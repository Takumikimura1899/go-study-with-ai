package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	domainservice "github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/service"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/infrastructure/config"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/infrastructure/logger"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/interface/handler"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/interface/presenter"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/interface/repository"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/usecase/cart"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/usecase/order"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/usecase/product"
)

func main() {
	// ロガーの初期化
	log := logger.NewDefaultLogger()
	slog.SetDefault(log)

	// 設定の読み込み
	cfg := config.Load()
	log.Info("configuration loaded")

	// 依存性の注入（手動DI）
	// リポジトリ層
	productRepo := repository.NewInMemoryProductRepository()
	cartRepo := repository.NewInMemoryCartRepository()
	orderRepo := repository.NewInMemoryOrderRepository()

	// ドメインサービス
	pricingService := domainservice.NewPricingService(cfg.Tax.Rate)

	// ユースケース層
	productUseCase := product.NewUseCase(productRepo)
	cartUseCase := cart.NewUseCase(cartRepo, productRepo, pricingService)
	orderUseCase := order.NewUseCase(orderRepo, cartRepo, productRepo, pricingService)

	// プレゼンター
	productPresenter := presenter.NewProductPresenter()
	cartPresenter := presenter.NewCartPresenter()
	orderPresenter := presenter.NewOrderPresenter()

	// ハンドラー
	productHandler := handler.NewProductHandler(productUseCase, productPresenter)
	cartHandler := handler.NewCartHandler(cartUseCase, cartPresenter)
	orderHandler := handler.NewOrderHandler(orderUseCase, orderPresenter)

	// ルーティングの設定
	mux := http.NewServeMux()

	// 商品エンドポイント
	mux.HandleFunc("POST /api/v1/products", productHandler.Create)
	mux.HandleFunc("GET /api/v1/products", productHandler.GetAll)
	mux.HandleFunc("GET /api/v1/products/available", productHandler.GetAvailable)
	mux.HandleFunc("GET /api/v1/products/{id}", productHandler.GetByID)
	mux.HandleFunc("PUT /api/v1/products/{id}", productHandler.Update)
	mux.HandleFunc("DELETE /api/v1/products/{id}", productHandler.Delete)

	// カートエンドポイント
	mux.HandleFunc("GET /api/v1/cart", cartHandler.GetCart)
	mux.HandleFunc("POST /api/v1/cart/items", cartHandler.AddItem)
	mux.HandleFunc("PUT /api/v1/cart/items/{product_id}", cartHandler.UpdateItem)
	mux.HandleFunc("DELETE /api/v1/cart/items/{product_id}", cartHandler.RemoveItem)
	mux.HandleFunc("DELETE /api/v1/cart", cartHandler.ClearCart)

	// 注文エンドポイント
	mux.HandleFunc("POST /api/v1/orders", orderHandler.CreateFromCart)
	mux.HandleFunc("GET /api/v1/orders", orderHandler.GetByUserID)
	mux.HandleFunc("GET /api/v1/orders/{id}", orderHandler.GetByID)
	mux.HandleFunc("POST /api/v1/orders/{id}/pay", orderHandler.Pay)
	mux.HandleFunc("POST /api/v1/orders/{id}/ship", orderHandler.Ship)
	mux.HandleFunc("POST /api/v1/orders/{id}/deliver", orderHandler.Deliver)
	mux.HandleFunc("POST /api/v1/orders/{id}/cancel", orderHandler.Cancel)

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
		log.Info("starting server", "port", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// シグナルを待機
	<-quit
	log.Info("shutting down server...")

	// グレースフルシャットダウン
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("server shutdown error", "error", err)
	}

	log.Info("server stopped")
}
