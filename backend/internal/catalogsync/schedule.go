package catalogsync

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// Runner executes one catalog sync run. Service implements Runner; tests can
// substitute a fake to exercise scheduling.
type Runner interface {
	Run(ctx context.Context, trigger, targetRepo string) (Run, error)
}

// Schedule runs a catalog sync immediately when runOnStart is true and then
// every interval until ctx is cancelled. At most one run executes at a time.
func Schedule(ctx context.Context, runner Runner, interval time.Duration, runOnStart bool, logger *slog.Logger) error {
	if runner == nil {
		return errors.New("catalogsync: runner is required")
	}
	if interval <= 0 {
		return errors.New("catalogsync: schedule interval must be positive")
	}
	if logger == nil {
		logger = slog.Default()
	}
	delay := interval
	if runOnStart {
		delay = 0
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			run, err := runner.Run(ctx, TriggerScheduled, "")
			switch {
			case errors.Is(err, ErrSyncRunning):
				logger.WarnContext(ctx, "catalog sync skipped: another run holds the lock")
			case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
				return err
			case err != nil:
				logger.ErrorContext(ctx, "catalog sync failed to start", "error", err)
			default:
				attrs := []any{
					"run_id", run.ID,
					"status", run.Status,
					"added", run.Stats.Added,
					"updated", run.Stats.Updated,
					"unchanged", run.Stats.Unchanged,
					"hidden", run.Stats.Hidden,
					"failed", run.Stats.Failed,
				}
				if run.DurationMS != nil {
					attrs = append(attrs, "duration_ms", *run.DurationMS)
				}
				logger.InfoContext(ctx, "catalog sync run finished", attrs...)
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			timer.Reset(interval)
		}
	}
}
