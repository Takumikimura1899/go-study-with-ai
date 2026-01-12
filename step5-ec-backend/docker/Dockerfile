# ビルドステージ
FROM golang:1.22-alpine AS builder

# 必要なパッケージをインストール
RUN apk add --no-cache git ca-certificates

# 作業ディレクトリを設定
WORKDIR /app

# 依存関係のキャッシュを活用するため、go.modとgo.sumを先にコピー
COPY go.mod go.sum* ./
RUN go mod download

# ソースコードをコピー
COPY . .

# 静的リンクでビルド
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /app/server \
    ./cmd/api

# 実行ステージ
FROM alpine:3.19

# セキュリティアップデートと必要なパッケージ
RUN apk --no-cache add ca-certificates tzdata

# 非rootユーザーを作成
RUN addgroup -g 1000 appgroup && \
    adduser -D -u 1000 -G appgroup appuser

# 作業ディレクトリを設定
WORKDIR /app

# ビルドステージから実行ファイルをコピー
COPY --from=builder /app/server .

# 所有権を変更
RUN chown -R appuser:appgroup /app

# 非rootユーザーに切り替え
USER appuser

# ポートを公開
EXPOSE 8080

# ヘルスチェック
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# アプリケーションを実行
ENTRYPOINT ["/app/server"]
