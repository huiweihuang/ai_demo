package jobs

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

type fakeProcessor struct{}

func (fakeProcessor) Generate(context.Context, domain.ChatRequest) (domain.GenerationResult, error) {
	return domain.GenerationResult{Answer: "async result"}, nil
}

type flakyProcessor struct{ calls int }

func (f *flakyProcessor) Generate(context.Context, domain.ChatRequest) (domain.GenerationResult, error) {
	f.calls++
	if f.calls < 2 {
		return domain.GenerationResult{}, errors.New("temporary")
	}
	return domain.GenerationResult{Answer: "retry result"}, nil
}

type blockingProcessor struct {
	started chan struct{}
	release chan struct{}
}

func (p *blockingProcessor) Generate(context.Context, domain.ChatRequest) (domain.GenerationResult, error) {
	select {
	case p.started <- struct{}{}:
	default:
	}
	<-p.release
	return domain.GenerationResult{Answer: "ok"}, nil
}

func TestSubmitCompletesJob(t *testing.T) {
	queue := NewQueue(fakeProcessor{}, 1)
	defer queue.Close()
	job := queue.Submit(context.Background(), "summarize this", "summary")
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		got, ok := queue.Get(job.ID)
		if ok && got.Status == "succeeded" {
			if got.Result != "async result" {
				t.Fatalf("unexpected result: %q", got.Result)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("job did not complete")
}

func TestQueueRetriesAndDeduplicatesJobs(t *testing.T) {
	processor := &flakyProcessor{}
	queue := NewQueue(processor, 1)
	defer queue.Close()
	job := queue.Submit(context.Background(), "retry", "summary", "idem-1")
	same := queue.Submit(context.Background(), "retry", "summary", "idem-1")
	if same.ID != job.ID {
		t.Fatalf("expected idempotent job id, got %s and %s", job.ID, same.ID)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		got, ok := queue.Get(job.ID)
		if ok && got.Status == "succeeded" {
			if got.Attempts < 2 || processor.calls < 2 {
				t.Fatalf("expected retry attempt, got %+v calls=%d", got, processor.calls)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("job did not complete after retry")
}

func TestQueueRejectsWhenPendingLimitReached(t *testing.T) {
	processor := &blockingProcessor{started: make(chan struct{}, 1), release: make(chan struct{})}
	queue := NewQueueWithOptions(processor, QueueOptions{Workers: 1, MaxPendingJobs: 1})
	defer queue.Close()
	first := queue.Submit(context.Background(), "first", "summary")
	<-processor.started
	second := queue.Submit(context.Background(), "second", "summary")
	close(processor.release)
	if second.Status != "rejected" {
		t.Fatalf("expected rejected job, got %+v first=%s", second, first.ID)
	}
}
