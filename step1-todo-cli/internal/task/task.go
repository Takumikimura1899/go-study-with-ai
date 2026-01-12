// Package task はタスク管理のドメインロジックを提供します。
package task

import (
	"errors"
	"fmt"
	"time"
)

// エラー定義
// errors.Is/As で比較可能なセンチネルエラーを定義
var (
	ErrTaskNotFound    = errors.New("task not found")
	ErrEmptyTitle      = errors.New("task title cannot be empty")
	ErrAlreadyComplete = errors.New("task is already completed")
)

// Status はタスクの状態を表す型
type Status string

const (
	StatusPending   Status = "pending"
	StatusCompleted Status = "completed"
)

// Task はTODOタスクを表す構造体
type Task struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// NewTask は新しいタスクを作成します。
// titleが空の場合はErrEmptyTitleを返します。
func NewTask(id int, title string) (*Task, error) {
	if title == "" {
		return nil, ErrEmptyTitle
	}
	return &Task{
		ID:        id,
		Title:     title,
		Status:    StatusPending,
		CreatedAt: time.Now(),
	}, nil
}

// Complete はタスクを完了状態にします。
// すでに完了している場合はErrAlreadyCompleteを返します。
func (t *Task) Complete() error {
	if t.Status == StatusCompleted {
		return fmt.Errorf("task %d: %w", t.ID, ErrAlreadyComplete)
	}
	t.Status = StatusCompleted
	now := time.Now()
	t.CompletedAt = &now
	return nil
}

// IsCompleted はタスクが完了しているかを返します。
func (t *Task) IsCompleted() bool {
	return t.Status == StatusCompleted
}

// String はタスクの文字列表現を返します。
func (t *Task) String() string {
	status := "[ ]"
	if t.IsCompleted() {
		status = "[x]"
	}
	return fmt.Sprintf("%s %d: %s", status, t.ID, t.Title)
}

// TaskService はタスク管理のビジネスロジックを提供します。
type TaskService struct {
	repo Repository
}

// NewTaskService は新しいTaskServiceを作成します。
func NewTaskService(repo Repository) *TaskService {
	return &TaskService{repo: repo}
}

// Add は新しいタスクを追加します。
func (s *TaskService) Add(title string) (*Task, error) {
	tasks, err := s.repo.FindAll()
	if err != nil {
		return nil, fmt.Errorf("failed to find tasks: %w", err)
	}

	// 新しいIDを生成（既存の最大ID + 1）
	maxID := 0
	for _, t := range tasks {
		if t.ID > maxID {
			maxID = t.ID
		}
	}

	task, err := NewTask(maxID+1, title)
	if err != nil {
		return nil, err
	}

	if err := s.repo.Save(task); err != nil {
		return nil, fmt.Errorf("failed to save task: %w", err)
	}

	return task, nil
}

// List は全てのタスクを取得します。
func (s *TaskService) List() ([]*Task, error) {
	tasks, err := s.repo.FindAll()
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %w", err)
	}
	return tasks, nil
}

// Complete は指定されたIDのタスクを完了状態にします。
func (s *TaskService) Complete(id int) error {
	task, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if err := task.Complete(); err != nil {
		return err
	}

	if err := s.repo.Update(task); err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	return nil
}

// Delete は指定されたIDのタスクを削除します。
func (s *TaskService) Delete(id int) error {
	if err := s.repo.Delete(id); err != nil {
		return err
	}
	return nil
}
