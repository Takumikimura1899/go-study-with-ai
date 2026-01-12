// Package handler はHTTPリクエストハンドラを提供します。
package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/t-kimura/go-study-with-ai/step2-bookshelf-api/internal/model"
	"github.com/t-kimura/go-study-with-ai/step2-bookshelf-api/internal/repository"
	"github.com/t-kimura/go-study-with-ai/step2-bookshelf-api/internal/validator"
)

// BookHandler は書籍APIのハンドラです。
type BookHandler struct {
	repo      repository.BookRepository
	validator *validator.BookValidator
}

// NewBookHandler は新しい BookHandler を作成します。
func NewBookHandler(repo repository.BookRepository, v *validator.BookValidator) *BookHandler {
	return &BookHandler{
		repo:      repo,
		validator: v,
	}
}

// RegisterRoutes はルートを登録します。
// Go 1.22+ の新しい ServeMux パターンを使用しています。
func (h *BookHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/books", h.List)
	mux.HandleFunc("GET /api/v1/books/{id}", h.Get)
	mux.HandleFunc("POST /api/v1/books", h.Create)
	mux.HandleFunc("PUT /api/v1/books/{id}", h.Update)
	mux.HandleFunc("DELETE /api/v1/books/{id}", h.Delete)
}

// List は全ての書籍を取得します。
// GET /api/v1/books
func (h *BookHandler) List(w http.ResponseWriter, r *http.Request) {
	books, err := h.repo.FindAll(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to fetch books", nil)
		return
	}

	respondJSON(w, http.StatusOK, books)
}

// Get は指定されたIDの書籍を取得します。
// GET /api/v1/books/{id}
func (h *BookHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "id is required", nil)
		return
	}

	book, err := h.repo.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrBookNotFound) {
			respondError(w, http.StatusNotFound, "book not found", nil)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to fetch book", nil)
		return
	}

	respondJSON(w, http.StatusOK, book)
}

// Create は新しい書籍を作成します。
// POST /api/v1/books
func (h *BookHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	if err := h.validator.ValidateCreate(&req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			respondError(w, http.StatusBadRequest, "validation failed", ve)
			return
		}
		respondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	book := &model.Book{
		Title:     req.Title,
		Author:    req.Author,
		ISBN:      req.ISBN,
		Publisher: req.Publisher,
		Year:      req.Year,
	}

	if err := h.repo.Create(r.Context(), book); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to create book", nil)
		return
	}

	respondJSON(w, http.StatusCreated, book)
}

// Update は既存の書籍を更新します。
// PUT /api/v1/books/{id}
func (h *BookHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "id is required", nil)
		return
	}

	// 既存の書籍を取得
	existing, err := h.repo.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrBookNotFound) {
			respondError(w, http.StatusNotFound, "book not found", nil)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to fetch book", nil)
		return
	}

	var req model.UpdateBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	if err := h.validator.ValidateUpdate(&req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			respondError(w, http.StatusBadRequest, "validation failed", ve)
			return
		}
		respondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	// 更新
	existing.Title = req.Title
	existing.Author = req.Author
	existing.ISBN = req.ISBN
	existing.Publisher = req.Publisher
	existing.Year = req.Year

	if err := h.repo.Update(r.Context(), existing); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to update book", nil)
		return
	}

	respondJSON(w, http.StatusOK, existing)
}

// Delete は指定されたIDの書籍を削除します。
// DELETE /api/v1/books/{id}
func (h *BookHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "id is required", nil)
		return
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrBookNotFound) {
			respondError(w, http.StatusNotFound, "book not found", nil)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to delete book", nil)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
