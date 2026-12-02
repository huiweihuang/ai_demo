package repository

import (
	"context"

	"github.com/huiweihuang/ai_demo/internal/domain"
	"gorm.io/gorm"
)

type postgresJobRepository struct{ db *gorm.DB }

func newPostgresJobRepository(ctx context.Context, db *gorm.DB) (JobRepository, error) {
	if err := db.WithContext(ctx).AutoMigrate(&jobModel{}); err != nil {
		return nil, err
	}
	return &postgresJobRepository{db: db}, nil
}

func (r *postgresJobRepository) Save(ctx context.Context, job domain.Job) error {
	row := toJobModel(job)
	return r.db.WithContext(ctx).Save(&row).Error
}

func (r *postgresJobRepository) Get(ctx context.Context, id string) (domain.Job, bool, error) {
	var row jobModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return domain.Job{}, false, nil
	}
	if err != nil {
		return domain.Job{}, false, err
	}
	return row.toDomain(), true, nil
}

func (r *postgresJobRepository) FindByIdempotencyKey(ctx context.Context, key string) (domain.Job, bool, error) {
	if key == "" {
		return domain.Job{}, false, nil
	}
	var row jobModel
	err := r.db.WithContext(ctx).Where("idempotency_key = ?", key).Order("created_at desc").First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return domain.Job{}, false, nil
	}
	if err != nil {
		return domain.Job{}, false, err
	}
	return row.toDomain(), true, nil
}
