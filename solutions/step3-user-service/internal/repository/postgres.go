package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/t-kimura/go-study-with-ai/step3-user-service/internal/model"
)

// PostgresUserRepository はPostgreSQLを使ったUserRepository実装です。
type PostgresUserRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresUserRepository は新しいPostgresUserRepositoryを作成します。
func NewPostgresUserRepository(pool *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{pool: pool}
}

// FindAll は全てのユーザーを取得します（ページネーション対応）。
func (r *PostgresUserRepository) FindAll(ctx context.Context, opts ListOptions) ([]*model.User, int, error) {
	// デフォルト値の設定
	if opts.Page < 1 {
		opts.Page = 1
	}
	if opts.PerPage < 1 {
		opts.PerPage = 10
	}

	// 総件数を取得
	var total int
	err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	// ユーザー一覧を取得
	offset := (opts.Page - 1) * opts.PerPage
	rows, err := r.pool.Query(ctx,
		`SELECT id, email, name, created_at, updated_at
		 FROM users
		 ORDER BY created_at DESC
		 LIMIT $1 OFFSET $2`,
		opts.PerPage, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query users: %w", err)
	}
	defer rows.Close()

	users := make([]*model.User, 0)
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, &u)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows error: %w", err)
	}

	return users, total, nil
}

// FindByID は指定されたIDのユーザーを取得します。
func (r *PostgresUserRepository) FindByID(ctx context.Context, id string) (*model.User, error) {
	var u model.User
	err := r.pool.QueryRow(ctx,
		`SELECT id, email, name, created_at, updated_at
		 FROM users
		 WHERE id = $1`,
		id,
	).Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt, &u.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("id=%s: %w", id, ErrUserNotFound)
		}
		return nil, fmt.Errorf("failed to query user: %w", err)
	}

	return &u, nil
}

// FindByEmail は指定されたメールアドレスのユーザーを取得します。
func (r *PostgresUserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var u model.User
	err := r.pool.QueryRow(ctx,
		`SELECT id, email, name, created_at, updated_at
		 FROM users
		 WHERE email = $1`,
		email,
	).Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt, &u.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("email=%s: %w", email, ErrUserNotFound)
		}
		return nil, fmt.Errorf("failed to query user: %w", err)
	}

	return &u, nil
}

// Create は新しいユーザーを作成します。
func (r *PostgresUserRepository) Create(ctx context.Context, user *model.User) error {
	// UUIDを生成
	user.ID = uuid.New().String()
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	_, err := r.pool.Exec(ctx,
		`INSERT INTO users (id, email, name, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		user.ID, user.Email, user.Name, user.CreatedAt, user.UpdatedAt,
	)

	if err != nil {
		// ユニーク制約違反をチェック
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("email=%s: %w", user.Email, ErrEmailAlreadyExists)
		}
		return fmt.Errorf("failed to insert user: %w", err)
	}

	return nil
}

// Update は既存のユーザーを更新します。
func (r *PostgresUserRepository) Update(ctx context.Context, user *model.User) error {
	user.UpdatedAt = time.Now()

	result, err := r.pool.Exec(ctx,
		`UPDATE users
		 SET email = $1, name = $2, updated_at = $3
		 WHERE id = $4`,
		user.Email, user.Name, user.UpdatedAt, user.ID,
	)

	if err != nil {
		// ユニーク制約違反をチェック
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("email=%s: %w", user.Email, ErrEmailAlreadyExists)
		}
		return fmt.Errorf("failed to update user: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("id=%s: %w", user.ID, ErrUserNotFound)
	}

	return nil
}

// Delete は指定されたIDのユーザーを削除します。
func (r *PostgresUserRepository) Delete(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx, "DELETE FROM users WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("id=%s: %w", id, ErrUserNotFound)
	}

	return nil
}
