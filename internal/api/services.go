package api

import (
	"context"
	"errors"

	"github.com/huiweihuang/go-scaffold-hw/log"
	"github.com/huiweihuang/ai_demo/config"
	"github.com/huiweihuang/ai_demo/internal/agent"
	"github.com/huiweihuang/ai_demo/internal/eval"
	"github.com/huiweihuang/ai_demo/internal/jobs"
	"github.com/huiweihuang/ai_demo/internal/knowledge"
	"github.com/huiweihuang/ai_demo/internal/llm"
	"github.com/huiweihuang/ai_demo/internal/memory"
	"github.com/huiweihuang/ai_demo/internal/observability"
	"github.com/huiweihuang/ai_demo/internal/repository"
	"github.com/huiweihuang/ai_demo/internal/rerank"
	"github.com/huiweihuang/ai_demo/internal/retrieval"
	thirdllm "github.com/huiweihuang/ai_demo/third/llm"
)

type Services struct {
	Repositories *repository.Repositories
	Agent        *agent.Service
	Queue        *jobs.Queue
	Tracer       *observability.Tracer
	Evaluator    *eval.Evaluator
}

var Default *Services

func InitServices(ctx context.Context) error {
	repos := repository.Default
	if repos == nil {
		return errors.New("repository is not initialized")
	}
	cfg := config.Conf.AI
	provider := thirdllm.NewProvider(cfg, config.Conf.Circuit)
	searchCfg := config.Conf.Search
	embedder := thirdllm.NewEmbeddingProvider(searchCfg)
	vectors := repos.Vectors
	if searchCfg.SearchMode == "bm25" {
		embedder = nil
		vectors = nil
	}
	if vectors != nil && embedder != nil {
		if err := indexVectors(ctx, repos, embedder, vectors); err != nil {
			log.WithContext(ctx).Warnf("build vector index failed, hybrid retrieval will fall back to BM25: %v", err)
			vectors = nil
		}
	}
	alpha := searchCfg.HybridAlpha
	if searchCfg.SearchMode == "vector" {
		alpha = 0
	}
	if searchCfg.SearchMode == "bm25" {
		alpha = 1
	}
	retrievers, err := repository.NewKnowledgeRetrievers(ctx, repos.Knowledge, embedder, vectors, knowledge.HybridOptions{
		BM25TopK: searchCfg.BM25TopK, VectorTopK: searchCfg.VectorTopK, FusionTopK: searchCfg.FusionTopK,
		RRFK: searchCfg.RRFK, Alpha: alpha, VectorMinScore: searchCfg.VectorMinScore,
	})
	if err != nil {
		return err
	}
	multi := retrieval.NewMulti(retrievers, retrieval.Options{
		Timeout: cfg.RetrievalTimeout, Concurrency: cfg.RetrievalConcurrency,
		FailureThreshold: cfg.RetrievalFailureThreshold, Cooldown: cfg.CircuitCooldown,
	})
	memoryManager := memory.NewManager(repos.Memory, memory.Options{MaxTurns: cfg.MemoryMaxTurns, MaxTokens: cfg.MemoryMaxTokens})
	tracer := observability.NewTracer(cfg.TraceBuffer, repos.Traces)
	service := agent.NewService(multi, rerank.NewLocal(), provider, memoryManager, tracer, 3, 8)
	queue := jobs.NewQueueWithOptionsAndTracer(service, jobs.QueueOptions{
		Workers: cfg.Workers, MaxPendingJobs: config.Conf.Limits.MaxPendingJobs, MaxJobsPerUser: config.Conf.Limits.MaxJobsPerUser,
	}, repos.Jobs, tracer)
	Default = &Services{Repositories: repos, Agent: service, Queue: queue, Tracer: tracer, Evaluator: eval.NewEvaluator(service)}
	return nil
}

func indexVectors(ctx context.Context, repos *repository.Repositories, embedder llm.EmbeddingProvider, vectors knowledge.VectorStore) error {
	sources, err := repos.Knowledge.Sources(ctx)
	if err != nil {
		return err
	}
	for _, source := range sources {
		docs, err := repos.Knowledge.DocumentsBySource(ctx, source)
		if err != nil {
			return err
		}
		if len(docs) == 0 {
			continue
		}
		texts := make([]string, 0, len(docs))
		for _, doc := range docs {
			texts = append(texts, doc.Title+"\n"+doc.Content)
		}
		embeddings, err := embedder.Embed(ctx, texts)
		if err != nil {
			return err
		}
		for index, doc := range docs {
			if err := vectors.Upsert(knowledge.VectorRecord{Source: source, Document: doc, Embedding: embeddings[index]}); err != nil {
				return err
			}
		}
	}
	return nil
}

func Close() {
	if Default != nil && Default.Queue != nil {
		Default.Queue.Close()
	}
	Default = nil
}
