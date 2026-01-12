package task

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// FileRepository はJSONファイルを使ったRepository実装です。
type FileRepository struct {
	filePath string
}

// NewFileRepository は新しいFileRepositoryを作成します。
// ファイルが存在しない場合は、ディレクトリを作成し空のタスクリストを初期化します。
func NewFileRepository(filePath string) (*FileRepository, error) {
	repo := &FileRepository{filePath: filePath}

	// ファイルが存在しない場合は初期化
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		// ディレクトリを作成
		dir := filepath.Dir(filePath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create directory: %w", err)
		}

		// 空のタスクリストで初期化
		if err := repo.saveAll([]*Task{}); err != nil {
			return nil, fmt.Errorf("failed to initialize task file: %w", err)
		}
	}

	return repo, nil
}

// FindAll は全てのタスクを取得します。
func (r *FileRepository) FindAll() ([]*Task, error) {
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var tasks []*Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf("failed to unmarshal tasks: %w", err)
	}

	return tasks, nil
}

// FindByID は指定されたIDのタスクを取得します。
func (r *FileRepository) FindByID(id int) (*Task, error) {
	tasks, err := r.FindAll()
	if err != nil {
		return nil, err
	}

	for _, t := range tasks {
		if t.ID == id {
			return t, nil
		}
	}

	return nil, fmt.Errorf("id=%d: %w", id, ErrTaskNotFound)
}

// Save は新しいタスクを保存します。
func (r *FileRepository) Save(task *Task) error {
	tasks, err := r.FindAll()
	if err != nil {
		return err
	}

	tasks = append(tasks, task)
	return r.saveAll(tasks)
}

// Update は既存のタスクを更新します。
func (r *FileRepository) Update(task *Task) error {
	tasks, err := r.FindAll()
	if err != nil {
		return err
	}

	found := false
	for i, t := range tasks {
		if t.ID == task.ID {
			tasks[i] = task
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("id=%d: %w", task.ID, ErrTaskNotFound)
	}

	return r.saveAll(tasks)
}

// Delete は指定されたIDのタスクを削除します。
func (r *FileRepository) Delete(id int) error {
	tasks, err := r.FindAll()
	if err != nil {
		return err
	}

	newTasks := make([]*Task, 0, len(tasks))
	found := false
	for _, t := range tasks {
		if t.ID == id {
			found = true
			continue
		}
		newTasks = append(newTasks, t)
	}

	if !found {
		return fmt.Errorf("id=%d: %w", id, ErrTaskNotFound)
	}

	return r.saveAll(newTasks)
}

// saveAll はタスクリスト全体をファイルに保存します。
func (r *FileRepository) saveAll(tasks []*Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal tasks: %w", err)
	}

	if err := os.WriteFile(r.filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
