package knowledge

import (
	"context"
	"math"
	"sort"
	"sync"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

type VectorRecord struct {
	Source    string          `json:"source"`
	Document  domain.Document `json:"document"`
	Embedding []float32       `json:"embedding"`
}

type VectorStore interface {
	Upsert(VectorRecord) error
	Search(context.Context, string, []float32, int, float64) []domain.RetrievalHit
}

type InMemoryVectorStore struct {
	mu      sync.RWMutex
	records map[string]VectorRecord
}

func NewInMemoryVectorStore() *InMemoryVectorStore {
	return &InMemoryVectorStore{records: map[string]VectorRecord{}}
}

func (s *InMemoryVectorStore) Upsert(record VectorRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records[record.Source+":"+record.Document.ID] = record
	return nil
}

func (s *InMemoryVectorStore) Search(ctx context.Context, source string, query []float32, topK int, minScore float64) []domain.RetrievalHit {
	if err := ctx.Err(); err != nil {
		return nil
	}
	if topK <= 0 {
		topK = 3
	}
	s.mu.RLock()
	hits := make([]domain.RetrievalHit, 0)
	for _, record := range s.records {
		if record.Source != source {
			continue
		}
		score := cosine(query, record.Embedding)
		if score < minScore {
			continue
		}
		hits = append(hits, domain.RetrievalHit{Document: record.Document, Score: score, CoarseScore: score, VectorScore: score, Source: source, Snippet: snippet(record.Document.Content, nil)})
	}
	s.mu.RUnlock()
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	if len(hits) > topK {
		hits = hits[:topK]
	}
	return hits
}

func cosine(a, b []float32) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, normA, normB float64
	for index := range a {
		dot += float64(a[index] * b[index])
		normA += float64(a[index] * a[index])
		normB += float64(b[index] * b[index])
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}
