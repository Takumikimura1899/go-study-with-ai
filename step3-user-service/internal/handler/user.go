// Package handler はHTTPリクエストハンドラを提供します。
package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/t-kimura/go-study-with-ai/step3-user-service/internal/model"
	"github.com/t-kimura/go-study-with-ai/step3-user-service/internal/repository"
	"github.com/t-kimura/go-study-with-ai/step3-user-service/internal/service"
)

// UserHandler はユーザーAPIのハンドラです。
type UserHandler struct {
	service *service.UserService
}

// NewUserHandler は新しいUserHandlerを作成します。
func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{service: svc}
}

// RegisterRoutes はルートを登録します。
func (h *UserHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/users", h.List)
	mux.HandleFunc("GET /api/v1/users/{id}", h.Get)
	mux.HandleFunc("POST /api/v1/users", h.Create)
	mux.HandleFunc("PUT /api/v1/users/{id}", h.Update)
	mux.HandleFunc("DELETE /api/v1/users/{id}", h.Delete)
}

// List はユーザー一覧を取得します。
// GET /api/v1/users?page=1&per_page=10
func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	// クエリパラメータを取得
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))

	result, err := h.service.List(r.Context(), page, perPage)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to fetch users", nil)
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// Get は指定されたIDのユーザーを取得します。
// GET /api/v1/users/{id}
func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "id is required", nil)
		return
	}

	user, err := h.service.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			respondError(w, http.StatusNotFound, "user not found", nil)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to fetch user", nil)
		return
	}

	respondJSON(w, http.StatusOK, user)
}

// Create は新しいユーザーを作成します。
// POST /api/v1/users
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	user, err := h.service.Create(r.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidEmail) {
			respondError(w, http.StatusBadRequest, "invalid email format", nil)
			return
		}
		if errors.Is(err, service.ErrEmptyName) {
			respondError(w, http.StatusBadRequest, "name is required", nil)
			return
		}
		if errors.Is(err, repository.ErrEmailAlreadyExists) {
			respondError(w, http.StatusConflict, "email already exists", nil)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to create user", nil)
		return
	}

	respondJSON(w, http.StatusCreated, user)
}

// Update は既存のユーザーを更新します。
// PUT /api/v1/users/{id}
func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "id is required", nil)
		return
	}

	var req model.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	user, err := h.service.Update(r.Context(), id, &req)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			respondError(w, http.StatusNotFound, "user not found", nil)
			return
		}
		if errors.Is(err, service.ErrInvalidEmail) {
			respondError(w, http.StatusBadRequest, "invalid email format", nil)
			return
		}
		if errors.Is(err, service.ErrEmptyName) {
			respondError(w, http.StatusBadRequest, "name is required", nil)
			return
		}
		if errors.Is(err, repository.ErrEmailAlreadyExists) {
			respondError(w, http.StatusConflict, "email already exists", nil)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to update user", nil)
		return
	}

	respondJSON(w, http.StatusOK, user)
}

// Delete は指定されたIDのユーザーを削除します。
// DELETE /api/v1/users/{id}
func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "id is required", nil)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			respondError(w, http.StatusNotFound, "user not found", nil)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to delete user", nil)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
