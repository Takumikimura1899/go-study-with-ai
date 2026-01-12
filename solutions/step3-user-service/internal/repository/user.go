// Package repository はデータアクセス層を提供します。
package repository

import (
	"context"
	"errors"

	"github.com/t-kimura/go-study-with-ai/step3-user-service/internal/model"
)

// エラー定義
var (
	ErrUserNotFound      = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("email already exists")
)

// ListOptions はユーザー一覧取得のオプションです。
type ListOptions struct {
	Page    int
	PerPage int
}

// UserRepository はユーザーデータへのアクセスを抽象化するインターフェースです。
type UserRepository interface {
	// FindAll は全てのユーザーを取得します（ページネーション対応）。
	FindAll(ctx context.Context, opts ListOptions) ([]*model.User, int, error)

	// FindByID は指定されたIDのユーザーを取得します。
	FindByID(ctx context.Context, id string) (*model.User, error)

	// FindByEmail は指定されたメールアドレスのユーザーを取得します。
	FindByEmail(ctx context.Context, email string) (*model.User, error)

	// Create は新しいユーザーを作成します。
	Create(ctx context.Context, user *model.User) error

	// Update は既存のユーザーを更新します。
	Update(ctx context.Context, user *model.User) error

	// Delete は指定されたIDのユーザーを削除します。
	Delete(ctx context.Context, id string) error
}
