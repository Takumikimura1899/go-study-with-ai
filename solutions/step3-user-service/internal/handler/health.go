package handler

import (
	"net/http"
)

// HealthHandler はヘルスチェックのハンドラです。
type HealthHandler struct{}

// NewHealthHandler は新しいHealthHandlerを作成します。
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// RegisterRoutes はルートを登録します。
func (h *HealthHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", h.Health)
}

// Health はヘルスチェックエンドポイントです。
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}
