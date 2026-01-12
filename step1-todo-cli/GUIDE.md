# STEP 1: TODO CLI - タスク管理CLIツール

## 概要

JSONファイルをストレージとするシンプルなTODO管理CLIツールを作成します。

```bash
# 使用例
todo add "牛乳を買う"
todo list
todo done 1
todo delete 1
```

## 学習目標

- [ ] go modules でのプロジェクト管理
- [ ] cmd/internal パターンによるパッケージ構成
- [ ] センチネルエラーとエラーラッピング
- [ ] インターフェースによる抽象化（Repository パターン）
- [ ] JSONファイルの読み書き
- [ ] テーブル駆動テスト

## 前提知識

- Go基本構文（変数、関数、構造体、インターフェース）
- コマンドラインの基本操作

## 最終的なディレクトリ構成

```
step1-todo-cli/
├── go.mod
├── cmd/
│   └── todo/
│       └── main.go              # エントリーポイント
└── internal/
    ├── task/
    │   ├── task.go              # ドメインロジック
    │   ├── task_test.go         # テスト
    │   ├── repository.go        # Repository インターフェース
    │   ├── memory_repository.go # インメモリ実装
    │   └── file_repository.go   # ファイル実装
    └── cli/
        ├── handler.go           # CLIハンドラ
        └── handler_test.go      # テスト
```

---

## 実装手順

### Phase 1: プロジェクト初期化

- [ ] プロジェクトディレクトリに移動
  ```bash
  cd step1-todo-cli
  ```

- [ ] go modules を初期化
  ```bash
  go mod init github.com/<your-username>/step1-todo-cli
  ```

- [ ] ディレクトリ構造を作成
  ```bash
  mkdir -p cmd/todo internal/task internal/cli
  ```

---

### Phase 2: ドメインロジック（internal/task/task.go）

#### 2.1 パッケージ宣言とインポート

- [ ] `package task` を宣言
- [ ] 必要なパッケージをインポート
  - `errors` - エラー定義
  - `fmt` - フォーマット
  - `time` - 時刻管理

#### 2.2 センチネルエラーの定義

- [ ] `ErrTaskNotFound` を定義（タスクが見つからない）
- [ ] `ErrEmptyTitle` を定義（タイトルが空）
- [ ] `ErrAlreadyComplete` を定義（すでに完了済み）

```go
var (
    ErrTaskNotFound    = errors.New("task not found")
    ErrEmptyTitle      = errors.New("task title cannot be empty")
    ErrAlreadyComplete = errors.New("task is already completed")
)
```

#### 2.3 Status 型の定義

- [ ] `Status` 型を定義（`string` の型エイリアス）
- [ ] `StatusPending` 定数を定義（`"pending"`）
- [ ] `StatusCompleted` 定数を定義（`"completed"`）

#### 2.4 Task 構造体の定義

- [ ] `Task` 構造体を定義
  - `ID int` - タスクID
  - `Title string` - タイトル
  - `Status Status` - 状態
  - `CreatedAt time.Time` - 作成日時
  - `CompletedAt *time.Time` - 完了日時（nil許容）
- [ ] 各フィールドにJSONタグを追加

#### 2.5 NewTask コンストラクタ

- [ ] `NewTask(id int, title string) (*Task, error)` を実装
- [ ] `title` が空の場合は `ErrEmptyTitle` を返す
- [ ] `Status` を `StatusPending` で初期化
- [ ] `CreatedAt` を `time.Now()` で初期化

#### 2.6 Task メソッド

- [ ] `Complete() error` を実装
  - すでに完了している場合は `ErrAlreadyComplete` をラップして返す
  - `Status` を `StatusCompleted` に変更
  - `CompletedAt` を現在時刻で設定

- [ ] `IsCompleted() bool` を実装
  - `Status == StatusCompleted` を返す

- [ ] `String() string` を実装
  - `[x] 1: タスク名` または `[ ] 1: タスク名` 形式で返す

#### 2.7 TaskService 構造体

- [ ] `TaskService` 構造体を定義
  - `repo Repository` フィールド（後で定義するインターフェース）

- [ ] `NewTaskService(repo Repository) *TaskService` を実装

#### 2.8 TaskService メソッド

- [ ] `Add(title string) (*Task, error)` を実装
  - 既存タスクから最大IDを取得
  - 新しいIDで `NewTask` を呼び出す
  - `repo.Save()` でタスクを保存
  - エラーは `fmt.Errorf` でラップ

- [ ] `List() ([]*Task, error)` を実装
  - `repo.FindAll()` を呼び出す

- [ ] `Complete(id int) error` を実装
  - `repo.FindByID()` でタスクを取得
  - `task.Complete()` を呼び出す
  - `repo.Update()` で更新を保存

- [ ] `Delete(id int) error` を実装
  - `repo.Delete()` を呼び出す

---

### Phase 3: Repository インターフェース（internal/task/repository.go）

- [ ] `Repository` インターフェースを定義
  - `FindAll() ([]*Task, error)`
  - `FindByID(id int) (*Task, error)`
  - `Save(task *Task) error`
  - `Update(task *Task) error`
  - `Delete(id int) error`

- [ ] 各メソッドにドキュメントコメントを追加

---

### Phase 4: インメモリ実装（internal/task/memory_repository.go）

- [ ] `MemoryRepository` 構造体を定義
  - `tasks map[int]*Task` フィールド

- [ ] `NewMemoryRepository() *MemoryRepository` を実装
  - `make(map[int]*Task)` で初期化

- [ ] `FindAll() ([]*Task, error)` を実装
  - map から全タスクをスライスに変換

- [ ] `FindByID(id int) (*Task, error)` を実装
  - 存在チェックし、なければ `ErrTaskNotFound` をラップして返す

- [ ] `Save(task *Task) error` を実装
  - map にタスクを追加

- [ ] `Update(task *Task) error` を実装
  - 存在チェック後、map を更新

- [ ] `Delete(id int) error` を実装
  - 存在チェック後、map から削除

---

### Phase 5: テスト（internal/task/task_test.go）

#### 5.1 テストファイルの準備

- [ ] `package task` を宣言
- [ ] `testing` パッケージをインポート

#### 5.2 NewTask のテスト

- [ ] `TestNewTask` を実装（テーブル駆動テスト）
  - 正常ケース：タスクが正しく作成される
  - 異常ケース：空タイトルで `ErrEmptyTitle`

```go
func TestNewTask(t *testing.T) {
    tests := []struct {
        name    string
        id      int
        title   string
        wantErr error
    }{
        {
            name:    "正常に作成できる",
            id:      1,
            title:   "テストタスク",
            wantErr: nil,
        },
        {
            name:    "空のタイトルはエラー",
            id:      1,
            title:   "",
            wantErr: ErrEmptyTitle,
        },
    }
    // ...テスト実行
}
```

#### 5.3 Task.Complete のテスト

- [ ] `TestTask_Complete` を実装
  - 正常ケース：ステータスが `StatusCompleted` に変更される
  - 異常ケース：すでに完了済みで `ErrAlreadyComplete`

#### 5.4 TaskService のテスト

- [ ] `TestTaskService_Add` を実装
  - `MemoryRepository` を使用
  - タスクが正しく追加されることを確認

- [ ] `TestTaskService_List` を実装

- [ ] `TestTaskService_Complete` を実装

- [ ] `TestTaskService_Delete` を実装

#### 5.5 テスト実行

- [ ] テストを実行して全てパスすることを確認
  ```bash
  go test -v ./internal/task/
  ```

---

### Phase 6: ファイル実装（internal/task/file_repository.go）

#### 6.1 構造体の定義

- [ ] `FileRepository` 構造体を定義
  - `filePath string` フィールド

#### 6.2 コンストラクタ

- [ ] `NewFileRepository(filePath string) (*FileRepository, error)` を実装
  - ファイルが存在しない場合：
    - `os.MkdirAll()` でディレクトリを作成
    - 空のタスクリストで初期化

#### 6.3 FindAll の実装

- [ ] `os.ReadFile()` でファイルを読み込む
- [ ] `json.Unmarshal()` でデコード
- [ ] エラーは `fmt.Errorf` でラップ

#### 6.4 FindByID の実装

- [ ] `FindAll()` を呼び出し
- [ ] ループで該当IDを検索
- [ ] 見つからなければ `ErrTaskNotFound`

#### 6.5 Save の実装

- [ ] `FindAll()` で既存タスクを取得
- [ ] 新しいタスクを追加
- [ ] `saveAll()` で保存

#### 6.6 Update の実装

- [ ] `FindAll()` で既存タスクを取得
- [ ] 該当IDのタスクを更新
- [ ] 見つからなければ `ErrTaskNotFound`
- [ ] `saveAll()` で保存

#### 6.7 Delete の実装

- [ ] `FindAll()` で既存タスクを取得
- [ ] 該当IDのタスクを除外した新しいスライスを作成
- [ ] 見つからなければ `ErrTaskNotFound`
- [ ] `saveAll()` で保存

#### 6.8 saveAll ヘルパー

- [ ] `saveAll(tasks []*Task) error` を実装（非公開）
- [ ] `json.MarshalIndent()` でエンコード（整形出力）
- [ ] `os.WriteFile()` でファイルに書き込み

---

### Phase 7: CLIハンドラ（internal/cli/handler.go）

#### 7.1 構造体の定義

- [ ] `Handler` 構造体を定義
  - `service *task.TaskService`
  - `out io.Writer` - 出力先（テスタビリティのため）

- [ ] `NewHandler(service *task.TaskService, out io.Writer) *Handler` を実装

#### 7.2 Run メソッド

- [ ] `Run(args []string) error` を実装
- [ ] 引数がない場合は `showUsage()` を呼び出す
- [ ] `switch` でコマンドを振り分け
  - `add` → `handleAdd()`
  - `list` → `handleList()`
  - `done` → `handleDone()`
  - `delete` → `handleDelete()`
  - `help` → `showUsage()`
  - その他 → 不明なコマンドメッセージ + `showUsage()`

#### 7.3 handleAdd の実装

- [ ] 引数チェック（タイトルが必要）
- [ ] `service.Add()` を呼び出す
- [ ] `errors.Is()` でエラーを判定
- [ ] 成功時にメッセージを出力

#### 7.4 handleList の実装

- [ ] `service.List()` を呼び出す
- [ ] タスクがない場合は「No tasks found.」
- [ ] ある場合は各タスクを出力

#### 7.5 handleDone の実装

- [ ] 引数チェック（IDが必要）
- [ ] `strconv.Atoi()` でIDを変換
- [ ] `service.Complete()` を呼び出す
- [ ] `errors.Is()` でエラーを判定

#### 7.6 handleDelete の実装

- [ ] 引数チェック（IDが必要）
- [ ] `strconv.Atoi()` でIDを変換
- [ ] `service.Delete()` を呼び出す
- [ ] `errors.Is()` でエラーを判定

#### 7.7 showUsage の実装

- [ ] ヘルプメッセージを出力

---

### Phase 8: エントリーポイント（cmd/todo/main.go）

#### 8.1 main 関数

- [ ] `run()` を呼び出す
- [ ] エラーがあれば `os.Stderr` に出力して `os.Exit(1)`

#### 8.2 run 関数

- [ ] `os.UserHomeDir()` でホームディレクトリを取得
- [ ] `filepath.Join()` でデータファイルパスを構築
  - 例: `~/.todo/tasks.json`
- [ ] `task.NewFileRepository()` でリポジトリを初期化
- [ ] `task.NewTaskService()` でサービスを初期化
- [ ] `cli.NewHandler()` でハンドラを初期化
- [ ] `handler.Run(os.Args[1:])` でコマンドを実行

---

### Phase 9: 動作確認

- [ ] ビルド
  ```bash
  go build -o todo ./cmd/todo
  ```

- [ ] タスク追加
  ```bash
  ./todo add "牛乳を買う"
  # Added: [ ] 1: 牛乳を買う
  ```

- [ ] タスク一覧
  ```bash
  ./todo list
  # Tasks:
  #   [ ] 1: 牛乳を買う
  ```

- [ ] タスク完了
  ```bash
  ./todo done 1
  # Completed task 1
  ```

- [ ] タスク削除
  ```bash
  ./todo delete 1
  # Deleted task 1
  ```

- [ ] ヘルプ
  ```bash
  ./todo help
  ```

---

## 検証方法

```bash
# 全テスト実行
go test -v ./...

# カバレッジ確認
go test -cover ./...

# ビルド確認
go build ./...
```

---

## 参照

完成形のコードは [solutions/step1-todo-cli/](../solutions/step1-todo-cli/) を参照してください。

---

## 次のステップ

STEP 1 が完了したら [STEP 2: Bookshelf API](../step2-bookshelf-api/GUIDE.md) に進んでください。
