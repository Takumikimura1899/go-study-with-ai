package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/t-kimura/go-study-with-ai/step1-todo-cli/internal/cli"
	"github.com/t-kimura/go-study-with-ai/step1-todo-cli/internal/task"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// データファイルのパスを決定
	// ホームディレクトリ配下に保存
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}
	dataFile := filepath.Join(homeDir, ".todo", "tasks.json")

	// Repository を初期化
	repo, err := task.NewFileRepository(dataFile)
	if err != nil {
		return fmt.Errorf("failed to initialize repository: %w", err)
	}

	// Service を初期化
	service := task.NewTaskService(repo)

	// CLI Handler を初期化
	handler := cli.NewHandler(service, os.Stdout)

	// コマンドを実行（os.Args[0] はプログラム名なので除外）
	return handler.Run(os.Args[1:])
}
