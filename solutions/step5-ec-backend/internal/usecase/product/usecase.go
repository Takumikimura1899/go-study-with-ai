// Package product は商品に関するユースケースを提供します。
package product

import (
	"context"
	"errors"

	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/entity"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/repository"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/valueobject"
)

// UseCaseエラー定義
var (
	ErrProductNotFound = errors.New("product not found")
)

// UseCase は商品に関するユースケースです。
type UseCase struct {
	productRepo repository.ProductRepository
}

// NewUseCase は新しいUseCaseを作成します。
func NewUseCase(productRepo repository.ProductRepository) *UseCase {
	return &UseCase{
		productRepo: productRepo,
	}
}

// CreateInput は商品作成の入力です。
type CreateInput struct {
	ID          string
	Name        string
	Description string
	Price       int64
	Currency    string
	Stock       int
}

// Create は新しい商品を作成します。
func (uc *UseCase) Create(ctx context.Context, input CreateInput) (*entity.Product, error) {
	price, err := valueobject.NewMoney(input.Price, valueobject.Currency(input.Currency))
	if err != nil {
		return nil, err
	}

	stock, err := valueobject.NewQuantity(input.Stock)
	if err != nil {
		return nil, err
	}

	product, err := entity.NewProduct(
		entity.ProductID(input.ID),
		input.Name,
		input.Description,
		price,
		stock,
	)
	if err != nil {
		return nil, err
	}

	if err := uc.productRepo.Save(ctx, product); err != nil {
		return nil, err
	}

	return product, nil
}

// GetByID は指定されたIDの商品を取得します。
func (uc *UseCase) GetByID(ctx context.Context, id string) (*entity.Product, error) {
	product, err := uc.productRepo.FindByID(ctx, entity.ProductID(id))
	if err != nil {
		return nil, ErrProductNotFound
	}
	return product, nil
}

// GetAll はすべての商品を取得します。
func (uc *UseCase) GetAll(ctx context.Context) ([]*entity.Product, error) {
	return uc.productRepo.FindAll(ctx)
}

// GetAvailable は購入可能な商品を取得します。
func (uc *UseCase) GetAvailable(ctx context.Context) ([]*entity.Product, error) {
	products, err := uc.productRepo.FindByStatus(ctx, entity.ProductStatusActive)
	if err != nil {
		return nil, err
	}

	// 在庫がある商品のみフィルタリング
	available := make([]*entity.Product, 0)
	for _, p := range products {
		if p.IsAvailable() {
			available = append(available, p)
		}
	}

	return available, nil
}

// UpdateInput は商品更新の入力です。
type UpdateInput struct {
	Name        string
	Description string
	Price       *int64   // nilの場合は更新しない
	Currency    *string  // nilの場合は更新しない
	Stock       *int     // nilの場合は更新しない
}

// Update は商品を更新します。
func (uc *UseCase) Update(ctx context.Context, id string, input UpdateInput) (*entity.Product, error) {
	product, err := uc.productRepo.FindByID(ctx, entity.ProductID(id))
	if err != nil {
		return nil, ErrProductNotFound
	}

	if input.Name != "" || input.Description != "" {
		if err := product.UpdateInfo(input.Name, input.Description); err != nil {
			return nil, err
		}
	}

	if input.Price != nil && input.Currency != nil {
		price, err := valueobject.NewMoney(*input.Price, valueobject.Currency(*input.Currency))
		if err != nil {
			return nil, err
		}
		product.UpdatePrice(price)
	}

	if input.Stock != nil {
		stock, err := valueobject.NewQuantity(*input.Stock)
		if err != nil {
			return nil, err
		}
		// 在庫数を直接設定するために、現在の在庫との差分を計算
		currentStock := product.Stock().Value()
		diff := *input.Stock - currentStock
		if diff > 0 {
			product.AddStock(valueobject.MustNewQuantity(diff))
		} else if diff < 0 {
			if err := product.ReduceStock(valueobject.MustNewQuantity(-diff)); err != nil {
				// 在庫不足の場合は0にリセット
				product.ReduceStock(product.Stock())
				product.AddStock(stock)
			}
		}
	}

	if err := uc.productRepo.Save(ctx, product); err != nil {
		return nil, err
	}

	return product, nil
}

// Delete は商品を削除します。
func (uc *UseCase) Delete(ctx context.Context, id string) error {
	product, err := uc.productRepo.FindByID(ctx, entity.ProductID(id))
	if err != nil {
		return ErrProductNotFound
	}

	// 削除前に非活性化
	product.Discontinue()
	if err := uc.productRepo.Save(ctx, product); err != nil {
		return err
	}

	return uc.productRepo.Delete(ctx, entity.ProductID(id))
}
