// Package cart はカートに関するユースケースを提供します。
package cart

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/entity"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/repository"
	domainservice "github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/service"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/valueobject"
)

// UseCaseエラー定義
var (
	ErrCartNotFound      = errors.New("cart not found")
	ErrProductNotFound   = errors.New("product not found")
	ErrProductUnavailable = errors.New("product is unavailable")
	ErrInsufficientStock = errors.New("insufficient stock")
)

// UseCase はカートに関するユースケースです。
type UseCase struct {
	cartRepo       repository.CartRepository
	productRepo    repository.ProductRepository
	pricingService *domainservice.PricingService
}

// NewUseCase は新しいUseCaseを作成します。
func NewUseCase(
	cartRepo repository.CartRepository,
	productRepo repository.ProductRepository,
	pricingService *domainservice.PricingService,
) *UseCase {
	return &UseCase{
		cartRepo:       cartRepo,
		productRepo:    productRepo,
		pricingService: pricingService,
	}
}

// GetOrCreateCart はユーザーのカートを取得、なければ作成します。
func (uc *UseCase) GetOrCreateCart(ctx context.Context, userID string) (*entity.Cart, error) {
	cart, err := uc.cartRepo.FindByUserID(ctx, entity.UserID(userID))
	if err == nil {
		return cart, nil
	}

	// カートが存在しない場合は新規作成
	newCart, err := entity.NewCart(
		entity.CartID(uuid.New().String()),
		entity.UserID(userID),
	)
	if err != nil {
		return nil, err
	}

	if err := uc.cartRepo.Save(ctx, newCart); err != nil {
		return nil, err
	}

	return newCart, nil
}

// AddItemInput はカートへのアイテム追加の入力です。
type AddItemInput struct {
	UserID    string
	ProductID string
	Quantity  int
}

// AddItem はカートにアイテムを追加します。
func (uc *UseCase) AddItem(ctx context.Context, input AddItemInput) (*entity.Cart, error) {
	// 商品を取得
	product, err := uc.productRepo.FindByID(ctx, entity.ProductID(input.ProductID))
	if err != nil {
		return nil, ErrProductNotFound
	}

	// 商品が購入可能か確認
	quantity, err := valueobject.NewQuantity(input.Quantity)
	if err != nil {
		return nil, err
	}

	if !product.CanPurchase(quantity) {
		if !product.IsAvailable() {
			return nil, ErrProductUnavailable
		}
		return nil, ErrInsufficientStock
	}

	// カートを取得または作成
	cart, err := uc.GetOrCreateCart(ctx, input.UserID)
	if err != nil {
		return nil, err
	}

	// アイテムを追加
	cart.AddItem(entity.ProductID(input.ProductID), quantity, product.Price())

	// カートを保存
	if err := uc.cartRepo.Save(ctx, cart); err != nil {
		return nil, err
	}

	return cart, nil
}

// UpdateItemInput はカートアイテム更新の入力です。
type UpdateItemInput struct {
	UserID    string
	ProductID string
	Quantity  int
}

// UpdateItem はカートのアイテム数量を更新します。
func (uc *UseCase) UpdateItem(ctx context.Context, input UpdateItemInput) (*entity.Cart, error) {
	cart, err := uc.cartRepo.FindByUserID(ctx, entity.UserID(input.UserID))
	if err != nil {
		return nil, ErrCartNotFound
	}

	quantity, err := valueobject.NewQuantity(input.Quantity)
	if err != nil {
		return nil, err
	}

	// 数量が0より大きい場合は在庫チェック
	if input.Quantity > 0 {
		product, err := uc.productRepo.FindByID(ctx, entity.ProductID(input.ProductID))
		if err != nil {
			return nil, ErrProductNotFound
		}

		if !product.CanPurchase(quantity) {
			return nil, ErrInsufficientStock
		}
	}

	if err := cart.UpdateItemQuantity(entity.ProductID(input.ProductID), quantity); err != nil {
		return nil, err
	}

	if err := uc.cartRepo.Save(ctx, cart); err != nil {
		return nil, err
	}

	return cart, nil
}

// RemoveItem はカートからアイテムを削除します。
func (uc *UseCase) RemoveItem(ctx context.Context, userID, productID string) (*entity.Cart, error) {
	cart, err := uc.cartRepo.FindByUserID(ctx, entity.UserID(userID))
	if err != nil {
		return nil, ErrCartNotFound
	}

	if err := cart.RemoveItem(entity.ProductID(productID)); err != nil {
		return nil, err
	}

	if err := uc.cartRepo.Save(ctx, cart); err != nil {
		return nil, err
	}

	return cart, nil
}

// ClearCart はカートを空にします。
func (uc *UseCase) ClearCart(ctx context.Context, userID string) error {
	cart, err := uc.cartRepo.FindByUserID(ctx, entity.UserID(userID))
	if err != nil {
		return ErrCartNotFound
	}

	cart.Clear()

	return uc.cartRepo.Save(ctx, cart)
}

// CartSummary はカートのサマリーです。
type CartSummary struct {
	Cart     *entity.Cart
	Subtotal valueobject.Money
	Tax      valueobject.Money
	Total    valueobject.Money
}

// GetCartSummary はカートのサマリーを取得します。
func (uc *UseCase) GetCartSummary(ctx context.Context, userID string) (*CartSummary, error) {
	cart, err := uc.GetOrCreateCart(ctx, userID)
	if err != nil {
		return nil, err
	}

	if cart.IsEmpty() {
		return &CartSummary{
			Cart:     cart,
			Subtotal: valueobject.Zero(valueobject.JPY),
			Tax:      valueobject.Zero(valueobject.JPY),
			Total:    valueobject.Zero(valueobject.JPY),
		}, nil
	}

	breakdown, err := uc.pricingService.CalculateBreakdown(cart)
	if err != nil {
		return nil, err
	}

	return &CartSummary{
		Cart:     cart,
		Subtotal: breakdown.Subtotal,
		Tax:      breakdown.Tax,
		Total:    breakdown.Total,
	}, nil
}
