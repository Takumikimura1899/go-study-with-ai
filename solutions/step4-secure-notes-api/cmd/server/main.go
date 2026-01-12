package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/auth"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/config"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/handler"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/repository"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/service"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/worker"
)

func main() {
	// ロガーの初期化
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	// 設定の読み込み
	cfg := config.Load()
	logger.Info("configuration loaded")

	// データベース接続
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.Database.DSN())
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	logger.Info("database connected")

	// 依存関係の初期化
	jwtManager := auth.NewJWTManager(
		cfg.JWT.SecretKey,
		cfg.JWT.AccessTokenTTL,
		cfg.JWT.RefreshTokenTTL,
	)
	passwordHasher := auth.NewPasswordHasher()
	authMiddleware := auth.NewAuthMiddleware(jwtManager)

	// リポジトリの初期化
	userRepo := repository.NewPostgresUserRepository(pool)
	noteRepo := repository.NewPostgresNoteRepository(pool)
	jobRepo := repository.NewPostgresJobRepository(pool)

	// サービスの初期化
	authService := service.NewAuthService(userRepo, jwtManager, passwordHasher)
	noteService := service.NewNoteService(noteRepo)
	exportService := service.NewExportService(noteRepo, jobRepo)

	// ワーカープールの初期化と開始
	workerPool := worker.NewPool(cfg.Worker.PoolSize, cfg.Worker.QueueSize, logger)
	workerPool.Start()

	// ハンドラの初期化
	authHandler := handler.NewAuthHandler(authService)
	noteHandler := handler.NewNoteHandler(noteService)
	jobHandler := handler.NewJobHandler(exportService, workerPool)

	// ルーティングの設定
	mux := http.NewServeMux()

	// 認証不要のエンドポイント
	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", authHandler.Refresh)

	// 認証が必要なエンドポイント
	mux.Handle("GET /api/v1/auth/me", authMiddleware.Authenticate(http.HandlerFunc(authHandler.Me)))

	// ノートエンドポイント（認証必須）
	mux.Handle("POST /api/v1/notes", authMiddleware.Authenticate(http.HandlerFunc(noteHandler.Create)))
	mux.Handle("GET /api/v1/notes", authMiddleware.Authenticate(http.HandlerFunc(noteHandler.List)))
	mux.Handle("GET /api/v1/notes/{id}", authMiddleware.Authenticate(http.HandlerFunc(noteHandler.Get)))
	mux.Handle("PUT /api/v1/notes/{id}", authMiddleware.Authenticate(http.HandlerFunc(noteHandler.Update)))
	mux.Handle("DELETE /api/v1/notes/{id}", authMiddleware.Authenticate(http.HandlerFunc(noteHandler.Delete)))

	// ジョブエンドポイント（認証必須）
	mux.Handle("POST /api/v1/jobs/export", authMiddleware.Authenticate(http.HandlerFunc(jobHandler.CreateExport)))
	mux.Handle("GET /api/v1/jobs", authMiddleware.Authenticate(http.HandlerFunc(jobHandler.ListJobs)))
	mux.Handle("GET /api/v1/jobs/{id}", authMiddleware.Authenticate(http.HandlerFunc(jobHandler.GetJob)))

	// ヘルスチェック
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	})

	// サーバーの設定
	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// シグナルハンドリング用のチャネル
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// サーバーを別のgoroutineで起動
	go func() {
		logger.Info("starting server", "port", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// シグナルを待機
	<-quit
	logger.Info("shutting down server...")

	// グレースフルシャットダウン
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// ワーカープールを停止
	workerPool.Stop()

	// サーバーを停止
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown error", "error", err)
	}

	logger.Info("server stopped")
}
