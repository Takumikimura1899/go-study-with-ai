// Package handler はHTTPリクエストの処理を担当します。
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/interface/presenter"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/usecase/product"
)

// ProductHandler は商品のHTTPハンドラです。
type ProductHandler struct {
	useCase   *product.UseCase
	presenter *presenter.ProductPresenter
}

// NewProductHandler は新しいProductHandlerを作成します。
func NewProductHandler(useCase *product.UseCase, presenter *presenter.ProductPresenter) *ProductHandler {
	return &ProductHandler{
		useCase:   useCase,
		presenter: presenter,
	}
}

// CreateRequest は商品作成リクエストです。
type CreateProductRequest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	Currency    string `json:"currency"`
	Stock       int    `json:"stock"`
}

// Create は新しい商品を作成します。
// POST /api/v1/products
func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	input := product.CreateInput{
		ID:          req.ID,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Currency:    req.Currency,
		Stock:       req.Stock,
	}

	p, err := h.useCase.Create(r.Context(), input)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, h.presenter.ToResponse(p))
}

// GetByID は指定されたIDの商品を取得します。
// GET /api/v1/products/{id}
func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "product id is required")
		return
	}

	p, err := h.useCase.GetByID(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, "product not found")
		return
	}

	respondJSON(w, http.StatusOK, h.presenter.ToResponse(p))
}

// GetAll はすべての商品を取得します。
// GET /api/v1/products
func (h *ProductHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	products, err := h.useCase.GetAll(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get products")
		return
	}

	respondJSON(w, http.StatusOK, h.presenter.ToListResponse(products))
}

// GetAvailable は購入可能な商品を取得します。
// GET /api/v1/products/available
func (h *ProductHandler) GetAvailable(w http.ResponseWriter, r *http.Request) {
	products, err := h.useCase.GetAvailable(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get products")
		return
	}

	respondJSON(w, http.StatusOK, h.presenter.ToListResponse(products))
}

// UpdateProductRequest は商品更新リクエストです。
type UpdateProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       *int64  `json:"price,omitempty"`
	Currency    *string `json:"currency,omitempty"`
	Stock       *int    `json:"stock,omitempty"`
}

// Update は商品を更新します。
// PUT /api/v1/products/{id}
func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "product id is required")
		return
	}

	var req UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	input := product.UpdateInput{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Currency:    req.Currency,
		Stock:       req.Stock,
	}

	p, err := h.useCase.Update(r.Context(), id, input)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, h.presenter.ToResponse(p))
}

// Delete は商品を削除します。
// DELETE /api/v1/products/{id}
func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "product id is required")
		return
	}

	if err := h.useCase.Delete(r.Context(), id); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// respondJSON はJSONレスポンスを返します。
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// respondError はエラーレスポンスを返します。
func respondError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
