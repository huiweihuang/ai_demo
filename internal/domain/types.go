package domain

import "time"

type Document struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
}

type ChatMessage struct {
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

type Session struct {
	ID        string        `json:"id"`
	Summary   string        `json:"summary"`
	Messages  []ChatMessage `json:"messages"`
	UpdatedAt time.Time     `json:"updatedAt"`
}

type ChatRequest struct {
	Query          string   `json:"query"`
	SessionID      string   `json:"sessionId"`
	TopK           int      `json:"topK"`
	KnowledgeBases []string `json:"knowledgeBases"`
}

type MemoryInfo struct {
	SessionID    string `json:"sessionId"`
	Turns        int    `json:"turns"`
	KeptTurns    int    `json:"keptTurns"`
	Summarized   bool   `json:"summarized"`
	PromptTokens int    `json:"promptTokens"`
}

type RetrievalSourceResult struct {
	Source      string         `json:"source"`
	Hits        []RetrievalHit `json:"hits"`
	Error       string         `json:"error,omitempty"`
	DurationMS  int64          `json:"durationMs"`
	CircuitOpen bool           `json:"circuitOpen,omitempty"`
}

type RerankCandidate struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Source      string  `json:"source"`
	CoarseScore float64 `json:"coarseScore"`
	RerankScore float64 `json:"rerankScore"`
}

type RerankInfo struct {
	CoarseCount  int               `json:"coarseCount"`
	FinalCount   int               `json:"finalCount"`
	CoarseTop1ID string            `json:"coarseTop1Id"`
	Top1ID       string            `json:"top1Id"`
	Candidates   []RerankCandidate `json:"candidates"`
}

type TokenUsage struct {
	PromptTokens     int `json:"promptTokens"`
	CompletionTokens int `json:"completionTokens"`
	TotalTokens      int `json:"totalTokens"`
}

type TraceSpan struct {
	ID         string         `json:"id"`
	ParentID   string         `json:"parentId,omitempty"`
	Name       string         `json:"name"`
	Start      time.Time      `json:"start"`
	End        time.Time      `json:"end"`
	DurationMS int64          `json:"durationMs"`
	Status     string         `json:"status"`
	Attributes map[string]any `json:"attributes,omitempty"`
	Error      string         `json:"error,omitempty"`
}

type TraceRecord struct {
	ID         string      `json:"id"`
	RequestID  string      `json:"requestId"`
	SessionID  string      `json:"sessionId"`
	Start      time.Time   `json:"start"`
	End        time.Time   `json:"end"`
	DurationMS int64       `json:"durationMs"`
	Status     string      `json:"status"`
	Spans      []TraceSpan `json:"spans"`
}

type EvalCase struct {
	ID               string   `json:"id"`
	Query            string   `json:"query"`
	ExpectedDocIDs   []string `json:"expectedDocIds"`
	ExpectedKeywords []string `json:"expectedKeywords"`
}

type EvalCaseResult struct {
	ID              string  `json:"id"`
	RetrievalHit    bool    `json:"retrievalHit"`
	CitationCovered bool    `json:"citationCovered"`
	KeywordCoverage float64 `json:"keywordCoverage"`
	LatencyMS       int64   `json:"latencyMs"`
	CoarseTop1      bool    `json:"coarseTop1"`
	RerankedTop1    bool    `json:"rerankedTop1"`
	MultiSourceOK   bool    `json:"multiSourceOk"`
	TracePresent    bool    `json:"tracePresent"`
}

type EvalReport struct {
	CaseCount        int              `json:"caseCount"`
	RetrievalHitRate float64          `json:"retrievalHitRate"`
	CitationCoverage float64          `json:"citationCoverage"`
	KeywordCoverage  float64          `json:"keywordCoverage"`
	PassRate         float64          `json:"passRate"`
	AvgLatencyMS     float64          `json:"avgLatencyMs"`
	P50LatencyMS     float64          `json:"p50LatencyMs"`
	P95LatencyMS     float64          `json:"p95LatencyMs"`
	CoarseTop1Rate   float64          `json:"coarseTop1Rate"`
	RerankTop1Rate   float64          `json:"rerankTop1Rate"`
	MultiSourceRate  float64          `json:"multiSourceRate"`
	TraceCoverage    float64          `json:"traceCoverage"`
	Cases            []EvalCaseResult `json:"cases"`
}

type RetrievalHit struct {
	Document    Document `json:"document"`
	Score       float64  `json:"score"`
	CoarseScore float64  `json:"coarseScore"`
	RerankScore float64  `json:"rerankScore"`
	BM25Score   float64  `json:"bm25Score,omitempty"`
	VectorScore float64  `json:"vectorScore,omitempty"`
	FusionScore float64  `json:"fusionScore,omitempty"`
	BM25Rank    int      `json:"bm25Rank,omitempty"`
	VectorRank  int      `json:"vectorRank,omitempty"`
	Source      string   `json:"source,omitempty"`
	Snippet     string   `json:"snippet"`
}

type GenerationResult struct {
	Answer    string                  `json:"answer"`
	Citations []RetrievalHit          `json:"citations"`
	Retrieval []RetrievalSourceResult `json:"retrieval"`
	Rerank    RerankInfo              `json:"rerank"`
	Memory    MemoryInfo              `json:"memory"`
	Usage     TokenUsage              `json:"usage"`
	TraceID   string                  `json:"traceId,omitempty"`
}

type Job struct {
	ID             string    `json:"id"`
	Status         string    `json:"status"`
	Kind           string    `json:"kind"`
	Query          string    `json:"query"`
	Result         string    `json:"result,omitempty"`
	Error          string    `json:"error,omitempty"`
	TraceID        string    `json:"traceId,omitempty"`
	IdempotencyKey string    `json:"idempotencyKey,omitempty"`
	Attempts       int       `json:"attempts"`
	MaxAttempts    int       `json:"maxAttempts"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}
