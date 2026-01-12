// Package middleware はHTTPミドルウェアを提供します。
package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

// responseWriter はレスポンスのステータスコードを記録するためのラッパーです。
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
	}
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// Logging はリクエストのログを出力するミドルウェアです。
func Logging(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// レスポンスライターをラップ
			rw := newResponseWriter(w)

			// 次のハンドラを実行
			next.ServeHTTP(rw, r)

			// ログを出力
			duration := time.Since(start)
			logger.Info("request",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", rw.statusCode),
				slog.Duration("duration", duration),
				slog.String("remote_addr", r.RemoteAddr),
			)
		})
	}
}
