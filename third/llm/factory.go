package llm

import (
	"net/http"
	"time"

	"github.com/huiweihuang/go-trace-sdk-hw/roundtriptrace"
	"github.com/huiweihuang/ai_demo/config"
	corellm "github.com/huiweihuang/ai_demo/internal/llm"
)

func NewProvider(cfg config.AIConfig, circuit config.CircuitConfig) corellm.Provider {
	var provider corellm.Provider = corellm.NewMockProvider()
	if cfg.LLMBaseURL != "" && cfg.LLMModel != "" {
		transport := roundtriptrace.TraceTransportProxy(http.DefaultTransport, roundtriptrace.WithDefaultPropagator())
		httpClient := &http.Client{Transport: transport, Timeout: 45 * time.Second}
		provider = corellm.NewOpenAICompatibleProvider(cfg.LLMBaseURL, cfg.LLMAPIKey, cfg.LLMModel, httpClient)
	}
	retryProvider := corellm.NewRetryProvider(provider, cfg.LLMRetries, cfg.LLMBackoff)
	return corellm.NewCircuitProvider(retryProvider, circuit.LLMFailureThreshold, circuit.LLMCooldown)
}

func NewEmbeddingProvider(cfg config.SearchConfig) corellm.EmbeddingProvider {
	if !cfg.EmbeddingEnabled {
		return nil
	}
	if cfg.EmbeddingBaseURL == "" || cfg.EmbeddingModel == "" {
		return corellm.NewMockEmbeddingProvider(cfg.EmbeddingDimensions)
	}
	transport := roundtriptrace.TraceTransportProxy(http.DefaultTransport, roundtriptrace.WithDefaultPropagator())
	httpClient := &http.Client{Transport: transport, Timeout: 30 * time.Second}
	return corellm.NewOpenAIEmbeddingProvider(cfg.EmbeddingBaseURL, cfg.EmbeddingAPIKey, cfg.EmbeddingModel, cfg.EmbeddingDimensions, httpClient)
}
