# STEP 4: Secure Notes API - 認証付きノート管理API

## 概要

JWT認証とワーカープールによる非同期処理を実装したノート管理APIを作成します。

```bash
# 使用例
# ユーザー登録
curl -X POST http://localhost:8080/api/v1/auth/register \
  -d '{"email":"test@example.com","password":"password123","name":"田中太郎"}'

# ログイン
curl -X POST http://localhost:8080/api/v1/auth/login \
  -d '{"email":"test@example.com","password":"password123"}'

# ノート作成（認証必須）
curl -X POST http://localhost:8080/api/v1/notes \
  -H "Authorization: Bearer <access_token>" \
  -d '{"title":"メモ","content":"内容"}'
```

## 学習目標

- [ ] JWT（JSON Web Token）認証
- [ ] bcrypt によるパスワードハッシュ化
- [ ] 認証ミドルウェアの実装
- [ ] goroutine と channel
- [ ] sync.WaitGroup
- [ ] ワーカープール（非同期ジョブ処理）
- [ ] context によるキャンセル

## 前提知識

- STEP 1〜3 で学んだ内容
- 認証の基本概念（トークン、セッション）

## 最終的なディレクトリ構成

```
step4-secure-notes-api/
├── go.mod
├── Makefile
├── docker-compose.yaml
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── auth/
│   │   ├── jwt.go               # JWT管理
│   │   ├── password.go          # パスワードハッシュ
│   │   └── middleware.go        # 認証ミドルウェア
│   ├── model/
│   │   ├── user.go
│   │   ├── note.go
│   │   └── job.go
│   ├── repository/
│   │   ├── user.go
│   │   ├── note.go
│   │   ├── job.go
│   │   ├── postgres.go
│   │   └── mock.go
│   ├── service/
│   │   ├── auth.go              # 認証サービス
│   │   ├── auth_test.go
│   │   ├── note.go
│   │   ├── note_test.go
│   │   └── export.go            # エクスポートサービス
│   ├── handler/
│   │   ├── auth.go
│   │   ├── note.go
│   │   └── job.go
│   └── worker/
│       ├── pool.go              # ワーカープール
│       └── job.go               # ジョブ定義
└── migrations/
```

---

## 実装手順

### Phase 1: プロジェクト初期化

- [ ] go modules を初期化
- [ ] ディレクトリ構造を作成
- [ ] 依存パッケージを追加
  ```bash
  go get github.com/golang-jwt/jwt/v5
  go get golang.org/x/crypto/bcrypt
  ```

---

### Phase 2: Model（internal/model/）

#### 2.1 User モデル

- [ ] `User` 構造体を定義
  - `ID string`
  - `Email string`
  - `PasswordHash string` - ハッシュ化されたパスワード
  - `Name string`
  - `CreatedAt time.Time`

- [ ] `RegisterRequest` 構造体を定義
  - `Email string`
  - `Password string`
  - `Name string`

- [ ] `LoginRequest` 構造体を定義
  - `Email string`
  - `Password string`

- [ ] `TokenResponse` 構造体を定義
  - `AccessToken string`
  - `RefreshToken string`
  - `ExpiresIn int`

#### 2.2 Note モデル

- [ ] `Note` 構造体を定義
  - `ID string`
  - `UserID string` - 所有者
  - `Title string`
  - `Content string`
  - `CreatedAt time.Time`
  - `UpdatedAt time.Time`

#### 2.3 Job モデル

- [ ] `JobStatus` 型を定義（pending, running, completed, failed）

- [ ] `Job` 構造体を定義
  - `ID string`
  - `UserID string`
  - `Type string`
  - `Status JobStatus`
  - `Result string`
  - `CreatedAt time.Time`
  - `CompletedAt *time.Time`

---

### Phase 3: パスワードハッシュ（internal/auth/password.go）

- [ ] `PasswordHasher` 構造体を定義
  - `cost int` - bcrypt のコスト

- [ ] `NewPasswordHasher(cost int) *PasswordHasher` を実装

- [ ] `Hash(password string) (string, error)` を実装
  ```go
  hashed, err := bcrypt.GenerateFromPassword([]byte(password), h.cost)
  if err != nil {
      return "", err
  }
  return string(hashed), nil
  ```

- [ ] `Compare(hashedPassword, password string) error` を実装
  ```go
  return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
  ```

---

### Phase 4: JWT管理（internal/auth/jwt.go）

#### 4.1 定義

- [ ] エラー定義
  - `ErrInvalidToken`
  - `ErrExpiredToken`

- [ ] `TokenType` 型を定義
  - `TokenTypeAccess`
  - `TokenTypeRefresh`

- [ ] `Claims` 構造体を定義
  - `UserID string`
  - `Email string`
  - `TokenType TokenType`
  - `jwt.RegisteredClaims` を埋め込み

#### 4.2 JWTManager

- [ ] `JWTManager` 構造体を定義
  - `secretKey []byte`
  - `accessTokenTTL time.Duration`
  - `refreshTokenTTL time.Duration`

- [ ] `NewJWTManager(secretKey string, accessTTL, refreshTTL time.Duration) *JWTManager` を実装

#### 4.3 トークン生成

- [ ] `GenerateAccessToken(userID, email string) (string, error)` を実装

- [ ] `GenerateRefreshToken(userID, email string) (string, error)` を実装

- [ ] `generateToken(userID, email string, tokenType TokenType, ttl time.Duration) (string, error)` を実装
  ```go
  claims := &Claims{
      UserID:    userID,
      Email:     email,
      TokenType: tokenType,
      RegisteredClaims: jwt.RegisteredClaims{
          ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
          IssuedAt:  jwt.NewNumericDate(time.Now()),
      },
  }
  token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
  return token.SignedString(m.secretKey)
  ```

#### 4.4 トークン検証

- [ ] `ValidateToken(tokenString string) (*Claims, error)` を実装
  - `jwt.ParseWithClaims()` でパース
  - 署名方式を検証（HMAC）
  - 有効期限切れエラーを区別

- [ ] `ValidateAccessToken(tokenString string) (*Claims, error)` を実装
  - `TokenType` が `TokenTypeAccess` であることを確認

- [ ] `ValidateRefreshToken(tokenString string) (*Claims, error)` を実装

---

### Phase 5: 認証ミドルウェア（internal/auth/middleware.go）

- [ ] `AuthMiddleware` 構造体を定義
  - `jwtManager *JWTManager`

- [ ] `NewAuthMiddleware(jwtManager *JWTManager) *AuthMiddleware` を実装

- [ ] `Authenticate(next http.Handler) http.Handler` を実装
  - `Authorization` ヘッダーから `Bearer` トークンを取得
  - トークンを検証
  - `context.WithValue()` でユーザーIDをコンテキストに設定
  - 認証失敗時は 401 Unauthorized

- [ ] コンテキストキー型を定義
  ```go
  type contextKey string
  const userIDKey contextKey = "userID"
  ```

- [ ] `GetUserIDFromContext(ctx context.Context) string` ヘルパーを実装

---

### Phase 6: Repository（internal/repository/）

#### 6.1 UserRepository

- [ ] インターフェースを定義
  - `FindByID(ctx, id) (*model.User, error)`
  - `FindByEmail(ctx, email) (*model.User, error)`
  - `Create(ctx, user *model.User) error`

- [ ] PostgreSQL実装

#### 6.2 NoteRepository

- [ ] インターフェースを定義
  - `FindByUserID(ctx, userID) ([]*model.Note, error)` - ユーザーのノート一覧
  - `FindByID(ctx, id) (*model.Note, error)`
  - `Create(ctx, note *model.Note) error`
  - `Update(ctx, note *model.Note) error`
  - `Delete(ctx, id string) error`

#### 6.3 JobRepository

- [ ] インターフェースを定義
  - `Create(ctx, job *model.Job) error`
  - `Update(ctx, job *model.Job) error`
  - `FindByID(ctx, id) (*model.Job, error)`
  - `FindByUserID(ctx, userID) ([]*model.Job, error)`

---

### Phase 7: Service（internal/service/）

#### 7.1 AuthService

- [ ] `AuthService` 構造体を定義
  - `userRepo repository.UserRepository`
  - `jwtManager *auth.JWTManager`
  - `passwordHasher *auth.PasswordHasher`

- [ ] `Register(ctx, req *model.RegisterRequest) (*model.User, error)` を実装
  - メール重複チェック
  - パスワードをハッシュ化
  - ユーザーを作成

- [ ] `Login(ctx, req *model.LoginRequest) (*model.TokenResponse, error)` を実装
  - メールでユーザーを検索
  - パスワードを検証
  - アクセストークンとリフレッシュトークンを生成

- [ ] `RefreshToken(ctx, refreshToken string) (*model.TokenResponse, error)` を実装
  - リフレッシュトークンを検証
  - 新しいトークンペアを生成

#### 7.2 NoteService

- [ ] `NoteService` 構造体を定義

- [ ] `List(ctx, userID string) ([]*model.Note, error)` を実装
  - **重要**: ユーザーIDで絞り込む（他人のノートは見れない）

- [ ] `Get(ctx, userID, noteID string) (*model.Note, error)` を実装
  - 所有者チェック

- [ ] `Create(ctx, userID string, req *model.CreateNoteRequest) (*model.Note, error)` を実装

- [ ] `Update(ctx, userID, noteID string, req *model.UpdateNoteRequest) (*model.Note, error)` を実装
  - 所有者チェック

- [ ] `Delete(ctx, userID, noteID string) error` を実装
  - 所有者チェック

#### 7.3 ExportService

- [ ] `ExportService` 構造体を定義
  - `noteRepo repository.NoteRepository`
  - `jobRepo repository.JobRepository`
  - `pool *worker.Pool`

- [ ] `StartExport(ctx, userID string) (*model.Job, error)` を実装
  - ジョブを作成（pending）
  - ワーカープールにジョブを投入
  - ジョブを返す

---

### Phase 8: ワーカープール（internal/worker/）

#### 8.1 Job インターフェース

- [ ] `Job` インターフェースを定義
  ```go
  type Job interface {
      Execute(ctx context.Context) error
  }
  ```

#### 8.2 Pool 構造体

- [ ] `Pool` 構造体を定義
  - `poolSize int` - ワーカー数
  - `queueSize int` - ジョブキューサイズ
  - `jobs chan Job` - ジョブチャネル
  - `wg sync.WaitGroup` - 完了待機
  - `ctx context.Context` - キャンセル用コンテキスト
  - `cancel context.CancelFunc`
  - `logger *slog.Logger`

- [ ] `NewPool(poolSize, queueSize int, logger *slog.Logger) *Pool` を実装
  ```go
  ctx, cancel := context.WithCancel(context.Background())
  return &Pool{
      poolSize:  poolSize,
      queueSize: queueSize,
      jobs:      make(chan Job, queueSize),
      ctx:       ctx,
      cancel:    cancel,
      logger:    logger,
  }
  ```

#### 8.3 Start メソッド

- [ ] `Start()` を実装
  - `poolSize` 個のワーカー goroutine を起動
  ```go
  for i := 0; i < p.poolSize; i++ {
      p.wg.Add(1)
      go p.worker(i)
  }
  ```

#### 8.4 worker メソッド

- [ ] `worker(id int)` を実装
  ```go
  defer p.wg.Done()
  for {
      select {
      case job, ok := <-p.jobs:
          if !ok {
              return // チャネルがクローズされた
          }
          p.processJob(id, job)
      case <-p.ctx.Done():
          // 残りのジョブを処理
          for job := range p.jobs {
              p.processJob(id, job)
          }
          return
      }
  }
  ```

#### 8.5 Submit メソッド

- [ ] `Submit(job Job)` を実装
  - ジョブをチャネルに送信
  - `select` でコンテキストキャンセルをチェック

- [ ] `TrySubmit(job Job) bool` を実装
  - キューがいっぱいなら false を返す（`default` ケース）

#### 8.6 Stop メソッド

- [ ] `Stop()` を実装
  - `cancel()` を呼び出し
  - `close(p.jobs)` でチャネルをクローズ
  - `p.wg.Wait()` でワーカーの完了を待機

---

### Phase 9: Handler（internal/handler/）

#### 9.1 AuthHandler

- [ ] `RegisterRoutes()` を実装
  ```go
  mux.HandleFunc("POST /api/v1/auth/register", h.Register)
  mux.HandleFunc("POST /api/v1/auth/login", h.Login)
  mux.HandleFunc("POST /api/v1/auth/refresh", h.Refresh)
  ```

- [ ] `Register`, `Login`, `Refresh` ハンドラを実装

#### 9.2 NoteHandler

- [ ] `RegisterRoutes()` を実装
  - **認証が必要なルート**
  ```go
  mux.Handle("GET /api/v1/notes", authMiddleware.Authenticate(http.HandlerFunc(h.List)))
  mux.Handle("GET /api/v1/notes/{id}", authMiddleware.Authenticate(http.HandlerFunc(h.Get)))
  mux.Handle("POST /api/v1/notes", authMiddleware.Authenticate(http.HandlerFunc(h.Create)))
  // ...
  ```

- [ ] 各ハンドラで `auth.GetUserIDFromContext(r.Context())` を使用

#### 9.3 JobHandler

- [ ] エクスポートジョブの開始
- [ ] ジョブステータスの取得

---

### Phase 10: main.go

- [ ] 依存関係の初期化
  ```go
  passwordHasher := auth.NewPasswordHasher(bcrypt.DefaultCost)
  jwtManager := auth.NewJWTManager(
      cfg.JWT.SecretKey,
      time.Duration(cfg.JWT.AccessTokenTTL)*time.Minute,
      time.Duration(cfg.JWT.RefreshTokenTTL)*time.Hour,
  )
  authMiddleware := auth.NewAuthMiddleware(jwtManager)
  ```

- [ ] ワーカープールの初期化と開始
  ```go
  pool := worker.NewPool(3, 100, logger)
  pool.Start()
  defer pool.Stop()
  ```

- [ ] グレースフルシャットダウンでワーカープールも停止

---

### Phase 11: マイグレーション

- [ ] `000001_create_users_table.up.sql`
  ```sql
  CREATE TABLE users (
      id UUID PRIMARY KEY,
      email VARCHAR(255) NOT NULL UNIQUE,
      password_hash VARCHAR(255) NOT NULL,
      name VARCHAR(255) NOT NULL,
      created_at TIMESTAMP NOT NULL DEFAULT NOW()
  );
  ```

- [ ] `000002_create_notes_table.up.sql`
  ```sql
  CREATE TABLE notes (
      id UUID PRIMARY KEY,
      user_id UUID NOT NULL REFERENCES users(id),
      title VARCHAR(255) NOT NULL,
      content TEXT,
      created_at TIMESTAMP NOT NULL DEFAULT NOW(),
      updated_at TIMESTAMP NOT NULL DEFAULT NOW()
  );
  CREATE INDEX idx_notes_user_id ON notes(user_id);
  ```

- [ ] `000003_create_jobs_table.up.sql`

---

### Phase 12: テスト

- [ ] `TestAuthService_Register` を実装
  - 正常登録
  - メール重複エラー

- [ ] `TestAuthService_Login` を実装
  - 正常ログイン
  - 不正なパスワード

- [ ] `TestNoteService_Get` を実装
  - 所有者のみアクセス可能

---

### Phase 13: 動作確認

- [ ] ユーザー登録
  ```bash
  curl -X POST http://localhost:8080/api/v1/auth/register \
    -H "Content-Type: application/json" \
    -d '{"email":"test@example.com","password":"password123","name":"田中太郎"}'
  ```

- [ ] ログイン
  ```bash
  curl -X POST http://localhost:8080/api/v1/auth/login \
    -H "Content-Type: application/json" \
    -d '{"email":"test@example.com","password":"password123"}'
  # access_token を取得
  ```

- [ ] ノート作成（認証あり）
  ```bash
  curl -X POST http://localhost:8080/api/v1/notes \
    -H "Authorization: Bearer <access_token>" \
    -H "Content-Type: application/json" \
    -d '{"title":"初めてのメモ","content":"これはテストです"}'
  ```

- [ ] 認証なしでアクセス（401エラー）
  ```bash
  curl http://localhost:8080/api/v1/notes
  # {"error":"authorization header required"}
  ```

---

## 並行処理の図解

```
Main goroutine
     │
     ├─── worker.Pool.Start()
     │         │
     │         ├─── worker #0 (goroutine)
     │         │         │
     │         │         └─── for { select { case job := <-jobs: ... } }
     │         │
     │         ├─── worker #1 (goroutine)
     │         │
     │         └─── worker #2 (goroutine)
     │
     ├─── HTTP Server
     │         │
     │         └─── POST /api/v1/jobs/export
     │                   │
     │                   └─── pool.Submit(exportJob)
     │                              │
     │                              └─── jobs channel ──→ worker が処理
     │
     └─── Signal Handler (SIGINT/SIGTERM)
               │
               └─── pool.Stop()
                        │
                        ├─── cancel() ← context をキャンセル
                        ├─── close(jobs) ← チャネルをクローズ
                        └─── wg.Wait() ← 全ワーカーの完了を待機
```

---

## 検証方法

```bash
# テスト実行
go test -v ./...

# ビルド確認
go build ./...

# サーバー起動
docker-compose up -d
go run ./cmd/server
```

---

## 参照

完成形のコードは [solutions/step4-secure-notes-api/](../solutions/step4-secure-notes-api/) を参照してください。

---

## 次のステップ

STEP 4 が完了したら [STEP 5: EC Backend](../step5-ec-backend/GUIDE.md) に進んでください。
