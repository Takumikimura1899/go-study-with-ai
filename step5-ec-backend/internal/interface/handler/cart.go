package handler

import (
	"encoding/json"
	"net/http"

	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/interface/presenter"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/usecase/cart"
)

// CartHandler はカートのHTTPハンドラです。
type CartHandler struct {
	useCase   *cart.UseCase
	presenter *presenter.CartPresenter
}

// NewCartHandler は新しいCartHandlerを作成します。
func NewCartHandler(useCase *cart.UseCase, presenter *presenter.CartPresenter) *CartHandler {
	return &CartHandler{
		useCase:   useCase,
		presenter: presenter,
	}
}

// GetCart はユーザーのカートを取得します。
// GET /api/v1/cart
func (h *CartHandler) GetCart(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusUnauthorized, "user id is required")
		return
	}

	summary, err := h.useCase.GetCartSummary(r.Context(), userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get cart")
		return
	}

	respondJSON(w, http.StatusOK, h.presenter.ToSummaryResponse(summary))
}

// AddItemRequest はカートへのアイテム追加リクエストです。
type AddItemRequest struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

// AddItem はカートにアイテムを追加します。
// POST /api/v1/cart/items
func (h *CartHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusUnauthorized, "user id is required")
		return
	}

	var req AddItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.ProductID == "" {
		respondError(w, http.StatusBadRequest, "product_id is required")
		return
	}
	if req.Quantity <= 0 {
		respondError(w, http.StatusBadRequest, "quantity must be positive")
		return
	}

	input := cart.AddItemInput{
		UserID:    userID,
		ProductID: req.ProductID,
		Quantity:  req.Quantity,
	}

	c, err := h.useCase.AddItem(r.Context(), input)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, h.presenter.ToResponse(c))
}

// UpdateItemRequest はカートアイテム更新リクエストです。
type UpdateItemRequest struct {
	Quantity int `json:"quantity"`
}

// UpdateItem はカートのアイテム数量を更新します。
// PUT /api/v1/cart/items/{product_id}
func (h *CartHandler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusUnauthorized, "user id is required")
		return
	}

	productID := r.PathValue("product_id")
	if productID == "" {
		respondError(w, http.StatusBadRequest, "product_id is required")
		return
	}

	var req UpdateItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	input := cart.UpdateItemInput{
		UserID:    userID,
		ProductID: productID,
		Quantity:  req.Quantity,
	}

	c, err := h.useCase.UpdateItem(r.Context(), input)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, h.presenter.ToResponse(c))
}

// RemoveItem はカートからアイテムを削除します。
// DELETE /api/v1/cart/items/{product_id}
func (h *CartHandler) RemoveItem(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusUnauthorized, "user id is required")
		return
	}

	productID := r.PathValue("product_id")
	if productID == "" {
		respondError(w, http.StatusBadRequest, "product_id is required")
		return
	}

	c, err := h.useCase.RemoveItem(r.Context(), userID, productID)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, h.presenter.ToResponse(c))
}

// ClearCart はカートを空にします。
// DELETE /api/v1/cart
func (h *CartHandler) ClearCart(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusUnauthorized, "user id is required")
		return
	}

	if err := h.useCase.ClearCart(r.Context(), userID); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
