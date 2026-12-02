package memory

import (
	"context"
	"strings"
	"testing"
)

func TestManagerCompressesOldTurns(t *testing.T) {
	manager := NewManager(NewInMemoryStore(), Options{MaxTurns: 4, MaxTokens: 140})
	ctx := context.Background()
	for i := 0; i < 20; i++ {
		if err := manager.Record(ctx, "s1", "user turn with context", "assistant answer with detail"); err != nil {
			t.Fatal(err)
		}
	}
	contextText, info, err := manager.Context(ctx, "s1")
	if err != nil {
		t.Fatal(err)
	}
	if info.Turns != 20 {
		t.Fatalf("expected 20 total turns, got %d", info.Turns)
	}
	if !info.Summarized {
		t.Fatal("expected old turns to be summarized")
	}
	if info.KeptTurns > 4 {
		t.Fatalf("kept too many turns: %d", info.KeptTurns)
	}
	if !strings.Contains(contextText, "Summary") {
		t.Fatalf("summary missing from context: %s", contextText)
	}
}
