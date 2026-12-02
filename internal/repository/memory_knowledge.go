package repository

import (
	"context"
	"sort"

	"github.com/huiweihuang/ai_demo/internal/domain"
	"github.com/huiweihuang/ai_demo/internal/knowledge"
)

type inMemoryKnowledgeRepository struct {
	stores map[string]*knowledge.Store
}

func NewInMemoryKnowledgeRepository() KnowledgeRepository {
	stores := make(map[string]*knowledge.Store)
	for _, store := range knowledge.NewDefaultSources() {
		stores[store.Name()] = store
	}
	return &inMemoryKnowledgeRepository{stores: stores}
}

func (r *inMemoryKnowledgeRepository) Documents(context.Context) ([]domain.Document, error) {
	out := make([]domain.Document, 0)
	for _, store := range r.stores {
		out = append(out, store.Documents()...)
	}
	return out, nil
}

func (r *inMemoryKnowledgeRepository) DocumentsBySource(_ context.Context, source string) ([]domain.Document, error) {
	store, ok := r.stores[source]
	if !ok {
		return nil, nil
	}
	return store.Documents(), nil
}

func (r *inMemoryKnowledgeRepository) Sources(context.Context) ([]string, error) {
	out := make([]string, 0, len(r.stores))
	for source := range r.stores {
		out = append(out, source)
	}
	sort.Strings(out)
	return out, nil
}

func (r *inMemoryKnowledgeRepository) SearchBM25(ctx context.Context, source, query string, topK int) ([]domain.RetrievalHit, error) {
	store, ok := r.stores[source]
	if !ok {
		return nil, nil
	}
	return store.Search(ctx, query, topK)
}
