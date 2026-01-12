# STEP 3: User Service - ユーザー管理API

## 概要

PostgreSQLでデータを永続化するユーザー管理APIサーバーを作成します。
このSTEPで **Service層** を導入し、ビジネスロジックをハンドラから分離します。

```bash
# 使用例
curl http://localhost:8080/api/v1/users
curl -X POST http://localhost:8080/api/v1/users -d '{"email":"test@example.com","name":"田中太郎"}'
```

## 学習目標

- [ ] PostgreSQL との連携（pgx ライブラリ）
- [ ] Service層の導入（Handler → Service → Repository）
- [ ] 環境変数による設定管理
- [ ] データベースマイグレーション
- [ ] ページネーションの実装
- [ ] トランザクション管理
- [ ] Docker Compose での開発環境構築

## 前提知識

- STEP 1, 2 で学んだ内容
- SQLの基本（SELECT, INSERT, UPDATE, DELETE）
- Docker の基本操作

## 最終的なディレクトリ構成

```
step3-user-service/
├── go.mod
├── Makefile
├── docker-compose.yaml
├── cmd/
│   └── server/
│       └── main.go              # エントリーポイント
├── internal/
│   ├── config/
│   │   └── config.go            # 設定管理
│   ├── model/
│   │   └── user.go              # データモデル
│   ├── repository/
│   │   ├── user.go              # Repository インターフェース
│   │   ├── postgres.go          # PostgreSQL実装
│   │   └── mock.go              # テスト用モック
│   ├── service/
│   │   ├── user.go              # ビジネスロジック
│   │   └── user_test.go         # テスト
│   ├── handler/
│   │   ├── user.go              # HTTPハンドラ
│   │   ├── health.go            # ヘルスチェック
│   │   └── response.go          # レスポンスヘルパー
│   └── middleware/
│       └── middleware.go        # ミドルウェア
└── migrations/
    ├── 000001_create_users_table.up.sql
    └── 000001_create_users_table.down.sql
```

---

## 実装手順

### Phase 1: プロジェクト初期化

- [ ] プロジェクトディレクトリに移動
  ```bash
  cd step3-user-service
  ```

- [ ] go modules を初期化
  ```bash
  go mod init github.com/<your-username>/step3-user-service
  ```

- [ ] ディレクトリ構造を作成
  ```bash
  mkdir -p cmd/server internal/{config,model,repository,service,handler,middleware} migrations
  ```

- [ ] 依存パッケージを追加
  ```bash
  go get github.com/jackc/pgx/v5
  go get github.com/google/uuid
  ```

---

### Phase 2: Docker環境（docker-compose.yaml）

- [ ] `docker-compose.yaml` を作成
  ```yaml
  services:
    db:
      image: postgres:16-alpine
      environment:
        POSTGRES_USER: postgres
        POSTGRES_PASSWORD: postgres
        POSTGRES_DB: userservice
      ports:
        - "5432:5432"
      volumes:
        - postgres_data:/var/lib/postgresql/data

  volumes:
    postgres_data:
  ```

- [ ] PostgreSQLを起動
  ```bash
  docker-compose up -d
  ```

---

### Phase 3: マイグレーション（migrations/）

#### 3.1 UP マイグレーション

- [ ] `000001_create_users_table.up.sql` を作成
  ```sql
  CREATE TABLE IF NOT EXISTS users (
      id UUID PRIMARY KEY,
      email VARCHAR(255) NOT NULL UNIQUE,
      name VARCHAR(255) NOT NULL,
      created_at TIMESTAMP NOT NULL DEFAULT NOW(),
      updated_at TIMESTAMP NOT NULL DEFAULT NOW()
  );

  CREATE INDEX idx_users_email ON users(email);
  ```

#### 3.2 DOWN マイグレーション

- [ ] `000001_create_users_table.down.sql` を作成
  ```sql
  DROP TABLE IF EXISTS users;
  ```

#### 3.3 マイグレーション実行

- [ ] golang-migrate をインストール（必要に応じて）
  ```bash
  go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
  ```

- [ ] マイグレーションを実行
  ```bash
  migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/userservice?sslmode=disable" up
  ```

---

### Phase 4: 設定管理（internal/config/config.go）

#### 4.1 Config 構造体

- [ ] `Config` 構造体を定義
  - `Server ServerConfig` - サーバー設定
  - `Database DatabaseConfig` - DB設定
  - `Log LogConfig` - ログ設定

- [ ] `ServerConfig` 構造体を定義
  - `Port string`
  - `ReadTimeout int`
  - `WriteTimeout int`

- [ ] `DatabaseConfig` 構造体を定義
  - `Host string`
  - `Port string`
  - `User string`
  - `Password string`
  - `DBName string`
  - `SSLMode string`

- [ ] `DSN() string` メソッドを実装
  - PostgreSQL接続文字列を返す

#### 4.2 Load 関数

- [ ] `Load() *Config` を実装
  - 環境変数から設定を読み込む
  - デフォルト値を設定

- [ ] `getEnv(key, defaultValue string) string` ヘルパーを実装

- [ ] `getEnvAsInt(key string, defaultValue int) int` ヘルパーを実装

---

### Phase 5: データモデル（internal/model/user.go）

- [ ] `User` 構造体を定義
  - `ID string`
  - `Email string`
  - `Name string`
  - `CreatedAt time.Time`
  - `UpdatedAt time.Time`

- [ ] `CreateUserRequest` 構造体を定義
  - `Email string`
  - `Name string`

- [ ] `UpdateUserRequest` 構造体を定義
  - `Email string`
  - `Name string`

- [ ] `UserListResponse` 構造体を定義（ページネーション対応）
  - `Users []*User`
  - `Total int`
  - `Page int`
  - `PerPage int`
  - `TotalPages int`

---

### Phase 6: Repository（internal/repository/）

#### 6.1 インターフェース（user.go）

- [ ] センチネルエラーを定義
  - `ErrUserNotFound`
  - `ErrEmailAlreadyExists`

- [ ] `ListOptions` 構造体を定義
  - `Page int`
  - `PerPage int`

- [ ] `UserRepository` インターフェースを定義
  - `FindAll(ctx context.Context, opts ListOptions) ([]*model.User, int, error)`
  - `FindByID(ctx context.Context, id string) (*model.User, error)`
  - `FindByEmail(ctx context.Context, email string) (*model.User, error)`
  - `Create(ctx context.Context, user *model.User) error`
  - `Update(ctx context.Context, user *model.User) error`
  - `Delete(ctx context.Context, id string) error`

#### 6.2 PostgreSQL実装（postgres.go）

- [ ] `PostgresUserRepository` 構造体を定義
  - `pool *pgxpool.Pool`

- [ ] `NewPostgresUserRepository(pool *pgxpool.Pool) *PostgresUserRepository` を実装

- [ ] `FindAll` を実装
  - `COUNT(*)` で総件数を取得
  - `LIMIT $1 OFFSET $2` でページネーション
  - `rows.Next()` でループ、`rows.Scan()` でマッピング

- [ ] `FindByID` を実装
  - `pgx.ErrNoRows` をチェックして `ErrUserNotFound` を返す

- [ ] `FindByEmail` を実装

- [ ] `Create` を実装
  - `uuid.New().String()` でID生成
  - `pgconn.PgError` で制約違反をチェック（コード "23505"）
  - `ErrEmailAlreadyExists` を返す

- [ ] `Update` を実装
  - `RowsAffected()` で更新件数をチェック

- [ ] `Delete` を実装
  - `RowsAffected()` で削除件数をチェック

#### 6.3 モック実装（mock.go）

- [ ] `MockUserRepository` 構造体を定義
  - 各メソッドのモック関数フィールド

- [ ] 各メソッドを実装
  - モック関数が設定されていれば呼び出す
  - なければデフォルト動作

---

### Phase 7: Service層（internal/service/user.go）

**重要**: Service層はビジネスロジックを担当します。
Handler → Service → Repository の流れを意識してください。

#### 7.1 エラー定義

- [ ] `ErrInvalidEmail` を定義
- [ ] `ErrEmptyName` を定義
- [ ] `emailRegex` 正規表現を定義

#### 7.2 UserService 構造体

- [ ] `UserService` 構造体を定義
  - `repo repository.UserRepository`

- [ ] `NewUserService(repo repository.UserRepository) *UserService` を実装

#### 7.3 List メソッド

- [ ] `List(ctx context.Context, page, perPage int) (*model.UserListResponse, error)` を実装
  - ページ番号のデフォルト値設定（1以上）
  - perPage のデフォルト値設定（1〜100の範囲）
  - 総ページ数の計算
  - `UserListResponse` を返す

#### 7.4 Get メソッド

- [ ] `Get(ctx context.Context, id string) (*model.User, error)` を実装

#### 7.5 Create メソッド

- [ ] `Create(ctx context.Context, req *model.CreateUserRequest) (*model.User, error)` を実装
  - `validateCreate()` でバリデーション
  - `strings.TrimSpace()` で空白を除去
  - Repository で保存

#### 7.6 Update メソッド

- [ ] `Update(ctx context.Context, id string, req *model.UpdateUserRequest) (*model.User, error)` を実装
  - バリデーション
  - 既存ユーザーを取得
  - フィールドを更新
  - Repository で更新

#### 7.7 Delete メソッド

- [ ] `Delete(ctx context.Context, id string) error` を実装

#### 7.8 バリデーションメソッド

- [ ] `validateCreate(req *model.CreateUserRequest) error` を実装
  - 名前が空ならエラー
  - メールが正規表現にマッチしなければエラー

- [ ] `validateUpdate(req *model.UpdateUserRequest) error` を実装

---

### Phase 8: Handler（internal/handler/user.go）

#### 8.1 構造体

- [ ] `UserHandler` 構造体を定義
  - `service *service.UserService` (Repository ではなく Service)

- [ ] `NewUserHandler(service *service.UserService) *UserHandler` を実装

#### 8.2 ルート登録

- [ ] `RegisterRoutes(mux *http.ServeMux)` を実装
  ```go
  mux.HandleFunc("GET /api/v1/users", h.List)
  mux.HandleFunc("GET /api/v1/users/{id}", h.Get)
  mux.HandleFunc("POST /api/v1/users", h.Create)
  mux.HandleFunc("PUT /api/v1/users/{id}", h.Update)
  mux.HandleFunc("DELETE /api/v1/users/{id}", h.Delete)
  ```

#### 8.3 List ハンドラ

- [ ] クエリパラメータから `page`, `per_page` を取得
  ```go
  page, _ := strconv.Atoi(r.URL.Query().Get("page"))
  perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
  ```
- [ ] `service.List()` を呼び出す

#### 8.4 Get ハンドラ

- [ ] パスパラメータから `id` を取得
- [ ] `service.Get()` を呼び出す
- [ ] `errors.Is()` で `ErrUserNotFound` をチェック

#### 8.5 Create ハンドラ

- [ ] リクエストボディをデコード
- [ ] `service.Create()` を呼び出す
- [ ] バリデーションエラーを適切に処理
- [ ] 成功時は 201 Created

#### 8.6 Update/Delete ハンドラ

- [ ] 同様に実装

---

### Phase 9: エントリーポイント（cmd/server/main.go）

- [ ] `config.Load()` で設定を読み込む

- [ ] ロガーを初期化

- [ ] PostgreSQL接続プールを作成
  ```go
  pool, err := pgxpool.New(ctx, cfg.Database.DSN())
  if err != nil {
      return fmt.Errorf("failed to connect to database: %w", err)
  }
  defer pool.Close()
  ```

- [ ] 接続確認
  ```go
  if err := pool.Ping(ctx); err != nil {
      return fmt.Errorf("failed to ping database: %w", err)
  }
  ```

- [ ] Repository → Service → Handler の順で初期化
  ```go
  userRepo := repository.NewPostgresUserRepository(pool)
  userService := service.NewUserService(userRepo)
  userHandler := handler.NewUserHandler(userService)
  ```

- [ ] ルーター・ミドルウェア・サーバーを設定

- [ ] グレースフルシャットダウンを実装

---

### Phase 10: テスト（internal/service/user_test.go）

- [ ] `MockUserRepository` を使用してテストを作成

- [ ] `TestUserService_List` を実装
  - ページネーションのデフォルト値
  - 総ページ数の計算

- [ ] `TestUserService_Create` を実装
  - 正常ケース
  - バリデーションエラー（空の名前）
  - バリデーションエラー（無効なメール）

- [ ] テスト実行
  ```bash
  go test -v ./internal/service/
  ```

---

### Phase 11: Makefile

- [ ] `Makefile` を作成
  ```makefile
  .PHONY: run test migrate-up migrate-down

  run:
      go run ./cmd/server

  test:
      go test -v ./...

  migrate-up:
      migrate -path migrations -database "$(DB_URL)" up

  migrate-down:
      migrate -path migrations -database "$(DB_URL)" down
  ```

---

### Phase 12: 動作確認

- [ ] Docker で PostgreSQL を起動
  ```bash
  docker-compose up -d
  ```

- [ ] マイグレーションを実行
  ```bash
  make migrate-up
  ```

- [ ] サーバーを起動
  ```bash
  go run ./cmd/server
  ```

- [ ] ユーザー作成
  ```bash
  curl -X POST http://localhost:8080/api/v1/users \
    -H "Content-Type: application/json" \
    -d '{"email":"test@example.com","name":"田中太郎"}'
  ```

- [ ] ユーザー一覧（ページネーション）
  ```bash
  curl "http://localhost:8080/api/v1/users?page=1&per_page=10"
  ```

- [ ] 存在しないユーザー取得
  ```bash
  curl http://localhost:8080/api/v1/users/nonexistent
  # 404 Not Found
  ```

---

## アーキテクチャの変化

```
STEP 2まで:
┌─────────┐     ┌────────────┐
│ Handler │ ──→ │ Repository │
└─────────┘     └────────────┘

STEP 3から:
┌─────────┐     ┌─────────┐     ┌────────────┐
│ Handler │ ──→ │ Service │ ──→ │ Repository │
└─────────┘     └─────────┘     └────────────┘

責任分離:
- Handler: HTTPリクエスト/レスポンスの処理
- Service: ビジネスロジック、バリデーション
- Repository: データ永続化
```

---

## 検証方法

```bash
# テスト実行
go test -v ./...

# カバレッジ確認
go test -cover ./...

# ビルド確認
go build ./...

# サーバー起動
docker-compose up -d
go run ./cmd/server
```

---

## 参照

完成形のコードは [solutions/step3-user-service/](../solutions/step3-user-service/) を参照してください。

---

## 次のステップ

STEP 3 が完了したら [STEP 4: Secure Notes API](../step4-secure-notes-api/GUIDE.md) に進んでください。
