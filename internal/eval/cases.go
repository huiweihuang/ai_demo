package eval

import "github.com/huiweihuang/ai_demo/internal/domain"

func DefaultCases() []domain.EvalCase {
	return []domain.EvalCase{
		{ID: "streaming", Query: "How should I design streaming chat and async generation?", ExpectedDocIDs: []string{"doc-streaming"}, ExpectedKeywords: []string{"stream", "async", "job"}},
		{ID: "rag", Query: "How do I make RAG answers traceable?", ExpectedDocIDs: []string{"doc-rag"}, ExpectedKeywords: []string{"citation", "retrieval"}},
		{ID: "jobs", Query: "How should an async task queue handle retries and idempotency?", ExpectedDocIDs: []string{"doc-jobs"}, ExpectedKeywords: []string{"queue", "retry", "idempotency"}},
		{ID: "eval", Query: "How should I evaluate AI answers and retrieval quality?", ExpectedDocIDs: []string{"doc-eval"}, ExpectedKeywords: []string{"evaluation", "retrieval", "quality"}},
		{ID: "order", Query: "How should payment callbacks and order fulfillment work?", ExpectedDocIDs: []string{"doc-order"}, ExpectedKeywords: []string{"idempotent", "payment", "fulfillment"}},
		{ID: "content", Query: "How should content publishing and release work?", ExpectedDocIDs: []string{"doc-content"}, ExpectedKeywords: []string{"content", "publishing", "release"}},
	}
}
