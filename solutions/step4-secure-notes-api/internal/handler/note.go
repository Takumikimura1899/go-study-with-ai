package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/auth"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/model"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/service"
)

// NoteHandler はノート関連のHTTPハンドラです。
type NoteHandler struct {
	noteService *service.NoteService
}

// NewNoteHandler は新しいNoteHandlerを作成します。
func NewNoteHandler(noteService *service.NoteService) *NoteHandler {
	return &NoteHandler{
		noteService: noteService,
	}
}

// Create はノートを作成します。
// POST /api/v1/notes
func (h *NoteHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := auth.GetUserIDFromContext(r.Context())
	if userID == "" {
		respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req model.CreateNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// バリデーション
	if req.Title == "" {
		respondError(w, http.StatusBadRequest, "title is required")
		return
	}

	note, err := h.noteService.Create(r.Context(), userID, &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to create note")
		return
	}

	respondJSON(w, http.StatusCreated, note)
}

// List はユーザーのノート一覧を取得します。
// GET /api/v1/notes
func (h *NoteHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := auth.GetUserIDFromContext(r.Context())
	if userID == "" {
		respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	notes, err := h.noteService.GetByUserID(r.Context(), userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get notes")
		return
	}

	if notes == nil {
		notes = []*model.Note{}
	}

	respondJSON(w, http.StatusOK, notes)
}

// Get は指定されたノートを取得します。
// GET /api/v1/notes/{id}
func (h *NoteHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID := auth.GetUserIDFromContext(r.Context())
	if userID == "" {
		respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	noteID := r.PathValue("id")
	if noteID == "" {
		respondError(w, http.StatusBadRequest, "note id is required")
		return
	}

	note, err := h.noteService.GetByID(r.Context(), userID, noteID)
	if err != nil {
		if errors.Is(err, service.ErrNoteNotFound) {
			respondError(w, http.StatusNotFound, "note not found")
			return
		}
		if errors.Is(err, service.ErrNotAuthorized) {
			respondError(w, http.StatusForbidden, "not authorized")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to get note")
		return
	}

	respondJSON(w, http.StatusOK, note)
}

// Update はノートを更新します。
// PUT /api/v1/notes/{id}
func (h *NoteHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID := auth.GetUserIDFromContext(r.Context())
	if userID == "" {
		respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	noteID := r.PathValue("id")
	if noteID == "" {
		respondError(w, http.StatusBadRequest, "note id is required")
		return
	}

	var req model.UpdateNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// バリデーション
	if req.Title == "" {
		respondError(w, http.StatusBadRequest, "title is required")
		return
	}

	note, err := h.noteService.Update(r.Context(), userID, noteID, &req)
	if err != nil {
		if errors.Is(err, service.ErrNoteNotFound) {
			respondError(w, http.StatusNotFound, "note not found")
			return
		}
		if errors.Is(err, service.ErrNotAuthorized) {
			respondError(w, http.StatusForbidden, "not authorized")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to update note")
		return
	}

	respondJSON(w, http.StatusOK, note)
}

// Delete はノートを削除します。
// DELETE /api/v1/notes/{id}
func (h *NoteHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := auth.GetUserIDFromContext(r.Context())
	if userID == "" {
		respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	noteID := r.PathValue("id")
	if noteID == "" {
		respondError(w, http.StatusBadRequest, "note id is required")
		return
	}

	err := h.noteService.Delete(r.Context(), userID, noteID)
	if err != nil {
		if errors.Is(err, service.ErrNoteNotFound) {
			respondError(w, http.StatusNotFound, "note not found")
			return
		}
		if errors.Is(err, service.ErrNotAuthorized) {
			respondError(w, http.StatusForbidden, "not authorized")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to delete note")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
