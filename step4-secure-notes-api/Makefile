.PHONY: all build run test clean docker-up docker-down migrate-up migrate-down

# デフォルトターゲット
all: build

# ビルド
build:
	go build -o bin/server ./cmd/server

# 実行
run:
	go run ./cmd/server

# テスト
test:
	go test -v ./...

# テスト（カバレッジ）
test-cover:
	go test -cover ./...

# クリーン
clean:
	rm -rf bin/

# Dockerコンテナ起動
docker-up:
	docker-compose up -d

# Dockerコンテナ停止
docker-down:
	docker-compose down

# マイグレーション実行
migrate-up:
	migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/securenotes?sslmode=disable" up

# マイグレーションロールバック
migrate-down:
	migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/securenotes?sslmode=disable" down

# 新規マイグレーション作成
migrate-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir ./migrations -seq $$name

# Lint
lint:
	golangci-lint run

# フォーマット
fmt:
	go fmt ./...
