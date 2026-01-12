package entity

import (
	"errors"
	"time"

	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/valueobject"
)

// Cartエラー定義
var (
	ErrInvalidCartID     = errors.New("invalid cart ID")
	ErrInvalidUserID     = errors.New("invalid user ID")
	ErrItemNotFound      = errors.New("item not found in cart")
	ErrEmptyCart         = errors.New("cart is empty")
)

// CartID はカートIDを表す値オブジェクトです。
type CartID string

func (id CartID) String() string { return string(id) }
func (id CartID) IsEmpty() bool  { return id == "" }

// UserID はユーザーIDを表す値オブジェクトです。
type UserID string

func (id UserID) String() string { return string(id) }
func (id UserID) IsEmpty() bool  { return id == "" }

// CartItem はカート内のアイテムを表します。
type CartItem struct {
	productID ProductID
	quantity  valueobject.Quantity
	price     valueobject.Money // 追加時点の価格
	addedAt   time.Time
}

// NewCartItem は新しいCartItemを作成します。
func NewCartItem(productID ProductID, quantity valueobject.Quantity, price valueobject.Money) *CartItem {
	return &CartItem{
		productID: productID,
		quantity:  quantity,
		price:     price,
		addedAt:   time.Now(),
	}
}

// Getters
func (ci *CartItem) ProductID() ProductID          { return ci.productID }
func (ci *CartItem) Quantity() valueobject.Quantity { return ci.quantity }
func (ci *CartItem) Price() valueobject.Money      { return ci.price }
func (ci *CartItem) AddedAt() time.Time            { return ci.addedAt }

// Subtotal はアイテムの小計を計算します。
func (ci *CartItem) Subtotal() (valueobject.Money, error) {
	return ci.price.Multiply(ci.quantity.Value())
}

// UpdateQuantity は数量を更新します。
func (ci *CartItem) UpdateQuantity(quantity valueobject.Quantity) {
	ci.quantity = quantity
}

// AddQuantity は数量を追加します。
func (ci *CartItem) AddQuantity(quantity valueobject.Quantity) {
	ci.quantity = ci.quantity.Add(quantity)
}

// Cart はショッピングカートエンティティです。
type Cart struct {
	id        CartID
	userID    UserID
	items     []*CartItem
	createdAt time.Time
	updatedAt time.Time
}

// NewCart は新しいCartを作成します。
func NewCart(id CartID, userID UserID) (*Cart, error) {
	if id.IsEmpty() {
		return nil, ErrInvalidCartID
	}
	if userID.IsEmpty() {
		return nil, ErrInvalidUserID
	}

	now := time.Now()
	return &Cart{
		id:        id,
		userID:    userID,
		items:     make([]*CartItem, 0),
		createdAt: now,
		updatedAt: now,
	}, nil
}

// ReconstructCart はDBから復元する際に使用します。
func ReconstructCart(id CartID, userID UserID, items []*CartItem, createdAt, updatedAt time.Time) *Cart {
	return &Cart{
		id:        id,
		userID:    userID,
		items:     items,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

// Getters
func (c *Cart) ID() CartID        { return c.id }
func (c *Cart) UserID() UserID    { return c.userID }
func (c *Cart) Items() []*CartItem { return c.items }
func (c *Cart) CreatedAt() time.Time { return c.createdAt }
func (c *Cart) UpdatedAt() time.Time { return c.updatedAt }

// IsEmpty はカートが空かどうかを返します。
func (c *Cart) IsEmpty() bool {
	return len(c.items) == 0
}

// ItemCount はカート内のアイテム数を返します。
func (c *Cart) ItemCount() int {
	return len(c.items)
}

// TotalQuantity はカート内の総数量を返します。
func (c *Cart) TotalQuantity() int {
	total := 0
	for _, item := range c.items {
		total += item.quantity.Value()
	}
	return total
}

// FindItem は商品IDでアイテムを検索します。
func (c *Cart) FindItem(productID ProductID) *CartItem {
	for _, item := range c.items {
		if item.productID == productID {
			return item
		}
	}
	return nil
}

// AddItem はアイテムをカートに追加します。
// 既に同じ商品がある場合は数量を加算します。
func (c *Cart) AddItem(productID ProductID, quantity valueobject.Quantity, price valueobject.Money) {
	existingItem := c.FindItem(productID)
	if existingItem != nil {
		existingItem.AddQuantity(quantity)
	} else {
		c.items = append(c.items, NewCartItem(productID, quantity, price))
	}
	c.updatedAt = time.Now()
}

// UpdateItemQuantity はアイテムの数量を更新します。
func (c *Cart) UpdateItemQuantity(productID ProductID, quantity valueobject.Quantity) error {
	item := c.FindItem(productID)
	if item == nil {
		return ErrItemNotFound
	}

	if quantity.IsZero() {
		return c.RemoveItem(productID)
	}

	item.UpdateQuantity(quantity)
	c.updatedAt = time.Now()
	return nil
}

// RemoveItem はアイテムをカートから削除します。
func (c *Cart) RemoveItem(productID ProductID) error {
	for i, item := range c.items {
		if item.productID == productID {
			c.items = append(c.items[:i], c.items[i+1:]...)
			c.updatedAt = time.Now()
			return nil
		}
	}
	return ErrItemNotFound
}

// Clear はカートを空にします。
func (c *Cart) Clear() {
	c.items = make([]*CartItem, 0)
	c.updatedAt = time.Now()
}

// CalculateTotal はカートの合計金額を計算します。
func (c *Cart) CalculateTotal() (valueobject.Money, error) {
	if c.IsEmpty() {
		return valueobject.Zero(valueobject.JPY), nil
	}

	// 最初のアイテムの通貨を取得
	currency := c.items[0].price.Currency()
	total := valueobject.Zero(currency)

	for _, item := range c.items {
		subtotal, err := item.Subtotal()
		if err != nil {
			return valueobject.Money{}, err
		}
		total, err = total.Add(subtotal)
		if err != nil {
			return valueobject.Money{}, err
		}
	}

	return total, nil
}
