package repository

import (
	"encoding/json"
	"time"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

type knowledgeDocumentModel struct {
	ID         uint   `gorm:"primaryKey"`
	Source     string `gorm:"size:64;uniqueIndex:uk_ai_doc_source_doc"`
	DocumentID string `gorm:"column:document_id;size:128;uniqueIndex:uk_ai_doc_source_doc"`
	Title      string `gorm:"size:255"`
	Content    string `gorm:"type:text"`
	TagsJSON   string `gorm:"type:text"`
}

func (knowledgeDocumentModel) TableName() string { return "ai_knowledge_documents" }

type jobModel struct {
	ID             string `gorm:"size:96;primaryKey"`
	Status         string `gorm:"size:32;index"`
	Kind           string `gorm:"size:64"`
	Query          string `gorm:"type:text"`
	Result         string `gorm:"type:text"`
	Error          string `gorm:"type:text"`
	TraceID        string `gorm:"size:96;index"`
	IdempotencyKey string `gorm:"size:128;index"`
	Attempts       int
	MaxAttempts    int
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (jobModel) TableName() string { return "ai_jobs" }

func toJobModel(job domain.Job) jobModel { return jobModel(job) }
func (m jobModel) toDomain() domain.Job  { return domain.Job(m) }

type traceModel struct {
	ID         string    `gorm:"size:96;primaryKey"`
	RequestID  string    `gorm:"size:96;index"`
	SessionID  string    `gorm:"size:96;index"`
	Status     string    `gorm:"size:32"`
	RecordJSON string    `gorm:"type:text"`
	CreatedAt  time.Time `gorm:"autoCreateTime"`
}

func (traceModel) TableName() string { return "ai_traces" }

func (m traceModel) toDomain() (domain.TraceRecord, error) {
	var out domain.TraceRecord
	err := json.Unmarshal([]byte(m.RecordJSON), &out)
	return out, err
}
