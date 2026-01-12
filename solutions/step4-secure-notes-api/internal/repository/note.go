package repository

import (
	"context"
	"errors"

	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/model"
)

// ノートリポジトリのエラー
var (
	ErrNoteNotFound = errors.New("note not found")
)

// NoteRepository はノートデータへのアクセスを提供するインターフェースです。
type NoteRepository interface {
	Create(ctx context.Context, note *model.Note) error
	GetByID(ctx context.Context, id string) (*model.Note, error)
	GetByUserID(ctx context.Context, userID string) ([]*model.Note, error)
	Update(ctx context.Context, note *model.Note) error
	Delete(ctx context.Context, id string) error
}
