# Go言語 実践学習カリキュラム

Go基本構文を習得済みの学習者が、業務でWeb API開発ができるレベルに到達することを目的とした段階的カリキュラムです。

## 学習者の前提条件

- Go基本構文（変数、関数、構造体、インターフェース）は書籍で学習済み
- コマンドラインの基本操作ができる
- Git の基本操作ができる

## カリキュラム概要

| STEP | プロジェクト | 学習テーマ | 難易度 |
|------|-------------|-----------|-------|
| 1 | [TODO CLI](./step1-todo-cli/) | Go基礎、パッケージ設計、テスト | ★☆☆☆☆ |
| 2 | [Bookshelf API](./step2-bookshelf-api/) | HTTP API、ミドルウェア | ★★☆☆☆ |
| 3 | [User Service](./step3-user-service/) | PostgreSQL、Service層 | ★★★☆☆ |
| 4 | [Secure Notes API](./step4-secure-notes-api/) | JWT認証、ワーカープール | ★★★★☆ |
| 5 | [EC Backend](./step5-ec-backend/) | クリーンアーキテクチャ、CI/CD | ★★★★★ |

## 学習の進め方

### 1. 各STEPのGUIDE.mdを開く

各ディレクトリにある `GUIDE.md` を開いて、実装手順を確認してください。

```
step1-todo-cli/GUIDE.md
step2-bookshelf-api/GUIDE.md
...
```

### 2. チェックボックスで進捗管理

GUIDE.md にはチェックボックス付きの実装手順があります。
完了したタスクにチェックを入れて進捗を管理してください。

```markdown
- [x] 完了したタスク
- [ ] 未完了のタスク
```

### 3. 困ったら完成形を参照

`solutions/` ディレクトリに完成形のコードがあります。
実装に詰まったら参考にしてください。

```
solutions/step1-todo-cli/
solutions/step2-bookshelf-api/
...
```

### 4. 検証

各STEPの完了後、以下を確認してください：

```bash
# テスト実行
go test -v ./...

# ビルド確認
go build ./...

# Lint（golangci-lintがインストールされている場合）
golangci-lint run
```

## アーキテクチャの進化

このカリキュラムでは、段階的にアーキテクチャが進化していきます。

```
STEP 1-2: シンプルな構成
┌─────────┐     ┌────────────┐
│ Handler │ ──→ │ Repository │
└─────────┘     └────────────┘

STEP 3-4: Service層の導入
┌─────────┐     ┌─────────┐     ┌────────────┐
│ Handler │ ──→ │ Service │ ──→ │ Repository │
└─────────┘     └─────────┘     └────────────┘

STEP 5: クリーンアーキテクチャ
┌─────────────────────────────────────────────────┐
│ Interface Layer                                 │
│ (Handler, Presenter, Repository Implementation) │
└───────────────────────┬─────────────────────────┘
                        │
                        ▼
┌─────────────────────────────────────────────────┐
│ UseCase Layer                                   │
│ (Application Logic)                             │
└───────────────────────┬─────────────────────────┘
                        │
                        ▼
┌─────────────────────────────────────────────────┐
│ Domain Layer                                    │
│ (Entity, ValueObject, Repository Interface)     │
└─────────────────────────────────────────────────┘
```

## 技術スタック

| カテゴリ | 使用技術 |
|---------|---------|
| HTTP | 標準ライブラリ (Go 1.22+) |
| Database | PostgreSQL, pgx |
| 認証 | JWT (golang-jwt/jwt) |
| ハッシュ | bcrypt |
| ログ | log/slog |
| テスト | testing (標準), testify |
| コンテナ | Docker, docker-compose |
| CI/CD | GitHub Actions |

## 各STEPで習得する技術

```
        STEP1  STEP2  STEP3  STEP4  STEP5
        ─────  ─────  ─────  ─────  ─────
パッケージ設計    ✓      ✓      ✓      ✓      ✓
インターフェース  ✓      ✓      ✓      ✓      ✓
エラー処理       ✓      ✓      ✓      ✓      ✓
テスト          ✓      ✓      ✓      ✓      ✓
HTTP API               ✓      ✓      ✓      ✓
ミドルウェア            ✓      ✓      ✓      ✓
PostgreSQL                    ✓      ✓
Service層                     ✓      ✓      ✓
JWT認証                              ✓
goroutine                            ✓
DDD/クリーンアーキ                           ✓
Docker/CI/CD                                ✓
```

## ディレクトリ構成

```
go-study-with-ai/
├── README.md              # このファイル
├── solutions/             # 完成形コード（参照用）
│   ├── step1-todo-cli/
│   ├── step2-bookshelf-api/
│   ├── step3-user-service/
│   ├── step4-secure-notes-api/
│   └── step5-ec-backend/
├── step1-todo-cli/
│   └── GUIDE.md           # STEP 1 実装ガイド
├── step2-bookshelf-api/
│   └── GUIDE.md
├── step3-user-service/
│   └── GUIDE.md
├── step4-secure-notes-api/
│   └── GUIDE.md
└── step5-ec-backend/
    └── GUIDE.md
```

## はじめる

STEP 1 から順番に進めてください。

```bash
cd step1-todo-cli
cat GUIDE.md
```

Good luck!
