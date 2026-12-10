package agent

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/amemiya02/deepseekcode/internal/llm"
	"github.com/amemiya02/deepseekcode/internal/permissions"
	"github.com/amemiya02/deepseekcode/internal/tools"
)

// TestMaxStepsBudgetIsPerRun pins the fix for the cumulative step cap: an
// Agent reused across prompts (dsc serve / ACP, the TUI) must give every Run a
// fresh budget. Before the fix the ledger length was compared directly, so once
// a session had spent its budget every later prompt stopped after one step.
func TestMaxStepsBudgetIsPerRun(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		emitSSE(w,
			`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"c1","type":"function","function":{"name":"bash","arguments":"{\"command\":\"true\"}"}}]}}]}`,
			`{"choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":10,"completion_tokens":2,"total_tokens":12}}`,
		)
	}))
	defer srv.Close()

	cwd := t.TempDir()
	reg := tools.New()
	tools.RegisterBuiltins(reg, 1024, 1024, cwd)
	pol := permissions.New(permissions.ModeYolo, cwd, nil, nil, nil)

	client := llm.NewClient("k", srv.URL)
	a := New(client, reg, pol, "test-model")
	a.System = "sys"
	// Same shape as the constructor default, but with a budget small enough to
	// exhaust inside a test.
	a.StopWhen = []StopCondition{a.maxSteps(2), a.loopDetection(5, 3)}

	reason, err := a.Run(context.Background(), "first")
	if err != nil {
		t.Fatalf("first Run: %v", err)
	}
	if reason != StopMaxSteps {
		t.Fatalf("first Run reason = %v, want %v", reason, StopMaxSteps)
	}
	if got := len(a.steps); got != 2 {
		t.Fatalf("first Run used %d steps, want 2", got)
	}

	reason, err = a.Run(context.Background(), "second")
	if err != nil {
		t.Fatalf("second Run: %v", err)
	}
	if reason != StopMaxSteps {
		t.Fatalf("second Run reason = %v, want %v", reason, StopMaxSteps)
	}
	// A fresh budget means the second prompt gets 2 more steps (ledger 2 -> 4).
	// With the old cumulative comparison it would stop after 1 (ledger 2 -> 3).
	if got := len(a.steps); got != 4 {
		t.Fatalf("after second Run ledger = %d, want 4 (second prompt must get a full budget)", got)
	}
}
