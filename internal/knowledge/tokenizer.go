package knowledge

import (
	"strings"
	"sync"
	"unicode"

	"github.com/go-ego/gse"
)

type Tokenizer interface {
	Tokenize(string) []string
}

type GSETokenizer struct{ seg gse.Segmenter }

func NewGSETokenizer() (*GSETokenizer, error) {
	var seg gse.Segmenter
	if err := seg.LoadDictEmbed("zh_s"); err != nil {
		return nil, err
	}
	return &GSETokenizer{seg: seg}, nil
}

func (t *GSETokenizer) Tokenize(input string) []string {
	return normalizeTerms(t.seg.Cut(strings.ToLower(input), true))
}

type SimpleTokenizer struct{}

func NewSimpleTokenizer() *SimpleTokenizer { return &SimpleTokenizer{} }

func (t *SimpleTokenizer) Tokenize(input string) []string {
	terms := make([]string, 0)
	var word []rune
	flush := func() {
		if len(word) > 0 {
			terms = append(terms, string(word))
			word = nil
		}
	}
	for _, r := range strings.ToLower(input) {
		if unicode.Is(unicode.Han, r) {
			flush()
			terms = append(terms, string(r))
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			word = append(word, r)
			continue
		}
		flush()
	}
	flush()
	return normalizeTerms(terms)
}

var (
	defaultTokenizerOnce sync.Once
	defaultTokenizer     Tokenizer = NewSimpleTokenizer()
	defaultBM25K1                  = 1.2
	defaultBM25B                   = 0.75
)

func DefaultTokenizer() Tokenizer {
	defaultTokenizerOnce.Do(func() {
		if tokenizer, err := NewGSETokenizer(); err == nil {
			defaultTokenizer = tokenizer
		}
	})
	return defaultTokenizer
}

func ConfigureSearch(tokenizer Tokenizer, k1, b float64) {
	if tokenizer != nil {
		defaultTokenizer = tokenizer
	}
	if k1 > 0 {
		defaultBM25K1 = k1
	}
	if b >= 0 && b <= 1 {
		defaultBM25B = b
	}
}

func normalizeTerms(input []string) []string {
	stop := map[string]bool{"的": true, "了": true, "和": true, "是": true, "在": true, "与": true, "及": true, "吗": true, "呢": true}
	out := make([]string, 0, len(input))
	for _, term := range input {
		term = strings.TrimSpace(strings.ToLower(term))
		if term == "" || stop[term] {
			continue
		}
		valid := true
		for _, r := range term {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
				valid = false
				break
			}
		}
		if valid {
			out = append(out, term)
		}
	}
	return out
}
