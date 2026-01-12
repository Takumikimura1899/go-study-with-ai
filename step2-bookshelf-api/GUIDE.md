# STEP 2: Bookshelf API - 書籍管理REST API

## 概要

インメモリストレージを使用するRESTful APIサーバーを作成します。

```bash
# 使用例
curl http://localhost:8080/api/v1/books
curl -X POST http://localhost:8080/api/v1/books -d '{"title":"Go入門","author":"山田太郎"}'
```

## 学習目標

- [ ] `net/http` パッケージでのHTTPサーバー実装
- [ ] Go 1.22+ の新しい `ServeMux` パターン（メソッド + パス）
- [ ] RESTful API設計（CRUD操作）
- [ ] ミドルウェアパターン（Logging, Recovery, CORS）
- [ ] HTTPリクエスト/レスポンスの処理
- [ ] グレースフルシャットダウン
- [ ] `log/slog` による構造化ログ

## 前提知識

- STEP 1 で学んだ内容（パッケージ設計、インターフェース、テスト）
- HTTP の基本概念（メソッド、ステータスコード）

## 最終的なディレクトリ構成

```
step2-bookshelf-api/
├── go.mod
├── cmd/
│   └── server/
│       └── main.go              # エントリーポイント
└── internal/
    ├── model/
    │   └── book.go              # データモデル、DTO
    ├── repository/
    │   ├── book.go              # Repository インターフェース
    │   └── memory.go            # インメモリ実装
    ├── validator/
    │   └── book.go              # バリデーション
    ├── handler/
    │   ├── book.go              # 書籍ハンドラ
    │   ├── book_test.go         # テスト
    │   ├── health.go            # ヘルスチェック
    │   └── response.go          # レスポンスヘルパー
    └── middleware/
        ├── chain.go             # ミドルウェアチェーン
        ├── logging.go           # ロギング
        ├── recovery.go          # パニック復旧
        └── cors.go              # CORS設定
```

---

## 実装手順

### Phase 1: プロジェクト初期化

- [ ] プロジェクトディレクトリに移動
  ```bash
  cd step2-bookshelf-api
  ```

- [ ] go modules を初期化
  ```bash
  go mod init github.com/<your-username>/step2-bookshelf-api
  ```

- [ ] ディレクトリ構造を作成
  ```bash
  mkdir -p cmd/server internal/{model,repository,validator,handler,middleware}
  ```

---

### Phase 2: データモデル（internal/model/book.go）

#### 2.1 Book 構造体

- [ ] `Book` 構造体を定義
  - `ID string` - 書籍ID
  - `Title string` - タイトル
  - `Author string` - 著者
  - `ISBN string` - ISBN（オプション）
  - `Publisher string` - 出版社（オプション）
  - `Year int` - 出版年（オプション）
  - `CreatedAt time.Time` - 作成日時
  - `UpdatedAt time.Time` - 更新日時

- [ ] 各フィールドにJSONタグを追加
  - オプションフィールドには `omitempty` を追加

#### 2.2 リクエストDTO

- [ ] `CreateBookRequest` 構造体を定義
  - `Title`, `Author` は必須
  - `ISBN`, `Publisher`, `Year` はオプション

- [ ] `UpdateBookRequest` 構造体を定義
  - 同様のフィールド

---

### Phase 3: Repository（internal/repository/）

#### 3.1 インターフェース（book.go）

- [ ] `ErrBookNotFound` センチネルエラーを定義

- [ ] `BookRepository` インターフェースを定義
  - `FindAll(ctx context.Context) ([]*model.Book, error)`
  - `FindByID(ctx context.Context, id string) (*model.Book, error)`
  - `Create(ctx context.Context, book *model.Book) error`
  - `Update(ctx context.Context, book *model.Book) error`
  - `Delete(ctx context.Context, id string) error`

#### 3.2 インメモリ実装（memory.go）

- [ ] `MemoryBookRepository` 構造体を定義
  - `books map[string]*model.Book`
  - `mu sync.RWMutex` - 同時アクセス制御

- [ ] `NewMemoryBookRepository() *MemoryBookRepository` を実装

- [ ] `FindAll` を実装
  - `mu.RLock()` / `mu.RUnlock()` で読み取りロック
  - map から全書籍をスライスに変換

- [ ] `FindByID` を実装
  - 存在チェック、なければ `ErrBookNotFound`

- [ ] `Create` を実装
  - `uuid.New().String()` でID生成（`github.com/google/uuid`）
  - `CreatedAt`, `UpdatedAt` を設定
  - `mu.Lock()` で書き込みロック

- [ ] `Update` を実装
  - 存在チェック
  - `UpdatedAt` を更新

- [ ] `Delete` を実装
  - 存在チェック
  - map から削除

---

### Phase 4: バリデーション（internal/validator/book.go）

#### 4.1 ValidationErrors 型

- [ ] `ValidationError` 構造体を定義
  - `Field string` - フィールド名
  - `Message string` - エラーメッセージ

- [ ] `ValidationErrors` 型を定義（`[]ValidationError` のエイリアス）

- [ ] `Error() string` メソッドを実装（`error` インターフェース）

#### 4.2 BookValidator

- [ ] `BookValidator` 構造体を定義

- [ ] `NewBookValidator() *BookValidator` を実装

- [ ] `ValidateCreate(req *model.CreateBookRequest) error` を実装
  - `Title` が空ならエラー追加
  - `Author` が空ならエラー追加
  - エラーがあれば `ValidationErrors` を返す

- [ ] `ValidateUpdate(req *model.UpdateBookRequest) error` を実装
  - 同様のバリデーション

---

### Phase 5: ミドルウェア（internal/middleware/）

#### 5.1 チェーン（chain.go）

- [ ] `Middleware` 型を定義
  ```go
  type Middleware func(http.Handler) http.Handler
  ```

- [ ] `Chain(middlewares ...Middleware) Middleware` を実装
  - 複数のミドルウェアを連結
  - 逆順でラップ（最初が最外側）

#### 5.2 ロギング（logging.go）

- [ ] `responseWriter` 構造体を定義
  - `http.ResponseWriter` を埋め込み
  - `statusCode int` フィールド

- [ ] `newResponseWriter(w http.ResponseWriter) *responseWriter` を実装

- [ ] `WriteHeader(code int)` メソッドをオーバーライド
  - `statusCode` を記録
  - 元の `WriteHeader` を呼び出す

- [ ] `Logging(logger *slog.Logger) Middleware` を実装
  - リクエスト開始時刻を記録
  - レスポンスライターをラップ
  - 次のハンドラを実行
  - メソッド、パス、ステータス、処理時間をログ出力

#### 5.3 リカバリー（recovery.go）

- [ ] `Recovery(logger *slog.Logger) Middleware` を実装
  - `defer recover()` でパニックをキャッチ
  - エラーログを出力
  - 500 Internal Server Error を返す

#### 5.4 CORS（cors.go）

- [ ] `CORSConfig` 構造体を定義
  - `AllowOrigins []string`
  - `AllowMethods []string`
  - `AllowHeaders []string`

- [ ] `DefaultCORSConfig() *CORSConfig` を実装
  - デフォルト値を返す

- [ ] `CORS(config *CORSConfig) Middleware` を実装
  - プリフライトリクエスト（OPTIONS）を処理
  - CORSヘッダーを設定

---

### Phase 6: レスポンスヘルパー（internal/handler/response.go）

- [ ] `respondJSON(w http.ResponseWriter, status int, data any)` を実装
  - `Content-Type: application/json` を設定
  - ステータスコードを設定
  - データをJSONエンコードして書き込み

- [ ] `ErrorResponse` 構造体を定義
  - `Error string` - エラーメッセージ
  - `Details any` - 詳細（バリデーションエラー等）

- [ ] `respondError(w http.ResponseWriter, status int, message string, details any)` を実装
  - `ErrorResponse` を作成
  - `respondJSON` を呼び出す

---

### Phase 7: 書籍ハンドラ（internal/handler/book.go）

#### 7.1 構造体とコンストラクタ

- [ ] `BookHandler` 構造体を定義
  - `repo repository.BookRepository`
  - `validator *validator.BookValidator`

- [ ] `NewBookHandler(repo, validator) *BookHandler` を実装

#### 7.2 ルート登録

- [ ] `RegisterRoutes(mux *http.ServeMux)` を実装
  - Go 1.22+ の新しいパターンを使用
  ```go
  mux.HandleFunc("GET /api/v1/books", h.List)
  mux.HandleFunc("GET /api/v1/books/{id}", h.Get)
  mux.HandleFunc("POST /api/v1/books", h.Create)
  mux.HandleFunc("PUT /api/v1/books/{id}", h.Update)
  mux.HandleFunc("DELETE /api/v1/books/{id}", h.Delete)
  ```

#### 7.3 List ハンドラ

- [ ] `List(w http.ResponseWriter, r *http.Request)` を実装
  - `repo.FindAll()` を呼び出す
  - エラー時は 500 を返す
  - 成功時は書籍リストを返す

#### 7.4 Get ハンドラ

- [ ] `Get(w http.ResponseWriter, r *http.Request)` を実装
  - `r.PathValue("id")` でパスパラメータを取得
  - `repo.FindByID()` を呼び出す
  - `ErrBookNotFound` なら 404 を返す

#### 7.5 Create ハンドラ

- [ ] `Create(w http.ResponseWriter, r *http.Request)` を実装
  - `json.NewDecoder(r.Body).Decode()` でリクエストをパース
  - バリデーションを実行
  - `errors.As()` で `ValidationErrors` を判定
  - `repo.Create()` を呼び出す
  - 成功時は 201 Created を返す

#### 7.6 Update ハンドラ

- [ ] `Update(w http.ResponseWriter, r *http.Request)` を実装
  - パスパラメータでIDを取得
  - 既存の書籍を取得
  - リクエストをパース、バリデーション
  - フィールドを更新
  - `repo.Update()` を呼び出す

#### 7.7 Delete ハンドラ

- [ ] `Delete(w http.ResponseWriter, r *http.Request)` を実装
  - パスパラメータでIDを取得
  - `repo.Delete()` を呼び出す
  - 成功時は 204 No Content を返す

---

### Phase 8: ヘルスチェック（internal/handler/health.go）

- [ ] `HealthHandler` 構造体を定義

- [ ] `NewHealthHandler() *HealthHandler` を実装

- [ ] `RegisterRoutes(mux *http.ServeMux)` を実装
  ```go
  mux.HandleFunc("GET /health", h.Health)
  ```

- [ ] `Health(w http.ResponseWriter, r *http.Request)` を実装
  - `{"status": "ok"}` を返す

---

### Phase 9: エントリーポイント（cmd/server/main.go）

#### 9.1 main 関数

- [ ] `run()` を呼び出す
- [ ] エラー時は `os.Stderr` に出力して `os.Exit(1)`

#### 9.2 run 関数

- [ ] ロガーを初期化
  ```go
  logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
      Level: slog.LevelInfo,
  }))
  ```

- [ ] 依存関係を初期化
  - `repository.NewMemoryBookRepository()`
  - `validator.NewBookValidator()`

- [ ] ルーターを作成
  ```go
  mux := http.NewServeMux()
  ```

- [ ] ハンドラを登録
  - `BookHandler.RegisterRoutes(mux)`
  - `HealthHandler.RegisterRoutes(mux)`

- [ ] ミドルウェアを適用
  ```go
  chain := middleware.Chain(
      middleware.Recovery(logger),
      middleware.Logging(logger),
      middleware.CORS(middleware.DefaultCORSConfig()),
  )
  ```

- [ ] サーバーを作成
  ```go
  server := &http.Server{
      Addr:         ":8080",
      Handler:      chain(mux),
      ReadTimeout:  10 * time.Second,
      WriteTimeout: 10 * time.Second,
  }
  ```

#### 9.3 グレースフルシャットダウン

- [ ] シグナルチャネルを作成
  ```go
  quit := make(chan os.Signal, 1)
  signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
  ```

- [ ] goroutine でシグナルを待機
  - シグナル受信時に `server.Shutdown()` を呼び出す

- [ ] `server.ListenAndServe()` を呼び出す

---

### Phase 10: テスト（internal/handler/book_test.go）

#### 10.1 テストの準備

- [ ] `httptest` パッケージを使用

- [ ] テストヘルパーを作成
  - テスト用のハンドラを初期化
  - `httptest.NewRecorder()` でレスポンスを記録

#### 10.2 List のテスト

- [ ] `TestBookHandler_List` を実装
  - 空のリポジトリで 200 と空配列
  - データありで 200 と書籍リスト

#### 10.3 Create のテスト

- [ ] `TestBookHandler_Create` を実装
  - 正常ケース：201 Created
  - バリデーションエラー：400 Bad Request

#### 10.4 Get のテスト

- [ ] `TestBookHandler_Get` を実装
  - 存在する書籍：200 OK
  - 存在しない書籍：404 Not Found

---

### Phase 11: 動作確認

- [ ] 依存パッケージをインストール
  ```bash
  go mod tidy
  ```

- [ ] サーバーを起動
  ```bash
  go run ./cmd/server
  ```

- [ ] ヘルスチェック
  ```bash
  curl http://localhost:8080/health
  # {"status":"ok"}
  ```

- [ ] 書籍作成
  ```bash
  curl -X POST http://localhost:8080/api/v1/books \
    -H "Content-Type: application/json" \
    -d '{"title":"Go入門","author":"山田太郎"}'
  ```

- [ ] 書籍一覧
  ```bash
  curl http://localhost:8080/api/v1/books
  ```

- [ ] 書籍取得
  ```bash
  curl http://localhost:8080/api/v1/books/{id}
  ```

- [ ] 書籍削除
  ```bash
  curl -X DELETE http://localhost:8080/api/v1/books/{id}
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

# サーバー起動
go run ./cmd/server
```

---

## 参照

完成形のコードは [solutions/step2-bookshelf-api/](../solutions/step2-bookshelf-api/) を参照してください。

---

## 次のステップ

STEP 2 が完了したら [STEP 3: User Service](../step3-user-service/GUIDE.md) に進んでください。
