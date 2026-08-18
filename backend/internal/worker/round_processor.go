package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

type CareRoundJob struct {
	ID          string
	Attempts    int
	MaxAttempts int
}
type CareRoundExecutor interface {
	Execute(context.Context, CareRoundJob) error
}

type CareRoundProcessor struct {
	executor CareRoundExecutor
	policy   RetryPolicy
	logger   *slog.Logger
	metrics  *Metrics
}

func NewCareRoundProcessor(executor CareRoundExecutor, policy RetryPolicy, logger *slog.Logger, metrics *Metrics) *CareRoundProcessor {
	if logger == nil {
		logger = slog.Default()
	}
	if metrics == nil {
		metrics = &Metrics{}
	}
	return &CareRoundProcessor{executor: executor, policy: policy, logger: logger, metrics: metrics}
}

func (p *CareRoundProcessor) Process(ctx context.Context, job CareRoundJob) error {
	if job.ID == "" {
		return fmt.Errorf("careRound job id is required")
	}
	if p.executor == nil {
		return fmt.Errorf("careRound executor is nil")
	}
	policy := p.policy
	if job.MaxAttempts > 0 && policy.Attempts > job.MaxAttempts {
		policy.Attempts = job.MaxAttempts
	}
	start := time.Now()
	err := RunWithRetry(ctx, policy, func(callCtx context.Context) error { job.Attempts++; return p.executor.Execute(callCtx, job) })
	p.metrics.RecordRun()
	if err != nil {
		p.metrics.RecordFailure()
		p.logger.Error("careRound job failed", "care_round_id", job.ID, "attempts", job.Attempts, "duration", time.Since(start), "error", err)
		return err
	}
	p.logger.Info("careRound job completed", "care_round_id", job.ID, "attempts", job.Attempts, "duration", time.Since(start))
	return nil
}
