// Package service はドメインサービスを定義します。
// ドメインサービスは複数のエンティティにまたがるビジネスロジックを提供します。
package service

import (
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/entity"
	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/valueobject"
)

// PricingService は価格計算サービスです。
type PricingService struct {
	taxRate float64 // 消費税率（例: 0.10 = 10%）
}

// NewPricingService は新しいPricingServiceを作成します。
func NewPricingService(taxRate float64) *PricingService {
	return &PricingService{
		taxRate: taxRate,
	}
}

// CalculateSubtotal はカートの小計を計算します。
func (s *PricingService) CalculateSubtotal(cart *entity.Cart) (valueobject.Money, error) {
	return cart.CalculateTotal()
}

// CalculateTax は税額を計算します。
func (s *PricingService) CalculateTax(subtotal valueobject.Money) (valueobject.Money, error) {
	taxAmount := int64(float64(subtotal.Amount()) * s.taxRate)
	return valueobject.NewMoney(taxAmount, subtotal.Currency())
}

// CalculateTotal は合計金額（税込）を計算します。
func (s *PricingService) CalculateTotal(cart *entity.Cart) (valueobject.Money, error) {
	subtotal, err := s.CalculateSubtotal(cart)
	if err != nil {
		return valueobject.Money{}, err
	}

	tax, err := s.CalculateTax(subtotal)
	if err != nil {
		return valueobject.Money{}, err
	}

	return subtotal.Add(tax)
}

// PriceBreakdown は価格の内訳を表します。
type PriceBreakdown struct {
	Subtotal valueobject.Money
	Tax      valueobject.Money
	Total    valueobject.Money
}

// CalculateBreakdown は価格の内訳を計算します。
func (s *PricingService) CalculateBreakdown(cart *entity.Cart) (*PriceBreakdown, error) {
	subtotal, err := s.CalculateSubtotal(cart)
	if err != nil {
		return nil, err
	}

	tax, err := s.CalculateTax(subtotal)
	if err != nil {
		return nil, err
	}

	total, err := subtotal.Add(tax)
	if err != nil {
		return nil, err
	}

	return &PriceBreakdown{
		Subtotal: subtotal,
		Tax:      tax,
		Total:    total,
	}, nil
}
