package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/huiweihuang/ai_demo/internal/domain"
	"github.com/huiweihuang/ai_demo/internal/knowledge"
	"gorm.io/gorm"
)

type postgresVectorStore struct {
	db         *gorm.DB
	dimensions int
}

func newPostgresVectorStore(ctx context.Context, db *gorm.DB, dimensions int) (knowledge.VectorStore, error) {
	if dimensions < 1 || dimensions > 8192 {
		return nil, fmt.Errorf("invalid vector dimensions: %d", dimensions)
	}
	if err := db.WithContext(ctx).Exec("CREATE EXTENSION IF NOT EXISTS vector").Error; err != nil {
		return nil, err
	}
	ddl := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS ai_knowledge_vectors (
		source VARCHAR(64) NOT NULL,
		document_id VARCHAR(128) NOT NULL,
		document_json TEXT NOT NULL,
		embedding vector(%d) NOT NULL,
		PRIMARY KEY (source, document_id)
	)`, dimensions)
	if err := db.WithContext(ctx).Exec(ddl).Error; err != nil {
		return nil, err
	}
	_ = db.WithContext(ctx).Exec("CREATE INDEX IF NOT EXISTS idx_ai_knowledge_vectors_embedding ON ai_knowledge_vectors USING hnsw (embedding vector_cosine_ops)").Error
	return &postgresVectorStore{db: db, dimensions: dimensions}, nil
}

func (s *postgresVectorStore) Upsert(record knowledge.VectorRecord) error {
	raw, err := json.Marshal(record.Document)
	if err != nil {
		return err
	}
	sql := `INSERT INTO ai_knowledge_vectors (source, document_id, document_json, embedding)
		VALUES (?, ?, ?, ?::vector)
		ON CONFLICT (source, document_id) DO UPDATE SET document_json = EXCLUDED.document_json, embedding = EXCLUDED.embedding`
	return s.db.Exec(sql, record.Source, record.Document.ID, string(raw), vectorLiteral(record.Embedding)).Error
}

func (s *postgresVectorStore) Search(ctx context.Context, source string, query []float32, topK int, minScore float64) []domain.RetrievalHit {
	if topK < 1 {
		topK = 3
	}
	var rows []struct {
		DocumentJSON string
		Score        float64
	}
	sql := `SELECT document_json, 1 - (embedding <=> ?::vector) AS score
		FROM ai_knowledge_vectors WHERE source = ? ORDER BY embedding <=> ?::vector LIMIT ?`
	literal := vectorLiteral(query)
	if err := s.db.WithContext(ctx).Raw(sql, literal, source, literal, topK).Scan(&rows).Error; err != nil {
		return nil
	}
	hits := make([]domain.RetrievalHit, 0, len(rows))
	for _, row := range rows {
		if row.Score < minScore {
			continue
		}
		var doc domain.Document
		if err := json.Unmarshal([]byte(row.DocumentJSON), &doc); err != nil {
			continue
		}
		hits = append(hits, domain.RetrievalHit{Document: doc, Score: row.Score, CoarseScore: row.Score, VectorScore: row.Score, Source: source, Snippet: knowledgeSnippet(doc.Content)})
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	return hits
}

func vectorLiteral(vector []float32) string {
	parts := make([]string, len(vector))
	for index, value := range vector {
		parts[index] = strconv.FormatFloat(float64(value), 'f', -1, 32)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func knowledgeSnippet(content string) string {
	runes := []rune(content)
	if len(runes) > 160 {
		runes = runes[:160]
	}
	return strings.TrimSpace(string(runes))
}
