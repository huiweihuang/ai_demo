package knowledge

import (
	"context"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

type Store struct {
	source    string
	docs      []domain.Document
	tokenizer Tokenizer
	index     *BM25Index
}

func NewStore(docs []domain.Document) *Store {
	return NewNamedStore("default", docs)
}

func NewNamedStore(source string, docs []domain.Document) *Store {
	return NewNamedStoreWithTokenizer(source, docs, DefaultTokenizer())
}

func NewNamedStoreWithTokenizer(source string, docs []domain.Document, tokenizer Tokenizer) *Store {
	store := &Store{source: source, docs: append([]domain.Document(nil), docs...), tokenizer: tokenizer}
	store.index = NewBM25Index(tokenizer, defaultBM25K1, defaultBM25B)
	store.index.Rebuild(store.docs)
	return store
}

func (s *Store) Name() string { return s.source }

func (s *Store) Documents() []domain.Document {
	return append([]domain.Document(nil), s.docs...)
}

func (s *Store) Search(ctx context.Context, query string, topK int) ([]domain.RetrievalHit, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	hits := s.index.Search(ctx, query, topK)
	for i := range hits {
		hits[i].Source = s.source
	}
	return hits, nil
}
