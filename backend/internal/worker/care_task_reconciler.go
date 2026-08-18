package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"eldercare-coordination/internal/domain"
)

type CareTaskExpiryRepository interface {
	ExpiringCareTasks(context.Context, time.Time, int) ([]domain.CareTask, error)
}

type CareTaskExpiryReconciler struct {
	repo    CareTaskExpiryRepository
	log     *slog.Logger
	metrics *Metrics
}

func NewCareTaskExpiryReconciler(repo CareTaskExpiryRepository, logger *slog.Logger, metrics *Metrics) *CareTaskExpiryReconciler {
	if logger == nil {
		logger = slog.Default()
	}
	if metrics == nil {
		metrics = &Metrics{}
	}
	return &CareTaskExpiryReconciler{repo: repo, log: logger, metrics: metrics}
}

func (r *CareTaskExpiryReconciler) Reconcile(ctx context.Context, now time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.repo == nil {
		return fmt.Errorf("task expiry repository is nil")
	}
	r.metrics.RecordRun()
	items, err := r.repo.ExpiringCareTasks(ctx, now, 100)
	if err != nil {
		r.metrics.RecordFailure()
		return err
	}
	r.metrics.RecordDue(len(items))
	for _, item := range items {
		r.log.Warn("task is near expiry", "care_task_id", item.ID, "task_code", item.TaskCode, "expires_at", item.ExpiresAt)
	}
	return nil
}
