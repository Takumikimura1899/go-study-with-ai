package repository

import (
	"context"

	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/entity"
)

// CartRepository はカートリポジトリのインターフェースです。
type CartRepository interface {
	// FindByID は指定されたIDのカートを取得します。
	FindByID(ctx context.Context, id entity.CartID) (*entity.Cart, error)

	// FindByUserID はユーザーのカートを取得します。
	FindByUserID(ctx context.Context, userID entity.UserID) (*entity.Cart, error)

	// Save はカートを保存します。
	Save(ctx context.Context, cart *entity.Cart) error

	// Delete はカートを削除します。
	Delete(ctx context.Context, id entity.CartID) error
}
