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
