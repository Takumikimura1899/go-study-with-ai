// Package model はアプリケーションのデータモデルを定義します。
package model

import "time"

// User はユーザーを表す構造体です。
type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // JSONに含めない
	Name         string    `json:"name"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// RegisterRequest はユーザー登録リクエストのDTOです。
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

// LoginRequest はログインリクエストのDTOです。
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// TokenResponse はトークンレスポンスのDTOです。
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"` // 秒
}

// RefreshRequest はトークンリフレッシュリクエストのDTOです。
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}
