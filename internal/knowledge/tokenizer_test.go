package knowledge

import "testing"

func TestGSETokenizerProducesChineseTerms(t *testing.T) {
	tokenizer, err := NewGSETokenizer()
	if err != nil {
		t.Fatal(err)
	}
	terms := tokenizer.Tokenize("如何设计流式对话和异步任务")
	if len(terms) < 4 {
		t.Fatalf("expected segmented terms, got %#v", terms)
	}
	found := false
	for _, term := range terms {
		if term == "流式" || term == "异步" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected phrase terms, got %#v", terms)
	}
}
