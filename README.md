# ai_demo

A public, runnable Go demo for AI application backends.
It shows architecture patterns for an AI learning product without copying proprietary company code or data.

## What it demonstrates

| Capability | Implementation |
|---|---|
| Multi-source retrieval | Three knowledge bases retrieved concurrently with per-source timeout and circuit breaking |
| Reranking | Coarse top-N candidates reranked to top-3/top-1 with measured top-1 accuracy |
| Session memory | Recent turns plus compressed older history, with in-memory or optional Redis storage |
| Trace | End-to-end spans plus `go-trace-sdk` HTTP propagation |
| Streaming | SSE events for meta, memory, retrieval, rerank, token, done and error |
| Async generation | Idempotency keys, bounded workers, retry attempts, trace ids and job states |
| Evaluation | Retrieval hit rate, coarse/rerank top-1, citation coverage, keyword coverage, p50/p95 and trace coverage |
| Security | API keys use a redacted Secret type and never appear in trace output |
| Runtime | `go-scaffold` lifecycle, Gin router, `go-scaffold/log`, structured local/Nacos config |
| Persistence | In-memory by default; optional PostgreSQL repositories and Redis session memory |

The demo is small enough to inspect in one sitting, but its boundaries are designed for production evolution.

## Frontend demo

### Demo home

![AI demo frontend](assets/demo-home.png)

### Streaming chat with retrieval, rerank and trace

![Streaming chat demo](assets/demo-stream.png)

## Architecture

```mermaid
flowchart LR
  UI[Web demo] --> API[Gin API + scaffold lifecycle]
  API --> GUARD[Request timeout + concurrency]
  GUARD --> MEMORY[Session memory]
  MEMORY --> RETRIEVE[Multi-source retrieval]
  RETRIEVE --> RERANK[Reranker]
  RERANK --> LLM[LLM provider]
  MEMORY --> REDIS[Redis optional]
  API --> JOBS[Async job queue]
  JOBS --> MEMORY
  API --> EVAL[Evaluation runner]
  EVAL --> MEMORY
  LLM --> MOCK[Offline mock]
  LLM --> OPENAI[OpenAI-compatible API]
  API --> PG[PostgreSQL optional]
  API --> TRACE[Trace repository + /v1/app/traces/:id]
```

## Quick start

```bash
cd /Users/wayne/Documents/go_project/source/ai_demo
cp .config-local.ini.example .config-local.ini
go run . server -e false -r ./.config-local.ini
```

Open http://localhost:8080. The server uses the offline mock provider by default, so no API key or network access is required.

### Browser checklist

1. Click `Stream answer` and observe memory, multi-source retrieval, rerank, streaming tokens and citations.
2. Click `Create job` and observe `queued`, `running`, `succeeded` and `attempts`.
3. Click `Run evaluation` and inspect retrieval, coarse/rerank top-1, trace coverage and latency.
4. Click `View latest trace` and inspect the five spans.

## API

- `GET /healthz`
- `GET /v1/app/knowledge`
- `POST /v1/app/chat/stream`
- `POST /v1/app/jobs`
- `GET /v1/app/jobs/:id`
- `POST /v1/api/eval`
- `GET /v1/api/eval/cases`
- `GET /v1/app/traces/:id`
- `GET /` - browser demo

## Example requests

Stream a response:

```bash
curl -N -X POST http://localhost:8080/v1/app/chat/stream \\
  -H "Content-Type: application/json" \\
  -d "{\"query\":\"How should I design streaming chat with async generation?\"}"
```

Create an async job:

```bash
curl -X POST http://localhost:8080/v1/app/jobs \\
  -H "Content-Type: application/json" \\
  -d "{\"query\":\"Generate a lesson summary\",\"kind\":\"lesson-summary\"}"
```

Run the evaluation set:

```bash
curl -X POST http://localhost:8080/v1/api/eval \\
  -H "Content-Type: application/json" -d "{}"
```

## Production-pattern behavior

### HTTP rate limiting and queue backpressure

Each JSON route is protected by a configurable token bucket. Exceeded limits return HTTP `429` with the standard response envelope. Job creation also enforces global and per-client active-job limits; a full queue returns `429` instead of blocking the request.

```ini
[ai_demo.limits]
chat_qps = 5
chat_burst = 10
jobs_qps = 2
jobs_burst = 5
eval_qps = 1
eval_burst = 2
max_pending_jobs = 1000
max_jobs_per_user = 50
```

### Circuit breakers

Retrieval sources have independent timeouts and circuit breakers. The LLM provider is wrapped by retry and circuit-breaker providers; after the failure threshold it fails fast until the cooldown expires.

```ini
[ai_demo.circuit]
llm_failure_threshold = 5
llm_cooldown = 10s
```

### Concurrent multi-source retrieval

The three knowledge bases are queried concurrently. Each source has its own timeout and circuit breaker. A slow or unavailable source returns a partial-failure result and does not block healthy sources.

### Reranking

Coarse retrieval returns up to eight candidates. The local reranker scores title and content overlap, then returns top three. On the six synthetic evaluation cases:

- Coarse top-1 accuracy: **83.3%**
- Rerank top-1 accuracy: **100%**

This is a synthetic regression set, not a production accuracy claim.

### Session memory

The memory manager keeps recent turns and compresses older turns when the turn or token budget is exceeded. It supports in-memory storage by default and Redis through the optional `[redis]` configuration.

### End-to-end trace

Each request records:

- `memory.context`
- `retrieval.multi`
- `rerank.local`
- `llm.generate`
- `memory.record`

The trace includes status, duration, tokens and structured attributes. API keys are represented by a redacted Secret type and are not written to traces.

### Local concurrency test

With the offline mock provider on this development machine:

- 100 requests at 20 concurrency: **21.21 QPS, p95 954 ms, 0 errors**
- 200 requests at 50 concurrency: **34.74 QPS, p95 1.96 s, 0 errors**

These are local measurements, not a production capacity guarantee.

## Configuration

Local mode reads `./.config-local.ini` through `go-scaffold`:

```bash
cp .config-local.ini.example .config-local.ini
go run . server -e false -r ./.config-local.ini
```

`.config-local.ini` is ignored by git. Nacos mode uses the same flags as the scaffold:

```bash
go run . server -e true -s <nacos-server> -n <namespace> -r ./nacos
```

Only sensitive values are overridden by environment variables:

- `LLM_API_KEY`
- `POSTGRES_PASSWORD`
- `REDIS_PASSWORD`

### Optional PostgreSQL repositories

Add a `[postgres]` section to `.config-local.ini`. Knowledge documents, jobs and traces use GORM repositories and are auto-migrated on startup. If PostgreSQL is not configured or initialization fails, the service logs the error and falls back to InMemory repositories.

### Search and vector retrieval

The retrieval pipeline now supports GSE Chinese tokenization, BM25, Embedding and hybrid RRF fusion. Local mode uses a deterministic Mock Embedding when no embedding endpoint is configured, so the demo still runs without network access.

```ini
[ai_demo.search]
tokenizer = gse
search_mode = hybrid
bm25_k1 = 1.2
bm25_b = 0.75
bm25_top_k = 20
vector_top_k = 20
fusion_top_k = 8
rrf_k = 60
hybrid_alpha = 0.5
embedding_enabled = true
embedding_base_url =
embedding_model =
embedding_dimensions = 1536
vector_store = memory
vector_min_score = 0.2
```

Set `vector_store = postgres` to use PostgreSQL pgvector. The service creates the `vector` extension, the vector table and an HNSW index; if pgvector is unavailable it falls back to the in-memory vector store.

### Optional Redis session store

Add a `[redis]` section to `.config-local.ini`. Session memory then uses Redis with `session_ttl`; without Redis it uses InMemory.

## Local load test

Start the server, then run:

```bash
go run ./cmd/loadtest -url http://localhost:8080 -n 200 -c 50
```

The tool reports QPS, p50, p95 and error count.

## Tests and build

```bash
GOCACHE=/private/tmp/ai_demo_gocache go test ./...
GOCACHE=/private/tmp/ai_demo_gocache go vet ./...
GOCACHE=/private/tmp/ai_demo_gocache go build -o /private/tmp/ai_demo_server .
```

## Troubleshooting

- Port 8080 is busy: change `[server] port` in `.config-local.ini`.
- Stop the service with `Ctrl+C`.
- Real model access: set `llm_base_url` and `llm_model` in `[ai_demo]`, and `LLM_API_KEY` through environment.
- Redis credentials are invalid or Redis is down: the service logs the error and falls back to the in-memory session store.
- PostgreSQL is optional; if unavailable, Knowledge, Jobs and Traces fall back to InMemory.
- This repository does not include customer data, internal prompts or production configuration.

## Project structure

```text
main.go             go-scaffold entry point
cmd                 server command and config loading
config              local/Nacos configuration
app                 lifecycle, Gin controllers and route registration
app/module/router/v1 /v1/app and /v1/api routes
internal/api        business orchestration facade
internal/repository repository interfaces + InMemory/PostgreSQL implementations
cmd/loadtest        Local concurrency benchmark
internal/agent      Memory -> retrieval -> rerank -> LLM orchestration
internal/guard      Semaphore, circuit breaker and retry
internal/knowledge  Synthetic multi-source knowledge bases
internal/retrieval  Concurrent retrieval with partial failures
internal/rerank     Pluggable reranker with local implementation
internal/memory     Turn compression, in-memory store and optional Redis store
internal/observability  Trace spans and in-memory trace store
internal/security   Redacted Secret type
internal/llm        Provider boundary, mock/OpenAI providers and retry wrapper
internal/jobs       Idempotent async jobs with retries and trace ids
internal/eval       Evaluation cases and production metrics
third/llm           provider factory + traced OpenAI-compatible HTTP client
web                 Browser demo
docs                Public case study and interview notes
```

## Production hardening

Implemented in this project:

- Per-source timeout and circuit breaking
- Concurrent multi-source retrieval
- Local rerank and rerank accuracy metrics
- Session memory with compression and optional Redis
- End-to-end trace with token and latency attributes
- Secret redaction
- Job idempotency, bounded workers and retry attempts

Still required for a real production deployment:

- Durable job storage and a queue such as RabbitMQ or Kafka
- Real RAG ingestion, embeddings and vector search
- Dense retrieval or a remote rerank model
- OpenTelemetry export to Jaeger/Tempo
- Authentication, tenant isolation and rate limits at the edge
- Prompt/model versioning and cost budgets

## Scope and privacy

All documents, examples and answers are synthetic. This repository does not include customer data, internal prompts or production configuration.

Before publishing, add the license you want to use for the repository.
