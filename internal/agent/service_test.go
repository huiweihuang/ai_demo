package agent

import (
	"context"
	"testing"
	"time"

	"github.com/huiweihuang/ai_demo/internal/domain"
	"github.com/huiweihuang/ai_demo/internal/knowledge"
	"github.com/huiweihuang/ai_demo/internal/llm"
	"github.com/huiweihuang/ai_demo/internal/memory"
	"github.com/huiweihuang/ai_demo/internal/observability"
	"github.com/huiweihuang/ai_demo/internal/rerank"
	"github.com/huiweihuang/ai_demo/internal/retrieval"
)

func TestGenerateReturnsAnswerCitationsAndTrace(t *testing.T) {
	store := knowledge.NewNamedStore("test", knowledge.DefaultDocuments())
	multi := retrieval.NewMulti([]retrieval.Retriever{store}, retrieval.Options{Timeout: time.Second, Concurrency: 1})
	memoryManager := memory.NewManager(memory.NewInMemoryStore(), memory.Options{MaxTurns: 4, MaxTokens: 500})
	tracer := observability.NewTracer(10)
	service := NewService(multi, rerank.NewLocal(), llm.NewMockProvider(), memoryManager, tracer, 3, 8)

	result, err := service.Generate(context.Background(), domain.ChatRequest{Query: "streaming async generation", SessionID: "s1"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Answer == "" || len(result.Citations) == 0 || result.TraceID == "" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if _, ok := tracer.Get(result.TraceID); !ok {
		t.Fatal("trace was not recorded")
	}
}
