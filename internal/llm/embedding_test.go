package llm

import (
	"context"
	"math"
	"testing"
)

func TestMockEmbeddingIsDeterministicAndNormalized(t *testing.T) {
	provider := NewMockEmbeddingProvider(16)
	first, err := provider.Embed(context.Background(), []string{"流式对话"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := provider.Embed(context.Background(), []string{"流式对话"})
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 1 || len(first[0]) != 16 {
		t.Fatalf("unexpected dimensions: %#v", first)
	}
	if first[0][0] != second[0][0] {
		t.Fatal("expected deterministic embeddings")
	}
	norm := 0.0
	for _, value := range first[0] {
		norm += float64(value * value)
	}
	if math.Abs(math.Sqrt(norm)-1) > 0.001 {
		t.Fatalf("expected normalized vector, norm=%f", math.Sqrt(norm))
	}
}
