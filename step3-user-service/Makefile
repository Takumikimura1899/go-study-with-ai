.PHONY: help build run test clean db-up db-down migrate-up migrate-down

# デフォルトターゲット
help:
	@echo "Usage:"
	@echo "  make build        - Build the application"
	@echo "  make run          - Run the application"
	@echo "  make test         - Run tests"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make db-up        - Start PostgreSQL container"
	@echo "  make db-down      - Stop PostgreSQL container"
	@echo "  make migrate-up   - Run database migrations"
	@echo "  make migrate-down - Rollback database migrations"

# ビルド
build:
	go build -o bin/server ./cmd/server

# 実行
run:
	go run ./cmd/server

# テスト
test:
	go test -v ./...

# クリーン
clean:
	rm -rf bin/

# PostgreSQLコンテナの起動
db-up:
	docker compose up -d postgres

# PostgreSQLコンテナの停止
db-down:
	docker compose down

# マイグレーション実行
# golang-migrateがインストールされている前提
migrate-up:
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/userservice?sslmode=disable" up

# マイグレーションロールバック
migrate-down:
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/userservice?sslmode=disable" down
