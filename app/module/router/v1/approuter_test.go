package v1

import (
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRegisterAddsV1Routes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	Register(engine.Group("/v1"))

	want := []string{
		"POST /v1/app/chat/stream",
		"POST /v1/app/jobs",
		"GET /v1/app/jobs/:id",
		"GET /v1/app/knowledge",
		"GET /v1/app/traces/:id",
		"POST /v1/api/eval",
		"GET /v1/api/eval/cases",
	}

	got := make(map[string]bool)
	for _, route := range engine.Routes() {
		got[route.Method+" "+route.Path] = true
	}
	for _, key := range want {
		if !got[key] {
			t.Fatalf("missing route %s", key)
		}
	}
}
