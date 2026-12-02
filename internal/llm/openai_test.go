package llm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOpenAICompatibleProviderGenerate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"provider answer"}}]}`))
	}))
	defer server.Close()
	provider := NewOpenAICompatibleProvider(server.URL, "key", "model", server.Client())
	answer, err := provider.Generate(context.Background(), Request{Question: "hello", Context: []string{"ctx"}})
	if err != nil || answer != "provider answer" {
		t.Fatalf("unexpected result: %q %v", answer, err)
	}
}
