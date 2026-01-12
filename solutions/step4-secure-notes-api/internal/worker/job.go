package worker

import (
	"context"

	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/model"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/service"
)

// ExportJob はエクスポートジョブを表します。
type ExportJob struct {
	job           *model.Job
	exportService *service.ExportService
}

// NewExportJob は新しいExportJobを作成します。
func NewExportJob(job *model.Job, exportService *service.ExportService) *ExportJob {
	return &ExportJob{
		job:           job,
		exportService: exportService,
	}
}

// Execute はエクスポートジョブを実行します。
func (j *ExportJob) Execute(ctx context.Context) error {
	return j.exportService.ProcessExportJob(ctx, j.job)
}
