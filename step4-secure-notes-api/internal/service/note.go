package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/model"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/repository"
)

// ノートサービスのエラー
var (
	ErrNoteNotFound  = errors.New("note not found")
	ErrNotAuthorized = errors.New("not authorized to access this note")
)

// NoteService はノート関連のビジネスロジックを提供します。
type NoteService struct {
	noteRepo repository.NoteRepository
}

// NewNoteService は新しいNoteServiceを作成します。
func NewNoteService(noteRepo repository.NoteRepository) *NoteService {
	return &NoteService{
		noteRepo: noteRepo,
	}
}

// Create は新しいノートを作成します。
func (s *NoteService) Create(ctx context.Context, userID string, req *model.CreateNoteRequest) (*model.Note, error) {
	now := time.Now()
	note := &model.Note{
		ID:        uuid.New().String(),
		UserID:    userID,
		Title:     req.Title,
		Content:   req.Content,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.noteRepo.Create(ctx, note); err != nil {
		return nil, err
	}

	return note, nil
}

// GetByID は指定されたIDのノートを取得します。
// ユーザーが所有者でない場合はエラーを返します。
func (s *NoteService) GetByID(ctx context.Context, userID, noteID string) (*model.Note, error) {
	note, err := s.noteRepo.GetByID(ctx, noteID)
	if err != nil {
		if errors.Is(err, repository.ErrNoteNotFound) {
			return nil, ErrNoteNotFound
		}
		return nil, err
	}

	// 所有者確認
	if note.UserID != userID {
		return nil, ErrNotAuthorized
	}

	return note, nil
}

// GetByUserID はユーザーの全ノートを取得します。
func (s *NoteService) GetByUserID(ctx context.Context, userID string) ([]*model.Note, error) {
	return s.noteRepo.GetByUserID(ctx, userID)
}

// Update はノートを更新します。
func (s *NoteService) Update(ctx context.Context, userID, noteID string, req *model.UpdateNoteRequest) (*model.Note, error) {
	note, err := s.noteRepo.GetByID(ctx, noteID)
	if err != nil {
		if errors.Is(err, repository.ErrNoteNotFound) {
			return nil, ErrNoteNotFound
		}
		return nil, err
	}

	// 所有者確認
	if note.UserID != userID {
		return nil, ErrNotAuthorized
	}

	note.Title = req.Title
	note.Content = req.Content
	note.UpdatedAt = time.Now()

	if err := s.noteRepo.Update(ctx, note); err != nil {
		return nil, err
	}

	return note, nil
}

// Delete はノートを削除します。
func (s *NoteService) Delete(ctx context.Context, userID, noteID string) error {
	note, err := s.noteRepo.GetByID(ctx, noteID)
	if err != nil {
		if errors.Is(err, repository.ErrNoteNotFound) {
			return ErrNoteNotFound
		}
		return err
	}

	// 所有者確認
	if note.UserID != userID {
		return ErrNotAuthorized
	}

	return s.noteRepo.Delete(ctx, noteID)
}
