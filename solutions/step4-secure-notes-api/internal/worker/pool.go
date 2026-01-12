// Package worker はワーカープールによる非同期ジョブ処理を提供します。
package worker

import (
	"context"
	"log/slog"
	"sync"
)

// Job はワーカーが処理するジョブを表します。
type Job interface {
	Execute(ctx context.Context) error
}

// Pool はワーカープールです。
type Pool struct {
	poolSize  int
	queueSize int
	jobs      chan Job
	wg        sync.WaitGroup
	ctx       context.Context
	cancel    context.CancelFunc
	logger    *slog.Logger
}

// NewPool は新しいワーカープールを作成します。
func NewPool(poolSize, queueSize int, logger *slog.Logger) *Pool {
	ctx, cancel := context.WithCancel(context.Background())
	return &Pool{
		poolSize:  poolSize,
		queueSize: queueSize,
		jobs:      make(chan Job, queueSize),
		ctx:       ctx,
		cancel:    cancel,
		logger:    logger,
	}
}

// Start はワーカープールを開始します。
func (p *Pool) Start() {
	p.logger.Info("starting worker pool", "pool_size", p.poolSize, "queue_size", p.queueSize)

	for i := 0; i < p.poolSize; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
}

// Submit はジョブをキューに追加します。
// キューがいっぱいの場合はブロックされます。
func (p *Pool) Submit(job Job) {
	select {
	case p.jobs <- job:
		p.logger.Debug("job submitted")
	case <-p.ctx.Done():
		p.logger.Warn("pool is shutting down, job not submitted")
	}
}

// TrySubmit はジョブをキューに追加を試みます。
// キューがいっぱいの場合はfalseを返します。
func (p *Pool) TrySubmit(job Job) bool {
	select {
	case p.jobs <- job:
		p.logger.Debug("job submitted")
		return true
	default:
		p.logger.Warn("job queue is full")
		return false
	}
}

// Stop はワーカープールを停止します。
// 実行中のジョブが完了するまで待機します。
func (p *Pool) Stop() {
	p.logger.Info("stopping worker pool")
	p.cancel()
	close(p.jobs)
	p.wg.Wait()
	p.logger.Info("worker pool stopped")
}

func (p *Pool) worker(id int) {
	defer p.wg.Done()
	p.logger.Debug("worker started", "worker_id", id)

	for {
		select {
		case job, ok := <-p.jobs:
			if !ok {
				p.logger.Debug("worker stopped (channel closed)", "worker_id", id)
				return
			}
			p.processJob(id, job)
		case <-p.ctx.Done():
			// コンテキストがキャンセルされても、残りのジョブを処理
			for job := range p.jobs {
				p.processJob(id, job)
			}
			p.logger.Debug("worker stopped (context cancelled)", "worker_id", id)
			return
		}
	}
}

func (p *Pool) processJob(workerID int, job Job) {
	p.logger.Debug("processing job", "worker_id", workerID)

	if err := job.Execute(p.ctx); err != nil {
		p.logger.Error("job failed", "worker_id", workerID, "error", err)
	} else {
		p.logger.Debug("job completed", "worker_id", workerID)
	}
}
