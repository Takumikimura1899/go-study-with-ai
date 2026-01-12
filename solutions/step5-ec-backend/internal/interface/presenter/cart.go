package presenter

import (
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/entity"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/usecase/cart"
)

// CartItemResponse はカートアイテムのレスポンスです。
type CartItemResponse struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
	Price     int64  `json:"price"`
	Currency  string `json:"currency"`
	Subtotal  int64  `json:"subtotal"`
}

// CartResponse はカートのレスポンスです。
type CartResponse struct {
	ID            string              `json:"id"`
	UserID        string              `json:"user_id"`
	Items         []*CartItemResponse `json:"items"`
	ItemCount     int                 `json:"item_count"`
	TotalQuantity int                 `json:"total_quantity"`
	Subtotal      int64               `json:"subtotal"`
	Tax           int64               `json:"tax"`
	Total         int64               `json:"total"`
	Currency      string              `json:"currency"`
}

// CartPresenter はカートのプレゼンターです。
type CartPresenter struct{}

// NewCartPresenter は新しいCartPresenterを作成します。
func NewCartPresenter() *CartPresenter {
	return &CartPresenter{}
}

// ToResponse はCartをCartResponseに変換します。
func (p *CartPresenter) ToResponse(c *entity.Cart) *CartResponse {
	items := make([]*CartItemResponse, len(c.Items()))
	for i, item := range c.Items() {
		subtotal, _ := item.Subtotal()
		items[i] = &CartItemResponse{
			ProductID: item.ProductID().String(),
			Quantity:  item.Quantity().Value(),
			Price:     item.Price().Amount(),
			Currency:  string(item.Price().Currency()),
			Subtotal:  subtotal.Amount(),
		}
	}

	total, _ := c.CalculateTotal()
	currency := "JPY"
	if len(c.Items()) > 0 {
		currency = string(c.Items()[0].Price().Currency())
	}

	return &CartResponse{
		ID:            c.ID().String(),
		UserID:        c.UserID().String(),
		Items:         items,
		ItemCount:     c.ItemCount(),
		TotalQuantity: c.TotalQuantity(),
		Subtotal:      total.Amount(),
		Tax:           0,
		Total:         total.Amount(),
		Currency:      currency,
	}
}

// ToSummaryResponse はCartSummaryをCartResponseに変換します。
func (p *CartPresenter) ToSummaryResponse(summary *cart.CartSummary) *CartResponse {
	items := make([]*CartItemResponse, len(summary.Cart.Items()))
	for i, item := range summary.Cart.Items() {
		subtotal, _ := item.Subtotal()
		items[i] = &CartItemResponse{
			ProductID: item.ProductID().String(),
			Quantity:  item.Quantity().Value(),
			Price:     item.Price().Amount(),
			Currency:  string(item.Price().Currency()),
			Subtotal:  subtotal.Amount(),
		}
	}

	currency := "JPY"
	if !summary.Subtotal.IsZero() {
		currency = string(summary.Subtotal.Currency())
	}

	return &CartResponse{
		ID:            summary.Cart.ID().String(),
		UserID:        summary.Cart.UserID().String(),
		Items:         items,
		ItemCount:     summary.Cart.ItemCount(),
		TotalQuantity: summary.Cart.TotalQuantity(),
		Subtotal:      summary.Subtotal.Amount(),
		Tax:           summary.Tax.Amount(),
		Total:         summary.Total.Amount(),
		Currency:      currency,
	}
}
