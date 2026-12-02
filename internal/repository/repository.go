package repository

import (
	"context"

	"github.com/huiweihuang/ai_demo/internal/domain"
	"github.com/huiweihuang/ai_demo/internal/knowledge"
	"github.com/huiweihuang/ai_demo/internal/memory"
)

type KnowledgeRepository interface {
	Documents(context.Context) ([]domain.Document, error)
	DocumentsBySource(context.Context, string) ([]domain.Document, error)
	Sources(context.Context) ([]string, error)
	SearchBM25(context.Context, string, string, int) ([]domain.RetrievalHit, error)
}

type JobRepository interface {
	Save(context.Context, domain.Job) error
	Get(context.Context, string) (domain.Job, bool, error)
	FindByIdempotencyKey(context.Context, string) (domain.Job, bool, error)
}

type TraceRepository interface {
	Save(context.Context, domain.TraceRecord) error
	Get(context.Context, string) (domain.TraceRecord, bool, error)
	Snapshot(context.Context, int) ([]domain.TraceRecord, error)
}

type Repositories struct {
	Knowledge KnowledgeRepository
	Jobs      JobRepository
	Traces    TraceRepository
	Memory    memory.Store
	Vectors   knowledge.VectorStore
}

var Default *Repositories
