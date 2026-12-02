package llm

import (
	"context"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

type Request struct {
	Question string
	Context  []string
}

type Provider interface {
	Name() string
	Generate(context.Context, Request) (string, error)
}

type UsageProvider interface {
	GenerateWithUsage(context.Context, Request) (string, domain.TokenUsage, error)
}

type StreamingProvider interface {
	Provider
	Stream(context.Context, Request, func(string) error) error
}
