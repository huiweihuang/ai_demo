package config

import (
	"testing"
	"time"
)

func TestApplyEnvOverridesAndDefaults(t *testing.T) {
	cfg := &Config{}
	t.Setenv("LLM_API_KEY", "secret-key")
	t.Setenv("POSTGRES_PASSWORD", "pg-secret")
	t.Setenv("REDIS_PASSWORD", "redis-secret")
	t.Setenv("EMBEDDING_API_KEY", "embedding-secret")
	ApplyEnvOverrides(cfg)
	if cfg.AI.LLMAPIKey != "secret-key" || cfg.Postgres.Password != "pg-secret" || cfg.Redis.Password != "redis-secret" {
		t.Fatal("environment overrides not applied")
	}
	if cfg.AI.Workers != 2 || cfg.AI.RequestTimeout != 60*time.Second || cfg.AI.TraceBuffer != 500 {
		t.Fatalf("unexpected defaults: %+v", cfg.AI)
	}
	if cfg.Limits.ChatQPS != 5 || cfg.Limits.JobsBurst != 5 || cfg.Limits.MaxPendingJobs != 1000 {
		t.Fatalf("unexpected limit defaults: %+v", cfg.Limits)
	}
	if cfg.Circuit.LLMFailureThreshold != 5 || cfg.Circuit.LLMCooldown != 10*time.Second {
		t.Fatalf("unexpected circuit defaults: %+v", cfg.Circuit)
	}
	if cfg.Search.Tokenizer != "gse" || cfg.Search.SearchMode != "hybrid" || cfg.Search.EmbeddingDimensions != 1536 {
		t.Fatalf("unexpected search defaults: %+v", cfg.Search)
	}
	if cfg.Search.EmbeddingAPIKey != "embedding-secret" {
		t.Fatal("embedding key override not applied")
	}
}
