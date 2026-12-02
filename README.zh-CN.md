# ai_demo

[English](README.md) | [简体中文](README.zh-CN.md)

一个可公开运行、面向 AI 应用后端的 Go 工程示例。
项目展示 AI 学习产品后端的典型架构模式，不包含任何公司私有代码或客户数据。

## 功能演示

| 能力 | 实现 |
|---|---|
| 多知识库检索 | 三个知识库并发检索，支持单数据源超时和熔断 |
| 重排序 | 将粗排 Top-N 候选重排为 Top-3/Top-1，并统计 Top-1 准确率 |
| 会话记忆 | 保留最近轮次并压缩较早历史，支持 InMemory 或可选 Redis |
| Trace | 端到端 Span，并通过 `go-trace-sdk` 传播 HTTP Trace Header |
| 流式输出 | 通过 SSE 发送 meta、memory、retrieval、rerank、token、done 和 error 事件 |
| 异步生成 | 幂等键、有界 Worker、重试次数、Trace ID 和 Job 状态 |
| 评测 | 检索命中率、粗排/重排 Top-1、引用覆盖率、关键词覆盖率、P50/P95 和 Trace 覆盖率 |
| 安全 | API Key 使用脱敏 Secret 类型，不写入 Trace |
| 运行时 | `go-scaffold` 生命周期、Gin Router、结构化日志、本地/Nacos 配置 |
| 持久化 | 默认 InMemory；可选 PostgreSQL Repository 和 Redis 会话存储 |

项目规模足够小，可以快速阅读；模块边界又为后续生产化演进保留了空间。

## 前端页面

### Demo 首页

![AI Demo 前端首页](assets/demo-home.png)

### 包含检索、重排和 Trace 的流式对话

![流式对话 Demo](assets/demo-stream.png)

## 整体架构

```mermaid
flowchart LR
  UI[Web Demo] --> API[Gin API + Scaffold Lifecycle]
  API --> GUARD[请求超时 + 并发控制]
  GUARD --> MEMORY[会话记忆]
  MEMORY --> RETRIEVE[多知识库检索]
  RETRIEVE --> RERANK[重排序]
  RERANK --> LLM[LLM Provider]
  MEMORY --> REDIS[Redis 可选]
  API --> JOBS[异步任务队列]
  JOBS --> MEMORY
  API --> EVAL[评测执行器]
  EVAL --> MEMORY
  LLM --> MOCK[离线 Mock]
  LLM --> OPENAI[OpenAI 兼容 API]
  API --> PG[PostgreSQL 可选]
  API --> TRACE[Trace Repository + /v1/app/traces/:id]
```

## 快速开始

```bash
cd ai_demo
cp .config-local.ini.example .config-local.ini
go run . server -e false -r ./.config-local.ini
```

打开 http://localhost:8080。服务默认使用离线 Mock Provider，不需要 API Key 或外部网络。

### 浏览器体验清单

1. 点击 `Stream answer`，观察会话记忆、多知识库检索、重排、流式 Token 和引用。
2. 点击 `Create job`，观察 `queued`、`running`、`succeeded` 和 `attempts`。
3. 点击 `Run evaluation`，查看检索、粗排/重排 Top-1、Trace 覆盖率和延迟。
4. 点击 `View latest trace`，查看完整 Span。

## API

- `GET /healthz`
- `GET /v1/app/knowledge`
- `POST /v1/app/chat/stream`
- `POST /v1/app/jobs`
- `GET /v1/app/jobs/:id`
- `POST /v1/api/eval`
- `GET /v1/api/eval/cases`
- `GET /v1/app/traces/:id`
- `GET /` - 浏览器 Demo

## 请求示例

流式对话：

```bash
curl -N -X POST http://localhost:8080/v1/app/chat/stream \
  -H "Content-Type: application/json" \
  -d "{\"query\":\"如何设计带异步生成的流式对话？\"}"
```

创建异步任务：

```bash
curl -X POST http://localhost:8080/v1/app/jobs \
  -H "Content-Type: application/json" \
  -d "{\"query\":\"生成课程摘要\",\"kind\":\"lesson-summary\"}"
```

执行评测：

```bash
curl -X POST http://localhost:8080/v1/api/eval \
  -H "Content-Type: application/json" -d "{}"
```

## 生产化模式

### HTTP 限流与队列背压

每个 JSON 路由都由可配置的 Token Bucket 保护。超过限制时返回 HTTP `429` 和标准响应结构。创建 Job 时还会检查全局及单客户端活跃任务上限；队列满时直接返回 `429`，不会阻塞请求。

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

### 熔断

每个知识库数据源都有独立的超时和 Circuit Breaker。LLM Provider 外层包装了重试和熔断；达到失败阈值后，在冷却期内快速失败。

```ini
[ai_demo.circuit]
llm_failure_threshold = 5
llm_cooldown = 10s
```

### 多知识库并发检索

三个知识库会并发查询。每个数据源有独立超时和熔断，单个数据源变慢或不可用时只返回局部失败结果，不会阻塞健康数据源。

### 重排序

粗排最多返回 8 个候选，本地重排序器根据标题和正文命中情况打分，再返回 Top-3。在 6 个合成评测用例上：

- 粗排 Top-1 准确率：**83.3%**
- 重排 Top-1 准确率：**100%**

这只是合成回归数据，不代表生产准确率。

### 会话记忆

Memory Manager 保留最近对话，并在轮数或 Token 预算超限时压缩较早的对话。默认使用 InMemory，配置 `[redis]` 后可切换为 Redis。

### 端到端 Trace

每次请求会记录：

- `memory.context`
- `retrieval.multi`
- `rerank.local`
- `llm.generate`
- `memory.record`

Trace 包含状态、耗时、Token 和结构化属性。API Key 使用脱敏 Secret 类型，不会写入 Trace。

### 本地并发测试

在本机使用离线 Mock Provider 的测试结果：

- 100 个请求，并发 20：**21.21 QPS，P95 954 ms，0 错误**
- 200 个请求，并发 50：**34.74 QPS，P95 1.96 s，0 错误**

这些只是本地测量结果，不代表生产容量。

## 配置

本地模式通过 `go-scaffold` 读取 `./.config-local.ini`：

```bash
cp .config-local.ini.example .config-local.ini
go run . server -e false -r ./.config-local.ini
```

`.config-local.ini` 已加入 `.gitignore`。Nacos 模式使用相同的脚手架参数：

```bash
go run . server -e true -s <nacos-server> -n <namespace> -r ./nacos
```

只有敏感值允许通过环境变量覆盖：

- `LLM_API_KEY`
- `POSTGRES_PASSWORD`
- `REDIS_PASSWORD`
- `EMBEDDING_API_KEY`

### 可选 PostgreSQL Repository

在 `.config-local.ini` 中增加 `[postgres]`。Knowledge、Jobs 和 Traces 会使用 GORM Repository，并在启动时自动执行 AutoMigrate。PostgreSQL 未配置或初始化失败时，服务记录错误并回退到 InMemory Repository。

### 搜索与向量检索

检索链路支持 GSE 中文分词、BM25、Embedding 和 Hybrid RRF 融合。没有配置 Embedding Endpoint 时，本地模式使用确定性的 Mock Embedding，因此断网也能运行。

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

设置 `vector_store = postgres` 可启用 PostgreSQL pgvector。服务会创建 `vector` 扩展、向量表和 HNSW 索引；pgvector 不可用时回退到 InMemory 向量存储。

### 可选 Redis 会话存储

在 `.config-local.ini` 中增加 `[redis]`。Session Memory 会使用 Redis 和 `session_ttl`；没有 Redis 时使用 InMemory。

## 本地压测

先启动服务，再执行：

```bash
go run ./cmd/loadtest -url http://localhost:8080 -n 200 -c 50
```

工具会输出 QPS、P50、P95 和错误数。

## 测试与构建

```bash
go test ./...
go vet ./...
go build -o ./ai_demo .
```

## 常见问题

- 端口 8080 被占用：修改 `.config-local.ini` 中的 `[server] port`。
- 停止服务：按 `Ctrl+C`。
- 接入真实模型：在 `[ai_demo]` 中设置 `llm_base_url`、`llm_model`，通过环境变量设置 `LLM_API_KEY`。
- Redis 凭据错误或 Redis 不可用：服务会记录错误并回退到 InMemory Session。
- PostgreSQL 是可选依赖；不可用时 Knowledge、Jobs 和 Traces 会回退 InMemory。
- 仓库不包含客户数据、内部提示词或生产配置。

## 项目结构

```text
main.go             go-scaffold 入口
cmd                 server 命令和配置加载
config              本地/Nacos 配置
app                 生命周期、Gin Controller 和路由注册
app/module/router/v1 /v1/app 和 /v1/api 路由
internal/api        业务编排 Facade
internal/repository Repository 接口 + InMemory/PostgreSQL 实现
cmd/loadtest        本地并发压测工具
internal/agent      Memory -> Retrieval -> Rerank -> LLM 编排
internal/guard      Semaphore、Circuit Breaker 和 Retry
internal/knowledge  合成多知识库
internal/retrieval  支持局部失败的并发检索
internal/rerank     可插拔 Reranker 和本地实现
internal/memory     轮次压缩、InMemory 和可选 Redis
internal/observability  Trace Span 与内存 Trace Store
internal/security   脱敏 Secret 类型
internal/llm        Provider 边界、Mock/OpenAI Provider 和重试包装
internal/jobs       幂等异步任务、重试和 Trace ID
internal/eval       评测用例和生产指标
third/llm           Provider 工厂和带 Trace 的 OpenAI 兼容客户端
web                 浏览器 Demo
assets              README 截图
```

## 生产化增强

当前项目已经实现：

- 单数据源超时和熔断
- 多知识库并发检索
- 本地重排及 Top-1 指标
- 带压缩能力的 Session Memory 和可选 Redis
- 包含 Token、延迟属性的端到端 Trace
- Secret 脱敏
- Job 幂等、有界 Worker 和重试

真实生产部署仍需补充：

- 持久化 Job 存储，以及 RabbitMQ、Kafka 等可靠队列
- 完整的 RAG 数据接入、Embedding 和向量检索
- Dense Retrieval 或远程 Rerank 模型
- 导出 OpenTelemetry 到 Jaeger/Tempo
- 身份认证、租户隔离和入口层限流
- Prompt/模型版本管理和成本预算

## 范围与隐私

所有文档、示例和回答均为合成数据。本仓库不包含客户数据、内部提示词或生产配置。

发布前请根据实际需要补充仓库 License。
