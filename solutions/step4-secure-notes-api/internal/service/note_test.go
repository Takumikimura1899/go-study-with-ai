package service

import (
	"context"
	"testing"

	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/model"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/repository"
)

func setupNoteService(t *testing.T) (*NoteService, *repository.MockNoteRepository) {
	t.Helper()
	noteRepo := repository.NewMockNoteRepository()
	return NewNoteService(noteRepo), noteRepo
}

func TestNoteService_Create(t *testing.T) {
	svc, _ := setupNoteService(t)

	req := &model.CreateNoteRequest{
		Title:   "Test Note",
		Content: "This is a test note",
	}

	note, err := svc.Create(context.Background(), "user-1", req)
	if err != nil {
		t.Errorf("Create() unexpected error = %v", err)
		return
	}

	if note.Title != req.Title {
		t.Errorf("Create() title = %v, want %v", note.Title, req.Title)
	}
	if note.Content != req.Content {
		t.Errorf("Create() content = %v, want %v", note.Content, req.Content)
	}
	if note.UserID != "user-1" {
		t.Errorf("Create() userID = %v, want %v", note.UserID, "user-1")
	}
	if note.ID == "" {
		t.Error("Create() ID should not be empty")
	}
}

func TestNoteService_GetByID(t *testing.T) {
	tests := []struct {
		name    string
		userID  string
		noteID  string
		setup   func(*repository.MockNoteRepository) string
		wantErr error
	}{
		{
			name:   "正常に取得できる",
			userID: "user-1",
			setup: func(r *repository.MockNoteRepository) string {
				r.Create(context.Background(), &model.Note{
					ID:      "note-1",
					UserID:  "user-1",
					Title:   "Test Note",
					Content: "Content",
				})
				return "note-1"
			},
			wantErr: nil,
		},
		{
			name:   "存在しないノートの場合はエラー",
			userID: "user-1",
			noteID: "notfound",
			setup: func(r *repository.MockNoteRepository) string {
				return "notfound"
			},
			wantErr: ErrNoteNotFound,
		},
		{
			name:   "他のユーザーのノートにはアクセスできない",
			userID: "user-2",
			setup: func(r *repository.MockNoteRepository) string {
				r.Create(context.Background(), &model.Note{
					ID:      "note-1",
					UserID:  "user-1",
					Title:   "Test Note",
					Content: "Content",
				})
				return "note-1"
			},
			wantErr: ErrNotAuthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo := setupNoteService(t)
			noteID := tt.setup(repo)

			_, err := svc.GetByID(context.Background(), tt.userID, noteID)

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("GetByID() error = nil, wantErr %v", tt.wantErr)
					return
				}
				if err != tt.wantErr {
					t.Errorf("GetByID() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Errorf("GetByID() unexpected error = %v", err)
			}
		})
	}
}

func TestNoteService_GetByUserID(t *testing.T) {
	svc, repo := setupNoteService(t)

	// ユーザー1のノートを2つ作成
	repo.Create(context.Background(), &model.Note{ID: "note-1", UserID: "user-1", Title: "Note 1"})
	repo.Create(context.Background(), &model.Note{ID: "note-2", UserID: "user-1", Title: "Note 2"})
	// ユーザー2のノートを1つ作成
	repo.Create(context.Background(), &model.Note{ID: "note-3", UserID: "user-2", Title: "Note 3"})

	notes, err := svc.GetByUserID(context.Background(), "user-1")
	if err != nil {
		t.Errorf("GetByUserID() unexpected error = %v", err)
		return
	}

	if len(notes) != 2 {
		t.Errorf("GetByUserID() returned %d notes, want 2", len(notes))
	}
}

func TestNoteService_Update(t *testing.T) {
	tests := []struct {
		name    string
		userID  string
		noteID  string
		setup   func(*repository.MockNoteRepository) string
		wantErr error
	}{
		{
			name:   "正常に更新できる",
			userID: "user-1",
			setup: func(r *repository.MockNoteRepository) string {
				r.Create(context.Background(), &model.Note{
					ID:      "note-1",
					UserID:  "user-1",
					Title:   "Old Title",
					Content: "Old Content",
				})
				return "note-1"
			},
			wantErr: nil,
		},
		{
			name:   "存在しないノートの場合はエラー",
			userID: "user-1",
			setup: func(r *repository.MockNoteRepository) string {
				return "notfound"
			},
			wantErr: ErrNoteNotFound,
		},
		{
			name:   "他のユーザーのノートは更新できない",
			userID: "user-2",
			setup: func(r *repository.MockNoteRepository) string {
				r.Create(context.Background(), &model.Note{
					ID:      "note-1",
					UserID:  "user-1",
					Title:   "Test Note",
					Content: "Content",
				})
				return "note-1"
			},
			wantErr: ErrNotAuthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo := setupNoteService(t)
			noteID := tt.setup(repo)

			req := &model.UpdateNoteRequest{
				Title:   "New Title",
				Content: "New Content",
			}

			note, err := svc.Update(context.Background(), tt.userID, noteID, req)

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("Update() error = nil, wantErr %v", tt.wantErr)
					return
				}
				if err != tt.wantErr {
					t.Errorf("Update() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Errorf("Update() unexpected error = %v", err)
				return
			}

			if note.Title != req.Title {
				t.Errorf("Update() title = %v, want %v", note.Title, req.Title)
			}
			if note.Content != req.Content {
				t.Errorf("Update() content = %v, want %v", note.Content, req.Content)
			}
		})
	}
}

func TestNoteService_Delete(t *testing.T) {
	tests := []struct {
		name    string
		userID  string
		setup   func(*repository.MockNoteRepository) string
		wantErr error
	}{
		{
			name:   "正常に削除できる",
			userID: "user-1",
			setup: func(r *repository.MockNoteRepository) string {
				r.Create(context.Background(), &model.Note{
					ID:      "note-1",
					UserID:  "user-1",
					Title:   "Test Note",
					Content: "Content",
				})
				return "note-1"
			},
			wantErr: nil,
		},
		{
			name:   "存在しないノートの場合はエラー",
			userID: "user-1",
			setup: func(r *repository.MockNoteRepository) string {
				return "notfound"
			},
			wantErr: ErrNoteNotFound,
		},
		{
			name:   "他のユーザーのノートは削除できない",
			userID: "user-2",
			setup: func(r *repository.MockNoteRepository) string {
				r.Create(context.Background(), &model.Note{
					ID:      "note-1",
					UserID:  "user-1",
					Title:   "Test Note",
					Content: "Content",
				})
				return "note-1"
			},
			wantErr: ErrNotAuthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo := setupNoteService(t)
			noteID := tt.setup(repo)

			err := svc.Delete(context.Background(), tt.userID, noteID)

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("Delete() error = nil, wantErr %v", tt.wantErr)
					return
				}
				if err != tt.wantErr {
					t.Errorf("Delete() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Errorf("Delete() unexpected error = %v", err)
			}
		})
	}
}
