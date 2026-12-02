package knowledge

import "github.com/huiweihuang/ai_demo/internal/domain"

func NewDefaultStore() *Store { return NewStore(DefaultDocuments()) }

func NewDefaultSources() []*Store {
	docs := DefaultDocuments()
	product := []domain.Document{docs[0], docs[1], docs[3]}
	engineering := []domain.Document{docs[2], docs[5], {
		ID: "doc-generic-platform", Title: "General platform engineering notes",
		Tags:    []string{"platform", "engineering"},
		Content: "A general platform note about streaming, async generation, retrieval and citations. It repeats common terms but does not describe a specific implementation.",
	}}
	operations := []domain.Document{docs[4], {
		ID: "doc-ops-notes", Title: "Operations and reliability notes",
		Tags:    []string{"operations", "reliability"},
		Content: "General operational notes about payments, fulfillment, retries and idempotent callbacks.",
	}}
	return []*Store{
		NewNamedStore("product", product),
		NewNamedStore("engineering", engineering),
		NewNamedStore("operations", operations),
	}
}

func DefaultDocuments() []domain.Document {
	return []domain.Document{
		{
			ID: "doc-streaming", Title: "Streaming chat and async generation",
			Tags:    []string{"sse", "streaming", "async", "llm"},
			Content: "For an AI learning product, stream the first response as soon as possible, then emit token events and a final snapshot. Long-running lesson generation should move to an async job with a job id, idempotency key, retry loop and status polling. Keep the live stream and the stored conversation consistent. 流式对话需要首包快、事件可恢复、最终快照唯一。",
		},
		{
			ID: "doc-rag", Title: "RAG retrieval and citations",
			Tags:    []string{"rag", "retrieval", "citation"},
			Content: "A practical RAG service separates document ingestion, retrieval and answer generation. Return citation ids with every answer, preserve the retrieved snippet, and measure retrieval hit rate and citation coverage. 检索增强生成需要可追踪的引用和评测闭环。",
		},
		{
			ID: "doc-jobs", Title: "Async task queue and reliability",
			Tags:    []string{"queue", "worker", "retry", "idempotency"},
			Content: "Use a bounded worker pool for expensive LLM calls. Each task should have a stable id, state transitions, timeout, retry policy and a dead-letter path. Avoid unbounded goroutines and make task status observable. 异步任务需要幂等、超时、重试和可观测性。",
		},
		{
			ID: "doc-eval", Title: "AI evaluation and quality gates",
			Tags:    []string{"evaluation", "quality", "regression"},
			Content: "Build a small evaluation set from real user questions. Track retrieval hit rate, citation coverage, keyword coverage, latency and failure rate. Run the same cases before and after prompt or model changes. AI 评测要覆盖检索、生成、引用和延迟。",
		},
		{
			ID: "doc-order", Title: "Order fulfillment and idempotent payments",
			Tags:    []string{"order", "payment", "fulfillment", "idempotency"},
			Content: "An order service should separate order creation, payment callback, entitlement fulfillment and notification side effects. Payment callbacks must be idempotent, refunds must reclaim entitlements, and every channel should share one fulfillment entry point. 订单履约要区分实时回调与补偿同步，保证幂等和可恢复。",
		},
		{
			ID: "doc-content", Title: "Content publishing pipeline",
			Tags:    []string{"content", "pipeline", "release"},
			Content: "A content platform should validate and version course assets before publishing. Use queue-based processing, idempotent consumers, environment promotion and audit logs. 内容中台需要校验、版本、发布、回滚和审计。",
		},
	}
}
