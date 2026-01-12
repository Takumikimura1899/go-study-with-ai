// Package model はアプリケーションのデータモデルを定義します。
package model

import "time"

// User はユーザーを表す構造体です。
type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateUserRequest はユーザー作成リクエストのDTOです。
type CreateUserRequest struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

// UpdateUserRequest はユーザー更新リクエストのDTOです。
type UpdateUserRequest struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

// UserListResponse はユーザー一覧レスポンスのDTOです（ページネーション対応）。
type UserListResponse struct {
	Users      []*User `json:"users"`
	Total      int     `json:"total"`
	Page       int     `json:"page"`
	PerPage    int     `json:"per_page"`
	TotalPages int     `json:"total_pages"`
}
