package knowledge

import (
	"context"
	"math"
	"sort"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

type BM25Index struct {
	tokenizer Tokenizer
	k1        float64
	b         float64
	docs      map[string]domain.Document
	docTerms  map[string]map[string]int
	docLen    map[string]int
	df        map[string]int
	avgDL     float64
}

func NewBM25Index(tokenizer Tokenizer, k1, b float64) *BM25Index {
	if tokenizer == nil {
		tokenizer = DefaultTokenizer()
	}
	if k1 <= 0 {
		k1 = 1.2
	}
	if b < 0 || b > 1 {
		b = 0.75
	}
	return &BM25Index{tokenizer: tokenizer, k1: k1, b: b, docs: map[string]domain.Document{}, docTerms: map[string]map[string]int{}, docLen: map[string]int{}, df: map[string]int{}}
}

func (i *BM25Index) Add(doc domain.Document) {
	titleTerms := i.tokenizer.Tokenize(doc.Title)
	contentTerms := i.tokenizer.Tokenize(doc.Content)
	tf := map[string]int{}
	for _, term := range titleTerms {
		tf[term] += 2
	}
	for _, term := range contentTerms {
		tf[term]++
	}
	if old, ok := i.docTerms[doc.ID]; ok {
		for term := range old {
			i.df[term]--
		}
	}
	i.docs[doc.ID] = doc
	i.docTerms[doc.ID] = tf
	length := len(titleTerms)*2 + len(contentTerms)
	i.docLen[doc.ID] = length
	for term := range tf {
		if i.df[term] == 0 {
			i.df[term] = 1
		} else {
			i.df[term]++
		}
	}
	i.recalculateAverage()
}

func (i *BM25Index) Rebuild(docs []domain.Document) {
	i.docs = map[string]domain.Document{}
	i.docTerms = map[string]map[string]int{}
	i.docLen = map[string]int{}
	i.df = map[string]int{}
	for _, doc := range docs {
		i.Add(doc)
	}
}

func (i *BM25Index) Search(ctx context.Context, query string, topK int) []domain.RetrievalHit {
	if ctx.Err() != nil || len(i.docs) == 0 {
		return nil
	}
	terms := uniqueTerms(i.tokenizer.Tokenize(query))
	if topK <= 0 {
		topK = 3
	}
	n := float64(len(i.docs))
	hits := make([]domain.RetrievalHit, 0, len(i.docs))
	for id, doc := range i.docs {
		tf := i.docTerms[id]
		score := 0.0
		for _, term := range terms {
			freq := float64(tf[term])
			if freq == 0 {
				continue
			}
			docFreq := float64(i.df[term])
			idf := math.Log(1 + (n-docFreq+0.5)/(docFreq+0.5))
			dl := float64(i.docLen[id])
			denom := freq + i.k1*(1-i.b+i.b*dl/i.avgDL)
			score += idf * freq * (i.k1 + 1) / denom
		}
		if score > 0 {
			hits = append(hits, domain.RetrievalHit{Document: doc, Score: score, CoarseScore: score, Snippet: snippet(doc.Content, terms)})
		}
	}
	sort.SliceStable(hits, func(a, b int) bool { return hits[a].Score > hits[b].Score })
	if len(hits) > topK {
		hits = hits[:topK]
	}
	return hits
}

func (i *BM25Index) recalculateAverage() {
	if len(i.docLen) == 0 {
		i.avgDL = 1
		return
	}
	total := 0
	for _, length := range i.docLen {
		total += length
	}
	i.avgDL = float64(total) / float64(len(i.docLen))
	if i.avgDL == 0 {
		i.avgDL = 1
	}
}

func uniqueTerms(terms []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(terms))
	for _, term := range terms {
		if !seen[term] {
			seen[term] = true
			out = append(out, term)
		}
	}
	return out
}
