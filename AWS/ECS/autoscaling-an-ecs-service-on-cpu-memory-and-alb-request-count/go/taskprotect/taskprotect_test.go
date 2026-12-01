package taskprotect

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeAgent mimics the ECS agent's task protection endpoint.
func fakeAgent(t *testing.T, denied bool) (*httptest.Server, *[]map[string]any) {
	var mu sync.Mutex
	var calls []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/task-protection/v1/state" {
			http.NotFound(w, r)
			return
		}
		var in map[string]any
		json.NewDecoder(r.Body).Decode(&in)
		mu.Lock()
		calls = append(calls, in)
		mu.Unlock()
		if denied {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"requestID":"r1","error":{"Arn":"arn:aws:ecs:ap-south-1:111122223333:task/shorty/abc","Code":"AccessDeniedException","Message":"not authorized to perform: ecs:UpdateTaskProtection"}}`))
			return
		}
		en := in["ProtectionEnabled"].(bool)
		json.NewEncoder(w).Encode(map[string]any{"protection": map[string]any{
			"ExpirationDate": nil, "ProtectionEnabled": en,
			"TaskArn": "arn:aws:ecs:ap-south-1:111122223333:task/shorty/abc",
		}})
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

func TestWhile(t *testing.T) {
	srv, calls := fakeAgent(t, false)
	t.Setenv("ECS_AGENT_URI", srv.URL)
	c, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	ran := false
	err = c.While(context.Background(), 30, func(context.Context) error { ran = true; return errors.New("job failed") })
	if !ran || err == nil || err.Error() != "job failed" {
		t.Fatalf("ran=%v err=%v", ran, err)
	}
	if len(*calls) != 2 {
		t.Fatalf("calls = %v", *calls)
	}
	if (*calls)[0]["ProtectionEnabled"] != true || (*calls)[0]["ExpiresInMinutes"] != float64(30) {
		t.Errorf("first call = %v", (*calls)[0])
	}
	if (*calls)[1]["ProtectionEnabled"] != false {
		t.Errorf("protection not removed after a failed job: %v", (*calls)[1])
	}
}

func TestAccessDenied(t *testing.T) {
	srv, _ := fakeAgent(t, true)
	c := &Client{AgentURI: srv.URL, HTTP: srv.Client()}
	err := c.Set(context.Background(), true, 10)
	if err == nil || !strings.Contains(err.Error(), "AccessDeniedException") {
		t.Fatalf("err = %v", err)
	}
}

func TestNotOnECS(t *testing.T) {
	t.Setenv("ECS_AGENT_URI", "")
	if _, err := FromEnv(); !errors.Is(err, ErrNotOnECS) {
		t.Fatalf("err = %v", err)
	}
}
