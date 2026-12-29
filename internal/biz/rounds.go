package biz

import (
	"context"
	"log/slog"
	"time"
)

// repeat calls round at once and then every interval until ctx is done. A round that fails is
// logged with the message failure, and the next one comes as always.
func repeat(ctx context.Context, interval time.Duration, logger *slog.Logger, failure string, round func(context.Context) error) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := round(ctx); err != nil && ctx.Err() == nil {
			logger.Warn(failure, "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// handAll calls hand for every ID that next returns, page by page. next returns up to limit IDs in order and after
// the ID after, which is empty at first.
func handAll(ctx context.Context, limit int, next func(ctx context.Context, after string, limit int) ([]string, error), hand func(ctx context.Context, id string) error) error {
	after := ""
	for {
		ids, err := next(ctx, after, limit)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if err := hand(ctx, id); err != nil {
				return err
			}
		}
		if len(ids) < limit {
			return nil
		}
		after = ids[len(ids)-1]
	}
}
