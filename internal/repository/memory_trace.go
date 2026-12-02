package repository

import (
	"context"
	"sync"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

type inMemoryTraceRepository struct {
	mu      sync.RWMutex
	records map[string]domain.TraceRecord
	order   []string
}

func NewInMemoryTraceRepository() TraceRepository {
	return &inMemoryTraceRepository{records: map[string]domain.TraceRecord{}}
}

func (r *inMemoryTraceRepository) Save(ctx context.Context, record domain.TraceRecord) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records[record.ID] = record
	r.order = append(r.order, record.ID)
	return nil
}

func (r *inMemoryTraceRepository) Get(ctx context.Context, id string) (domain.TraceRecord, bool, error) {
	if err := ctx.Err(); err != nil {
		return domain.TraceRecord{}, false, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	record, ok := r.records[id]
	return record, ok, nil
}

func (r *inMemoryTraceRepository) Snapshot(ctx context.Context, limit int) ([]domain.TraceRecord, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	start := 0
	if limit > 0 && len(r.order) > limit {
		start = len(r.order) - limit
	}
	out := make([]domain.TraceRecord, 0, len(r.order)-start)
	for _, id := range r.order[start:] {
		out = append(out, r.records[id])
	}
	return out, nil
}
