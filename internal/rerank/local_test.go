package rerank

import (
	"context"
	"testing"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

func TestLocalRerankerPromotesTitleMatch(t *testing.T) {
	query := "How should I design streaming chat with async generation?"
	candidates := []domain.RetrievalHit{
		{Document: domain.Document{ID: "generic", Title: "General engineering overview", Content: "streaming async generation systems"}, Score: 100},
		{Document: domain.Document{ID: "expected", Title: "Streaming chat and async generation", Content: "Design a streaming chat service with async generation jobs."}, Score: 80},
	}
	hits, info, err := NewLocal().Rerank(context.Background(), query, candidates, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Document.ID != "expected" {
		t.Fatalf("unexpected rerank result: %+v", hits)
	}
	if info.CoarseTop1ID != "generic" || info.Top1ID != "expected" {
		t.Fatalf("unexpected rerank info: %+v", info)
	}
}
