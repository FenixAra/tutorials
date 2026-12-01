// Package smoke is an ECS blue/green lifecycle hook that smoke tests the
// green service revision through the ALB test listener rule before any
// production traffic reaches it.
package smoke

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
)

// Event is what ECS sends to a Lambda lifecycle hook.
type Event struct {
	ExecutionID      string `json:"executionId"`
	LifecycleStage   string `json:"lifecycleStage"`
	ResourceArn      string `json:"resourceArn"`
	ExecutionDetails struct {
		ServiceArn               string         `json:"serviceArn"`
		TargetServiceRevisionArn string         `json:"targetServiceRevisionArn"`
		TestTrafficWeights       map[string]int `json:"testTrafficWeights"`
		ProductionTrafficWeights map[string]int `json:"productionTrafficWeights"`
	} `json:"executionDetails"`
	HookDetails map[string]any `json:"hookDetails"`
}

// Response tells ECS what to do next.
type Response struct {
	HookStatus    string         `json:"hookStatus"` // SUCCEEDED, FAILED or IN_PROGRESS
	CallBackDelay int            `json:"callBackDelay,omitempty"`
	HookDetails   map[string]any `json:"hookDetails,omitempty"`
}

type Hook struct {
	BaseURL    string            // e.g. http://my-alb-123.ap-south-1.elb.amazonaws.com
	TestHeader map[string]string // the header the test listener rule matches
	HTTP       *http.Client
	Log        *slog.Logger
	MaxTries   int // IN_PROGRESS retries before giving up
}

// RollingBack is true when production traffic is moving back to blue.
// ECS re-invokes the traffic shift hooks during a rollback; never block that.
// Only the *_TRAFFIC_SHIFT stages count: PRE_PRODUCTION_TRAFFIC_SHIFT has the
// same weights (green 0, blue 100) on a normal forward deployment.
func (e Event) RollingBack() bool {
	d := e.ExecutionDetails
	weights := d.ProductionTrafficWeights
	switch e.LifecycleStage {
	case "PRODUCTION_TRAFFIC_SHIFT":
	case "TEST_TRAFFIC_SHIFT":
		weights = d.TestTrafficWeights
	default:
		return false
	}
	w, ok := weights[d.TargetServiceRevisionArn]
	return ok && w == 0 && len(weights) > 1 && sum(weights) == 100
}

func sum(m map[string]int) int {
	t := 0
	for _, v := range m {
		t += v
	}
	return t
}

func (h *Hook) Handle(ctx context.Context, ev Event) (Response, error) {
	log := h.Log.With("stage", ev.LifecycleStage, "execution", ev.ExecutionID)
	if ev.RollingBack() {
		log.Info("rollback in progress, not testing")
		return Response{HookStatus: "SUCCEEDED"}, nil
	}
	try := 1
	if v, ok := ev.HookDetails["try"].(float64); ok {
		try = int(v) + 1
	}
	err := h.run(ctx)
	switch {
	case err == nil:
		log.Info("smoke test passed", "try", try)
		return Response{HookStatus: "SUCCEEDED"}, nil
	case try < h.MaxTries:
		// Green may still be registering with the test rule; ask ECS to call again.
		log.Warn("smoke test failed, will retry", "try", try, "err", err)
		return Response{HookStatus: "IN_PROGRESS", CallBackDelay: 20, HookDetails: map[string]any{"try": try}}, nil
	default:
		log.Error("smoke test failed, rolling back", "try", try, "err", err)
		return Response{HookStatus: "FAILED"}, nil
	}
}

// run checks shorty's endpoints end to end on the green tasks.
func (h *Hook) run(ctx context.Context) error {
	if _, err := h.do(ctx, http.MethodGet, "/readyz", "", http.StatusOK); err != nil {
		return err
	}
	body, err := h.do(ctx, http.MethodPost, "/links", `{"url":"https://example.com/smoke"}`, http.StatusCreated)
	if err != nil {
		return err
	}
	var l struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(body, &l); err != nil || l.Code == "" {
		return fmt.Errorf("POST /links: bad body %q", body)
	}
	defer h.do(context.WithoutCancel(ctx), http.MethodDelete, "/links/"+l.Code, "", http.StatusNoContent)
	if _, err := h.do(ctx, http.MethodGet, "/"+l.Code, "", http.StatusFound); err != nil {
		return err
	}
	return nil
}

func (h *Hook) do(ctx context.Context, method, path, body string, want int) ([]byte, error) {
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(h.BaseURL, "/")+path, r)
	if err != nil {
		return nil, err
	}
	for k, v := range h.TestHeader {
		req.Header.Set(k, v)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := h.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode != want {
		return b, fmt.Errorf("%s %s: got %d, want %d: %s", method, path, resp.StatusCode, want, bytes.TrimSpace(b))
	}
	return b, nil
}
