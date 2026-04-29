package sagewai

import (
	"encoding/json"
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
