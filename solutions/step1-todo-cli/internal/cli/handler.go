// Package cli はCLIコマンドのハンドラを提供します。
package cli

import (
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/t-kimura/go-study-with-ai/step1-todo-cli/internal/task"
)

// Handler はCLIコマンドを処理するハンドラです。
type Handler struct {
	service *task.TaskService
	out     io.Writer
}

// NewHandler は新しいHandlerを作成します。
func NewHandler(service *task.TaskService, out io.Writer) *Handler {
	return &Handler{
		service: service,
		out:     out,
	}
}

// Run はコマンドライン引数を解析して適切なコマンドを実行します。
func (h *Handler) Run(args []string) error {
	if len(args) < 1 {
		return h.showUsage()
	}

	command := args[0]
	cmdArgs := args[1:]

	switch command {
	case "add":
		return h.handleAdd(cmdArgs)
	case "list":
		return h.handleList()
	case "done":
		return h.handleDone(cmdArgs)
	case "delete":
		return h.handleDelete(cmdArgs)
	case "help":
		return h.showUsage()
	default:
		fmt.Fprintf(h.out, "Unknown command: %s\n\n", command)
		return h.showUsage()
	}
}

// handleAdd は"add"コマンドを処理します。
func (h *Handler) handleAdd(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: todo add <title>")
	}

	title := args[0]
	t, err := h.service.Add(title)
	if err != nil {
		if errors.Is(err, task.ErrEmptyTitle) {
			return fmt.Errorf("title cannot be empty")
		}
		return fmt.Errorf("failed to add task: %w", err)
	}

	fmt.Fprintf(h.out, "Added: %s\n", t)
	return nil
}

// handleList は"list"コマンドを処理します。
func (h *Handler) handleList() error {
	tasks, err := h.service.List()
	if err != nil {
		return fmt.Errorf("failed to list tasks: %w", err)
	}

	if len(tasks) == 0 {
		fmt.Fprintln(h.out, "No tasks found.")
		return nil
	}

	fmt.Fprintln(h.out, "Tasks:")
	for _, t := range tasks {
		fmt.Fprintf(h.out, "  %s\n", t)
	}
	return nil
}

// handleDone は"done"コマンドを処理します。
func (h *Handler) handleDone(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: todo done <id>")
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid task ID: %s", args[0])
	}

	if err := h.service.Complete(id); err != nil {
		if errors.Is(err, task.ErrTaskNotFound) {
			return fmt.Errorf("task %d not found", id)
		}
		if errors.Is(err, task.ErrAlreadyComplete) {
			return fmt.Errorf("task %d is already completed", id)
		}
		return fmt.Errorf("failed to complete task: %w", err)
	}

	fmt.Fprintf(h.out, "Completed task %d\n", id)
	return nil
}

// handleDelete は"delete"コマンドを処理します。
func (h *Handler) handleDelete(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: todo delete <id>")
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid task ID: %s", args[0])
	}

	if err := h.service.Delete(id); err != nil {
		if errors.Is(err, task.ErrTaskNotFound) {
			return fmt.Errorf("task %d not found", id)
		}
		return fmt.Errorf("failed to delete task: %w", err)
	}

	fmt.Fprintf(h.out, "Deleted task %d\n", id)
	return nil
}

// showUsage はヘルプメッセージを表示します。
func (h *Handler) showUsage() error {
	usage := `todo - A simple task management CLI

Usage:
  todo <command> [arguments]

Commands:
  add <title>    Add a new task
  list           List all tasks
  done <id>      Mark a task as completed
  delete <id>    Delete a task
  help           Show this help message

Examples:
  todo add "Buy milk"
  todo list
  todo done 1
  todo delete 1
`
	fmt.Fprint(h.out, usage)
	return nil
}
