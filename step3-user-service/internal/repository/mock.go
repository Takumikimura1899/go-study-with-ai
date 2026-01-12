package repository

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/t-kimura/go-study-with-ai/step3-user-service/internal/model"
)

// MockUserRepository はテスト用のモックRepository実装です。
type MockUserRepository struct {
	mu    sync.RWMutex
	users map[string]*model.User
}

// NewMockUserRepository は新しいMockUserRepositoryを作成します。
func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: make(map[string]*model.User),
	}
}

// FindAll は全てのユーザーを取得します。
func (r *MockUserRepository) FindAll(ctx context.Context, opts ListOptions) ([]*model.User, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if opts.Page < 1 {
		opts.Page = 1
	}
	if opts.PerPage < 1 {
		opts.PerPage = 10
	}

	users := make([]*model.User, 0, len(r.users))
	for _, u := range r.users {
		users = append(users, u)
	}

	total := len(users)

	// ページネーション
	start := (opts.Page - 1) * opts.PerPage
	if start >= len(users) {
		return []*model.User{}, total, nil
	}

	end := start + opts.PerPage
	if end > len(users) {
		end = len(users)
	}

	return users[start:end], total, nil
}

// FindByID は指定されたIDのユーザーを取得します。
func (r *MockUserRepository) FindByID(ctx context.Context, id string) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, ok := r.users[id]
	if !ok {
		return nil, fmt.Errorf("id=%s: %w", id, ErrUserNotFound)
	}
	return user, nil
}

// FindByEmail は指定されたメールアドレスのユーザーを取得します。
func (r *MockUserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, u := range r.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, fmt.Errorf("email=%s: %w", email, ErrUserNotFound)
}

// Create は新しいユーザーを作成します。
func (r *MockUserRepository) Create(ctx context.Context, user *model.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// メールアドレスの重複チェック
	for _, u := range r.users {
		if u.Email == user.Email {
			return fmt.Errorf("email=%s: %w", user.Email, ErrEmailAlreadyExists)
		}
	}

	user.ID = uuid.New().String()
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	r.users[user.ID] = user
	return nil
}

// Update は既存のユーザーを更新します。
func (r *MockUserRepository) Update(ctx context.Context, user *model.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.users[user.ID]; !ok {
		return fmt.Errorf("id=%s: %w", user.ID, ErrUserNotFound)
	}

	// メールアドレスの重複チェック（自分以外）
	for _, u := range r.users {
		if u.Email == user.Email && u.ID != user.ID {
			return fmt.Errorf("email=%s: %w", user.Email, ErrEmailAlreadyExists)
		}
	}

	user.UpdatedAt = time.Now()
	r.users[user.ID] = user
	return nil
}

// Delete は指定されたIDのユーザーを削除します。
func (r *MockUserRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.users[id]; !ok {
		return fmt.Errorf("id=%s: %w", id, ErrUserNotFound)
	}

	delete(r.users, id)
	return nil
}
