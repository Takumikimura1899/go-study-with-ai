package valueobject

import "errors"

// Quantityエラー定義
var (
	ErrInvalidQuantity = errors.New("quantity must be positive")
	ErrExceedsStock    = errors.New("quantity exceeds available stock")
)

// Quantity は数量を表す値オブジェクトです。
type Quantity struct {
	value int
}

// NewQuantity は新しいQuantityを作成します。
func NewQuantity(value int) (Quantity, error) {
	if value < 0 {
		return Quantity{}, ErrInvalidQuantity
	}
	return Quantity{value: value}, nil
}

// MustNewQuantity はパニックする可能性のあるQuantity作成（テスト用）
func MustNewQuantity(value int) Quantity {
	q, err := NewQuantity(value)
	if err != nil {
		panic(err)
	}
	return q
}

// Zero は0を返します。
func ZeroQuantity() Quantity {
	return Quantity{value: 0}
}

// Value は値を返します。
func (q Quantity) Value() int {
	return q.value
}

// Add は数量を加算した新しいQuantityを返します。
func (q Quantity) Add(other Quantity) Quantity {
	return Quantity{value: q.value + other.value}
}

// Subtract は数量を減算した新しいQuantityを返します。
func (q Quantity) Subtract(other Quantity) (Quantity, error) {
	newValue := q.value - other.value
	if newValue < 0 {
		return Quantity{}, ErrInvalidQuantity
	}
	return Quantity{value: newValue}, nil
}

// Equals は2つのQuantityが等しいかどうかを返します。
func (q Quantity) Equals(other Quantity) bool {
	return q.value == other.value
}

// IsZero は数量が0かどうかを返します。
func (q Quantity) IsZero() bool {
	return q.value == 0
}

// GreaterThan は他のQuantityより大きいかどうかを返します。
func (q Quantity) GreaterThan(other Quantity) bool {
	return q.value > other.value
}

// GreaterThanOrEqual は他のQuantity以上かどうかを返します。
func (q Quantity) GreaterThanOrEqual(other Quantity) bool {
	return q.value >= other.value
}
