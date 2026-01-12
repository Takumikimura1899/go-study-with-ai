// Package repository はリポジトリインターフェースを定義します。
// これらのインターフェースはドメイン層で定義され、インフラストラクチャ層で実装されます。
package repository

import (
	"context"

	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/entity"
)

// ProductRepository は商品リポジトリのインターフェースです。
type ProductRepository interface {
	// FindByID は指定されたIDの商品を取得します。
	FindByID(ctx context.Context, id entity.ProductID) (*entity.Product, error)

	// FindAll はすべての商品を取得します。
	FindAll(ctx context.Context) ([]*entity.Product, error)

	// FindByStatus は指定されたステータスの商品を取得します。
	FindByStatus(ctx context.Context, status entity.ProductStatus) ([]*entity.Product, error)

	// Save は商品を保存します。
	Save(ctx context.Context, product *entity.Product) error

	// Delete は商品を削除します。
	Delete(ctx context.Context, id entity.ProductID) error
}
