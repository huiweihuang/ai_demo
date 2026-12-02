package llm

import (
	"context"
	"strings"
	"testing"
)

func TestMockProviderUsesContext(t *testing.T) {
	provider := NewMockProvider()
	answer, err := provider.Generate(context.Background(), Request{Question: "How?", Context: []string{"streaming keeps the first token fast", "async jobs protect the request path"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(answer, "streaming") || !strings.Contains(answer, "async jobs") {
		t.Fatalf("context missing from answer: %s", answer)
	}
}

func TestMockProviderStreamEmitsAnswer(t *testing.T) {
	provider := NewMockProvider()
	var b strings.Builder
	err := provider.Stream(context.Background(), Request{Question: "How?", Context: []string{"streaming keeps the first token fast"}}, func(chunk string) error {
		b.WriteString(chunk)
		return nil
	})
	if err != nil || b.Len() == 0 {
		t.Fatalf("stream failed: %v", err)
	}
}
