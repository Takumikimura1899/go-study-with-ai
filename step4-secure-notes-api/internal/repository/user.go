// Package repository はデータアクセス層を提供します。
package repository

import (
	"context"
	"errors"

	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/model"
)

// ユーザーリポジトリのエラー
var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
)

// UserRepository はユーザーデータへのアクセスを提供するインターフェースです。
type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, id string) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	Update(ctx context.Context, user *model.User) error
	Delete(ctx context.Context, id string) error
}
