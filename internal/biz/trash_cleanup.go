package biz

import (
	"context"
	"log/slog"
	"time"
)

// expiredBatch is how many expired deletions the cleaner reads at once.
const expiredBatch = 100

// ExpiredDeletionReader finds what the Trash no longer has to keep.
type ExpiredDeletionReader interface {
	// ExpiredDeletions returns up to limit IDs of deletions whose retention is over
	// at now, in order and after the ID after, which is empty at first.
	ExpiredDeletions(ctx context.Context, now time.Time, after string, limit int) ([]string, error)
}

// PurgeQueue hands the ID of an expired deletion to background workers.
type PurgeQueue interface {
	EnqueuePurge(ctx context.Context, deletionID string) error
}

// TrashCleaner hands expired deletions to the queue. It keeps no record of that:
// one that is still stored in the next round is handed over again, so a lost task
// only delays the purge, and TrashExpiry ignores a repeated one.
type TrashCleaner struct {
	Repo     ExpiredDeletionReader
	Queue    PurgeQueue
	Interval time.Duration
	Logger   *slog.Logger
}

// Run looks for expired deletions every Interval until ctx is done, then returns nil.
func (c *TrashCleaner) Run(ctx context.Context) error {
	repeat(ctx, c.Interval, c.Logger, "trash cleanup failed", func(ctx context.Context) error {
		now := time.Now().UTC()
		expired := func(ctx context.Context, after string, limit int) ([]string, error) {
			return c.Repo.ExpiredDeletions(ctx, now, after, limit)
		}
		return handAll(ctx, expiredBatch, expired, c.Queue.EnqueuePurge)
	})
	return nil
}

// TrashJob names the purges of the cleanup for a JobRecorder. Their outcomes are
// purged, skipped (already gone or not expired) and error.
const TrashJob = "trash_purge"

// TrashExpiry purges the deletions that TrashCleaner found.
type TrashExpiry struct {
	Trash  TrashUsecase
	Logger *slog.Logger
	Jobs   JobRecorder // Optional.
}

// Purge removes the deletion if it is still expired. It can run any number of
// times and at once with other workers. After an error it left everything as it was,
// and the queue or the next round of TrashCleaner repeats it.
func (e *TrashExpiry) Purge(ctx context.Context, deletionID string) error {
	started := time.Now()
	outcome := "error"
	if e.Jobs != nil {
		defer func() { e.Jobs.RecordJob(ctx, TrashJob, outcome, time.Since(started)) }()
	}
	purged, err := e.Trash.Expire(ctx, deletionID)
	if err != nil {
		return err
	}
	outcome = "skipped"
	if purged {
		outcome = "purged"
		e.Logger.InfoContext(ctx, "expired deletion purged", "deletion_id", deletionID)
	}
	return nil
}
