// Package order は注文に関するユースケースを提供します。
package order

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/entity"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/repository"
	domainservice "github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/service"
)

// UseCaseエラー定義
var (
	ErrOrderNotFound     = errors.New("order not found")
	ErrCartEmpty         = errors.New("cart is empty")
	ErrProductNotFound   = errors.New("product not found")
	ErrInsufficientStock = errors.New("insufficient stock")
)

// UseCase は注文に関するユースケースです。
type UseCase struct {
	orderRepo      repository.OrderRepository
	cartRepo       repository.CartRepository
	productRepo    repository.ProductRepository
	pricingService *domainservice.PricingService
}

// NewUseCase は新しいUseCaseを作成します。
func NewUseCase(
	orderRepo repository.OrderRepository,
	cartRepo repository.CartRepository,
	productRepo repository.ProductRepository,
	pricingService *domainservice.PricingService,
) *UseCase {
	return &UseCase{
		orderRepo:      orderRepo,
		cartRepo:       cartRepo,
		productRepo:    productRepo,
		pricingService: pricingService,
	}
}

// CreateFromCart はカートから注文を作成します。
func (uc *UseCase) CreateFromCart(ctx context.Context, userID string) (*entity.Order, error) {
	// カートを取得
	cart, err := uc.cartRepo.FindByUserID(ctx, entity.UserID(userID))
	if err != nil {
		return nil, ErrCartEmpty
	}

	if cart.IsEmpty() {
		return nil, ErrCartEmpty
	}

	// 各商品の在庫を確認し、OrderItemを作成
	orderItems := make([]*entity.OrderItem, 0, len(cart.Items()))
	for _, cartItem := range cart.Items() {
		product, err := uc.productRepo.FindByID(ctx, cartItem.ProductID())
		if err != nil {
			return nil, ErrProductNotFound
		}

		if !product.CanPurchase(cartItem.Quantity()) {
			return nil, ErrInsufficientStock
		}

		orderItem := entity.NewOrderItem(
			product.ID(),
			product.Name(),
			cartItem.Quantity(),
			product.Price(), // 現在の価格を使用
		)
		orderItems = append(orderItems, orderItem)
	}

	// 合計金額を計算
	total, err := uc.pricingService.CalculateTotal(cart)
	if err != nil {
		return nil, err
	}

	// 注文を作成
	order, err := entity.NewOrder(
		entity.OrderID(uuid.New().String()),
		entity.UserID(userID),
		orderItems,
		total,
	)
	if err != nil {
		return nil, err
	}

	// 在庫を減らす
	for _, cartItem := range cart.Items() {
		product, _ := uc.productRepo.FindByID(ctx, cartItem.ProductID())
		if err := product.ReduceStock(cartItem.Quantity()); err != nil {
			return nil, err
		}
		if err := uc.productRepo.Save(ctx, product); err != nil {
			return nil, err
		}
	}

	// 注文を保存
	if err := uc.orderRepo.Save(ctx, order); err != nil {
		return nil, err
	}

	// カートを空にする
	cart.Clear()
	if err := uc.cartRepo.Save(ctx, cart); err != nil {
		return nil, err
	}

	return order, nil
}

// GetByID は指定されたIDの注文を取得します。
func (uc *UseCase) GetByID(ctx context.Context, orderID string) (*entity.Order, error) {
	order, err := uc.orderRepo.FindByID(ctx, entity.OrderID(orderID))
	if err != nil {
		return nil, ErrOrderNotFound
	}
	return order, nil
}

// GetByUserID はユーザーの注文一覧を取得します。
func (uc *UseCase) GetByUserID(ctx context.Context, userID string) ([]*entity.Order, error) {
	return uc.orderRepo.FindByUserID(ctx, entity.UserID(userID))
}

// Pay は注文の支払いを完了します。
func (uc *UseCase) Pay(ctx context.Context, orderID string) (*entity.Order, error) {
	order, err := uc.orderRepo.FindByID(ctx, entity.OrderID(orderID))
	if err != nil {
		return nil, ErrOrderNotFound
	}

	if err := order.Pay(); err != nil {
		return nil, err
	}

	if err := uc.orderRepo.Save(ctx, order); err != nil {
		return nil, err
	}

	return order, nil
}

// Ship は注文を発送します。
func (uc *UseCase) Ship(ctx context.Context, orderID string) (*entity.Order, error) {
	order, err := uc.orderRepo.FindByID(ctx, entity.OrderID(orderID))
	if err != nil {
		return nil, ErrOrderNotFound
	}

	if err := order.Ship(); err != nil {
		return nil, err
	}

	if err := uc.orderRepo.Save(ctx, order); err != nil {
		return nil, err
	}

	return order, nil
}

// Deliver は注文の配達を完了します。
func (uc *UseCase) Deliver(ctx context.Context, orderID string) (*entity.Order, error) {
	order, err := uc.orderRepo.FindByID(ctx, entity.OrderID(orderID))
	if err != nil {
		return nil, ErrOrderNotFound
	}

	if err := order.Deliver(); err != nil {
		return nil, err
	}

	if err := uc.orderRepo.Save(ctx, order); err != nil {
		return nil, err
	}

	return order, nil
}

// Cancel は注文をキャンセルします。
func (uc *UseCase) Cancel(ctx context.Context, orderID string) (*entity.Order, error) {
	order, err := uc.orderRepo.FindByID(ctx, entity.OrderID(orderID))
	if err != nil {
		return nil, ErrOrderNotFound
	}

	if err := order.Cancel(); err != nil {
		return nil, err
	}

	// 在庫を戻す
	for _, item := range order.Items() {
		product, err := uc.productRepo.FindByID(ctx, item.ProductID())
		if err != nil {
			continue // 商品が削除されている場合はスキップ
		}
		product.AddStock(item.Quantity())
		if err := uc.productRepo.Save(ctx, product); err != nil {
			return nil, err
		}
	}

	if err := uc.orderRepo.Save(ctx, order); err != nil {
		return nil, err
	}

	return order, nil
}
