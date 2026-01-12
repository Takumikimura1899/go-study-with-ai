package entity

import (
	"testing"

	"github.com/t-kimura/go-study-with-ai/step5-ec-backend/internal/domain/valueobject"
)

func TestNewProduct(t *testing.T) {
	tests := []struct {
		name        string
		id          ProductID
		productName string
		description string
		price       valueobject.Money
		stock       valueobject.Quantity
		wantErr     error
	}{
		{
			name:        "正常に作成できる",
			id:          ProductID("prod-1"),
			productName: "テスト商品",
			description: "テスト用の商品です",
			price:       valueobject.MustNewMoney(1000, valueobject.JPY),
			stock:       valueobject.MustNewQuantity(10),
			wantErr:     nil,
		},
		{
			name:        "空のIDはエラー",
			id:          ProductID(""),
			productName: "テスト商品",
			description: "テスト用の商品です",
			price:       valueobject.MustNewMoney(1000, valueobject.JPY),
			stock:       valueobject.MustNewQuantity(10),
			wantErr:     ErrInvalidProductID,
		},
		{
			name:        "空の商品名はエラー",
			id:          ProductID("prod-1"),
			productName: "",
			description: "テスト用の商品です",
			price:       valueobject.MustNewMoney(1000, valueobject.JPY),
			stock:       valueobject.MustNewQuantity(10),
			wantErr:     ErrEmptyProductName,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := NewProduct(tt.id, tt.productName, tt.description, tt.price, tt.stock)

			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("NewProduct() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Errorf("NewProduct() unexpected error = %v", err)
				return
			}

			if p.ID() != tt.id {
				t.Errorf("ID() = %v, want %v", p.ID(), tt.id)
			}
			if p.Name() != tt.productName {
				t.Errorf("Name() = %v, want %v", p.Name(), tt.productName)
			}
			if p.Status() != ProductStatusActive {
				t.Errorf("Status() = %v, want %v", p.Status(), ProductStatusActive)
			}
		})
	}
}

func TestProduct_CanPurchase(t *testing.T) {
	price := valueobject.MustNewMoney(1000, valueobject.JPY)
	stock := valueobject.MustNewQuantity(5)
	product, _ := NewProduct(ProductID("prod-1"), "テスト商品", "説明", price, stock)

	tests := []struct {
		name     string
		quantity valueobject.Quantity
		want     bool
	}{
		{
			name:     "在庫内であれば購入可能",
			quantity: valueobject.MustNewQuantity(3),
			want:     true,
		},
		{
			name:     "在庫ちょうどでも購入可能",
			quantity: valueobject.MustNewQuantity(5),
			want:     true,
		},
		{
			name:     "在庫超過は購入不可",
			quantity: valueobject.MustNewQuantity(6),
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := product.CanPurchase(tt.quantity); got != tt.want {
				t.Errorf("CanPurchase() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestProduct_ReduceStock(t *testing.T) {
	price := valueobject.MustNewMoney(1000, valueobject.JPY)
	stock := valueobject.MustNewQuantity(10)
	product, _ := NewProduct(ProductID("prod-1"), "テスト商品", "説明", price, stock)

	t.Run("正常に在庫を減らせる", func(t *testing.T) {
		err := product.ReduceStock(valueobject.MustNewQuantity(3))
		if err != nil {
			t.Errorf("ReduceStock() unexpected error = %v", err)
			return
		}
		if product.Stock().Value() != 7 {
			t.Errorf("Stock() = %v, want 7", product.Stock().Value())
		}
	})

	t.Run("在庫超過はエラー", func(t *testing.T) {
		err := product.ReduceStock(valueobject.MustNewQuantity(100))
		if err != ErrInsufficientStock {
			t.Errorf("ReduceStock() error = %v, want %v", err, ErrInsufficientStock)
		}
	})
}

func TestProduct_IsAvailable(t *testing.T) {
	price := valueobject.MustNewMoney(1000, valueobject.JPY)
	stock := valueobject.MustNewQuantity(5)
	product, _ := NewProduct(ProductID("prod-1"), "テスト商品", "説明", price, stock)

	t.Run("アクティブで在庫ありは購入可能", func(t *testing.T) {
		if !product.IsAvailable() {
			t.Error("IsAvailable() should return true")
		}
	})

	t.Run("非アクティブは購入不可", func(t *testing.T) {
		product.Deactivate()
		if product.IsAvailable() {
			t.Error("IsAvailable() should return false after deactivation")
		}
	})
}
