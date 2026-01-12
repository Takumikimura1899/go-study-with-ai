package model

import "time"

// Note はノートを表す構造体です。
type Note struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateNoteRequest はノート作成リクエストのDTOです。
type CreateNoteRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

// UpdateNoteRequest はノート更新リクエストのDTOです。
type UpdateNoteRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}
