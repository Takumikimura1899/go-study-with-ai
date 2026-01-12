// Package presenter はレスポンスのフォーマットを担当します。
package presenter

import (
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/entity"
)

// ProductResponse は商品のレスポンスです。
type ProductResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	Currency    string `json:"currency"`
	Stock       int    `json:"stock"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// ProductPresenter は商品のプレゼンターです。
type ProductPresenter struct{}

// NewProductPresenter は新しいProductPresenterを作成します。
func NewProductPresenter() *ProductPresenter {
	return &ProductPresenter{}
}

// ToResponse はProductをProductResponseに変換します。
func (p *ProductPresenter) ToResponse(product *entity.Product) *ProductResponse {
	return &ProductResponse{
		ID:          product.ID().String(),
		Name:        product.Name(),
		Description: product.Description(),
		Price:       product.Price().Amount(),
		Currency:    string(product.Price().Currency()),
		Stock:       product.Stock().Value(),
		Status:      string(product.Status()),
		CreatedAt:   product.CreatedAt().Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   product.UpdatedAt().Format("2006-01-02T15:04:05Z"),
	}
}

// ToListResponse はProductスライスをProductResponseスライスに変換します。
func (p *ProductPresenter) ToListResponse(products []*entity.Product) []*ProductResponse {
	responses := make([]*ProductResponse, len(products))
	for i, product := range products {
		responses[i] = p.ToResponse(product)
	}
	return responses
}
