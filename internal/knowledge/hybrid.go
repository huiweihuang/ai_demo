package knowledge

import (
	"context"
	"sort"

	"github.com/huiweihuang/ai_demo/internal/domain"
	"github.com/huiweihuang/ai_demo/internal/llm"
)

type BM25Searcher interface {
	SearchBM25(context.Context, string, string, int) ([]domain.RetrievalHit, error)
}

type HybridOptions struct {
	BM25TopK       int
	VectorTopK     int
	FusionTopK     int
	RRFK           float64
	Alpha          float64
	VectorMinScore float64
}

type HybridRetriever struct {
	source   string
	bm25     BM25Searcher
	embedder llm.EmbeddingProvider
	vectors  VectorStore
	opts     HybridOptions
}

func NewHybridRetriever(source string, bm25 BM25Searcher, embedder llm.EmbeddingProvider, vectors VectorStore, opts HybridOptions) *HybridRetriever {
	if opts.BM25TopK < 1 {
		opts.BM25TopK = 20
	}
	if opts.VectorTopK < 1 {
		opts.VectorTopK = 20
	}
	if opts.FusionTopK < 1 {
		opts.FusionTopK = 8
	}
	if opts.RRFK <= 0 {
		opts.RRFK = 60
	}
	if opts.Alpha < 0 || opts.Alpha > 1 {
		opts.Alpha = 0.5
	}
	return &HybridRetriever{source: source, bm25: bm25, embedder: embedder, vectors: vectors, opts: opts}
}

func (r *HybridRetriever) Name() string { return r.source }

func (r *HybridRetriever) Search(ctx context.Context, query string, topK int) ([]domain.RetrievalHit, error) {
	bm25Hits, err := r.bm25.SearchBM25(ctx, r.source, query, r.opts.BM25TopK)
	if err != nil {
		return nil, err
	}
	if r.embedder == nil || r.vectors == nil {
		if len(bm25Hits) > topK {
			bm25Hits = bm25Hits[:topK]
		}
		return bm25Hits, nil
	}
	queryVectors, err := r.embedder.Embed(ctx, []string{query})
	if err != nil || len(queryVectors) == 0 {
		if len(bm25Hits) > topK {
			bm25Hits = bm25Hits[:topK]
		}
		return bm25Hits, nil
	}
	vectorHits := r.vectors.Search(ctx, r.source, queryVectors[0], r.opts.VectorTopK, r.opts.VectorMinScore)
	return fuseHits(bm25Hits, vectorHits, topK, r.opts), nil
}

func fuseHits(bm25Hits, vectorHits []domain.RetrievalHit, topK int, opts HybridOptions) []domain.RetrievalHit {
	byID := map[string]domain.RetrievalHit{}
	for index, hit := range bm25Hits {
		hit.BM25Score = hit.Score
		hit.BM25Rank = index + 1
		hit.FusionScore += opts.Alpha / (opts.RRFK + float64(index+1))
		byID[hit.Document.ID] = hit
	}
	for index, hit := range vectorHits {
		existing, ok := byID[hit.Document.ID]
		if !ok {
			existing = hit
			existing.Snippet = hit.Snippet
		}
		existing.VectorScore = hit.VectorScore
		existing.VectorRank = index + 1
		existing.FusionScore += (1 - opts.Alpha) / (opts.RRFK + float64(index+1))
		byID[hit.Document.ID] = existing
	}
	out := make([]domain.RetrievalHit, 0, len(byID))
	for _, hit := range byID {
		hit.Score = hit.FusionScore
		hit.CoarseScore = hit.FusionScore
		out = append(out, hit)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].FusionScore > out[j].FusionScore })
	limit := topK
	if limit < 1 || limit > opts.FusionTopK {
		limit = opts.FusionTopK
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}
