package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"eldercare-coordination/internal/repository"
)

type ExpirationSource interface {
	MarkExpiredCareTasks(context.Context, time.Time, int) (repository.ReconcileResult, error)
}

type ExpirationReconciler struct {
	source  ExpirationSource
	logger  *slog.Logger
	metrics *Metrics
}

func NewExpirationReconciler(source ExpirationSource, logger *slog.Logger, metrics *Metrics) *ExpirationReconciler {
	if logger == nil {
		logger = slog.Default()
	}
	if metrics == nil {
		metrics = &Metrics{}
	}
	return &ExpirationReconciler{source: source, logger: logger, metrics: metrics}
}

func (r *ExpirationReconciler) Reconcile(ctx context.Context, now time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.source == nil {
		return fmt.Errorf("expiration source is nil")
	}
	r.metrics.RecordRun()
	result, err := r.source.MarkExpiredCareTasks(ctx, now, 100)
	if err != nil {
		r.metrics.RecordFailure()
		return err
	}
	r.metrics.RecordDue(result.Marked)
	if result.Marked > 0 {
		r.logger.Info("expired care_tasks reconciled", "scanned", result.Scanned, "marked", result.Marked)
	}
	return nil
}
