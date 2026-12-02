package repository

import (
	"context"
	"sync"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

type inMemoryJobRepository struct {
	mu   sync.RWMutex
	jobs map[string]domain.Job
	idem map[string]string
}

func NewInMemoryJobRepository() JobRepository {
	return &inMemoryJobRepository{jobs: map[string]domain.Job{}, idem: map[string]string{}}
}

func (r *inMemoryJobRepository) Save(ctx context.Context, job domain.Job) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.jobs[job.ID] = job
	if job.IdempotencyKey != "" {
		r.idem[job.IdempotencyKey] = job.ID
	}
	return nil
}

func (r *inMemoryJobRepository) Get(ctx context.Context, id string) (domain.Job, bool, error) {
	if err := ctx.Err(); err != nil {
		return domain.Job{}, false, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	job, ok := r.jobs[id]
	return job, ok, nil
}

func (r *inMemoryJobRepository) FindByIdempotencyKey(ctx context.Context, key string) (domain.Job, bool, error) {
	if key == "" {
		return domain.Job{}, false, nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	id, ok := r.idem[key]
	if !ok {
		return domain.Job{}, false, nil
	}
	job, ok := r.jobs[id]
	return job, ok, nil
}
