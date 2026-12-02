package llm

import (
	"context"
	"crypto/sha256"
	"math"
)

type EmbeddingProvider interface {
	Name() string
	Dimensions() int
	Embed(context.Context, []string) ([][]float32, error)
}

type MockEmbeddingProvider struct{ dimensions int }

func NewMockEmbeddingProvider(dimensions int) *MockEmbeddingProvider {
	if dimensions < 1 {
		dimensions = 64
	}
	return &MockEmbeddingProvider{dimensions: dimensions}
}

func (p *MockEmbeddingProvider) Name() string    { return "mock-embedding" }
func (p *MockEmbeddingProvider) Dimensions() int { return p.dimensions }

func (p *MockEmbeddingProvider) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, 0, len(texts))
	for _, text := range texts {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		sum := sha256.Sum256([]byte(text))
		vector := make([]float32, p.dimensions)
		var norm float64
		for index := range vector {
			value := float64(int(sum[index%len(sum)])-127) / 127
			vector[index] = float32(value)
			norm += value * value
		}
		if norm == 0 {
			vector[0] = 1
			out = append(out, vector)
			continue
		}
		scale := 1 / math.Sqrt(norm)
		for index := range vector {
			vector[index] = float32(float64(vector[index]) * scale)
		}
		out = append(out, vector)
	}
	return out, nil
}
