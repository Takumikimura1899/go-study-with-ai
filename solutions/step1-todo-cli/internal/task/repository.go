package task

// Repository はタスクの永続化を抽象化するインターフェースです。
// このインターフェースにより、ファイル、DB、インメモリなど
// 様々な実装を差し替え可能にします。
type Repository interface {
	// FindAll は全てのタスクを取得します。
	FindAll() ([]*Task, error)

	// FindByID は指定されたIDのタスクを取得します。
	// タスクが見つからない場合はErrTaskNotFoundを返します。
	FindByID(id int) (*Task, error)

	// Save は新しいタスクを保存します。
	Save(task *Task) error

	// Update は既存のタスクを更新します。
	// タスクが見つからない場合はErrTaskNotFoundを返します。
	Update(task *Task) error

	// Delete は指定されたIDのタスクを削除します。
	// タスクが見つからない場合はErrTaskNotFoundを返します。
	Delete(id int) error
}
