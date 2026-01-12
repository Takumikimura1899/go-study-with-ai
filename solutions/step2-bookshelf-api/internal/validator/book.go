// Package validator は入力バリデーションを提供します。
package validator

import (
	"errors"
	"fmt"
	"strings"

	"github.com/t-kimura/go-study-with-ai/step2-bookshelf-api/internal/model"
)

// ValidationError はバリデーションエラーを表します。
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// ValidationErrors は複数のバリデーションエラーを保持します。
type ValidationErrors []*ValidationError

func (e ValidationErrors) Error() string {
	if len(e) == 0 {
		return ""
	}
	var msgs []string
	for _, err := range e {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

// BookValidator は書籍のバリデーションを行います。
type BookValidator struct{}

// NewBookValidator は新しい BookValidator を作成します。
func NewBookValidator() *BookValidator {
	return &BookValidator{}
}

// ValidateCreate は CreateBookRequest のバリデーションを行います。
func (v *BookValidator) ValidateCreate(req *model.CreateBookRequest) error {
	var errs ValidationErrors

	if strings.TrimSpace(req.Title) == "" {
		errs = append(errs, &ValidationError{
			Field:   "title",
			Message: "title is required",
		})
	}

	if strings.TrimSpace(req.Author) == "" {
		errs = append(errs, &ValidationError{
			Field:   "author",
			Message: "author is required",
		})
	}

	if req.Year != 0 && (req.Year < 1000 || req.Year > 9999) {
		errs = append(errs, &ValidationError{
			Field:   "year",
			Message: "year must be a 4-digit number",
		})
	}

	if len(errs) > 0 {
		return errs
	}
	return nil
}

// ValidateUpdate は UpdateBookRequest のバリデーションを行います。
func (v *BookValidator) ValidateUpdate(req *model.UpdateBookRequest) error {
	var errs ValidationErrors

	if strings.TrimSpace(req.Title) == "" {
		errs = append(errs, &ValidationError{
			Field:   "title",
			Message: "title is required",
		})
	}

	if strings.TrimSpace(req.Author) == "" {
		errs = append(errs, &ValidationError{
			Field:   "author",
			Message: "author is required",
		})
	}

	if req.Year != 0 && (req.Year < 1000 || req.Year > 9999) {
		errs = append(errs, &ValidationError{
			Field:   "year",
			Message: "year must be a 4-digit number",
		})
	}

	if len(errs) > 0 {
		return errs
	}
	return nil
}

// IsValidationError はエラーがバリデーションエラーかどうかを判定します。
func IsValidationError(err error) bool {
	var ve ValidationErrors
	return errors.As(err, &ve)
}
