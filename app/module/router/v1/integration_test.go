package v1

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/huiweihuang/ai_demo/config"
	ai "github.com/huiweihuang/ai_demo/internal/api"
	"github.com/huiweihuang/ai_demo/internal/memory"
	"github.com/huiweihuang/ai_demo/internal/repository"
)

func TestKnowledgeRouteUsesCommonResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	config.Conf.AI.ApplyDefaults()
	config.Conf.Search = config.SearchConfig{Tokenizer: "simple", SearchMode: "hybrid", BM25K1: 1.2, BM25B: 0.75, BM25TopK: 20, VectorTopK: 20, FusionTopK: 8, RRFK: 60, HybridAlpha: 0.5, EmbeddingEnabled: true, EmbeddingDimensions: 16, VectorStore: "memory"}
	repository.Default = &repository.Repositories{
		Knowledge: repository.NewInMemoryKnowledgeRepository(),
		Jobs:      repository.NewInMemoryJobRepository(),
		Traces:    repository.NewInMemoryTraceRepository(),
		Memory:    memory.NewInMemoryStore(),
	}
	if err := ai.InitServices(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer ai.Close()

	engine := gin.New()
	Register(engine.Group("/v1"))
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/v1/app/knowledge", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", recorder.Code, recorder.Body.String())
	}
	var payload struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			Documents []map[string]any `json:"documents"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Code != 200 || payload.Msg != "success" || len(payload.Data.Documents) == 0 {
		t.Fatalf("unexpected payload: %+v", payload)
	}
}
