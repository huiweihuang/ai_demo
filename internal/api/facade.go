package api

import (
	"context"

	"github.com/huiweihuang/ai_demo/internal/agent"
	"github.com/huiweihuang/ai_demo/internal/domain"
	"github.com/huiweihuang/ai_demo/internal/eval"
)

func ChatStream(ctx context.Context, req domain.ChatRequest, callbacks agent.Callbacks) (domain.GenerationResult, error) {
	return Default.Agent.Stream(ctx, req, callbacks)
}

func KnowledgeDocuments(ctx context.Context) ([]domain.Document, error) {
	return Default.Repositories.Knowledge.Documents(ctx)
}

func SubmitJob(ctx context.Context, query, kind, idempotencyKey, owner string) domain.Job {
	return Default.Queue.SubmitWithOwner(ctx, query, kind, idempotencyKey, owner)
}

func GetJob(ctx context.Context, id string) (domain.Job, bool, error) {
	return Default.Repositories.Jobs.Get(ctx, id)
}

func RunEval(ctx context.Context, cases []domain.EvalCase) domain.EvalReport {
	if len(cases) == 0 {
		cases = eval.DefaultCases()
	}
	return Default.Evaluator.Run(ctx, cases)
}

func EvalCases() []domain.EvalCase { return eval.DefaultCases() }

func GetTrace(ctx context.Context, id string) (domain.TraceRecord, bool, error) {
	return Default.Repositories.Traces.Get(ctx, id)
}
