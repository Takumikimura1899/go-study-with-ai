package auth

import (
	"context"
	"net/http"
	"strings"
)

// コンテキストキー
type contextKey string

const (
	// UserIDKey はコンテキストからユーザーIDを取得するためのキーです。
	UserIDKey contextKey = "user_id"
	// EmailKey はコンテキストからメールアドレスを取得するためのキーです。
	EmailKey contextKey = "email"
)

// AuthMiddleware はJWT認証を行うミドルウェアです。
type AuthMiddleware struct {
	jwtManager *JWTManager
}

// NewAuthMiddleware は新しいAuthMiddlewareを作成します。
func NewAuthMiddleware(jwtManager *JWTManager) *AuthMiddleware {
	return &AuthMiddleware{
		jwtManager: jwtManager,
	}
}

// Authenticate は認証を要求するミドルウェアです。
func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Authorizationヘッダーからトークンを取得
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, `{"error": "authorization header required"}`, http.StatusUnauthorized)
			return
		}

		// Bearer トークンの形式を確認
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			http.Error(w, `{"error": "invalid authorization header format"}`, http.StatusUnauthorized)
			return
		}

		tokenString := parts[1]

		// トークンを検証
		claims, err := m.jwtManager.ValidateAccessToken(tokenString)
		if err != nil {
			if err == ErrExpiredToken {
				http.Error(w, `{"error": "token has expired"}`, http.StatusUnauthorized)
				return
			}
			http.Error(w, `{"error": "invalid token"}`, http.StatusUnauthorized)
			return
		}

		// ユーザー情報をコンテキストに追加
		ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, EmailKey, claims.Email)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetUserIDFromContext はコンテキストからユーザーIDを取得します。
func GetUserIDFromContext(ctx context.Context) string {
	userID, ok := ctx.Value(UserIDKey).(string)
	if !ok {
		return ""
	}
	return userID
}

// GetEmailFromContext はコンテキストからメールアドレスを取得します。
func GetEmailFromContext(ctx context.Context) string {
	email, ok := ctx.Value(EmailKey).(string)
	if !ok {
		return ""
	}
	return email
}
