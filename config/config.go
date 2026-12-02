package config

import (
	"os"
	"time"

	"github.com/huiweihuang/go-scaffold-hw/log"
	"github.com/huiweihuang/go-scaffold-hw/server"
	"github.com/huiweihuang/go-scaffold-hw/storage/rdb/connector"
)

const (
	GroupID = "ai-demo"
	DataID  = "config.ini"
)

var Conf = &Config{}

type Config struct {
	Server   server.Config  `ini:"server"`
	Log      log.Config     `ini:"log"`
	Postgres PostgresConfig `ini:"postgres"`
	Redis    RedisConfig    `ini:"redis"`
	AI       AIConfig       `ini:"ai_demo"`
	Limits   LimitConfig    `ini:"ai_demo.limits"`
	Circuit  CircuitConfig  `ini:"ai_demo.circuit"`
	Search   SearchConfig   `ini:"ai_demo.search"`
}

type PostgresConfig connector.DatabaseConfig

func (c PostgresConfig) Enabled() bool {
	return c.Host != "" && c.Database != ""
}

func (c PostgresConfig) Connector() connector.DatabaseConfig {
	cfg := connector.DatabaseConfig(c)
	if cfg.Type == "" {
		cfg.Type = "postgres"
	}
	if cfg.Port == 0 {
		cfg.Port = 5432
	}
	return cfg
}

type RedisConfig struct {
	Host     string `ini:"host"`
	Port     int    `ini:"port,default(6379)"`
	User     string `ini:"user"`
	Password string `ini:"password"`
	Database int    `ini:"database,default(0)"`
}

func (c RedisConfig) Enabled() bool {
	return c.Host != ""
}

type LimitConfig struct {
	ChatQPS        float64 `ini:"chat_qps"`
	ChatBurst      int     `ini:"chat_burst"`
	JobsQPS        float64 `ini:"jobs_qps"`
	JobsBurst      int     `ini:"jobs_burst"`
	EvalQPS        float64 `ini:"eval_qps"`
	EvalBurst      int     `ini:"eval_burst"`
	DefaultQPS     float64 `ini:"default_qps"`
	DefaultBurst   int     `ini:"default_burst"`
	MaxPendingJobs int     `ini:"max_pending_jobs"`
	MaxJobsPerUser int     `ini:"max_jobs_per_user"`
}

type CircuitConfig struct {
	LLMFailureThreshold int           `ini:"llm_failure_threshold"`
	LLMCooldown         time.Duration `ini:"llm_cooldown"`
}

type SearchConfig struct {
	Tokenizer           string  `ini:"tokenizer"`
	SearchMode          string  `ini:"search_mode"`
	BM25K1              float64 `ini:"bm25_k1"`
	BM25B               float64 `ini:"bm25_b"`
	BM25TopK            int     `ini:"bm25_top_k"`
	VectorTopK          int     `ini:"vector_top_k"`
	FusionTopK          int     `ini:"fusion_top_k"`
	RRFK                float64 `ini:"rrf_k"`
	HybridAlpha         float64 `ini:"hybrid_alpha"`
	EmbeddingEnabled    bool    `ini:"embedding_enabled"`
	EmbeddingBaseURL    string  `ini:"embedding_base_url"`
	EmbeddingAPIKey     string  `ini:"embedding_api_key"`
	EmbeddingModel      string  `ini:"embedding_model"`
	EmbeddingDimensions int     `ini:"embedding_dimensions"`
	VectorStore         string  `ini:"vector_store"`
	VectorMinScore      float64 `ini:"vector_min_score"`
}

type AIConfig struct {
	WebDir                    string        `ini:"web_dir"`
	Workers                   int           `ini:"workers"`
	LLMBaseURL                string        `ini:"llm_base_url"`
	LLMAPIKey                 string        `ini:"llm_api_key"`
	LLMModel                  string        `ini:"llm_model"`
	LLMRetries                int           `ini:"llm_retries"`
	LLMBackoff                time.Duration `ini:"llm_retry_backoff"`
	RequestTimeout            time.Duration `ini:"request_timeout"`
	RetrievalTimeout          time.Duration `ini:"retrieval_timeout"`
	RetrievalConcurrency      int           `ini:"retrieval_concurrency"`
	RetrievalFailureThreshold int           `ini:"retrieval_failure_threshold"`
	CircuitCooldown           time.Duration `ini:"retrieval_circuit_cooldown"`
	MemoryMaxTurns            int           `ini:"memory_max_turns"`
	MemoryMaxTokens           int           `ini:"memory_max_tokens"`
	SessionTTL                time.Duration `ini:"session_ttl"`
	RerankTimeout             time.Duration `ini:"rerank_timeout"`
	TraceBuffer               int           `ini:"trace_buffer"`
}

func (c *AIConfig) ApplyDefaults() {
	if c.WebDir == "" {
		c.WebDir = "./web"
	}
	if c.Workers < 1 {
		c.Workers = 2
	}
	if c.LLMRetries < 1 {
		c.LLMRetries = 2
	}
	if c.LLMBackoff <= 0 {
		c.LLMBackoff = 100 * time.Millisecond
	}
	if c.RequestTimeout <= 0 {
		c.RequestTimeout = 60 * time.Second
	}
	if c.RetrievalTimeout <= 0 {
		c.RetrievalTimeout = 300 * time.Millisecond
	}
	if c.RetrievalConcurrency < 1 {
		c.RetrievalConcurrency = 3
	}
	if c.RetrievalFailureThreshold < 1 {
		c.RetrievalFailureThreshold = 3
	}
	if c.CircuitCooldown <= 0 {
		c.CircuitCooldown = 5 * time.Second
	}
	if c.MemoryMaxTurns < 1 {
		c.MemoryMaxTurns = 6
	}
	if c.MemoryMaxTokens < 1 {
		c.MemoryMaxTokens = 1800
	}
	if c.SessionTTL <= 0 {
		c.SessionTTL = 24 * time.Hour
	}
	if c.RerankTimeout <= 0 {
		c.RerankTimeout = 500 * time.Millisecond
	}
	if c.TraceBuffer < 1 {
		c.TraceBuffer = 500
	}
}

func ApplyEnvOverrides(c *Config) {
	c.AI.ApplyDefaults()
	c.applyLimits()
	if v := os.Getenv("LLM_API_KEY"); v != "" {
		c.AI.LLMAPIKey = v
	}
	if v := os.Getenv("POSTGRES_PASSWORD"); v != "" {
		c.Postgres.Password = v
	}
	if v := os.Getenv("REDIS_PASSWORD"); v != "" {
		c.Redis.Password = v
	}
	if v := os.Getenv("EMBEDDING_API_KEY"); v != "" {
		c.Search.EmbeddingAPIKey = v
	}
}

func (c *Config) applyLimits() {
	if c.Limits.ChatQPS <= 0 {
		c.Limits.ChatQPS = 5
	}
	if c.Limits.ChatBurst < 1 {
		c.Limits.ChatBurst = 10
	}
	if c.Limits.JobsQPS <= 0 {
		c.Limits.JobsQPS = 2
	}
	if c.Limits.JobsBurst < 1 {
		c.Limits.JobsBurst = 5
	}
	if c.Limits.EvalQPS <= 0 {
		c.Limits.EvalQPS = 1
	}
	if c.Limits.EvalBurst < 1 {
		c.Limits.EvalBurst = 2
	}
	if c.Limits.DefaultQPS <= 0 {
		c.Limits.DefaultQPS = 20
	}
	if c.Limits.DefaultBurst < 1 {
		c.Limits.DefaultBurst = 40
	}
	if c.Limits.MaxPendingJobs < 1 {
		c.Limits.MaxPendingJobs = 1000
	}
	if c.Limits.MaxJobsPerUser < 1 {
		c.Limits.MaxJobsPerUser = 50
	}
	if c.Circuit.LLMFailureThreshold < 1 {
		c.Circuit.LLMFailureThreshold = 5
	}
	if c.Circuit.LLMCooldown <= 0 {
		c.Circuit.LLMCooldown = 10 * time.Second
	}
	if c.Search.Tokenizer == "" {
		c.Search.Tokenizer = "gse"
	}
	if c.Search.SearchMode == "" {
		c.Search.SearchMode = "hybrid"
	}
	if c.Search.BM25K1 <= 0 {
		c.Search.BM25K1 = 1.2
	}
	if c.Search.BM25B < 0 || c.Search.BM25B > 1 {
		c.Search.BM25B = 0.75
	}
	if c.Search.BM25TopK < 1 {
		c.Search.BM25TopK = 20
	}
	if c.Search.VectorTopK < 1 {
		c.Search.VectorTopK = 20
	}
	if c.Search.FusionTopK < 1 {
		c.Search.FusionTopK = 8
	}
	if c.Search.RRFK <= 0 {
		c.Search.RRFK = 60
	}
	if c.Search.HybridAlpha < 0 || c.Search.HybridAlpha > 1 {
		c.Search.HybridAlpha = 0.5
	}
	if c.Search.EmbeddingDimensions < 1 {
		c.Search.EmbeddingDimensions = 1536
	}
	if c.Search.VectorStore == "" {
		c.Search.VectorStore = "memory"
	}
	if c.Search.VectorMinScore == 0 {
		c.Search.VectorMinScore = 0.2
	}
}
