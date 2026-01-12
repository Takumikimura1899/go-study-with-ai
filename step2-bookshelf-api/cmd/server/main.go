package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/t-kimura/go-study-with-ai/step2-bookshelf-api/internal/handler"
	"github.com/t-kimura/go-study-with-ai/step2-bookshelf-api/internal/middleware"
	"github.com/t-kimura/go-study-with-ai/step2-bookshelf-api/internal/repository"
	"github.com/t-kimura/go-study-with-ai/step2-bookshelf-api/internal/validator"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// ロガーを初期化
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	// 依存関係を初期化
	bookRepo := repository.NewMemoryBookRepository()
	bookValidator := validator.NewBookValidator()

	// ルーターを作成
	mux := http.NewServeMux()

	// ハンドラを登録
	bookHandler := handler.NewBookHandler(bookRepo, bookValidator)
	bookHandler.RegisterRoutes(mux)

	healthHandler := handler.NewHealthHandler()
	healthHandler.RegisterRoutes(mux)

	// ミドルウェアを適用
	chain := middleware.Chain(
		middleware.Recovery(logger),
		middleware.Logging(logger),
		middleware.CORS(middleware.DefaultCORSConfig()),
	)

	// サーバーを作成
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      chain(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// グレースフルシャットダウンの準備
	done := make(chan bool, 1)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		logger.Info("server is shutting down...")

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			logger.Error("server shutdown error", slog.Any("error", err))
		}
		close(done)
	}()

	// サーバーを起動
	logger.Info("server is starting", slog.String("port", port))
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		return fmt.Errorf("server error: %w", err)
	}

	<-done
	logger.Info("server stopped")
	return nil
}
