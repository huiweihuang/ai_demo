package llm

import (
	"context"
	"time"

	"github.com/huiweihuang/ai_demo/internal/domain"
	"github.com/huiweihuang/ai_demo/internal/guard"
)

type RetryProvider struct {
	inner    Provider
	attempts int
	backoff  time.Duration
}

func NewRetryProvider(inner Provider, attempts int, backoff time.Duration) *RetryProvider {
	if attempts < 1 {
		attempts = 2
	}
	if backoff <= 0 {
		backoff = 100 * time.Millisecond
	}
	return &RetryProvider{inner: inner, attempts: attempts, backoff: backoff}
}

func (p *RetryProvider) Name() string { return p.inner.Name() }

func (p *RetryProvider) Generate(ctx context.Context, req Request) (string, error) {
	var answer string
	err := guard.Retry(ctx, p.attempts, p.backoff, func() error {
		var innerErr error
		answer, innerErr = p.inner.Generate(ctx, req)
		return innerErr
	})
	return answer, err
}

func (p *RetryProvider) GenerateWithUsage(ctx context.Context, req Request) (string, domain.TokenUsage, error) {
	var answer string
	var usage domain.TokenUsage
	err := guard.Retry(ctx, p.attempts, p.backoff, func() error {
		var innerErr error
		if provider, ok := p.inner.(UsageProvider); ok {
			answer, usage, innerErr = provider.GenerateWithUsage(ctx, req)
			return innerErr
		}
		answer, innerErr = p.inner.Generate(ctx, req)
		usage = EstimateUsage(req, answer)
		return innerErr
	})
	return answer, usage, err
}

func (p *RetryProvider) Stream(ctx context.Context, req Request, emit func(string) error) error {
	if streaming, ok := p.inner.(StreamingProvider); ok {
		return streaming.Stream(ctx, req, emit)
	}
	answer, err := p.Generate(ctx, req)
	if err != nil {
		return err
	}
	return emit(answer)
}

func EstimateUsage(req Request, answer string) domain.TokenUsage {
	prompt := len([]rune(req.Question))/2 + 1
	for _, item := range req.Context {
		prompt += len([]rune(item))/2 + 1
	}
	completion := len([]rune(answer))/2 + 1
	return domain.TokenUsage{PromptTokens: prompt, CompletionTokens: completion, TotalTokens: prompt + completion}
}
