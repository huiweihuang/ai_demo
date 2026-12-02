package retrieval

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/huiweihuang/ai_demo/internal/domain"
	"github.com/huiweihuang/ai_demo/internal/guard"
)

type Retriever interface {
	Name() string
	Search(context.Context, string, int) ([]domain.RetrievalHit, error)
}

type Options struct {
	Timeout          time.Duration
	Concurrency      int
	FailureThreshold int
	Cooldown         time.Duration
}

type Multi struct {
	sources  []Retriever
	opts     Options
	sem      *guard.Semaphore
	breakers map[string]*guard.CircuitBreaker
}

func NewMulti(sources []Retriever, opts Options) *Multi {
	if opts.Timeout <= 0 {
		opts.Timeout = 300 * time.Millisecond
	}
	if opts.Concurrency < 1 {
		opts.Concurrency = 3
	}
	if opts.FailureThreshold < 1 {
		opts.FailureThreshold = 3
	}
	if opts.Cooldown <= 0 {
		opts.Cooldown = 5 * time.Second
	}
	breakers := make(map[string]*guard.CircuitBreaker, len(sources))
	for _, source := range sources {
		breakers[source.Name()] = guard.NewCircuitBreaker(opts.FailureThreshold, opts.Cooldown)
	}
	return &Multi{sources: sources, opts: opts, sem: guard.NewSemaphore(opts.Concurrency), breakers: breakers}
}

func (m *Multi) Search(ctx context.Context, query string, topK int) []domain.RetrievalSourceResult {
	return m.SearchSelected(ctx, query, topK, nil)
}

func (m *Multi) SearchSelected(ctx context.Context, query string, topK int, selected []string) []domain.RetrievalSourceResult {
	sources := m.sources
	if len(selected) > 0 {
		allowed := map[string]bool{}
		for _, name := range selected {
			allowed[name] = true
		}
		filtered := make([]Retriever, 0, len(selected))
		for _, source := range m.sources {
			if allowed[source.Name()] {
				filtered = append(filtered, source)
			}
		}
		sources = filtered
	}
	return m.searchAll(ctx, query, topK, sources)
}

func (m *Multi) Documents() []domain.Document {
	out := []domain.Document{}
	for _, source := range m.sources {
		if docs, ok := source.(interface{ Documents() []domain.Document }); ok {
			out = append(out, docs.Documents()...)
		}
	}
	return out
}

func (m *Multi) searchAll(ctx context.Context, query string, topK int, sources []Retriever) []domain.RetrievalSourceResult {
	results := make([]domain.RetrievalSourceResult, len(sources))
	var wg sync.WaitGroup
	for i, source := range sources {
		wg.Add(1)
		go func(index int, retriever Retriever) {
			defer wg.Done()
			results[index] = m.searchSource(ctx, retriever, query, topK)
		}(i, source)
	}
	wg.Wait()
	return results
}

func (m *Multi) searchSource(ctx context.Context, source Retriever, query string, topK int) domain.RetrievalSourceResult {
	started := time.Now()
	result := domain.RetrievalSourceResult{Source: source.Name()}
	breaker := m.breakers[source.Name()]
	if !breaker.Allow() {
		result.CircuitOpen = true
		result.Error = "circuit open"
		result.DurationMS = time.Since(started).Milliseconds()
		return result
	}
	if err := m.sem.Acquire(ctx); err != nil {
		result.Error = err.Error()
		result.DurationMS = time.Since(started).Milliseconds()
		return result
	}
	defer m.sem.Release()

	sourceCtx, cancel := context.WithTimeout(ctx, m.opts.Timeout)
	defer cancel()
	hits, err := source.Search(sourceCtx, query, topK)
	result.DurationMS = time.Since(started).Milliseconds()
	if err != nil {
		breaker.Failure()
		result.Error = normalizeError(sourceCtx, err)
		return result
	}
	breaker.Success()
	result.Hits = hits
	for i := range result.Hits {
		result.Hits[i].Source = source.Name()
		if result.Hits[i].CoarseScore == 0 {
			result.Hits[i].CoarseScore = result.Hits[i].Score
		}
	}
	return result
}

func normalizeError(ctx context.Context, err error) string {
	if ctx.Err() != nil {
		return fmt.Sprintf("source timeout: %v", ctx.Err())
	}
	return err.Error()
}
