package service

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/model"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/repository"
)

// エクスポートサービスのエラー
var (
	ErrInvalidFormat = errors.New("invalid export format")
	ErrJobNotFound   = errors.New("job not found")
)

// ExportService はエクスポート関連のビジネスロジックを提供します。
type ExportService struct {
	noteRepo repository.NoteRepository
	jobRepo  repository.JobRepository
}

// NewExportService は新しいExportServiceを作成します。
func NewExportService(noteRepo repository.NoteRepository, jobRepo repository.JobRepository) *ExportService {
	return &ExportService{
		noteRepo: noteRepo,
		jobRepo:  jobRepo,
	}
}

// CreateExportJob はエクスポートジョブを作成します。
func (s *ExportService) CreateExportJob(ctx context.Context, userID, format string) (*model.Job, error) {
	if format != "json" && format != "csv" {
		return nil, ErrInvalidFormat
	}

	now := time.Now()
	job := &model.Job{
		ID:        uuid.New().String(),
		UserID:    userID,
		Type:      "export_" + format,
		Status:    model.JobStatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.jobRepo.Create(ctx, job); err != nil {
		return nil, err
	}

	return job, nil
}

// ProcessExportJob はエクスポートジョブを処理します。
// この関数はワーカープールから呼び出されます。
func (s *ExportService) ProcessExportJob(ctx context.Context, job *model.Job) error {
	// ステータスを処理中に更新
	job.Status = model.JobStatusProcessing
	job.UpdatedAt = time.Now()
	if err := s.jobRepo.Update(ctx, job); err != nil {
		return err
	}

	// ノートを取得
	notes, err := s.noteRepo.GetByUserID(ctx, job.UserID)
	if err != nil {
		s.markJobFailed(ctx, job, err.Error())
		return err
	}

	// フォーマットに応じてエクスポート
	var result string
	format := strings.TrimPrefix(job.Type, "export_")

	switch format {
	case "json":
		result, err = s.exportToJSON(notes)
	case "csv":
		result, err = s.exportToCSV(notes)
	default:
		err = ErrInvalidFormat
	}

	if err != nil {
		s.markJobFailed(ctx, job, err.Error())
		return err
	}

	// ジョブを完了に更新
	job.Status = model.JobStatusCompleted
	job.Result = result
	job.UpdatedAt = time.Now()
	return s.jobRepo.Update(ctx, job)
}

// GetJob はジョブを取得します。
func (s *ExportService) GetJob(ctx context.Context, userID, jobID string) (*model.Job, error) {
	job, err := s.jobRepo.GetByID(ctx, jobID)
	if err != nil {
		if errors.Is(err, repository.ErrJobNotFound) {
			return nil, ErrJobNotFound
		}
		return nil, err
	}

	// 所有者確認
	if job.UserID != userID {
		return nil, ErrJobNotFound
	}

	return job, nil
}

// GetJobs はユーザーのジョブ一覧を取得します。
func (s *ExportService) GetJobs(ctx context.Context, userID string) ([]*model.Job, error) {
	return s.jobRepo.GetByUserID(ctx, userID)
}

func (s *ExportService) exportToJSON(notes []*model.Note) (string, error) {
	data, err := json.MarshalIndent(notes, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (s *ExportService) exportToCSV(notes []*model.Note) (string, error) {
	var buf strings.Builder
	writer := csv.NewWriter(&buf)

	// ヘッダー
	if err := writer.Write([]string{"ID", "Title", "Content", "CreatedAt", "UpdatedAt"}); err != nil {
		return "", err
	}

	// データ
	for _, note := range notes {
		record := []string{
			note.ID,
			note.Title,
			note.Content,
			note.CreatedAt.Format(time.RFC3339),
			note.UpdatedAt.Format(time.RFC3339),
		}
		if err := writer.Write(record); err != nil {
			return "", err
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func (s *ExportService) markJobFailed(ctx context.Context, job *model.Job, errMsg string) {
	job.Status = model.JobStatusFailed
	job.Error = errMsg
	job.UpdatedAt = time.Now()
	s.jobRepo.Update(ctx, job)
}
