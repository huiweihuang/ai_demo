package knowledge

import (
	"strings"
	"unicode"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

func tokenize(input string) []string {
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

func scoreDocument(doc domain.Document, terms []string) float64 {
	title := strings.ToLower(doc.Title)
	content := strings.ToLower(doc.Content)
	var score float64
	for _, term := range terms {
		score += float64(strings.Count(title, term)) * 4
		score += float64(strings.Count(content, term))
	}
	return score
}

func snippet(content string, terms []string) string {
	runes := []rune(content)
	index := -1
	lower := strings.ToLower(content)
	for _, term := range terms {
		if i := strings.Index(lower, term); i >= 0 {
			index = len([]rune(lower[:i]))
			break
		}
	}
	if index < 0 {
		index = 0
	}
	start := index - 30
	if start < 0 {
		start = 0
	}
	end := start + 160
	if end > len(runes) {
		end = len(runes)
	}
	return strings.TrimSpace(string(runes[start:end]))
}
