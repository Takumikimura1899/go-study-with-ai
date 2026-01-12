// Package repository はデータアクセス層を提供します。
package repository

import (
	"context"
	"errors"

	"github.com/t-kimura/go-study-with-ai/step2-bookshelf-api/internal/model"
)

// エラー定義
var (
	ErrBookNotFound = errors.New("book not found")
)

// BookRepository は書籍データへのアクセスを抽象化するインターフェースです。
type BookRepository interface {
	// FindAll は全ての書籍を取得します。
	FindAll(ctx context.Context) ([]*model.Book, error)

	// FindByID は指定されたIDの書籍を取得します。
	FindByID(ctx context.Context, id string) (*model.Book, error)

	// Create は新しい書籍を作成します。
	Create(ctx context.Context, book *model.Book) error

	// Update は既存の書籍を更新します。
	Update(ctx context.Context, book *model.Book) error

	// Delete は指定されたIDの書籍を削除します。
	Delete(ctx context.Context, id string) error
}
