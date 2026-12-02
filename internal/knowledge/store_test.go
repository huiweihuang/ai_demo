package knowledge

import (
	"context"
	"testing"
)

func TestSearchReturnsRelevantDocument(t *testing.T) {
	store := NewDefaultStore()
	hits, err := store.Search(context.Background(), "streaming async generation", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) == 0 {
		t.Fatal("expected at least one retrieval hit")
	}
	if hits[0].Document.ID != "doc-streaming" {
		t.Fatalf("expected streaming document first, got %q", hits[0].Document.ID)
	}
}
