package observability

import (
	"context"
	"testing"
)

func TestTraceRecordsSpans(t *testing.T) {
	tracer := NewTracer(10)
	ctx, trace := tracer.StartTrace(context.Background(), "req-1", "sess-1")
	ctx, span := tracer.StartSpan(ctx, trace, "retrieval", map[string]any{"source": "engineering"})
	span.End(nil, map[string]any{"hits": 2})
	tracer.Finish(trace, "ok")

	record, ok := tracer.Get(trace.ID())
	if !ok || len(record.Spans) != 1 {
		t.Fatalf("unexpected trace: %+v", record)
	}
	if record.Spans[0].Name != "retrieval" || record.Spans[0].DurationMS < 0 {
		t.Fatalf("unexpected span: %+v", record.Spans[0])
	}
}
