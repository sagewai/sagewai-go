package sagewai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExecutionModeJSON(t *testing.T) {
	for _, mode := range []ExecutionMode{
		ExecutionModeBare, ExecutionModeSandboxed, ExecutionModeIdentity,
		ExecutionModeFull, ExecutionModeFullJIT,
	} {
		b, err := json.Marshal(mode)
		if err != nil {
			t.Fatalf("marshal %s: %v", mode, err)
		}
		var got ExecutionMode
		if err := json.Unmarshal(b, &got); err != nil {
			t.Fatalf("unmarshal %s: %v", mode, err)
		}
		if got != mode {
			t.Fatalf("round-trip: got %s, want %s", got, mode)
		}
	}
}

func TestEnqueueRequestSerialization(t *testing.T) {
	req := EnqueueRequest{
		InputData:           map[string]any{"brief": "build a portfolio site"},
		ExecutionMode:       ExecutionModeFull,
		SecurityProfileRef:  "customer-portfolio",
		ArtifactDestination: &ArtifactDestination{Type: "github", Target: "org/repo"},
	}
	b, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	want := `{"input_data":{"brief":"build a portfolio site"},"execution_mode":"full","security_profile_ref":"customer-portfolio","artifact_destination":{"type":"github","target":"org/repo"}}`
	if string(b) != want {
		t.Fatalf("got %s, want %s", b, want)
	}
}

func TestEnqueueRun(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/api/v1/workflows/enqueue" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var got map[string]any
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if got["workflow_name"] != "build-site" {
			t.Fatalf("workflow_name: got %v, want build-site", got["workflow_name"])
		}
		if got["execution_mode"] != "full" {
			t.Fatalf("execution_mode: got %v, want full", got["execution_mode"])
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(EnqueueResponse{RunID: "abc123", Status: "pending"})
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithAPIKey("test"))
	resp, err := client.EnqueueRun(context.Background(), "build-site", &EnqueueRequest{
		InputData:     map[string]any{"brief": "..."},
		ExecutionMode: ExecutionModeFull,
	})
	if err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	if resp.RunID != "abc123" || resp.Status != "pending" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestGetWorkflowRun(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/workflows/runs/abc123" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(WorkflowRun{
			WorkflowName:  "build-site",
			RunID:         "abc123",
			Status:        "completed",
			ExecutionMode: ExecutionModeFull,
		})
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithAPIKey("test"))
	run, err := client.GetWorkflowRun(context.Background(), "abc123")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if run.Status != "completed" {
		t.Fatalf("status: got %s, want completed", run.Status)
	}
}
