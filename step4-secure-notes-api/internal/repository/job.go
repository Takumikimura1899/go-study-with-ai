package repository

import (
	"context"
	"errors"

	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/model"
)

// ジョブリポジトリのエラー
var (
	ErrJobNotFound = errors.New("job not found")
)

// JobRepository はジョブデータへのアクセスを提供するインターフェースです。
type JobRepository interface {
	Create(ctx context.Context, job *model.Job) error
	GetByID(ctx context.Context, id string) (*model.Job, error)
	GetByUserID(ctx context.Context, userID string) ([]*model.Job, error)
	Update(ctx context.Context, job *model.Job) error
}
