package data

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
	"grindstone/internal/telemetry"
)

type outboxEvent struct {
	ID           string
	Kind         string
	Payload      []byte
	State        biz.OutboxState
	Attempts     int
	AvailableAt  time.Time
	QueuedAt     *time.Time
	ClaimToken   *string
	ClaimedUntil *time.Time
	LastError    *string
	ExpiresAt    *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// outboxWriter implements biz.OutboxWriter inside a transaction. Producers
// embed it in their own transactional writer, so events commit or roll back
// with the business change.
type outboxWriter struct{ tx *gorm.DB }

func (w outboxWriter) InsertOutboxEvents(ctx context.Context, records []biz.OutboxRecord) error {
	rows := make([]outboxEvent, len(records))
	for i, r := range records {
		rows[i] = outboxEvent{ID: r.ID, Kind: r.Kind, Payload: r.Ciphertext, State: biz.OutboxPending,
			AvailableAt: r.CreatedAt, CreatedAt: r.CreatedAt, UpdatedAt: r.CreatedAt}
		if !r.ExpiresAt.IsZero() {
			rows[i].ExpiresAt = &r.ExpiresAt
		}
	}
	// A statement has a limit of parameters.
	if err := w.tx.WithContext(ctx).CreateInBatches(&rows, 1000).Error; err != nil {
		return err
	}
	// A later rollback can still discard these jobs. Only delivery proves a commit.
	if telemetry.RequestID(ctx) != "" {
		for _, row := range rows {
			slog.InfoContext(ctx, "outbox event staged", "event_id", row.ID)
		}
	}
	return nil
}

const unfinished = "state IN ('pending', 'queued', 'processing')"

func (s *Store) TakeDueOutboxEvents(ctx context.Context, now, stale time.Time, limit int) ([]string, error) {
	var ids []string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// SKIP LOCKED lets several dispatchers share the backlog without blocking.
		err := tx.Raw(`SELECT id FROM outbox_events
			WHERE (state = 'pending' AND available_at <= ?)
			   OR (state = 'queued' AND queued_at < ?)
			   OR (state = 'processing' AND claimed_until < ?)
			ORDER BY available_at LIMIT ? FOR UPDATE SKIP LOCKED`, now, stale, now, limit).Scan(&ids).Error
		if err != nil || len(ids) == 0 {
			return err
		}
		return tx.Model(&outboxEvent{}).Where("id IN ?", ids).Updates(map[string]any{
			"state": biz.OutboxQueued, "queued_at": now, "claim_token": nil, "claimed_until": nil, "updated_at": now,
		}).Error
	})
	return ids, err
}

func (s *Store) ReleaseOutboxEvents(ctx context.Context, ids []string) error {
	return s.db.WithContext(ctx).Model(&outboxEvent{}).Where("id IN ? AND state = ?", ids, biz.OutboxQueued).
		Updates(map[string]any{"state": biz.OutboxPending, "queued_at": nil}).Error
}

func (s *Store) ClaimOutboxEvent(ctx context.Context, id string, c biz.OutboxClaim) (biz.OutboxRecord, bool, error) {
	var row outboxEvent
	claimed := false
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// A single conditional update decides the race between duplicate tasks.
		result := tx.Exec(`UPDATE outbox_events
			SET state = 'processing', claim_token = ?, claimed_until = ?, attempts = attempts + 1, updated_at = ?
			WHERE id = ? AND available_at <= ?
			  AND (state IN ('pending', 'queued') OR (state = 'processing' AND claimed_until < ?))`,
			c.Token, c.Until, c.Now, id, c.Now, c.Now)
		if result.Error != nil || result.RowsAffected == 0 {
			return result.Error
		}
		claimed = true
		return tx.Select("id", "kind", "payload", "attempts", "expires_at", "created_at").Where("id = ?", id).Take(&row).Error
	})
	if err != nil || !claimed {
		return biz.OutboxRecord{}, false, err
	}
	r := biz.OutboxRecord{ID: row.ID, Kind: row.Kind, Ciphertext: row.Payload, Attempts: row.Attempts, CreatedAt: row.CreatedAt}
	if row.ExpiresAt != nil {
		r.ExpiresAt = *row.ExpiresAt
	}
	return r, true, nil
}

func (s *Store) FinishOutboxEvent(ctx context.Context, id, token string, f biz.OutboxFinish) (bool, error) {
	changes := map[string]any{"state": f.State, "claim_token": nil, "claimed_until": nil, "queued_at": nil, "updated_at": f.At,
		"last_error": nil}
	if f.Error != "" {
		changes["last_error"] = f.Error
	}
	if f.ReturnAttempt {
		changes["attempts"] = gorm.Expr("attempts - 1")
	}
	if f.State == biz.OutboxPending {
		changes["available_at"] = f.RetryAt
	} else if f.KeepPayload {
		changes["payload"] = gorm.Expr("CASE WHEN retried_at IS NULL THEN payload END")
	} else {
		changes["payload"] = nil
	}
	result := s.db.WithContext(ctx).Model(&outboxEvent{}).
		Where("id = ? AND claim_token = ? AND state = ?", id, token, biz.OutboxProcessing).Updates(changes)
	return result.RowsAffected == 1, result.Error
}

// OutboxBacklog counts the events that are not finished, and the failed ones, at now.
func (s *Store) OutboxBacklog(ctx context.Context, now time.Time) (biz.OutboxBacklog, error) {
	var row struct {
		Due, Retrying, Queued, Processing, Failed int
		OldestDue                                 *time.Time
	}
	err := s.db.WithContext(ctx).Raw(`SELECT
			count(*) FILTER (WHERE state = 'pending' AND available_at <= @now) AS due,
			min(available_at) FILTER (WHERE state = 'pending' AND available_at <= @now) AS oldest_due,
			count(*) FILTER (WHERE state = 'pending' AND available_at > @now) AS retrying,
			count(*) FILTER (WHERE state = 'queued') AS queued,
			count(*) FILTER (WHERE state = 'processing') AS processing,
			count(*) FILTER (WHERE state = 'failed') AS failed
		FROM (
			SELECT state, available_at FROM outbox_events
			UNION ALL SELECT state, created_at FROM maintenance_jobs
		) jobs`, sql.Named("now", now)).Scan(&row).Error
	if err != nil {
		return biz.OutboxBacklog{}, err
	}
	backlog := biz.OutboxBacklog{Due: row.Due, Retrying: row.Retrying, Queued: row.Queued, Processing: row.Processing, Failed: row.Failed}
	if row.OldestDue != nil {
		backlog.OldestDue = *row.OldestDue
	}
	return backlog, nil
}

func (s *Store) PurgeOutboxEvents(ctx context.Context, cutoff time.Time) error {
	if err := s.db.WithContext(ctx).Exec(`DELETE FROM maintenance_attempts WHERE task_id IN
		(SELECT id FROM maintenance_jobs WHERE state <> 'processing' AND updated_at < ?)`, cutoff).Error; err != nil {
		return err
	}
	return s.db.WithContext(ctx).Where("NOT ("+unfinished+") AND updated_at < ?", cutoff).Delete(&outboxEvent{}).Error
}
