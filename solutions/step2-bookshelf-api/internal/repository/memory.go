package repository

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/t-kimura/go-study-with-ai/step2-bookshelf-api/internal/model"
)

// MemoryBookRepository はインメモリの BookRepository 実装です。
// スレッドセーフな実装になっています。
type MemoryBookRepository struct {
	mu     sync.RWMutex
	books  map[string]*model.Book
	nextID int
}

// NewMemoryBookRepository は新しい MemoryBookRepository を作成します。
func NewMemoryBookRepository() *MemoryBookRepository {
	return &MemoryBookRepository{
		books:  make(map[string]*model.Book),
		nextID: 1,
	}
}

// FindAll は全ての書籍を取得します。
func (r *MemoryBookRepository) FindAll(ctx context.Context) ([]*model.Book, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	books := make([]*model.Book, 0, len(r.books))
	for _, b := range r.books {
		books = append(books, b)
	}
	return books, nil
}

// FindByID は指定されたIDの書籍を取得します。
func (r *MemoryBookRepository) FindByID(ctx context.Context, id string) (*model.Book, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	book, ok := r.books[id]
	if !ok {
		return nil, fmt.Errorf("id=%s: %w", id, ErrBookNotFound)
	}
	return book, nil
}

// Create は新しい書籍を作成します。
func (r *MemoryBookRepository) Create(ctx context.Context, book *model.Book) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// IDを生成
	book.ID = fmt.Sprintf("%d", r.nextID)
	r.nextID++

	now := time.Now()
	book.CreatedAt = now
	book.UpdatedAt = now

	r.books[book.ID] = book
	return nil
}

// Update は既存の書籍を更新します。
func (r *MemoryBookRepository) Update(ctx context.Context, book *model.Book) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.books[book.ID]; !ok {
		return fmt.Errorf("id=%s: %w", book.ID, ErrBookNotFound)
	}

	book.UpdatedAt = time.Now()
	r.books[book.ID] = book
	return nil
}

// Delete は指定されたIDの書籍を削除します。
func (r *MemoryBookRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.books[id]; !ok {
		return fmt.Errorf("id=%s: %w", id, ErrBookNotFound)
	}

	delete(r.books, id)
	return nil
}
