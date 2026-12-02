package repository

import (
	"context"

	"github.com/huiweihuang/ai_demo/internal/knowledge"
	"github.com/huiweihuang/ai_demo/internal/llm"
	"github.com/huiweihuang/ai_demo/internal/retrieval"
)

func NewKnowledgeRetrievers(ctx context.Context, repo KnowledgeRepository, embedder llm.EmbeddingProvider, vectors knowledge.VectorStore, opts knowledge.HybridOptions) ([]retrieval.Retriever, error) {
	sources, err := repo.Sources(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]retrieval.Retriever, 0, len(sources))
	for _, source := range sources {
		out = append(out, knowledge.NewHybridRetriever(source, repo, embedder, vectors, opts))
	}
	return out, nil
}
