// Package repository はリポジトリの実装を提供します。
package repository

import (
	"context"
	"errors"
	"sync"

	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/entity"
)

// エラー定義
var (
	ErrNotFound = errors.New("not found")
)

// InMemoryProductRepository はインメモリの商品リポジトリです。
type InMemoryProductRepository struct {
	mu       sync.RWMutex
	products map[entity.ProductID]*entity.Product
}

// NewInMemoryProductRepository は新しいInMemoryProductRepositoryを作成します。
func NewInMemoryProductRepository() *InMemoryProductRepository {
	return &InMemoryProductRepository{
		products: make(map[entity.ProductID]*entity.Product),
	}
}

func (r *InMemoryProductRepository) FindByID(ctx context.Context, id entity.ProductID) (*entity.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, ok := r.products[id]
	if !ok {
		return nil, ErrNotFound
	}
	return product, nil
}

func (r *InMemoryProductRepository) FindAll(ctx context.Context) ([]*entity.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	products := make([]*entity.Product, 0, len(r.products))
	for _, p := range r.products {
		products = append(products, p)
	}
	return products, nil
}

func (r *InMemoryProductRepository) FindByStatus(ctx context.Context, status entity.ProductStatus) ([]*entity.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	products := make([]*entity.Product, 0)
	for _, p := range r.products {
		if p.Status() == status {
			products = append(products, p)
		}
	}
	return products, nil
}

func (r *InMemoryProductRepository) Save(ctx context.Context, product *entity.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.products[product.ID()] = product
	return nil
}

func (r *InMemoryProductRepository) Delete(ctx context.Context, id entity.ProductID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.products[id]; !ok {
		return ErrNotFound
	}
	delete(r.products, id)
	return nil
}

// InMemoryCartRepository はインメモリのカートリポジトリです。
type InMemoryCartRepository struct {
	mu    sync.RWMutex
	carts map[entity.CartID]*entity.Cart
}

// NewInMemoryCartRepository は新しいInMemoryCartRepositoryを作成します。
func NewInMemoryCartRepository() *InMemoryCartRepository {
	return &InMemoryCartRepository{
		carts: make(map[entity.CartID]*entity.Cart),
	}
}

func (r *InMemoryCartRepository) FindByID(ctx context.Context, id entity.CartID) (*entity.Cart, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	cart, ok := r.carts[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cart, nil
}

func (r *InMemoryCartRepository) FindByUserID(ctx context.Context, userID entity.UserID) (*entity.Cart, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, cart := range r.carts {
		if cart.UserID() == userID {
			return cart, nil
		}
	}
	return nil, ErrNotFound
}

func (r *InMemoryCartRepository) Save(ctx context.Context, cart *entity.Cart) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.carts[cart.ID()] = cart
	return nil
}

func (r *InMemoryCartRepository) Delete(ctx context.Context, id entity.CartID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.carts[id]; !ok {
		return ErrNotFound
	}
	delete(r.carts, id)
	return nil
}

// InMemoryOrderRepository はインメモリの注文リポジトリです。
type InMemoryOrderRepository struct {
	mu     sync.RWMutex
	orders map[entity.OrderID]*entity.Order
}

// NewInMemoryOrderRepository は新しいInMemoryOrderRepositoryを作成します。
func NewInMemoryOrderRepository() *InMemoryOrderRepository {
	return &InMemoryOrderRepository{
		orders: make(map[entity.OrderID]*entity.Order),
	}
}

func (r *InMemoryOrderRepository) FindByID(ctx context.Context, id entity.OrderID) (*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	order, ok := r.orders[id]
	if !ok {
		return nil, ErrNotFound
	}
	return order, nil
}

func (r *InMemoryOrderRepository) FindByUserID(ctx context.Context, userID entity.UserID) ([]*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	orders := make([]*entity.Order, 0)
	for _, o := range r.orders {
		if o.UserID() == userID {
			orders = append(orders, o)
		}
	}
	return orders, nil
}

func (r *InMemoryOrderRepository) FindByStatus(ctx context.Context, status entity.OrderStatus) ([]*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	orders := make([]*entity.Order, 0)
	for _, o := range r.orders {
		if o.Status() == status {
			orders = append(orders, o)
		}
	}
	return orders, nil
}

func (r *InMemoryOrderRepository) Save(ctx context.Context, order *entity.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.orders[order.ID()] = order
	return nil
}
