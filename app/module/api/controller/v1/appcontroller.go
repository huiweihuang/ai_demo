package v1

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	base "github.com/huiweihuang/ai_demo/app/module/api/controller"
	"github.com/huiweihuang/ai_demo/app/module/middleware"
	"github.com/huiweihuang/ai_demo/config"
	"github.com/huiweihuang/ai_demo/internal/agent"
	ai "github.com/huiweihuang/ai_demo/internal/api"
	"github.com/huiweihuang/ai_demo/internal/domain"
)

type AppController struct{ base.BaseController }

func (ctl AppController) ChatStream(c *gin.Context) {
	ctl.Init(c)
	var req domain.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Query) == "" {
		ctl.Fail(c, fmt.Errorf("query is required"))
		return
	}
	if req.SessionID == "" {
		req.SessionID = fmt.Sprintf("session-%d", time.Now().UnixNano())
	}
	if ai.Default == nil || ai.Default.Agent == nil {
		ctl.Fail(c, fmt.Errorf("service is not initialized"))
		return
	}
	c.Header("Content-Type", "text/event-stream; charset=utf-8")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	requestID := fmt.Sprintf("req-%d", time.Now().UnixNano())
	ctx, trace := ai.Default.Tracer.StartTrace(c.Request.Context(), requestID, req.SessionID)
	status := "ok"
	defer func() { ai.Default.Tracer.Finish(trace, status) }()
	if err := writeSSE(c, "meta", map[string]any{"requestId": requestID, "traceId": trace.ID(), "sessionId": req.SessionID, "provider": ai.Default.Agent.ProviderName()}); err != nil {
		status = "error"
		return
	}
	timeout := config.Conf.AI.RequestTimeout
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	result, err := ai.ChatStream(ctx, req, agent.Callbacks{
		OnMemory: func(info domain.MemoryInfo) error { return writeSSE(c, "memory", info) },
		OnRetrieval: func(results []domain.RetrievalSourceResult) error {
			return writeSSE(c, "retrieval", map[string]any{"sources": results})
		},
		OnRerank: func(info domain.RerankInfo) error { return writeSSE(c, "rerank", info) },
		OnToken:  func(chunk string) error { return writeSSE(c, "token", map[string]string{"text": chunk}) },
	})
	if err != nil {
		status = "error"
		_ = writeSSE(c, "error", map[string]string{"message": err.Error(), "traceId": trace.ID()})
		return
	}
	_ = writeSSE(c, "done", map[string]any{"requestId": requestID, "traceId": result.TraceID, "answer": result.Answer, "citations": result.Citations, "retrieval": result.Retrieval, "rerank": result.Rerank, "memory": result.Memory, "usage": result.Usage, "traceUrl": "/v1/app/traces/" + result.TraceID})
}

func writeSSE(c *gin.Context, event string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, data); err != nil {
		return err
	}
	c.Writer.Flush()
	return nil
}

type createJobRequest struct {
	Query string `json:"query"`
	Kind  string `json:"kind"`
}

func (ctl AppController) CreateJob(c *gin.Context) {
	ctl.Init(c)
	var req createJobRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Query) == "" {
		ctl.Fail(c, fmt.Errorf("query is required"))
		return
	}
	if req.Kind == "" {
		req.Kind = "generation"
	}
	job := ai.SubmitJob(c.Request.Context(), req.Query, req.Kind, c.GetHeader("Idempotency-Key"), middleware.ClientKey(c))
	if job.Status == "rejected" {
		c.JSON(http.StatusTooManyRequests, gin.H{"code": http.StatusTooManyRequests, "msg": job.Error, "data": job})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"code": http.StatusAccepted, "msg": "success", "data": job})
}

func (ctl AppController) GetJob(c *gin.Context) {
	ctl.Init(c)
	job, ok, err := ai.GetJob(c.Request.Context(), c.Param("id"))
	if err != nil {
		ctl.Fail(c, err)
		return
	}
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"code": http.StatusNotFound, "msg": "job not found", "data": nil})
		return
	}
	ctl.OkData(c, job)
}

func (ctl AppController) Knowledge(c *gin.Context) {
	ctl.Init(c)
	docs, err := ai.KnowledgeDocuments(c.Request.Context())
	if err != nil {
		ctl.Fail(c, err)
		return
	}
	ctl.OkData(c, map[string]any{"documents": docs})
}

func (ctl AppController) Trace(c *gin.Context) {
	ctl.Init(c)
	record, ok, err := ai.GetTrace(c.Request.Context(), c.Param("id"))
	if err != nil {
		ctl.Fail(c, err)
		return
	}
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"code": http.StatusNotFound, "msg": "trace not found", "data": nil})
		return
	}
	ctl.OkData(c, record)
}
