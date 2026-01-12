// Package entity はドメインエンティティを定義します。
// エンティティは一意のIDを持ち、ライフサイクルを通じて同一性を保ちます。
package entity

import (
	"errors"
	"time"

	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/valueobject"
)

// Productエラー定義
var (
	ErrEmptyProductName   = errors.New("product name cannot be empty")
	ErrInvalidProductID   = errors.New("invalid product ID")
	ErrInsufficientStock  = errors.New("insufficient stock")
	ErrProductUnavailable = errors.New("product is unavailable")
)

// ProductID は商品IDを表す値オブジェクトです。
type ProductID string

// String は文字列表現を返します。
func (id ProductID) String() string {
	return string(id)
}

// IsEmpty はIDが空かどうかを返します。
func (id ProductID) IsEmpty() bool {
	return id == ""
}

// ProductStatus は商品のステータスを表します。
type ProductStatus string

const (
	ProductStatusActive       ProductStatus = "active"
	ProductStatusInactive     ProductStatus = "inactive"
	ProductStatusDiscontinued ProductStatus = "discontinued"
)

// Product は商品エンティティです。
type Product struct {
	id          ProductID
	name        string
	description string
	price       valueobject.Money
	stock       valueobject.Quantity
	status      ProductStatus
	createdAt   time.Time
	updatedAt   time.Time
}

// NewProduct は新しいProductを作成します。
func NewProduct(id ProductID, name string, description string, price valueobject.Money, stock valueobject.Quantity) (*Product, error) {
	if id.IsEmpty() {
		return nil, ErrInvalidProductID
	}
	if name == "" {
		return nil, ErrEmptyProductName
	}

	now := time.Now()
	return &Product{
		id:          id,
		name:        name,
		description: description,
		price:       price,
		stock:       stock,
		status:      ProductStatusActive,
		createdAt:   now,
		updatedAt:   now,
	}, nil
}

// ReconstructProduct はDBから復元する際に使用します。
func ReconstructProduct(id ProductID, name, description string, price valueobject.Money, stock valueobject.Quantity, status ProductStatus, createdAt, updatedAt time.Time) *Product {
	return &Product{
		id:          id,
		name:        name,
		description: description,
		price:       price,
		stock:       stock,
		status:      status,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
	}
}

// Getters
func (p *Product) ID() ProductID              { return p.id }
func (p *Product) Name() string               { return p.name }
func (p *Product) Description() string        { return p.description }
func (p *Product) Price() valueobject.Money   { return p.price }
func (p *Product) Stock() valueobject.Quantity { return p.stock }
func (p *Product) Status() ProductStatus      { return p.status }
func (p *Product) CreatedAt() time.Time       { return p.createdAt }
func (p *Product) UpdatedAt() time.Time       { return p.updatedAt }

// IsAvailable は商品が購入可能かどうかを返します。
func (p *Product) IsAvailable() bool {
	return p.status == ProductStatusActive && !p.stock.IsZero()
}

// CanPurchase は指定数量を購入可能かどうかを返します。
func (p *Product) CanPurchase(quantity valueobject.Quantity) bool {
	return p.IsAvailable() && p.stock.GreaterThanOrEqual(quantity)
}

// ReduceStock は在庫を減らします。
func (p *Product) ReduceStock(quantity valueobject.Quantity) error {
	if !p.CanPurchase(quantity) {
		return ErrInsufficientStock
	}

	newStock, err := p.stock.Subtract(quantity)
	if err != nil {
		return err
	}

	p.stock = newStock
	p.updatedAt = time.Now()
	return nil
}

// AddStock は在庫を追加します。
func (p *Product) AddStock(quantity valueobject.Quantity) {
	p.stock = p.stock.Add(quantity)
	p.updatedAt = time.Now()
}

// UpdatePrice は価格を更新します。
func (p *Product) UpdatePrice(price valueobject.Money) {
	p.price = price
	p.updatedAt = time.Now()
}

// UpdateInfo は商品情報を更新します。
func (p *Product) UpdateInfo(name, description string) error {
	if name == "" {
		return ErrEmptyProductName
	}
	p.name = name
	p.description = description
	p.updatedAt = time.Now()
	return nil
}

// Deactivate は商品を非活性化します。
func (p *Product) Deactivate() {
	p.status = ProductStatusInactive
	p.updatedAt = time.Now()
}

// Activate は商品を活性化します。
func (p *Product) Activate() {
	p.status = ProductStatusActive
	p.updatedAt = time.Now()
}

// Discontinue は商品を廃止します。
func (p *Product) Discontinue() {
	p.status = ProductStatusDiscontinued
	p.updatedAt = time.Now()
}

// CalculateTotal は指定数量の合計金額を計算します。
func (p *Product) CalculateTotal(quantity valueobject.Quantity) (valueobject.Money, error) {
	return p.price.Multiply(quantity.Value())
}
