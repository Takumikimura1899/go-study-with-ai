package task

import (
	"errors"
	"testing"
)

// TestNewTask はNewTask関数のテストです。
// テーブル駆動テストパターンを使用しています。
func TestNewTask(t *testing.T) {
	tests := []struct {
		name    string
		id      int
		title   string
		wantErr error
	}{
		{
			name:    "正常系: タスクを作成できる",
			id:      1,
			title:   "Buy milk",
			wantErr: nil,
		},
		{
			name:    "異常系: 空のタイトルはエラー",
			id:      1,
			title:   "",
			wantErr: ErrEmptyTitle,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task, err := NewTask(tt.id, tt.title)

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("expected error %v, got nil", tt.wantErr)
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

			if task.ID != tt.id {
				t.Errorf("expected ID %d, got %d", tt.id, task.ID)
			}
			if task.Title != tt.title {
				t.Errorf("expected title %q, got %q", tt.title, task.Title)
			}
			if task.Status != StatusPending {
				t.Errorf("expected status %q, got %q", StatusPending, task.Status)
			}
		})
	}
}

// TestTask_Complete はTask.Complete()メソッドのテストです。
func TestTask_Complete(t *testing.T) {
	tests := []struct {
		name          string
		initialStatus Status
		wantErr       error
	}{
		{
			name:          "正常系: 未完了タスクを完了できる",
			initialStatus: StatusPending,
			wantErr:       nil,
		},
		{
			name:          "異常系: 完了済みタスクは再完了できない",
			initialStatus: StatusCompleted,
			wantErr:       ErrAlreadyComplete,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := &Task{
				ID:     1,
				Title:  "Test",
				Status: tt.initialStatus,
			}

			err := task.Complete()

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

			if task.Status != StatusCompleted {
				t.Errorf("expected status %q, got %q", StatusCompleted, task.Status)
			}
			if task.CompletedAt == nil {
				t.Error("expected CompletedAt to be set")
			}
		})
	}
}

// TestTaskService_Add はTaskService.Add()メソッドのテストです。
func TestTaskService_Add(t *testing.T) {
	tests := []struct {
		name    string
		title   string
		wantErr error
	}{
		{
			name:    "正常系: タスクを追加できる",
			title:   "Buy milk",
			wantErr: nil,
		},
		{
			name:    "異常系: 空のタイトルはエラー",
			title:   "",
			wantErr: ErrEmptyTitle,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewMemoryRepository()
			service := NewTaskService(repo)

			task, err := service.Add(tt.title)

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

			if task.Title != tt.title {
				t.Errorf("expected title %q, got %q", tt.title, task.Title)
			}
			if task.ID != 1 {
				t.Errorf("expected ID 1, got %d", task.ID)
			}
		})
	}
}

// TestTaskService_Complete はTaskService.Complete()メソッドのテストです。
func TestTaskService_Complete(t *testing.T) {
	tests := []struct {
		name      string
		setupRepo func(*MemoryRepository)
		taskID    int
		wantErr   error
	}{
		{
			name: "正常系: タスクを完了できる",
			setupRepo: func(repo *MemoryRepository) {
				task, _ := NewTask(1, "Test")
				repo.Save(task)
			},
			taskID:  1,
			wantErr: nil,
		},
		{
			name:      "異常系: 存在しないタスクはエラー",
			setupRepo: func(repo *MemoryRepository) {},
			taskID:    999,
			wantErr:   ErrTaskNotFound,
		},
		{
			name: "異常系: 完了済みタスクは再完了できない",
			setupRepo: func(repo *MemoryRepository) {
				task, _ := NewTask(1, "Test")
				task.Complete()
				repo.Save(task)
			},
			taskID:  1,
			wantErr: ErrAlreadyComplete,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewMemoryRepository()
			tt.setupRepo(repo)
			service := NewTaskService(repo)

			err := service.Complete(tt.taskID)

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

// TestTaskService_Delete はTaskService.Delete()メソッドのテストです。
func TestTaskService_Delete(t *testing.T) {
	tests := []struct {
		name      string
		setupRepo func(*MemoryRepository)
		taskID    int
		wantErr   error
	}{
		{
			name: "正常系: タスクを削除できる",
			setupRepo: func(repo *MemoryRepository) {
				task, _ := NewTask(1, "Test")
				repo.Save(task)
			},
			taskID:  1,
			wantErr: nil,
		},
		{
			name:      "異常系: 存在しないタスクはエラー",
			setupRepo: func(repo *MemoryRepository) {},
			taskID:    999,
			wantErr:   ErrTaskNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewMemoryRepository()
			tt.setupRepo(repo)
			service := NewTaskService(repo)

			err := service.Delete(tt.taskID)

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
