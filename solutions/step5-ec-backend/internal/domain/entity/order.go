package entity

import (
	"errors"
	"time"

	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/valueobject"
)

// Orderエラー定義
var (
	ErrInvalidOrderID       = errors.New("invalid order ID")
	ErrEmptyOrderItems      = errors.New("order must have at least one item")
	ErrOrderAlreadyPaid     = errors.New("order is already paid")
	ErrOrderNotPaid         = errors.New("order is not paid")
	ErrOrderAlreadyShipped  = errors.New("order is already shipped")
	ErrOrderAlreadyCancelled = errors.New("order is already cancelled")
	ErrCannotCancelOrder    = errors.New("cannot cancel order in current status")
)

// OrderID は注文IDを表す値オブジェクトです。
type OrderID string

func (id OrderID) String() string { return string(id) }
func (id OrderID) IsEmpty() bool  { return id == "" }

// OrderStatus は注文のステータスを表します。
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"    // 支払い待ち
	OrderStatusPaid       OrderStatus = "paid"       // 支払い済み
	OrderStatusShipped    OrderStatus = "shipped"    // 発送済み
	OrderStatusDelivered  OrderStatus = "delivered"  // 配達完了
	OrderStatusCancelled  OrderStatus = "cancelled"  // キャンセル
)

// OrderItem は注文内のアイテムを表します。
type OrderItem struct {
	productID   ProductID
	productName string // 注文時点の商品名
	quantity    valueobject.Quantity
	unitPrice   valueobject.Money // 注文時点の単価
}

// NewOrderItem は新しいOrderItemを作成します。
func NewOrderItem(productID ProductID, productName string, quantity valueobject.Quantity, unitPrice valueobject.Money) *OrderItem {
	return &OrderItem{
		productID:   productID,
		productName: productName,
		quantity:    quantity,
		unitPrice:   unitPrice,
	}
}

// Getters
func (oi *OrderItem) ProductID() ProductID          { return oi.productID }
func (oi *OrderItem) ProductName() string           { return oi.productName }
func (oi *OrderItem) Quantity() valueobject.Quantity { return oi.quantity }
func (oi *OrderItem) UnitPrice() valueobject.Money  { return oi.unitPrice }

// Subtotal はアイテムの小計を計算します。
func (oi *OrderItem) Subtotal() (valueobject.Money, error) {
	return oi.unitPrice.Multiply(oi.quantity.Value())
}

// Order は注文エンティティです。
type Order struct {
	id          OrderID
	userID      UserID
	items       []*OrderItem
	totalAmount valueobject.Money
	status      OrderStatus
	orderedAt   time.Time
	paidAt      *time.Time
	shippedAt   *time.Time
	deliveredAt *time.Time
	cancelledAt *time.Time
}

// NewOrder は新しいOrderを作成します。
func NewOrder(id OrderID, userID UserID, items []*OrderItem, totalAmount valueobject.Money) (*Order, error) {
	if id.IsEmpty() {
		return nil, ErrInvalidOrderID
	}
	if userID.IsEmpty() {
		return nil, ErrInvalidUserID
	}
	if len(items) == 0 {
		return nil, ErrEmptyOrderItems
	}

	return &Order{
		id:          id,
		userID:      userID,
		items:       items,
		totalAmount: totalAmount,
		status:      OrderStatusPending,
		orderedAt:   time.Now(),
	}, nil
}

// ReconstructOrder はDBから復元する際に使用します。
func ReconstructOrder(
	id OrderID, userID UserID, items []*OrderItem, totalAmount valueobject.Money,
	status OrderStatus, orderedAt time.Time, paidAt, shippedAt, deliveredAt, cancelledAt *time.Time,
) *Order {
	return &Order{
		id:          id,
		userID:      userID,
		items:       items,
		totalAmount: totalAmount,
		status:      status,
		orderedAt:   orderedAt,
		paidAt:      paidAt,
		shippedAt:   shippedAt,
		deliveredAt: deliveredAt,
		cancelledAt: cancelledAt,
	}
}

// Getters
func (o *Order) ID() OrderID                 { return o.id }
func (o *Order) UserID() UserID              { return o.userID }
func (o *Order) Items() []*OrderItem         { return o.items }
func (o *Order) TotalAmount() valueobject.Money { return o.totalAmount }
func (o *Order) Status() OrderStatus         { return o.status }
func (o *Order) OrderedAt() time.Time        { return o.orderedAt }
func (o *Order) PaidAt() *time.Time          { return o.paidAt }
func (o *Order) ShippedAt() *time.Time       { return o.shippedAt }
func (o *Order) DeliveredAt() *time.Time     { return o.deliveredAt }
func (o *Order) CancelledAt() *time.Time     { return o.cancelledAt }

// ItemCount は注文内のアイテム数を返します。
func (o *Order) ItemCount() int {
	return len(o.items)
}

// TotalQuantity は注文内の総数量を返します。
func (o *Order) TotalQuantity() int {
	total := 0
	for _, item := range o.items {
		total += item.quantity.Value()
	}
	return total
}

// IsPending は支払い待ちかどうかを返します。
func (o *Order) IsPending() bool {
	return o.status == OrderStatusPending
}

// IsPaid は支払い済みかどうかを返します。
func (o *Order) IsPaid() bool {
	return o.status == OrderStatusPaid || o.status == OrderStatusShipped || o.status == OrderStatusDelivered
}

// IsCancelled はキャンセル済みかどうかを返します。
func (o *Order) IsCancelled() bool {
	return o.status == OrderStatusCancelled
}

// CanCancel はキャンセル可能かどうかを返します。
func (o *Order) CanCancel() bool {
	return o.status == OrderStatusPending || o.status == OrderStatusPaid
}

// Pay は支払いを完了します。
func (o *Order) Pay() error {
	if o.status != OrderStatusPending {
		return ErrOrderAlreadyPaid
	}

	now := time.Now()
	o.status = OrderStatusPaid
	o.paidAt = &now
	return nil
}

// Ship は発送します。
func (o *Order) Ship() error {
	if o.status != OrderStatusPaid {
		return ErrOrderNotPaid
	}

	now := time.Now()
	o.status = OrderStatusShipped
	o.shippedAt = &now
	return nil
}

// Deliver は配達を完了します。
func (o *Order) Deliver() error {
	if o.status != OrderStatusShipped {
		return ErrOrderAlreadyShipped
	}

	now := time.Now()
	o.status = OrderStatusDelivered
	o.deliveredAt = &now
	return nil
}

// Cancel はキャンセルします。
func (o *Order) Cancel() error {
	if o.status == OrderStatusCancelled {
		return ErrOrderAlreadyCancelled
	}
	if !o.CanCancel() {
		return ErrCannotCancelOrder
	}

	now := time.Now()
	o.status = OrderStatusCancelled
	o.cancelledAt = &now
	return nil
}
