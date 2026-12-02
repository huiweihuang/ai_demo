package jobs

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/huiweihuang/ai_demo/internal/domain"
	"github.com/huiweihuang/ai_demo/internal/observability"
	"github.com/huiweihuang/ai_demo/internal/repository"
)

type Processor interface {
	Generate(context.Context, domain.ChatRequest) (domain.GenerationResult, error)
}

type Queue struct {
	processor Processor
	tracer    *observability.Tracer
	repo      repository.JobRepository
	inputs    chan jobInput
	opts      QueueOptions
	pending   atomic.Int64
	ownerMu   sync.Mutex
	ownerJobs map[string]int
	wg        sync.WaitGroup
	closed    atomic.Bool
	seq       atomic.Uint64
}

type jobInput struct{ id, query, kind, owner string }

type QueueOptions struct {
	Workers        int
	MaxPendingJobs int
	MaxJobsPerUser int
}

func NewQueue(processor Processor, workers int) *Queue {
	return NewQueueWithOptions(processor, QueueOptions{Workers: workers})
}

func NewQueueWithTracer(processor Processor, workers int, tracer *observability.Tracer) *Queue {
	return NewQueueWithOptionsAndTracer(processor, QueueOptions{Workers: workers}, repository.NewInMemoryJobRepository(), tracer)
}

func NewQueueWithRepository(processor Processor, workers int, repo repository.JobRepository, tracer *observability.Tracer) *Queue {
	return NewQueueWithOptionsAndTracer(processor, QueueOptions{Workers: workers}, repo, tracer)
}

func NewQueueWithOptions(processor Processor, opts QueueOptions) *Queue {
	return NewQueueWithOptionsAndTracer(processor, opts, repository.NewInMemoryJobRepository(), observability.NewTracer(200))
}

func NewQueueWithOptionsAndTracer(processor Processor, opts QueueOptions, repo repository.JobRepository, tracer *observability.Tracer) *Queue {
	if opts.Workers < 1 {
		opts.Workers = 1
	}
	if opts.MaxPendingJobs < 1 {
		opts.MaxPendingJobs = 64
	}
	if tracer == nil {
		tracer = observability.NewTracer(200)
	}
	q := &Queue{processor: processor, tracer: tracer, repo: repo, opts: opts, inputs: make(chan jobInput, opts.MaxPendingJobs), ownerJobs: map[string]int{}}
	for i := 0; i < opts.Workers; i++ {
		q.wg.Add(1)
		go q.worker()
	}
	return q
}

func (q *Queue) Submit(ctx context.Context, query, kind string, idempotencyKey ...string) domain.Job {
	key := ""
	if len(idempotencyKey) > 0 {
		key = idempotencyKey[0]
	}
	return q.SubmitWithOwner(ctx, query, kind, key, "")
}

func (q *Queue) SubmitWithOwner(ctx context.Context, query, kind, key, owner string) domain.Job {
	if key != "" {
		if job, ok, _ := q.repo.FindByIdempotencyKey(ctx, key); ok {
			return job
		}
	}
	now := time.Now()
	job := domain.Job{ID: fmt.Sprintf("job-%d-%d", now.UnixNano(), q.seq.Add(1)), Status: "queued", Kind: kind, Query: query, IdempotencyKey: key, Attempts: 0, MaxAttempts: 3, CreatedAt: now, UpdatedAt: now}
	if q.closed.Load() || !q.reserve(owner) {
		job.Status = "rejected"
		job.Error = "job queue is full"
		job.IdempotencyKey = ""
		_ = q.repo.Save(ctx, job)
		return job
	}
	if err := q.repo.Save(ctx, job); err != nil {
		q.release(owner)
		job.Status = "failed"
		job.Error = err.Error()
		return job
	}
	select {
	case q.inputs <- jobInput{id: job.ID, query: query, kind: kind, owner: owner}:
	default:
		q.release(owner)
		job.Status = "rejected"
		job.Error = "job queue is full"
		job.IdempotencyKey = ""
		job.UpdatedAt = time.Now()
		_ = q.repo.Save(ctx, job)
	case <-ctx.Done():
		q.release(owner)
		q.fail(job.ID, ctx.Err(), "", "failed")
	}
	return job
}

func (q *Queue) reserve(owner string) bool {
	if q.pending.Load() >= int64(q.opts.MaxPendingJobs) {
		return false
	}
	q.ownerMu.Lock()
	defer q.ownerMu.Unlock()
	if owner != "" && q.opts.MaxJobsPerUser > 0 && q.ownerJobs[owner] >= q.opts.MaxJobsPerUser {
		return false
	}
	q.pending.Add(1)
	if owner != "" {
		q.ownerJobs[owner]++
	}
	return true
}

func (q *Queue) release(owner string) {
	q.pending.Add(-1)
	if owner == "" {
		return
	}
	q.ownerMu.Lock()
	defer q.ownerMu.Unlock()
	if q.ownerJobs[owner] <= 1 {
		delete(q.ownerJobs, owner)
	} else {
		q.ownerJobs[owner]--
	}
}

func (q *Queue) Get(id string) (domain.Job, bool) {
	job, ok, _ := q.repo.Get(context.Background(), id)
	return job, ok
}

func (q *Queue) Close() {
	if q.closed.CompareAndSwap(false, true) {
		close(q.inputs)
		q.wg.Wait()
	}
}

func (q *Queue) worker() {
	defer q.wg.Done()
	for input := range q.inputs {
		q.setRunning(input.id)
		ctx, trace := q.tracer.StartTrace(context.Background(), input.id, "job-"+input.id)
		var result domain.GenerationResult
		var err error
		for attempt := 1; attempt <= 3; attempt++ {
			q.setAttempt(input.id)
			result, err = q.processor.Generate(ctx, domain.ChatRequest{Query: input.query, SessionID: "job-" + input.id})
			if err == nil {
				break
			}
			if attempt < 3 {
				time.Sleep(time.Duration(attempt) * 50 * time.Millisecond)
			}
		}
		status := "ok"
		if err != nil {
			status = "error"
			q.fail(input.id, err, trace.ID(), "failed")
		} else {
			q.complete(input.id, result, trace.ID())
		}
		q.tracer.Finish(trace, status)
		q.release(input.owner)
	}
}

func (q *Queue) setRunning(id string) {
	job, ok, _ := q.repo.Get(context.Background(), id)
	if !ok {
		return
	}
	job.Status = "running"
	job.UpdatedAt = time.Now()
	_ = q.repo.Save(context.Background(), job)
}

func (q *Queue) setAttempt(id string) {
	job, ok, _ := q.repo.Get(context.Background(), id)
	if !ok {
		return
	}
	job.Attempts++
	job.UpdatedAt = time.Now()
	_ = q.repo.Save(context.Background(), job)
}

func (q *Queue) complete(id string, result domain.GenerationResult, traceID string) {
	job, ok, _ := q.repo.Get(context.Background(), id)
	if !ok {
		return
	}
	job.Status = "succeeded"
	job.Result = result.Answer
	job.TraceID = traceID
	job.UpdatedAt = time.Now()
	_ = q.repo.Save(context.Background(), job)
}

func (q *Queue) fail(id string, err error, traceID, status string) {
	job, ok, _ := q.repo.Get(context.Background(), id)
	if !ok {
		return
	}
	job.Status = status
	job.Error = err.Error()
	job.TraceID = traceID
	job.UpdatedAt = time.Now()
	_ = q.repo.Save(context.Background(), job)
}
