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

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/t-kimura/go-study-with-ai/step3-user-service/internal/config"
	"github.com/t-kimura/go-study-with-ai/step3-user-service/internal/handler"
	"github.com/t-kimura/go-study-with-ai/step3-user-service/internal/middleware"
	"github.com/t-kimura/go-study-with-ai/step3-user-service/internal/repository"
	"github.com/t-kimura/go-study-with-ai/step3-user-service/internal/service"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// 設定を読み込み
	cfg := config.Load()

	// ロガーを初期化
	var logHandler slog.Handler
	if cfg.Log.Format == "json" {
		logHandler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: parseLogLevel(cfg.Log.Level),
		})
	} else {
		logHandler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: parseLogLevel(cfg.Log.Level),
		})
	}
	logger := slog.New(logHandler)

	// データベース接続
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.Database.DSN())
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer pool.Close()

	// 接続確認
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}
	logger.Info("connected to database")

	// 依存関係を初期化
	userRepo := repository.NewPostgresUserRepository(pool)
	userService := service.NewUserService(userRepo)

	// ルーターを作成
	mux := http.NewServeMux()

	// ハンドラを登録
	userHandler := handler.NewUserHandler(userService)
	userHandler.RegisterRoutes(mux)

	healthHandler := handler.NewHealthHandler()
	healthHandler.RegisterRoutes(mux)

	// ミドルウェアを適用
	chain := middleware.Chain(
		middleware.Recovery(logger),
		middleware.Logging(logger),
		middleware.CORS(),
	)

	// サーバーを作成
	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      chain(mux),
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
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
	logger.Info("server is starting", slog.String("port", cfg.Server.Port))
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		return fmt.Errorf("server error: %w", err)
	}

	<-done
	logger.Info("server stopped")
	return nil
}

// parseLogLevel はログレベル文字列をslog.Levelに変換します。
func parseLogLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
