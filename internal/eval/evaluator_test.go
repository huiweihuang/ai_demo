package eval

import (
	"context"
	"testing"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

type fakeProcessor struct{}

func (fakeProcessor) Generate(context.Context, domain.ChatRequest) (domain.GenerationResult, error) {
	return domain.GenerationResult{
		Answer:    "Use streaming and citations.",
		Citations: []domain.RetrievalHit{{Document: domain.Document{ID: "doc-streaming"}}},
	}, nil
}

func TestRunComputesCoreMetrics(t *testing.T) {
	report := NewEvaluator(fakeProcessor{}).Run(context.Background(), []domain.EvalCase{{
		ID: "case-1", Query: "streaming", ExpectedDocIDs: []string{"doc-streaming"}, ExpectedKeywords: []string{"streaming", "citations"},
	}})
	if report.CaseCount != 1 || report.RetrievalHitRate != 1 || report.CitationCoverage != 1 || report.PassRate != 1 {
		t.Fatalf("unexpected report: %+v", report)
	}
}
