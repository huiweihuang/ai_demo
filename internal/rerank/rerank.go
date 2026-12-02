package rerank

import (
	"context"
	"sort"
	"strings"
	"unicode"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

type Reranker interface {
	Rerank(context.Context, string, []domain.RetrievalHit, int) ([]domain.RetrievalHit, domain.RerankInfo, error)
}

type Local struct{}

func NewLocal() *Local { return &Local{} }

func (l *Local) Rerank(ctx context.Context, query string, candidates []domain.RetrievalHit, topK int) ([]domain.RetrievalHit, domain.RerankInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, domain.RerankInfo{}, err
	}
	if topK < 1 {
		topK = 3
	}
	info := domain.RerankInfo{CoarseCount: len(candidates)}
	if len(candidates) == 0 {
		return nil, info, nil
	}
	info.CoarseTop1ID = candidates[0].Document.ID
	terms := terms(query)
	scored := append([]domain.RetrievalHit(nil), candidates...)
	for i := range scored {
		scored[i].RerankScore = rerankScore(terms, scored[i])
	}
	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].RerankScore == scored[j].RerankScore {
			return scored[i].CoarseScore > scored[j].CoarseScore
		}
		return scored[i].RerankScore > scored[j].RerankScore
	})
	if len(scored) > topK {
		scored = scored[:topK]
	}
	info.FinalCount = len(scored)
	info.Top1ID = scored[0].Document.ID
	info.Candidates = make([]domain.RerankCandidate, 0, len(scored))
	for _, hit := range scored {
		info.Candidates = append(info.Candidates, domain.RerankCandidate{
			ID: hit.Document.ID, Title: hit.Document.Title, Source: hit.Source,
			CoarseScore: hit.CoarseScore, RerankScore: hit.RerankScore,
		})
	}
	return scored, info, nil
}

func rerankScore(queryTerms []string, hit domain.RetrievalHit) float64 {
	title := strings.ToLower(hit.Document.Title)
	content := strings.ToLower(hit.Document.Content)
	var score float64
	for _, term := range queryTerms {
		if strings.Contains(title, term) {
			score += 10
		}
		if strings.Contains(content, term) {
			score += 2
		}
	}
	if hit.CoarseScore > 0 {
		score += hit.CoarseScore * 0.01
	}
	return score
}

func terms(input string) []string {
	seen := map[string]bool{}
	out := []string{}
	var word []rune
	flush := func() {
		if len(word) == 0 {
			return
		}
		token := string(word)
		if !seen[token] {
			seen[token] = true
			out = append(out, token)
		}
		word = nil
	}
	for _, r := range strings.ToLower(input) {
		if unicode.Is(unicode.Han, r) {
			flush()
			token := string(r)
			if !seen[token] {
				seen[token] = true
				out = append(out, token)
			}
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			word = append(word, r)
			continue
		}
		flush()
	}
	flush()
	return out
}
