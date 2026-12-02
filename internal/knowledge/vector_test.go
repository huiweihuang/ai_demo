package knowledge

import (
	"context"
	"testing"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

func TestInMemoryVectorStoreRanksByCosine(t *testing.T) {
	store := NewInMemoryVectorStore()
	store.Upsert(VectorRecord{Source: "s", Embedding: []float32{1, 0}, Document: domain.Document{ID: "a"}})
	store.Upsert(VectorRecord{Source: "s", Embedding: []float32{0, 1}, Document: domain.Document{ID: "b"}})
	hits := store.Search(context.Background(), "s", []float32{1, 0}, 2, 0)
	if len(hits) != 2 || hits[0].Document.ID != "a" {
		t.Fatalf("unexpected hits: %+v", hits)
	}
}
