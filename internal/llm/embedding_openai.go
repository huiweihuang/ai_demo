package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/huiweihuang/go-libs-hw/httpoperate"
)

type OpenAIEmbeddingProvider struct {
	baseURL    string
	apiKey     string
	model      string
	dimensions int
	client     *http.Client
}

func NewOpenAIEmbeddingProvider(baseURL, apiKey, model string, dimensions int, client *http.Client) *OpenAIEmbeddingProvider {
	if dimensions < 1 {
		dimensions = 1536
	}
	return &OpenAIEmbeddingProvider{baseURL: strings.TrimRight(baseURL, "/"), apiKey: apiKey, model: model, dimensions: dimensions, client: client}
}

func (p *OpenAIEmbeddingProvider) Name() string    { return "openai-embedding" }
func (p *OpenAIEmbeddingProvider) Dimensions() int { return p.dimensions }

func (p *OpenAIEmbeddingProvider) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	body, err := json.Marshal(map[string]any{"model": p.model, "input": texts, "encoding_format": "float"})
	if err != nil {
		return nil, err
	}
	client := httpoperate.MakeServiceClient(p.client, httpoperate.WithJsonFormat())
	resp, err := client.Request(ctx, &httpoperate.RestyRequest{Method: http.MethodPost, Url: p.baseURL + "/embeddings", Header: map[string]string{"Authorization": "Bearer " + p.apiKey}, Body: body})
	if err != nil {
		return nil, err
	}
	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		return nil, fmt.Errorf("embedding status %d: %s", resp.StatusCode(), string(resp.Body()))
	}
	var parsed struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp.Body(), &parsed); err != nil {
		return nil, err
	}
	out := make([][]float32, 0, len(parsed.Data))
	for _, item := range parsed.Data {
		out = append(out, item.Embedding)
	}
	if len(out) != len(texts) {
		return nil, fmt.Errorf("embedding count mismatch: got %d want %d", len(out), len(texts))
	}
	return out, nil
}
