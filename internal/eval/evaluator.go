package eval

import (
	"context"
	"sort"
	"time"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

type Processor interface {
	Generate(context.Context, domain.ChatRequest) (domain.GenerationResult, error)
}

type Evaluator struct{ processor Processor }

func NewEvaluator(processor Processor) *Evaluator {
	return &Evaluator{processor: processor}
}

func (e *Evaluator) Run(ctx context.Context, cases []domain.EvalCase) domain.EvalReport {
	report := domain.EvalReport{CaseCount: len(cases)}
	if len(cases) == 0 {
		return report
	}
	var hits, citations, passed, coarseTop1s, rerankTop1s, multiSourceOKs, tracePresentCount int
	var keywordTotal float64
	latencies := make([]float64, 0, len(cases))
	for _, item := range cases {
		started := time.Now()
		result, err := e.processor.Generate(ctx, domain.ChatRequest{Query: item.Query, SessionID: "eval-" + item.ID})
		latency := time.Since(started).Milliseconds()
		latencies = append(latencies, float64(latency))

		ids := map[string]bool{}
		for _, citation := range result.Citations {
			ids[citation.Document.ID] = true
		}
		hit := containsAny(ids, item.ExpectedDocIDs)
		covered := len(result.Citations) > 0
		coverage := keywordCoverage(result.Answer, item.ExpectedKeywords)
		coarseTop1 := boolContains(item.ExpectedDocIDs, result.Rerank.CoarseTop1ID)
		rerankTop1 := boolContains(item.ExpectedDocIDs, result.Rerank.Top1ID)
		multiSourceOK := hasMultiSourceHits(result.Retrieval)
		tracePresent := result.TraceID != ""
		casePassed := err == nil && hit && covered && coverage == 1
		if hit {
			hits++
		}
		if covered {
			citations++
		}
		if casePassed {
			passed++
		}
		if coarseTop1 {
			coarseTop1s++
		}
		if rerankTop1 {
			rerankTop1s++
		}
		if multiSourceOK {
			multiSourceOKs++
		}
		if tracePresent {
			tracePresentCount++
		}
		keywordTotal += coverage
		report.Cases = append(report.Cases, domain.EvalCaseResult{
			ID: item.ID, RetrievalHit: hit, CitationCovered: covered,
			KeywordCoverage: coverage, LatencyMS: latency, CoarseTop1: coarseTop1,
			RerankedTop1: rerankTop1, MultiSourceOK: multiSourceOK, TracePresent: tracePresent,
		})
	}
	report.RetrievalHitRate = ratio(hits, len(cases))
	report.CitationCoverage = ratio(citations, len(cases))
	report.KeywordCoverage = keywordTotal / float64(len(cases))
	report.PassRate = ratio(passed, len(cases))
	report.CoarseTop1Rate = ratio(coarseTop1s, len(cases))
	report.RerankTop1Rate = ratio(rerankTop1s, len(cases))
	report.MultiSourceRate = ratio(multiSourceOKs, len(cases))
	report.TraceCoverage = ratio(tracePresentCount, len(cases))
	report.AvgLatencyMS = average(latencies)
	report.P50LatencyMS = percentile(latencies, 0.50)
	report.P95LatencyMS = percentile(latencies, 0.95)
	return report
}

func hasMultiSourceHits(results []domain.RetrievalSourceResult) bool {
	withHits := 0
	for _, result := range results {
		if len(result.Hits) > 0 {
			withHits++
		}
	}
	return withHits > 0
}

func ratio(value, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(value) / float64(total)
}

func average(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var total float64
	for _, value := range values {
		total += value
	}
	return total / float64(len(values))
}

func percentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return 0
	}
	copied := append([]float64(nil), values...)
	sort.Float64s(copied)
	index := int(float64(len(copied)-1) * p)
	return copied[index]
}
