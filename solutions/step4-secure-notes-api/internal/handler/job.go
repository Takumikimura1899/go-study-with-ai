package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/auth"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/model"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/service"
	"github.com/t-kimura/go-study-with-ai/step4-secure-notes-api/internal/worker"
)

// JobHandler はジョブ関連のHTTPハンドラです。
type JobHandler struct {
	exportService *service.ExportService
	workerPool    *worker.Pool
}

// NewJobHandler は新しいJobHandlerを作成します。
func NewJobHandler(exportService *service.ExportService, workerPool *worker.Pool) *JobHandler {
	return &JobHandler{
		exportService: exportService,
		workerPool:    workerPool,
	}
}

// CreateExport はエクスポートジョブを作成します。
// POST /api/v1/jobs/export
func (h *JobHandler) CreateExport(w http.ResponseWriter, r *http.Request) {
	userID := auth.GetUserIDFromContext(r.Context())
	if userID == "" {
		respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req model.ExportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// バリデーション
	if req.Format == "" {
		req.Format = "json" // デフォルト
	}
	if req.Format != "json" && req.Format != "csv" {
		respondError(w, http.StatusBadRequest, "format must be 'json' or 'csv'")
		return
	}

	job, err := h.exportService.CreateExportJob(r.Context(), userID, req.Format)
	if err != nil {
		if errors.Is(err, service.ErrInvalidFormat) {
			respondError(w, http.StatusBadRequest, "invalid format")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to create export job")
		return
	}

	// ワーカープールにジョブを追加
	exportJob := worker.NewExportJob(job, h.exportService)
	if !h.workerPool.TrySubmit(exportJob) {
		respondError(w, http.StatusServiceUnavailable, "job queue is full, please try again later")
		return
	}

	respondJSON(w, http.StatusAccepted, job)
}

// GetJob はジョブの状態を取得します。
// GET /api/v1/jobs/{id}
func (h *JobHandler) GetJob(w http.ResponseWriter, r *http.Request) {
	userID := auth.GetUserIDFromContext(r.Context())
	if userID == "" {
		respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	jobID := r.PathValue("id")
	if jobID == "" {
		respondError(w, http.StatusBadRequest, "job id is required")
		return
	}

	job, err := h.exportService.GetJob(r.Context(), userID, jobID)
	if err != nil {
		if errors.Is(err, service.ErrJobNotFound) {
			respondError(w, http.StatusNotFound, "job not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to get job")
		return
	}

	respondJSON(w, http.StatusOK, job)
}

// ListJobs はユーザーのジョブ一覧を取得します。
// GET /api/v1/jobs
func (h *JobHandler) ListJobs(w http.ResponseWriter, r *http.Request) {
	userID := auth.GetUserIDFromContext(r.Context())
	if userID == "" {
		respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	jobs, err := h.exportService.GetJobs(r.Context(), userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get jobs")
		return
	}

	if jobs == nil {
		jobs = []*model.Job{}
	}

	respondJSON(w, http.StatusOK, jobs)
}
