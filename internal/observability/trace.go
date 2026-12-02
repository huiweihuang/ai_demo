package observability

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/huiweihuang/ai_demo/internal/domain"
	"github.com/huiweihuang/ai_demo/internal/repository"
)

type Tracer struct {
	max   int
	store repository.TraceRepository
	seq   atomic.Uint64
}

type traceKey struct{}

type Trace struct {
	mu     sync.Mutex
	record domain.TraceRecord
}

type Span struct {
	trace  *Trace
	record domain.TraceSpan
}

func NewTracer(max int, stores ...repository.TraceRepository) *Tracer {
	if max < 1 {
		max = 100
	}
	store := repository.NewInMemoryTraceRepository()
	if len(stores) > 0 && stores[0] != nil {
		store = stores[0]
	}
	return &Tracer{max: max, store: store}
}

func (t *Tracer) StartTrace(ctx context.Context, requestID, sessionID string) (context.Context, *Trace) {
	now := time.Now()
	id := fmt.Sprintf("trace-%d-%d", now.UnixNano(), t.seq.Add(1))
	trace := &Trace{record: domain.TraceRecord{ID: id, RequestID: requestID, SessionID: sessionID, Start: now, Status: "running"}}
	return context.WithValue(ctx, traceKey{}, trace), trace
}

func FromContext(ctx context.Context) *Trace {
	trace, _ := ctx.Value(traceKey{}).(*Trace)
	return trace
}

func (t *Tracer) StartSpan(ctx context.Context, trace *Trace, name string, attrs map[string]any) (context.Context, *Span) {
	span := &Span{trace: trace, record: domain.TraceSpan{ID: fmt.Sprintf("span-%d", time.Now().UnixNano()), Name: name, Start: time.Now(), Status: "running", Attributes: cloneAttrs(attrs)}}
	return ctx, span
}

func (s *Span) End(err error, attrs map[string]any) {
	s.record.End = time.Now()
	s.record.DurationMS = s.record.End.Sub(s.record.Start).Milliseconds()
	if err != nil {
		s.record.Status = "error"
		s.record.Error = err.Error()
	} else {
		s.record.Status = "ok"
	}
	for key, value := range attrs {
		if s.record.Attributes == nil {
			s.record.Attributes = map[string]any{}
		}
		s.record.Attributes[key] = value
	}
	s.trace.mu.Lock()
	s.trace.record.Spans = append(s.trace.record.Spans, s.record)
	s.trace.mu.Unlock()
}

func (t *Tracer) Finish(trace *Trace, status string) {
	trace.mu.Lock()
	trace.record.End = time.Now()
	trace.record.DurationMS = trace.record.End.Sub(trace.record.Start).Milliseconds()
	trace.record.Status = status
	record := cloneRecord(trace.record)
	trace.mu.Unlock()

	_ = t.store.Save(context.Background(), record)
}

func (t *Tracer) Get(id string) (domain.TraceRecord, bool) {
	record, ok, _ := t.store.Get(context.Background(), id)
	return cloneRecord(record), ok
}

func (t *Tracer) Snapshot() []domain.TraceRecord {
	out, _ := t.store.Snapshot(context.Background(), t.max)
	return out
}

func (t *Trace) Snapshot() domain.TraceRecord {
	t.mu.Lock()
	defer t.mu.Unlock()
	return cloneRecord(t.record)
}

func (t *Trace) ID() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.record.ID
}

func cloneAttrs(in map[string]any) map[string]any {
	out := map[string]any{}
	for key, value := range in {
		out[key] = value
	}
	return out
}

func cloneRecord(in domain.TraceRecord) domain.TraceRecord {
	out := in
	out.Spans = append([]domain.TraceSpan(nil), in.Spans...)
	for i := range out.Spans {
		out.Spans[i].Attributes = cloneAttrs(out.Spans[i].Attributes)
	}
	return out
}
