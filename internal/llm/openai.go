package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/huiweihuang/go-libs-hw/httpoperate"
	"github.com/huiweihuang/ai_demo/internal/domain"
)

type OpenAICompatibleProvider struct {
	baseURL string
	apiKey  string
	model   string
	client  *http.Client
}

func NewOpenAICompatibleProvider(baseURL, apiKey, model string, client *http.Client) *OpenAICompatibleProvider {
	if client == nil {
		client = &http.Client{Timeout: 45 * time.Second}
	}
	return &OpenAICompatibleProvider{baseURL: strings.TrimRight(baseURL, "/"), apiKey: apiKey, model: model, client: client}
}

func (p *OpenAICompatibleProvider) Name() string { return "openai-compatible" }

func (p *OpenAICompatibleProvider) Generate(ctx context.Context, req Request) (string, error) {
	answer, _, err := p.GenerateWithUsage(ctx, req)
	return answer, err
}

func (p *OpenAICompatibleProvider) GenerateWithUsage(ctx context.Context, req Request) (string, domain.TokenUsage, error) {
	payload := map[string]any{
		"model": p.model, "temperature": 0.2,
		"messages": []map[string]string{
			{"role": "system", "content": "You are a concise AI application backend assistant. Use the provided context and cite sources by title."},
			{"role": "user", "content": buildPrompt(req)},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", domain.TokenUsage{}, err
	}
	client := httpoperate.MakeServiceClient(p.client, httpoperate.WithJsonFormat())
	resp, err := client.Request(ctx, &httpoperate.RestyRequest{
		Method: http.MethodPost,
		Url:    p.baseURL + "/chat/completions",
		Header: map[string]string{"Authorization": "Bearer " + p.apiKey},
		Body:   body,
	})
	if err != nil {
		return "", domain.TokenUsage{}, err
	}
	data := resp.Body()
	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		return "", domain.TokenUsage{}, fmt.Errorf("llm status %d: %s", resp.StatusCode(), string(data))
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return "", domain.TokenUsage{}, err
	}
	if len(parsed.Choices) == 0 {
		return "", domain.TokenUsage{}, fmt.Errorf("llm returned no choices")
	}
	answer := parsed.Choices[0].Message.Content
	usage := domain.TokenUsage{PromptTokens: parsed.Usage.PromptTokens, CompletionTokens: parsed.Usage.CompletionTokens, TotalTokens: parsed.Usage.TotalTokens}
	if usage.TotalTokens == 0 {
		usage = EstimateUsage(req, answer)
	}
	return answer, usage, nil
}

func buildPrompt(req Request) string {
	var b strings.Builder
	b.WriteString("Question: ")
	b.WriteString(req.Question)
	b.WriteString("\n\nContext:\n")
	for i, item := range req.Context {
		b.WriteString(fmt.Sprintf("[%d] %s\n", i+1, item))
	}
	return b.String()
}
