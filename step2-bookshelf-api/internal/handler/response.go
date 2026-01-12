package handler

import (
	"encoding/json"
	"net/http"
)

// ErrorResponse はエラーレスポンスの構造体です。
type ErrorResponse struct {
	Error   string      `json:"error"`
	Details interface{} `json:"details,omitempty"`
}

// respondJSON はJSONレスポンスを返します。
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

// respondError はエラーレスポンスを返します。
func respondError(w http.ResponseWriter, status int, message string, details interface{}) {
	resp := ErrorResponse{
		Error:   message,
		Details: details,
	}
	respondJSON(w, status, resp)
}
