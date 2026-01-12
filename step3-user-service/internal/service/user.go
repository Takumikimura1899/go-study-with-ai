// Package service はビジネスロジックを提供します。
package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/t-kimura/go-study-with-ai/step3-user-service/internal/model"
	"github.com/t-kimura/go-study-with-ai/step3-user-service/internal/repository"
)

// エラー定義
var (
	ErrInvalidEmail = errors.New("invalid email format")
	ErrEmptyName    = errors.New("name cannot be empty")
)

// emailの正規表現（簡易版）
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

// UserService はユーザー管理のビジネスロジックを提供します。
type UserService struct {
	repo repository.UserRepository
}

// NewUserService は新しいUserServiceを作成します。
func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// List はユーザー一覧を取得します。
func (s *UserService) List(ctx context.Context, page, perPage int) (*model.UserListResponse, error) {
	// デフォルト値の設定
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	if perPage > 100 {
		perPage = 100 // 最大100件
	}

	opts := repository.ListOptions{
		Page:    page,
		PerPage: perPage,
	}

	users, total, err := s.repo.FindAll(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	// 総ページ数を計算
	totalPages := total / perPage
	if total%perPage > 0 {
		totalPages++
	}

	return &model.UserListResponse{
		Users:      users,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

// Get は指定されたIDのユーザーを取得します。
func (s *UserService) Get(ctx context.Context, id string) (*model.User, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// Create は新しいユーザーを作成します。
func (s *UserService) Create(ctx context.Context, req *model.CreateUserRequest) (*model.User, error) {
	// バリデーション
	if err := s.validateCreate(req); err != nil {
		return nil, err
	}

	user := &model.User{
		Email: strings.TrimSpace(req.Email),
		Name:  strings.TrimSpace(req.Name),
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// Update は既存のユーザーを更新します。
func (s *UserService) Update(ctx context.Context, id string, req *model.UpdateUserRequest) (*model.User, error) {
	// バリデーション
	if err := s.validateUpdate(req); err != nil {
		return nil, err
	}

	// 既存のユーザーを取得
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 更新
	user.Email = strings.TrimSpace(req.Email)
	user.Name = strings.TrimSpace(req.Name)

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// Delete は指定されたIDのユーザーを削除します。
func (s *UserService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// validateCreate はCreateUserRequestのバリデーションを行います。
func (s *UserService) validateCreate(req *model.CreateUserRequest) error {
	if strings.TrimSpace(req.Name) == "" {
		return ErrEmptyName
	}

	email := strings.TrimSpace(req.Email)
	if !emailRegex.MatchString(email) {
		return ErrInvalidEmail
	}

	return nil
}

// validateUpdate はUpdateUserRequestのバリデーションを行います。
func (s *UserService) validateUpdate(req *model.UpdateUserRequest) error {
	if strings.TrimSpace(req.Name) == "" {
		return ErrEmptyName
	}

	email := strings.TrimSpace(req.Email)
	if !emailRegex.MatchString(email) {
		return ErrInvalidEmail
	}

	return nil
}
