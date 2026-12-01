package opencode

import (
	"testing"

	"mygo-work/internal/agent"
)

func TestHistorySnippet(t *testing.T) {
	history := agent.History{Messages: []agent.Message{
		{Role: "user", Parts: []agent.Part{{Kind: "text", Text: "Please fix the build"}}},
		{Role: "assistant", Parts: []agent.Part{
			{Kind: "reasoning", Text: "Smoke file created in reasoning"},
			{Kind: "text", Text: "Smoke file created successfully."},
		}},
	}}
	snippet, ok := historySnippet(history, "FILE CREATED")
	if !ok || snippet == "" {
		t.Fatalf("historySnippet() = %q, %v", snippet, ok)
	}
	if _, ok := historySnippet(history, "missing"); ok {
		t.Fatal("historySnippet matched missing text")
	}
}
