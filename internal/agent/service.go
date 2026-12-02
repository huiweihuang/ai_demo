package agent

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/huiweihuang/ai_demo/internal/domain"
	"github.com/huiweihuang/ai_demo/internal/llm"
	"github.com/huiweihuang/ai_demo/internal/memory"
	"github.com/huiweihuang/ai_demo/internal/observability"
	"github.com/huiweihuang/ai_demo/internal/rerank"
	"github.com/huiweihuang/ai_demo/internal/retrieval"
)

type Service struct {
	retriever *retrieval.Multi
	reranker  rerank.Reranker
	provider  llm.Provider
	memory    *memory.Manager
	tracer    *observability.Tracer
	topK      int
	coarseK   int
}

type Callbacks struct {
	OnMemory    func(domain.MemoryInfo) error
	OnRetrieval func([]domain.RetrievalSourceResult) error
	OnRerank    func(domain.RerankInfo) error
	OnToken     func(string) error
}

func NewService(retriever *retrieval.Multi, reranker rerank.Reranker, provider llm.Provider, memoryManager *memory.Manager, tracer *observability.Tracer, topK, coarseK int) *Service {
	if topK < 1 {
		topK = 3
	}
	if coarseK < topK {
		coarseK = 8
	}
	return &Service{retriever: retriever, reranker: reranker, provider: provider, memory: memoryManager, tracer: tracer, topK: topK, coarseK: coarseK}
}

func (s *Service) ProviderName() string { return s.provider.Name() }

func (s *Service) Tracer() *observability.Tracer { return s.tracer }

func (s *Service) Documents() []domain.Document { return s.retriever.Documents() }

func (s *Service) Generate(ctx context.Context, req domain.ChatRequest) (domain.GenerationResult, error) {
	ctx, trace, owned := s.traceFor(ctx, req.SessionID)
	result, err := s.run(ctx, req, Callbacks{})
	status := "ok"
	if err != nil {
		status = "error"
	}
	if owned {
		s.tracer.Finish(trace, status)
	}
	return result, err
}

func (s *Service) Stream(ctx context.Context, req domain.ChatRequest, callbacks Callbacks) (domain.GenerationResult, error) {
	ctx, trace, owned := s.traceFor(ctx, req.SessionID)
	result, err := s.run(ctx, req, callbacks)
	status := "ok"
	if err != nil {
		status = "error"
	}
	if owned {
		s.tracer.Finish(trace, status)
	}
	return result, err
}

func (s *Service) run(ctx context.Context, req domain.ChatRequest, callbacks Callbacks) (domain.GenerationResult, error) {
	if strings.TrimSpace(req.Query) == "" {
		return domain.GenerationResult{}, fmt.Errorf("query is required")
	}
	if req.SessionID == "" {
		req.SessionID = fmt.Sprintf("session-%d", time.Now().UnixNano())
	}
	trace := observability.FromContext(ctx)

	ctx, memorySpan := s.tracer.StartSpan(ctx, trace, "memory.context", map[string]any{"session_id": req.SessionID})
	memoryContext, memoryInfo, err := s.memory.Context(ctx, req.SessionID)
	memorySpan.End(err, map[string]any{"turns": memoryInfo.Turns, "kept_turns": memoryInfo.KeptTurns, "prompt_tokens": memoryInfo.PromptTokens})
	if err != nil {
		return domain.GenerationResult{}, err
	}
	if callbacks.OnMemory != nil {
		if err := callbacks.OnMemory(memoryInfo); err != nil {
			return domain.GenerationResult{}, err
		}
	}

	ctx, retrievalSpan := s.tracer.StartSpan(ctx, trace, "retrieval.multi", map[string]any{"top_k": s.coarseK})
	sourceResults := s.retriever.SearchSelected(ctx, req.Query, s.coarseK, req.KnowledgeBases)
	retrievalSpan.End(nil, map[string]any{"sources": summarizeSources(sourceResults)})
	if callbacks.OnRetrieval != nil {
		if err := callbacks.OnRetrieval(sourceResults); err != nil {
			return domain.GenerationResult{}, err
		}
	}
	candidates := mergeHits(sourceResults)
	topK := s.topK
	if req.TopK > 0 && req.TopK <= s.coarseK {
		topK = req.TopK
	}

	ctx, rerankSpan := s.tracer.StartSpan(ctx, trace, "rerank.local", map[string]any{"coarse_count": len(candidates)})
	hits, rerankInfo, err := s.reranker.Rerank(ctx, req.Query, candidates, topK)
	rerankSpan.End(err, map[string]any{"top1": rerankInfo.Top1ID, "coarse_top1": rerankInfo.CoarseTop1ID, "final_count": rerankInfo.FinalCount})
	if err != nil {
		return domain.GenerationResult{}, err
	}
	if callbacks.OnRerank != nil {
		if err := callbacks.OnRerank(rerankInfo); err != nil {
			return domain.GenerationResult{}, err
		}
	}

	request := buildRequest(req.Query, memoryContext, hits)
	ctx, llmSpan := s.tracer.StartSpan(ctx, trace, "llm.generate", map[string]any{"provider": s.provider.Name(), "context_items": len(request.Context)})
	answer, usage, err := s.generate(ctx, request, callbacks.OnToken)
	llmSpan.End(err, map[string]any{"prompt_tokens": usage.PromptTokens, "completion_tokens": usage.CompletionTokens, "total_tokens": usage.TotalTokens})
	if err != nil {
		return domain.GenerationResult{}, err
	}

	ctx, recordSpan := s.tracer.StartSpan(ctx, trace, "memory.record", map[string]any{"session_id": req.SessionID})
	recordErr := s.memory.Record(ctx, req.SessionID, req.Query, answer)
	recordSpan.End(recordErr, nil)

	return domain.GenerationResult{
		Answer: answer, Citations: hits, Retrieval: sourceResults,
		Rerank: rerankInfo, Memory: memoryInfo, Usage: usage,
		TraceID: trace.ID(),
	}, nil
}

func (s *Service) generate(ctx context.Context, request llm.Request, onToken func(string) error) (string, domain.TokenUsage, error) {
	if streaming, ok := s.provider.(llm.StreamingProvider); ok && onToken != nil {
		var b strings.Builder
		err := streaming.Stream(ctx, request, func(chunk string) error {
			b.WriteString(chunk)
			return onToken(chunk)
		})
		answer := b.String()
		return answer, llm.EstimateUsage(request, answer), err
	}
	if provider, ok := s.provider.(llm.UsageProvider); ok {
		answer, usage, err := provider.GenerateWithUsage(ctx, request)
		return answer, usage, err
	}
	answer, err := s.provider.Generate(ctx, request)
	return answer, llm.EstimateUsage(request, answer), err
}

func (s *Service) traceFor(ctx context.Context, sessionID string) (context.Context, *observability.Trace, bool) {
	if trace := observability.FromContext(ctx); trace != nil {
		return ctx, trace, false
	}
	ctx, trace := s.tracer.StartTrace(ctx, "", sessionID)
	return ctx, trace, true
}

func mergeHits(sourceResults []domain.RetrievalSourceResult) []domain.RetrievalHit {
	byID := map[string]domain.RetrievalHit{}
	for _, source := range sourceResults {
		for _, hit := range source.Hits {
			if hit.Source == "" {
				hit.Source = source.Source
			}
			existing, ok := byID[hit.Document.ID]
			if !ok || hit.CoarseScore > existing.CoarseScore {
				byID[hit.Document.ID] = hit
			}
		}
	}
	out := make([]domain.RetrievalHit, 0, len(byID))
	for _, hit := range byID {
		out = append(out, hit)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CoarseScore > out[j].CoarseScore })
	return out
}

func summarizeSources(results []domain.RetrievalSourceResult) []string {
	out := make([]string, 0, len(results))
	for _, result := range results {
		status := "ok"
		if result.Error != "" {
			status = "error"
		}
		out = append(out, fmt.Sprintf("%s:%s:%d", result.Source, status, len(result.Hits)))
	}
	return out
}

func buildRequest(query, memoryContext string, hits []domain.RetrievalHit) llm.Request {
	contextItems := make([]string, 0, len(hits)+1)
	if memoryContext != "" {
		contextItems = append(contextItems, "Conversation memory:\n"+memoryContext)
	}
	for _, hit := range hits {
		contextItems = append(contextItems, fmt.Sprintf("[%s] %s: %s", hit.Document.ID, hit.Document.Title, hit.Snippet))
	}
	return llm.Request{Question: query, Context: contextItems}
}
