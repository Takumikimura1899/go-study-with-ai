package service

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/t-kimura/go-study-with-ai/step3-user-service/internal/model"
	"github.com/t-kimura/go-study-with-ai/step3-user-service/internal/repository"
)

// setupService はテスト用のServiceをセットアップします。
func setupService() (*UserService, *repository.MockUserRepository) {
	repo := repository.NewMockUserRepository()
	service := NewUserService(repo)
	return service, repo
}

// TestUserService_Create はユーザー作成のテストです。
func TestUserService_Create(t *testing.T) {
	tests := []struct {
		name    string
		req     *model.CreateUserRequest
		wantErr error
	}{
		{
			name: "正常系: ユーザーを作成できる",
			req: &model.CreateUserRequest{
				Email: "test@example.com",
				Name:  "Test User",
			},
			wantErr: nil,
		},
		{
			name: "異常系: 名前が空",
			req: &model.CreateUserRequest{
				Email: "test@example.com",
				Name:  "",
			},
			wantErr: ErrEmptyName,
		},
		{
			name: "異常系: メールアドレスが不正",
			req: &model.CreateUserRequest{
				Email: "invalid-email",
				Name:  "Test User",
			},
			wantErr: ErrInvalidEmail,
		},
		{
			name: "異常系: メールアドレスが空",
			req: &model.CreateUserRequest{
				Email: "",
				Name:  "Test User",
			},
			wantErr: ErrInvalidEmail,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := setupService()
			ctx := context.Background()

			user, err := svc.Create(ctx, tt.req)

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("expected error, got nil")
					return
				}
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if user.Email != tt.req.Email {
				t.Errorf("expected email %q, got %q", tt.req.Email, user.Email)
			}
			if user.Name != tt.req.Name {
				t.Errorf("expected name %q, got %q", tt.req.Name, user.Name)
			}
			if user.ID == "" {
				t.Error("expected ID to be set")
			}
		})
	}
}

// TestUserService_Create_DuplicateEmail はメールアドレス重複のテストです。
func TestUserService_Create_DuplicateEmail(t *testing.T) {
	svc, _ := setupService()
	ctx := context.Background()

	// 最初のユーザーを作成
	_, err := svc.Create(ctx, &model.CreateUserRequest{
		Email: "test@example.com",
		Name:  "User 1",
	})
	if err != nil {
		t.Fatalf("failed to create first user: %v", err)
	}

	// 同じメールアドレスで2人目を作成
	_, err = svc.Create(ctx, &model.CreateUserRequest{
		Email: "test@example.com",
		Name:  "User 2",
	})

	if !errors.Is(err, repository.ErrEmailAlreadyExists) {
		t.Errorf("expected ErrEmailAlreadyExists, got %v", err)
	}
}

// TestUserService_Get はユーザー取得のテストです。
func TestUserService_Get(t *testing.T) {
	svc, _ := setupService()
	ctx := context.Background()

	// ユーザーを作成
	created, _ := svc.Create(ctx, &model.CreateUserRequest{
		Email: "test@example.com",
		Name:  "Test User",
	})

	tests := []struct {
		name    string
		id      string
		wantErr error
	}{
		{
			name:    "正常系: ユーザーを取得できる",
			id:      created.ID,
			wantErr: nil,
		},
		{
			name:    "異常系: 存在しないID",
			id:      "non-existent-id",
			wantErr: repository.ErrUserNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := svc.Get(ctx, tt.id)

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("expected error, got nil")
					return
				}
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if user.ID != tt.id {
				t.Errorf("expected ID %q, got %q", tt.id, user.ID)
			}
		})
	}
}

// TestUserService_Update はユーザー更新のテストです。
func TestUserService_Update(t *testing.T) {
	svc, _ := setupService()
	ctx := context.Background()

	// ユーザーを作成
	created, _ := svc.Create(ctx, &model.CreateUserRequest{
		Email: "test@example.com",
		Name:  "Test User",
	})

	tests := []struct {
		name    string
		id      string
		req     *model.UpdateUserRequest
		wantErr error
	}{
		{
			name: "正常系: ユーザーを更新できる",
			id:   created.ID,
			req: &model.UpdateUserRequest{
				Email: "updated@example.com",
				Name:  "Updated User",
			},
			wantErr: nil,
		},
		{
			name: "異常系: 存在しないID",
			id:   "non-existent-id",
			req: &model.UpdateUserRequest{
				Email: "test@example.com",
				Name:  "Test User",
			},
			wantErr: repository.ErrUserNotFound,
		},
		{
			name: "異常系: 名前が空",
			id:   created.ID,
			req: &model.UpdateUserRequest{
				Email: "test@example.com",
				Name:  "",
			},
			wantErr: ErrEmptyName,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := svc.Update(ctx, tt.id, tt.req)

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("expected error, got nil")
					return
				}
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if user.Email != tt.req.Email {
				t.Errorf("expected email %q, got %q", tt.req.Email, user.Email)
			}
		})
	}
}

// TestUserService_Delete はユーザー削除のテストです。
func TestUserService_Delete(t *testing.T) {
	svc, _ := setupService()
	ctx := context.Background()

	// ユーザーを作成
	created, _ := svc.Create(ctx, &model.CreateUserRequest{
		Email: "test@example.com",
		Name:  "Test User",
	})

	tests := []struct {
		name    string
		id      string
		wantErr error
	}{
		{
			name:    "正常系: ユーザーを削除できる",
			id:      created.ID,
			wantErr: nil,
		},
		{
			name:    "異常系: 存在しないID",
			id:      "non-existent-id",
			wantErr: repository.ErrUserNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.Delete(ctx, tt.id)

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("expected error, got nil")
					return
				}
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

// TestUserService_List はユーザー一覧取得のテストです。
func TestUserService_List(t *testing.T) {
	svc, _ := setupService()
	ctx := context.Background()

	// 複数ユーザーを作成
	for i := 0; i < 15; i++ {
		svc.Create(ctx, &model.CreateUserRequest{
			Email: fmt.Sprintf("user%d@example.com", i),
			Name:  fmt.Sprintf("User %d", i),
		})
	}

	tests := []struct {
		name        string
		page        int
		perPage     int
		wantCount   int
		wantTotal   int
		wantPages   int
	}{
		{
			name:      "1ページ目（10件）",
			page:      1,
			perPage:   10,
			wantCount: 10,
			wantTotal: 15,
			wantPages: 2,
		},
		{
			name:      "2ページ目（残り5件）",
			page:      2,
			perPage:   10,
			wantCount: 5,
			wantTotal: 15,
			wantPages: 2,
		},
		{
			name:      "デフォルト値",
			page:      0,
			perPage:   0,
			wantCount: 10,
			wantTotal: 15,
			wantPages: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := svc.List(ctx, tt.page, tt.perPage)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(result.Users) != tt.wantCount {
				t.Errorf("expected %d users, got %d", tt.wantCount, len(result.Users))
			}
			if result.Total != tt.wantTotal {
				t.Errorf("expected total %d, got %d", tt.wantTotal, result.Total)
			}
			if result.TotalPages != tt.wantPages {
				t.Errorf("expected %d pages, got %d", tt.wantPages, result.TotalPages)
			}
		})
	}
}
