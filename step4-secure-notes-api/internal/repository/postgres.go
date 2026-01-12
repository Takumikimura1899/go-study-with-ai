package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/model"
)

// PostgresUserRepository はPostgreSQLを使用したUserRepositoryの実装です。
type PostgresUserRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresUserRepository は新しいPostgresUserRepositoryを作成します。
func NewPostgresUserRepository(pool *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{pool: pool}
}

func (r *PostgresUserRepository) Create(ctx context.Context, user *model.User) error {
	query := `
		INSERT INTO users (id, email, password_hash, name, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.pool.Exec(ctx, query, user.ID, user.Email, user.PasswordHash, user.Name, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		// 重複エラーのチェック
		if err.Error() == "ERROR: duplicate key value violates unique constraint \"users_email_key\" (SQLSTATE 23505)" {
			return ErrUserAlreadyExists
		}
		return err
	}
	return nil
}

func (r *PostgresUserRepository) GetByID(ctx context.Context, id string) (*model.User, error) {
	query := `SELECT id, email, password_hash, name, created_at, updated_at FROM users WHERE id = $1`
	row := r.pool.QueryRow(ctx, query, id)

	var user model.User
	err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *PostgresUserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `SELECT id, email, password_hash, name, created_at, updated_at FROM users WHERE email = $1`
	row := r.pool.QueryRow(ctx, query, email)

	var user model.User
	err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *PostgresUserRepository) Update(ctx context.Context, user *model.User) error {
	query := `UPDATE users SET email = $1, password_hash = $2, name = $3, updated_at = $4 WHERE id = $5`
	result, err := r.pool.Exec(ctx, query, user.Email, user.PasswordHash, user.Name, user.UpdatedAt, user.ID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *PostgresUserRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM users WHERE id = $1`
	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

// PostgresNoteRepository はPostgreSQLを使用したNoteRepositoryの実装です。
type PostgresNoteRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresNoteRepository は新しいPostgresNoteRepositoryを作成します。
func NewPostgresNoteRepository(pool *pgxpool.Pool) *PostgresNoteRepository {
	return &PostgresNoteRepository{pool: pool}
}

func (r *PostgresNoteRepository) Create(ctx context.Context, note *model.Note) error {
	query := `
		INSERT INTO notes (id, user_id, title, content, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.pool.Exec(ctx, query, note.ID, note.UserID, note.Title, note.Content, note.CreatedAt, note.UpdatedAt)
	return err
}

func (r *PostgresNoteRepository) GetByID(ctx context.Context, id string) (*model.Note, error) {
	query := `SELECT id, user_id, title, content, created_at, updated_at FROM notes WHERE id = $1`
	row := r.pool.QueryRow(ctx, query, id)

	var note model.Note
	err := row.Scan(&note.ID, &note.UserID, &note.Title, &note.Content, &note.CreatedAt, &note.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNoteNotFound
		}
		return nil, err
	}
	return &note, nil
}

func (r *PostgresNoteRepository) GetByUserID(ctx context.Context, userID string) ([]*model.Note, error) {
	query := `SELECT id, user_id, title, content, created_at, updated_at FROM notes WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []*model.Note
	for rows.Next() {
		var note model.Note
		if err := rows.Scan(&note.ID, &note.UserID, &note.Title, &note.Content, &note.CreatedAt, &note.UpdatedAt); err != nil {
			return nil, err
		}
		notes = append(notes, &note)
	}
	return notes, rows.Err()
}

func (r *PostgresNoteRepository) Update(ctx context.Context, note *model.Note) error {
	query := `UPDATE notes SET title = $1, content = $2, updated_at = $3 WHERE id = $4`
	result, err := r.pool.Exec(ctx, query, note.Title, note.Content, note.UpdatedAt, note.ID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNoteNotFound
	}
	return nil
}

func (r *PostgresNoteRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM notes WHERE id = $1`
	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNoteNotFound
	}
	return nil
}

// PostgresJobRepository はPostgreSQLを使用したJobRepositoryの実装です。
type PostgresJobRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresJobRepository は新しいPostgresJobRepositoryを作成します。
func NewPostgresJobRepository(pool *pgxpool.Pool) *PostgresJobRepository {
	return &PostgresJobRepository{pool: pool}
}

func (r *PostgresJobRepository) Create(ctx context.Context, job *model.Job) error {
	query := `
		INSERT INTO jobs (id, user_id, type, status, result, error, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.pool.Exec(ctx, query, job.ID, job.UserID, job.Type, job.Status, job.Result, job.Error, job.CreatedAt, job.UpdatedAt)
	return err
}

func (r *PostgresJobRepository) GetByID(ctx context.Context, id string) (*model.Job, error) {
	query := `SELECT id, user_id, type, status, result, error, created_at, updated_at FROM jobs WHERE id = $1`
	row := r.pool.QueryRow(ctx, query, id)

	var job model.Job
	err := row.Scan(&job.ID, &job.UserID, &job.Type, &job.Status, &job.Result, &job.Error, &job.CreatedAt, &job.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrJobNotFound
		}
		return nil, err
	}
	return &job, nil
}

func (r *PostgresJobRepository) GetByUserID(ctx context.Context, userID string) ([]*model.Job, error) {
	query := `SELECT id, user_id, type, status, result, error, created_at, updated_at FROM jobs WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []*model.Job
	for rows.Next() {
		var job model.Job
		if err := rows.Scan(&job.ID, &job.UserID, &job.Type, &job.Status, &job.Result, &job.Error, &job.CreatedAt, &job.UpdatedAt); err != nil {
			return nil, err
		}
		jobs = append(jobs, &job)
	}
	return jobs, rows.Err()
}

func (r *PostgresJobRepository) Update(ctx context.Context, job *model.Job) error {
	query := `UPDATE jobs SET status = $1, result = $2, error = $3, updated_at = $4 WHERE id = $5`
	result, err := r.pool.Exec(ctx, query, job.Status, job.Result, job.Error, job.UpdatedAt, job.ID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrJobNotFound
	}
	return nil
}
