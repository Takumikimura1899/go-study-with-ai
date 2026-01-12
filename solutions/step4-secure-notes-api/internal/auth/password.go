package auth

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// パスワード関連のエラー
var (
	ErrPasswordTooShort = errors.New("password must be at least 8 characters")
	ErrPasswordMismatch = errors.New("password does not match")
)

// PasswordHasher はパスワードのハッシュ化と検証を行います。
type PasswordHasher struct {
	cost int
}

// NewPasswordHasher は新しいPasswordHasherを作成します。
func NewPasswordHasher() *PasswordHasher {
	return &PasswordHasher{
		cost: bcrypt.DefaultCost,
	}
}

// NewPasswordHasherWithCost はコストを指定してPasswordHasherを作成します。
// テスト時に低いコストを使用して高速化するために使用します。
func NewPasswordHasherWithCost(cost int) *PasswordHasher {
	return &PasswordHasher{
		cost: cost,
	}
}

// Hash はパスワードをハッシュ化します。
func (h *PasswordHasher) Hash(password string) (string, error) {
	if len(password) < 8 {
		return "", ErrPasswordTooShort
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), h.cost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

// Compare はパスワードとハッシュを比較します。
func (h *PasswordHasher) Compare(hashedPassword, password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return ErrPasswordMismatch
		}
		return err
	}
	return nil
}
