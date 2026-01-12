package handler

import (
	"net/http"

	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/interface/presenter"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/usecase/order"
)

// OrderHandler は注文のHTTPハンドラです。
type OrderHandler struct {
	useCase   *order.UseCase
	presenter *presenter.OrderPresenter
}

// NewOrderHandler は新しいOrderHandlerを作成します。
func NewOrderHandler(useCase *order.UseCase, presenter *presenter.OrderPresenter) *OrderHandler {
	return &OrderHandler{
		useCase:   useCase,
		presenter: presenter,
	}
}

// CreateFromCart はカートから注文を作成します。
// POST /api/v1/orders
func (h *OrderHandler) CreateFromCart(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusUnauthorized, "user id is required")
		return
	}

	o, err := h.useCase.CreateFromCart(r.Context(), userID)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, h.presenter.ToResponse(o))
}

// GetByID は指定されたIDの注文を取得します。
// GET /api/v1/orders/{id}
func (h *OrderHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "order id is required")
		return
	}

	o, err := h.useCase.GetByID(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, "order not found")
		return
	}

	respondJSON(w, http.StatusOK, h.presenter.ToResponse(o))
}

// GetByUserID はユーザーの注文一覧を取得します。
// GET /api/v1/orders
func (h *OrderHandler) GetByUserID(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusUnauthorized, "user id is required")
		return
	}

	orders, err := h.useCase.GetByUserID(r.Context(), userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get orders")
		return
	}

	respondJSON(w, http.StatusOK, h.presenter.ToListResponse(orders))
}

// Pay は注文の支払いを完了します。
// POST /api/v1/orders/{id}/pay
func (h *OrderHandler) Pay(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "order id is required")
		return
	}

	o, err := h.useCase.Pay(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, h.presenter.ToResponse(o))
}

// Ship は注文を発送します。
// POST /api/v1/orders/{id}/ship
func (h *OrderHandler) Ship(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "order id is required")
		return
	}

	o, err := h.useCase.Ship(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, h.presenter.ToResponse(o))
}

// Deliver は注文の配達を完了します。
// POST /api/v1/orders/{id}/deliver
func (h *OrderHandler) Deliver(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "order id is required")
		return
	}

	o, err := h.useCase.Deliver(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, h.presenter.ToResponse(o))
}

// Cancel は注文をキャンセルします。
// POST /api/v1/orders/{id}/cancel
func (h *OrderHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "order id is required")
		return
	}

	o, err := h.useCase.Cancel(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, h.presenter.ToResponse(o))
}
