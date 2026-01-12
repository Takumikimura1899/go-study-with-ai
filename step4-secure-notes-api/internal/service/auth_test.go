package service

import (
	"context"
	"testing"
	"time"

	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/auth"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/model"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/repository"
)

func setupAuthService(t *testing.T) (*AuthService, *repository.MockUserRepository) {
	t.Helper()
	userRepo := repository.NewMockUserRepository()
	jwtManager := auth.NewJWTManager("test-secret-key", 15*time.Minute, 7*24*time.Hour)
	// テスト用に低コストのハッシャーを使用
	hasher := auth.NewPasswordHasherWithCost(4)
	return NewAuthService(userRepo, jwtManager, hasher), userRepo
}

func TestAuthService_Register(t *testing.T) {
	tests := []struct {
		name    string
		req     *model.RegisterRequest
		setup   func(*repository.MockUserRepository)
		wantErr error
	}{
		{
			name: "正常に登録できる",
			req: &model.RegisterRequest{
				Email:    "test@example.com",
				Password: "password123",
				Name:     "Test User",
			},
			setup:   func(r *repository.MockUserRepository) {},
			wantErr: nil,
		},
		{
			name: "パスワードが短すぎる場合はエラー",
			req: &model.RegisterRequest{
				Email:    "test@example.com",
				Password: "short",
				Name:     "Test User",
			},
			setup:   func(r *repository.MockUserRepository) {},
			wantErr: auth.ErrPasswordTooShort,
		},
		{
			name: "既存のメールアドレスの場合はエラー",
			req: &model.RegisterRequest{
				Email:    "existing@example.com",
				Password: "password123",
				Name:     "Test User",
			},
			setup: func(r *repository.MockUserRepository) {
				r.Create(context.Background(), &model.User{
					ID:    "existing-id",
					Email: "existing@example.com",
					Name:  "Existing User",
				})
			},
			wantErr: ErrEmailAlreadyExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo := setupAuthService(t)
			tt.setup(repo)

			user, err := svc.Register(context.Background(), tt.req)

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("Register() error = nil, wantErr %v", tt.wantErr)
					return
				}
				if err != tt.wantErr {
					t.Errorf("Register() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Errorf("Register() unexpected error = %v", err)
				return
			}

			if user.Email != tt.req.Email {
				t.Errorf("Register() email = %v, want %v", user.Email, tt.req.Email)
			}
			if user.Name != tt.req.Name {
				t.Errorf("Register() name = %v, want %v", user.Name, tt.req.Name)
			}
			if user.ID == "" {
				t.Error("Register() ID should not be empty")
			}
		})
	}
}

func TestAuthService_Login(t *testing.T) {
	tests := []struct {
		name    string
		req     *model.LoginRequest
		setup   func(*AuthService, *repository.MockUserRepository)
		wantErr error
	}{
		{
			name: "正常にログインできる",
			req: &model.LoginRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			setup: func(svc *AuthService, r *repository.MockUserRepository) {
				svc.Register(context.Background(), &model.RegisterRequest{
					Email:    "test@example.com",
					Password: "password123",
					Name:     "Test User",
				})
			},
			wantErr: nil,
		},
		{
			name: "存在しないユーザーの場合はエラー",
			req: &model.LoginRequest{
				Email:    "notfound@example.com",
				Password: "password123",
			},
			setup:   func(svc *AuthService, r *repository.MockUserRepository) {},
			wantErr: ErrInvalidCredentials,
		},
		{
			name: "パスワードが間違っている場合はエラー",
			req: &model.LoginRequest{
				Email:    "test@example.com",
				Password: "wrongpassword",
			},
			setup: func(svc *AuthService, r *repository.MockUserRepository) {
				svc.Register(context.Background(), &model.RegisterRequest{
					Email:    "test@example.com",
					Password: "password123",
					Name:     "Test User",
				})
			},
			wantErr: ErrInvalidCredentials,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo := setupAuthService(t)
			tt.setup(svc, repo)

			token, err := svc.Login(context.Background(), tt.req)

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("Login() error = nil, wantErr %v", tt.wantErr)
					return
				}
				if err != tt.wantErr {
					t.Errorf("Login() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Errorf("Login() unexpected error = %v", err)
				return
			}

			if token.AccessToken == "" {
				t.Error("Login() AccessToken should not be empty")
			}
			if token.RefreshToken == "" {
				t.Error("Login() RefreshToken should not be empty")
			}
			if token.ExpiresIn <= 0 {
				t.Error("Login() ExpiresIn should be positive")
			}
		})
	}
}

func TestAuthService_RefreshToken(t *testing.T) {
	t.Run("正常にリフレッシュできる", func(t *testing.T) {
		svc, _ := setupAuthService(t)

		// ユーザーを登録してログイン
		svc.Register(context.Background(), &model.RegisterRequest{
			Email:    "test@example.com",
			Password: "password123",
			Name:     "Test User",
		})
		loginToken, _ := svc.Login(context.Background(), &model.LoginRequest{
			Email:    "test@example.com",
			Password: "password123",
		})

		// リフレッシュ
		newToken, err := svc.RefreshToken(context.Background(), loginToken.RefreshToken)
		if err != nil {
			t.Errorf("RefreshToken() unexpected error = %v", err)
			return
		}

		if newToken.AccessToken == "" {
			t.Error("RefreshToken() AccessToken should not be empty")
		}
		if newToken.RefreshToken == "" {
			t.Error("RefreshToken() RefreshToken should not be empty")
		}
	})

	t.Run("無効なリフレッシュトークンの場合はエラー", func(t *testing.T) {
		svc, _ := setupAuthService(t)

		_, err := svc.RefreshToken(context.Background(), "invalid-token")
		if err == nil {
			t.Error("RefreshToken() expected error for invalid token")
		}
	})
}
