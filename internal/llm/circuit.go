package llm

import (
	"context"
	"errors"
	"time"

	"github.com/huiweihuang/ai_demo/internal/domain"
	"github.com/huiweihuang/ai_demo/internal/guard"
)

var ErrCircuitOpen = errors.New("llm circuit open")

type CircuitProvider struct {
	inner   Provider
	breaker *guard.CircuitBreaker
}

func NewCircuitProvider(inner Provider, failureThreshold int, cooldown time.Duration) *CircuitProvider {
	return &CircuitProvider{inner: inner, breaker: guard.NewCircuitBreaker(failureThreshold, cooldown)}
}

func (p *CircuitProvider) Name() string { return p.inner.Name() }

func (p *CircuitProvider) Generate(ctx context.Context, req Request) (string, error) {
	if !p.breaker.Allow() {
		return "", ErrCircuitOpen
	}
	answer, err := p.inner.Generate(ctx, req)
	p.observe(err)
	return answer, err
}

func (p *CircuitProvider) GenerateWithUsage(ctx context.Context, req Request) (string, domain.TokenUsage, error) {
	if !p.breaker.Allow() {
		return "", domain.TokenUsage{}, ErrCircuitOpen
	}
	if provider, ok := p.inner.(UsageProvider); ok {
		answer, usage, err := provider.GenerateWithUsage(ctx, req)
		p.observe(err)
		return answer, usage, err
	}
	answer, err := p.inner.Generate(ctx, req)
	p.observe(err)
	return answer, EstimateUsage(req, answer), err
}

func (p *CircuitProvider) Stream(ctx context.Context, req Request, emit func(string) error) error {
	if !p.breaker.Allow() {
		return ErrCircuitOpen
	}
	var err error
	if streaming, ok := p.inner.(StreamingProvider); ok {
		err = streaming.Stream(ctx, req, emit)
	} else {
		var answer string
		answer, err = p.inner.Generate(ctx, req)
		if err == nil {
			err = emit(answer)
		}
	}
	p.observe(err)
	return err
}

func (p *CircuitProvider) observe(err error) {
	if err != nil {
		p.breaker.Failure()
		return
	}
	p.breaker.Success()
}
