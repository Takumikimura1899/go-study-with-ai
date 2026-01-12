package repository

import (
	"context"

	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/entity"
)

// OrderRepository は注文リポジトリのインターフェースです。
type OrderRepository interface {
	// FindByID は指定されたIDの注文を取得します。
	FindByID(ctx context.Context, id entity.OrderID) (*entity.Order, error)

	// FindByUserID はユーザーの注文一覧を取得します。
	FindByUserID(ctx context.Context, userID entity.UserID) ([]*entity.Order, error)

	// FindByStatus は指定されたステータスの注文を取得します。
	FindByStatus(ctx context.Context, status entity.OrderStatus) ([]*entity.Order, error)

	// Save は注文を保存します。
	Save(ctx context.Context, order *entity.Order) error
}
