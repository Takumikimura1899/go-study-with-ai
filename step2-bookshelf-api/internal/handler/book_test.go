package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/t-kimura/go-study-with-ai/step2-bookshelf-api/internal/model"
	"github.com/t-kimura/go-study-with-ai/step2-bookshelf-api/internal/repository"
	"github.com/t-kimura/go-study-with-ai/step2-bookshelf-api/internal/validator"
)

// setupBookHandler はテスト用のハンドラをセットアップします。
func setupBookHandler() (*BookHandler, *http.ServeMux, *repository.MemoryBookRepository) {
	repo := repository.NewMemoryBookRepository()
	v := validator.NewBookValidator()
	handler := NewBookHandler(repo, v)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	return handler, mux, repo
}

// TestBookHandler_Create は書籍作成エンドポイントのテストです。
func TestBookHandler_Create(t *testing.T) {
	tests := []struct {
		name       string
		body       interface{}
		wantStatus int
	}{
		{
			name: "正常系: 書籍を作成できる",
			body: model.CreateBookRequest{
				Title:  "Go Programming",
				Author: "John Doe",
				Year:   2024,
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "異常系: タイトルが空",
			body: model.CreateBookRequest{
				Title:  "",
				Author: "John Doe",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "異常系: 著者が空",
			body: model.CreateBookRequest{
				Title:  "Go Programming",
				Author: "",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "異常系: 不正なJSON",
			body:       "invalid json",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, mux, _ := setupBookHandler()

			var body []byte
			switch v := tt.body.(type) {
			case string:
				body = []byte(v)
			default:
				body, _ = json.Marshal(v)
			}

			req := httptest.NewRequest(http.MethodPost, "/api/v1/books", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}
}

// TestBookHandler_List は書籍一覧エンドポイントのテストです。
func TestBookHandler_List(t *testing.T) {
	_, mux, repo := setupBookHandler()

	// テストデータを追加
	book := &model.Book{Title: "Test Book", Author: "Test Author"}
	repo.Create(nil, book)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/books", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var books []*model.Book
	if err := json.NewDecoder(rec.Body).Decode(&books); err != nil {
		t.Errorf("failed to decode response: %v", err)
	}

	if len(books) != 1 {
		t.Errorf("expected 1 book, got %d", len(books))
	}
}

// TestBookHandler_Get は書籍取得エンドポイントのテストです。
func TestBookHandler_Get(t *testing.T) {
	tests := []struct {
		name       string
		setupRepo  func(*repository.MemoryBookRepository) string // IDを返す
		wantStatus int
	}{
		{
			name: "正常系: 書籍を取得できる",
			setupRepo: func(repo *repository.MemoryBookRepository) string {
				book := &model.Book{Title: "Test Book", Author: "Test Author"}
				repo.Create(nil, book)
				return book.ID
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "異常系: 存在しない書籍",
			setupRepo: func(repo *repository.MemoryBookRepository) string {
				return "999"
			},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, mux, repo := setupBookHandler()
			id := tt.setupRepo(repo)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/books/"+id, nil)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}
}

// TestBookHandler_Update は書籍更新エンドポイントのテストです。
func TestBookHandler_Update(t *testing.T) {
	tests := []struct {
		name       string
		setupRepo  func(*repository.MemoryBookRepository) string
		body       model.UpdateBookRequest
		wantStatus int
	}{
		{
			name: "正常系: 書籍を更新できる",
			setupRepo: func(repo *repository.MemoryBookRepository) string {
				book := &model.Book{Title: "Old Title", Author: "Old Author"}
				repo.Create(nil, book)
				return book.ID
			},
			body: model.UpdateBookRequest{
				Title:  "New Title",
				Author: "New Author",
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "異常系: 存在しない書籍",
			setupRepo: func(repo *repository.MemoryBookRepository) string {
				return "999"
			},
			body: model.UpdateBookRequest{
				Title:  "New Title",
				Author: "New Author",
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "異常系: バリデーションエラー",
			setupRepo: func(repo *repository.MemoryBookRepository) string {
				book := &model.Book{Title: "Old Title", Author: "Old Author"}
				repo.Create(nil, book)
				return book.ID
			},
			body: model.UpdateBookRequest{
				Title:  "",
				Author: "New Author",
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, mux, repo := setupBookHandler()
			id := tt.setupRepo(repo)

			body, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPut, "/api/v1/books/"+id, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}
}

// TestBookHandler_Delete は書籍削除エンドポイントのテストです。
func TestBookHandler_Delete(t *testing.T) {
	tests := []struct {
		name       string
		setupRepo  func(*repository.MemoryBookRepository) string
		wantStatus int
	}{
		{
			name: "正常系: 書籍を削除できる",
			setupRepo: func(repo *repository.MemoryBookRepository) string {
				book := &model.Book{Title: "Test Book", Author: "Test Author"}
				repo.Create(nil, book)
				return book.ID
			},
			wantStatus: http.StatusNoContent,
		},
		{
			name: "異常系: 存在しない書籍",
			setupRepo: func(repo *repository.MemoryBookRepository) string {
				return "999"
			},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, mux, repo := setupBookHandler()
			id := tt.setupRepo(repo)

			req := httptest.NewRequest(http.MethodDelete, "/api/v1/books/"+id, nil)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}
}
