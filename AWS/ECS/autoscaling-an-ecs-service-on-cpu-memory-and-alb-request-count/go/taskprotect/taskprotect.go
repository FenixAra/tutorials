// Package taskprotect turns ECS task scale-in protection on and off from
// inside a task, through the ECS agent endpoint in $ECS_AGENT_URI.
// The task role needs ecs:UpdateTaskProtection (and ecs:GetTaskProtection).
package taskprotect

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"
)

// ErrNotOnECS means ECS_AGENT_URI is not set, e.g. when running locally.
var ErrNotOnECS = errors.New("taskprotect: ECS_AGENT_URI not set")

type Client struct {
	AgentURI string
	HTTP     *http.Client
}

// FromEnv returns a client for the current task.
func FromEnv() (*Client, error) {
	u := os.Getenv("ECS_AGENT_URI")
	if u == "" {
		return nil, ErrNotOnECS
	}
	return &Client{AgentURI: u, HTTP: &http.Client{Timeout: 5 * time.Second}}, nil
}

type stateResponse struct {
	Protection *struct {
		ExpirationDate    *string `json:"ExpirationDate"`
		ProtectionEnabled bool    `json:"ProtectionEnabled"`
		TaskArn           string  `json:"TaskArn"`
	} `json:"protection"`
	Failure *struct {
		Reason string `json:"Reason"`
	} `json:"failure"`
	Error *struct {
		Code    string `json:"Code"`
		Message string `json:"Message"`
	} `json:"error"`
}

// Set enables protection for up to minutes (1 to 2880), or disables it.
func (c *Client) Set(ctx context.Context, enabled bool, minutes int) error {
	body := map[string]any{"ProtectionEnabled": enabled}
	if enabled && minutes > 0 {
		body["ExpiresInMinutes"] = minutes
	}
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, c.AgentURI+"/task-protection/v1/state", bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var out stateResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return fmt.Errorf("taskprotect: status %d: %w", resp.StatusCode, err)
	}
	switch {
	case out.Error != nil:
		return fmt.Errorf("taskprotect: %s: %s", out.Error.Code, out.Error.Message)
	case out.Failure != nil:
		return fmt.Errorf("taskprotect: %s", out.Failure.Reason)
	case out.Protection == nil || out.Protection.ProtectionEnabled != enabled:
		return fmt.Errorf("taskprotect: unexpected response (status %d)", resp.StatusCode)
	}
	return nil
}

// While protects the task while fn runs and always tries to drop the
// protection afterwards, so a finished task doesn't block scale-in.
func (c *Client) While(ctx context.Context, minutes int, fn func(context.Context) error) error {
	if err := c.Set(ctx, true, minutes); err != nil {
		return err
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = c.Set(ctx, false, 0)
	}()
	return fn(ctx)
}
