.PHONY: all build run test clean docker-build docker-up docker-down lint fmt

# デフォルトターゲット
all: build

# ビルド
build:
	go build -o bin/server ./cmd/api

# 実行
run:
	go run ./cmd/api

# テスト
test:
	go test -v ./...

# テスト（カバレッジ）
test-cover:
	go test -cover ./...

# テスト（レース検出）
test-race:
	go test -race ./...

# クリーン
clean:
	rm -rf bin/

# Dockerイメージビルド
docker-build:
	docker build -f docker/Dockerfile -t ec-backend .

# Dockerコンテナ起動
docker-up:
	docker-compose up -d

# Dockerコンテナ停止
docker-down:
	docker-compose down

# Lint
lint:
	golangci-lint run

# フォーマット
fmt:
	go fmt ./...

# ベンチマーク
bench:
	go test -bench=. ./...
