package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/t-kimura/go-study-with-ai/step1-todo-cli/internal/task"
)

// setupHandler はテスト用のHandlerをセットアップします。
func setupHandler() (*Handler, *bytes.Buffer, *task.MemoryRepository) {
	repo := task.NewMemoryRepository()
	service := task.NewTaskService(repo)
	out := &bytes.Buffer{}
	handler := NewHandler(service, out)
	return handler, out, repo
}

// TestHandler_Add はaddコマンドのテストです。
func TestHandler_Add(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantOutput string
		wantErr    bool
	}{
		{
			name:       "正常系: タスクを追加できる",
			args:       []string{"add", "Buy milk"},
			wantOutput: "Added:",
			wantErr:    false,
		},
		{
			name:       "異常系: 引数なしはエラー",
			args:       []string{"add"},
			wantOutput: "",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, out, _ := setupHandler()

			err := handler.Run(tt.args)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if !strings.Contains(out.String(), tt.wantOutput) {
				t.Errorf("expected output to contain %q, got %q", tt.wantOutput, out.String())
			}
		})
	}
}

// TestHandler_List はlistコマンドのテストです。
func TestHandler_List(t *testing.T) {
	tests := []struct {
		name       string
		setupRepo  func(*task.MemoryRepository)
		wantOutput string
	}{
		{
			name:       "タスクがない場合",
			setupRepo:  func(repo *task.MemoryRepository) {},
			wantOutput: "No tasks found",
		},
		{
			name: "タスクがある場合",
			setupRepo: func(repo *task.MemoryRepository) {
				t, _ := task.NewTask(1, "Test task")
				repo.Save(t)
			},
			wantOutput: "Test task",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, out, repo := setupHandler()
			tt.setupRepo(repo)

			err := handler.Run([]string{"list"})

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if !strings.Contains(out.String(), tt.wantOutput) {
				t.Errorf("expected output to contain %q, got %q", tt.wantOutput, out.String())
			}
		})
	}
}

// TestHandler_Done はdoneコマンドのテストです。
func TestHandler_Done(t *testing.T) {
	tests := []struct {
		name       string
		setupRepo  func(*task.MemoryRepository)
		args       []string
		wantOutput string
		wantErr    bool
	}{
		{
			name: "正常系: タスクを完了できる",
			setupRepo: func(repo *task.MemoryRepository) {
				t, _ := task.NewTask(1, "Test")
				repo.Save(t)
			},
			args:       []string{"done", "1"},
			wantOutput: "Completed task 1",
			wantErr:    false,
		},
		{
			name:       "異常系: 存在しないタスク",
			setupRepo:  func(repo *task.MemoryRepository) {},
			args:       []string{"done", "999"},
			wantOutput: "",
			wantErr:    true,
		},
		{
			name:       "異常系: 不正なID",
			setupRepo:  func(repo *task.MemoryRepository) {},
			args:       []string{"done", "abc"},
			wantOutput: "",
			wantErr:    true,
		},
		{
			name:       "異常系: 引数なし",
			setupRepo:  func(repo *task.MemoryRepository) {},
			args:       []string{"done"},
			wantOutput: "",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, out, repo := setupHandler()
			tt.setupRepo(repo)

			err := handler.Run(tt.args)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if !strings.Contains(out.String(), tt.wantOutput) {
				t.Errorf("expected output to contain %q, got %q", tt.wantOutput, out.String())
			}
		})
	}
}

// TestHandler_Delete はdeleteコマンドのテストです。
func TestHandler_Delete(t *testing.T) {
	tests := []struct {
		name       string
		setupRepo  func(*task.MemoryRepository)
		args       []string
		wantOutput string
		wantErr    bool
	}{
		{
			name: "正常系: タスクを削除できる",
			setupRepo: func(repo *task.MemoryRepository) {
				t, _ := task.NewTask(1, "Test")
				repo.Save(t)
			},
			args:       []string{"delete", "1"},
			wantOutput: "Deleted task 1",
			wantErr:    false,
		},
		{
			name:       "異常系: 存在しないタスク",
			setupRepo:  func(repo *task.MemoryRepository) {},
			args:       []string{"delete", "999"},
			wantOutput: "",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, out, repo := setupHandler()
			tt.setupRepo(repo)

			err := handler.Run(tt.args)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if !strings.Contains(out.String(), tt.wantOutput) {
				t.Errorf("expected output to contain %q, got %q", tt.wantOutput, out.String())
			}
		})
	}
}

// TestHandler_Help はhelpコマンドのテストです。
func TestHandler_Help(t *testing.T) {
	handler, out, _ := setupHandler()

	err := handler.Run([]string{"help"})

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if !strings.Contains(out.String(), "Usage:") {
		t.Errorf("expected output to contain usage info, got %q", out.String())
	}
}

// TestHandler_UnknownCommand は不明なコマンドのテストです。
func TestHandler_UnknownCommand(t *testing.T) {
	handler, out, _ := setupHandler()

	err := handler.Run([]string{"unknown"})

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if !strings.Contains(out.String(), "Unknown command") {
		t.Errorf("expected output to contain 'Unknown command', got %q", out.String())
	}
}
