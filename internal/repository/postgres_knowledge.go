package repository

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/huiweihuang/ai_demo/internal/domain"
	"github.com/huiweihuang/ai_demo/internal/knowledge"
	"gorm.io/gorm"
)

type postgresKnowledgeRepository struct{ db *gorm.DB }

func newPostgresKnowledgeRepository(ctx context.Context, db *gorm.DB) (KnowledgeRepository, error) {
	if err := db.WithContext(ctx).AutoMigrate(&knowledgeDocumentModel{}); err != nil {
		return nil, err
	}
	repo := &postgresKnowledgeRepository{db: db}
	if err := repo.seed(ctx); err != nil {
		return nil, err
	}
	return repo, nil
}

func (r *postgresKnowledgeRepository) seed(ctx context.Context) error {
	for _, store := range knowledge.NewDefaultSources() {
		for _, doc := range store.Documents() {
			tags, _ := json.Marshal(doc.Tags)
			row := knowledgeDocumentModel{Source: store.Name(), DocumentID: doc.ID, Title: doc.Title, Content: doc.Content, TagsJSON: string(tags)}
			if err := r.db.WithContext(ctx).Where("source = ? AND document_id = ?", store.Name(), doc.ID).
				FirstOrCreate(&row).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *postgresKnowledgeRepository) Documents(ctx context.Context) ([]domain.Document, error) {
	var rows []knowledgeDocumentModel
	if err := r.db.WithContext(ctx).Order("source asc, document_id asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domain.Document, 0, len(rows))
	for _, row := range rows {
		var tags []string
		_ = json.Unmarshal([]byte(row.TagsJSON), &tags)
		out = append(out, domain.Document{ID: row.DocumentID, Title: row.Title, Content: row.Content, Tags: tags})
	}
	return out, nil
}

func (r *postgresKnowledgeRepository) DocumentsBySource(ctx context.Context, source string) ([]domain.Document, error) {
	var rows []knowledgeDocumentModel
	if err := r.db.WithContext(ctx).Where("source = ?", source).Order("document_id asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domain.Document, 0, len(rows))
	for _, row := range rows {
		var tags []string
		_ = json.Unmarshal([]byte(row.TagsJSON), &tags)
		out = append(out, domain.Document{ID: row.DocumentID, Title: row.Title, Content: row.Content, Tags: tags})
	}
	return out, nil
}

func (r *postgresKnowledgeRepository) Sources(ctx context.Context) ([]string, error) {
	var sources []string
	err := r.db.WithContext(ctx).Model(&knowledgeDocumentModel{}).Distinct().Pluck("source", &sources).Error
	sort.Strings(sources)
	return sources, err
}

func (r *postgresKnowledgeRepository) SearchBM25(ctx context.Context, source, query string, topK int) ([]domain.RetrievalHit, error) {
	docs, err := r.DocumentsBySource(ctx, source)
	if err != nil {
		return nil, err
	}
	return knowledge.NewNamedStore(source, docs).Search(ctx, query, topK)
}
