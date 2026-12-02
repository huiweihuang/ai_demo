package repository

import (
	"context"
	"encoding/json"

	"github.com/huiweihuang/ai_demo/internal/domain"
	"gorm.io/gorm"
)

type postgresTraceRepository struct{ db *gorm.DB }

func newPostgresTraceRepository(ctx context.Context, db *gorm.DB) (TraceRepository, error) {
	if err := db.WithContext(ctx).AutoMigrate(&traceModel{}); err != nil {
		return nil, err
	}
	return &postgresTraceRepository{db: db}, nil
}

func (r *postgresTraceRepository) Save(ctx context.Context, record domain.TraceRecord) error {
	raw, err := json.Marshal(record)
	if err != nil {
		return err
	}
	row := traceModel{ID: record.ID, RequestID: record.RequestID, SessionID: record.SessionID, Status: record.Status, RecordJSON: string(raw)}
	return r.db.WithContext(ctx).Save(&row).Error
}

func (r *postgresTraceRepository) Get(ctx context.Context, id string) (domain.TraceRecord, bool, error) {
	var row traceModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return domain.TraceRecord{}, false, nil
	}
	if err != nil {
		return domain.TraceRecord{}, false, err
	}
	record, err := row.toDomain()
	return record, err == nil, err
}

func (r *postgresTraceRepository) Snapshot(ctx context.Context, limit int) ([]domain.TraceRecord, error) {
	if limit < 1 {
		limit = 100
	}
	var rows []traceModel
	if err := r.db.WithContext(ctx).Order("created_at desc").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domain.TraceRecord, 0, len(rows))
	for _, row := range rows {
		record, err := row.toDomain()
		if err != nil {
			return nil, err
		}
		out = append(out, record)
	}
	return out, nil
}
