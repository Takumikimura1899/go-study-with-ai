package task

import (
	"fmt"
)

// MemoryRepository はインメモリのRepository実装です。
// 主にテスト用途で使用します。
type MemoryRepository struct {
	tasks map[int]*Task
}

// NewMemoryRepository は新しいMemoryRepositoryを作成します。
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		tasks: make(map[int]*Task),
	}
}

// FindAll は全てのタスクを取得します。
func (r *MemoryRepository) FindAll() ([]*Task, error) {
	tasks := make([]*Task, 0, len(r.tasks))
	for _, t := range r.tasks {
		tasks = append(tasks, t)
	}
	return tasks, nil
}

// FindByID は指定されたIDのタスクを取得します。
func (r *MemoryRepository) FindByID(id int) (*Task, error) {
	t, ok := r.tasks[id]
	if !ok {
		return nil, fmt.Errorf("id=%d: %w", id, ErrTaskNotFound)
	}
	return t, nil
}

// Save は新しいタスクを保存します。
func (r *MemoryRepository) Save(task *Task) error {
	r.tasks[task.ID] = task
	return nil
}

// Update は既存のタスクを更新します。
func (r *MemoryRepository) Update(task *Task) error {
	if _, ok := r.tasks[task.ID]; !ok {
		return fmt.Errorf("id=%d: %w", task.ID, ErrTaskNotFound)
	}
	r.tasks[task.ID] = task
	return nil
}

// Delete は指定されたIDのタスクを削除します。
func (r *MemoryRepository) Delete(id int) error {
	if _, ok := r.tasks[id]; !ok {
		return fmt.Errorf("id=%d: %w", id, ErrTaskNotFound)
	}
	delete(r.tasks, id)
	return nil
}
