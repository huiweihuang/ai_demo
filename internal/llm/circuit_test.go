package llm

import (
	"context"
	"errors"
	"testing"
	"time"
)

type failingProvider struct{ calls int }

func (p *failingProvider) Name() string { return "failing" }
func (p *failingProvider) Generate(context.Context, Request) (string, error) {
	p.calls++
	return "", errors.New("provider unavailable")
}

func TestCircuitProviderOpensAfterFailure(t *testing.T) {
	inner := &failingProvider{}
	provider := NewCircuitProvider(inner, 1, time.Minute)
	if _, err := provider.Generate(context.Background(), Request{Question: "q"}); err == nil {
		t.Fatal("expected first failure")
	}
	if _, err := provider.Generate(context.Background(), Request{Question: "q"}); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("expected circuit open, got %v", err)
	}
	if inner.calls != 1 {
		t.Fatalf("expected one inner call, got %d", inner.calls)
	}
}
