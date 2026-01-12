package presenter

import (
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/entity"
)

// OrderItemResponse は注文アイテムのレスポンスです。
type OrderItemResponse struct {
	ProductID   string `json:"product_id"`
	ProductName string `json:"product_name"`
	Quantity    int    `json:"quantity"`
	UnitPrice   int64  `json:"unit_price"`
	Subtotal    int64  `json:"subtotal"`
	Currency    string `json:"currency"`
}

// OrderResponse は注文のレスポンスです。
type OrderResponse struct {
	ID          string               `json:"id"`
	UserID      string               `json:"user_id"`
	Items       []*OrderItemResponse `json:"items"`
	ItemCount   int                  `json:"item_count"`
	TotalAmount int64                `json:"total_amount"`
	Currency    string               `json:"currency"`
	Status      string               `json:"status"`
	OrderedAt   string               `json:"ordered_at"`
	PaidAt      *string              `json:"paid_at,omitempty"`
	ShippedAt   *string              `json:"shipped_at,omitempty"`
	DeliveredAt *string              `json:"delivered_at,omitempty"`
	CancelledAt *string              `json:"cancelled_at,omitempty"`
}

// OrderPresenter は注文のプレゼンターです。
type OrderPresenter struct{}

// NewOrderPresenter は新しいOrderPresenterを作成します。
func NewOrderPresenter() *OrderPresenter {
	return &OrderPresenter{}
}

// ToResponse はOrderをOrderResponseに変換します。
func (p *OrderPresenter) ToResponse(order *entity.Order) *OrderResponse {
	items := make([]*OrderItemResponse, len(order.Items()))
	for i, item := range order.Items() {
		subtotal, _ := item.Subtotal()
		items[i] = &OrderItemResponse{
			ProductID:   item.ProductID().String(),
			ProductName: item.ProductName(),
			Quantity:    item.Quantity().Value(),
			UnitPrice:   item.UnitPrice().Amount(),
			Subtotal:    subtotal.Amount(),
			Currency:    string(item.UnitPrice().Currency()),
		}
	}

	response := &OrderResponse{
		ID:          order.ID().String(),
		UserID:      order.UserID().String(),
		Items:       items,
		ItemCount:   order.ItemCount(),
		TotalAmount: order.TotalAmount().Amount(),
		Currency:    string(order.TotalAmount().Currency()),
		Status:      string(order.Status()),
		OrderedAt:   order.OrderedAt().Format("2006-01-02T15:04:05Z"),
	}

	if order.PaidAt() != nil {
		t := order.PaidAt().Format("2006-01-02T15:04:05Z")
		response.PaidAt = &t
	}
	if order.ShippedAt() != nil {
		t := order.ShippedAt().Format("2006-01-02T15:04:05Z")
		response.ShippedAt = &t
	}
	if order.DeliveredAt() != nil {
		t := order.DeliveredAt().Format("2006-01-02T15:04:05Z")
		response.DeliveredAt = &t
	}
	if order.CancelledAt() != nil {
		t := order.CancelledAt().Format("2006-01-02T15:04:05Z")
		response.CancelledAt = &t
	}

	return response
}

// ToListResponse はOrderスライスをOrderResponseスライスに変換します。
func (p *OrderPresenter) ToListResponse(orders []*entity.Order) []*OrderResponse {
	responses := make([]*OrderResponse, len(orders))
	for i, order := range orders {
		responses[i] = p.ToResponse(order)
	}
	return responses
}
