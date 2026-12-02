package retrieval

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

type fakeRetriever struct {
	name string
	hit  *domain.RetrievalHit
	err  error
	wait time.Duration
}

func (f fakeRetriever) Name() string { return f.name }

func (f fakeRetriever) Search(ctx context.Context, query string, topK int) ([]domain.RetrievalHit, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(f.wait):
	}
	if f.err != nil {
		return nil, f.err
	}
	if f.hit == nil {
		return nil, nil
	}
	return []domain.RetrievalHit{*f.hit}, nil
}

func TestMultiRetrieverReturnsPartialResults(t *testing.T) {
	fast := fakeRetriever{name: "fast", hit: &domain.RetrievalHit{Document: domain.Document{ID: "doc-fast"}}}
	slow := fakeRetriever{name: "slow", wait: 100 * time.Millisecond}
	bad := fakeRetriever{name: "bad", err: errors.New("source unavailable")}
	multi := NewMulti([]Retriever{fast, slow, bad}, Options{Timeout: 20 * time.Millisecond, Concurrency: 3})

	results := multi.Search(context.Background(), "streaming", 5)
	if len(results) != 3 {
		t.Fatalf("expected 3 source results, got %d", len(results))
	}
	for _, result := range results {
		switch result.Source {
		case "fast":
			if len(result.Hits) != 1 || result.Error != "" {
				t.Fatalf("fast source failed: %+v", result)
			}
		default:
			if result.Error == "" {
				t.Fatalf("expected error for %s: %+v", result.Source, result)
			}
		}
	}
}
