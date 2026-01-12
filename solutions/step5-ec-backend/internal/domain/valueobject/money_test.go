package valueobject

import (
	"testing"
)

func TestNewMoney(t *testing.T) {
	tests := []struct {
		name     string
		amount   int64
		currency Currency
		wantErr  error
	}{
		{
			name:     "正常に作成できる",
			amount:   1000,
			currency: JPY,
			wantErr:  nil,
		},
		{
			name:     "0円も作成できる",
			amount:   0,
			currency: JPY,
			wantErr:  nil,
		},
		{
			name:     "負の金額はエラー",
			amount:   -100,
			currency: JPY,
			wantErr:  ErrNegativeAmount,
		},
		{
			name:     "無効な通貨はエラー",
			amount:   1000,
			currency: Currency("EUR"),
			wantErr:  ErrInvalidCurrency,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := NewMoney(tt.amount, tt.currency)

			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("NewMoney() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Errorf("NewMoney() unexpected error = %v", err)
				return
			}

			if m.Amount() != tt.amount {
				t.Errorf("Amount() = %v, want %v", m.Amount(), tt.amount)
			}
			if m.Currency() != tt.currency {
				t.Errorf("Currency() = %v, want %v", m.Currency(), tt.currency)
			}
		})
	}
}

func TestMoney_Add(t *testing.T) {
	m1 := MustNewMoney(1000, JPY)
	m2 := MustNewMoney(500, JPY)
	m3 := MustNewMoney(100, USD)

	t.Run("同じ通貨は加算できる", func(t *testing.T) {
		result, err := m1.Add(m2)
		if err != nil {
			t.Errorf("Add() unexpected error = %v", err)
			return
		}
		if result.Amount() != 1500 {
			t.Errorf("Add() amount = %v, want 1500", result.Amount())
		}
	})

	t.Run("異なる通貨は加算できない", func(t *testing.T) {
		_, err := m1.Add(m3)
		if err != ErrCurrencyMismatch {
			t.Errorf("Add() error = %v, want %v", err, ErrCurrencyMismatch)
		}
	})
}

func TestMoney_Subtract(t *testing.T) {
	m1 := MustNewMoney(1000, JPY)
	m2 := MustNewMoney(500, JPY)
	m3 := MustNewMoney(1500, JPY)

	t.Run("正常に減算できる", func(t *testing.T) {
		result, err := m1.Subtract(m2)
		if err != nil {
			t.Errorf("Subtract() unexpected error = %v", err)
			return
		}
		if result.Amount() != 500 {
			t.Errorf("Subtract() amount = %v, want 500", result.Amount())
		}
	})

	t.Run("結果が負になる減算はエラー", func(t *testing.T) {
		_, err := m1.Subtract(m3)
		if err != ErrNegativeAmount {
			t.Errorf("Subtract() error = %v, want %v", err, ErrNegativeAmount)
		}
	})
}

func TestMoney_Multiply(t *testing.T) {
	m := MustNewMoney(100, JPY)

	t.Run("正常に乗算できる", func(t *testing.T) {
		result, err := m.Multiply(5)
		if err != nil {
			t.Errorf("Multiply() unexpected error = %v", err)
			return
		}
		if result.Amount() != 500 {
			t.Errorf("Multiply() amount = %v, want 500", result.Amount())
		}
	})

	t.Run("負の乗数はエラー", func(t *testing.T) {
		_, err := m.Multiply(-1)
		if err != ErrNegativeAmount {
			t.Errorf("Multiply() error = %v, want %v", err, ErrNegativeAmount)
		}
	})
}

func TestMoney_Equals(t *testing.T) {
	m1 := MustNewMoney(1000, JPY)
	m2 := MustNewMoney(1000, JPY)
	m3 := MustNewMoney(500, JPY)
	m4 := MustNewMoney(1000, USD)

	if !m1.Equals(m2) {
		t.Error("Equals() should return true for same amount and currency")
	}

	if m1.Equals(m3) {
		t.Error("Equals() should return false for different amount")
	}

	if m1.Equals(m4) {
		t.Error("Equals() should return false for different currency")
	}
}
