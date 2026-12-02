package knowledge

import (
	"context"
	"testing"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

func TestBM25RanksRareRelevantDocumentFirst(t *testing.T) {
	index := NewBM25Index(NewSimpleTokenizer(), 1.2, 0.75)
	index.Add(domain.Document{ID: "a", Title: "stream design", Content: "common streaming content"})
	index.Add(domain.Document{ID: "b", Title: "async retry", Content: "queue retry idempotency"})
	hits := index.Search(context.Background(), "idempotency retry", 2)
	if len(hits) == 0 || hits[0].Document.ID != "b" {
		t.Fatalf("unexpected hits: %+v", hits)
	}
}
