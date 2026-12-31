package data

import (
	"context"
	"database/sql"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

const jobState = `CASE
	WHEN state = 'pending' AND available_at > now() THEN 'scheduled'
	WHEN state = 'queued' THEN 'pending'
	WHEN state = 'delivered' THEN 'completed'
	ELSE state END`

// Only work that has never been claimed is safe to cancel. A lost claim
// could already have had an effect before the worker disappeared.
// Jobs with separate run records have their own lifecycle. Dropping an
// outbox delivery would strand the run without a consumer.
const canCancelJob = `state IN ('pending','queued') AND available_at <= now()
	AND kind NOT IN ('automation.run', 'webhook.send', 'export.generate', 'timesheet.generate')
	AND attempts = 0 AND last_error IS NULL AND retried_at IS NULL
	AND NOT EXISTS (SELECT 1 FROM job_attempts WHERE event_id = outbox_events.id)`

const jobRows = `SELECT id, kind, previous_attempts, created_at, updated_at, available_at,
	` + jobState + ` AS state, ` + canCancelJob + ` AS can_cancel, ` + canRetryJob + ` AS can_retry,
	coalesce(last_error,'') AS outcome FROM outbox_events
	UNION ALL SELECT id, kind, 0, created_at, updated_at, created_at, state, false, false, outcome FROM maintenance_jobs`

func (s *Store) ListJobs(ctx context.Context, state string, page int) (biz.JobPage, error) {
	const size = 25
	result := biz.JobPage{Counts: make(map[string]int32)}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var counts []struct {
			State string
			Total int32
		}
		if err := tx.Raw("SELECT state, count(*) AS total FROM (" + jobRows + ") jobs GROUP BY state").Scan(&counts).Error; err != nil {
			return err
		}
		for _, c := range counts {
			result.Counts[c.State] = c.Total
		}
		rows := tx.Table("(" + jobRows + ") AS jobs")
		if state != "" {
			rows = rows.Where("state = ?", state)
		}
		if err := rows.Order("created_at DESC, id DESC").Offset((page - 1) * size).Limit(size + 1).Scan(&result.Items).Error; err != nil {
			return err
		}
		if len(result.Items) > size {
			result.Items = result.Items[:size]
			result.HasMore = true
		}
		if len(result.Items) == 0 {
			return nil
		}
		ids := make([]string, len(result.Items))
		for i, job := range result.Items {
			ids[i] = job.ID
		}
		var attempts []biz.JobAttempt
		if err := tx.Raw(`SELECT event_id, result, started_at, manual,
			least(2147483647, greatest(0, extract(epoch FROM (coalesce(finished_at, now()) - started_at)) * 1000))::int AS duration_ms
			FROM (
				SELECT event_id, result, started_at, finished_at, manual, sequence FROM job_attempts WHERE event_id IN ?
				UNION ALL SELECT task_id, result, started_at, finished_at, false, sequence FROM maintenance_history WHERE task_id IN ?
			) history ORDER BY sequence`, ids, ids).Scan(&attempts).Error; err != nil {
			return err
		}
		result.Attempts = make(map[string][]biz.JobAttempt)
		for _, attempt := range attempts {
			result.Attempts[attempt.EventID] = append(result.Attempts[attempt.EventID], attempt)
		}
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	return result, err
}

const canRetryJob = `state = 'failed' AND last_error = 'attempts_exhausted' AND payload IS NOT NULL
	AND retried_at IS NULL AND (expires_at IS NULL OR expires_at > now())`

func (s *Store) ChangeJob(ctx context.Context, id, state string) error {
	// PostgreSQL rechecks the same predicates shown in the dashboard after
	// waiting on a concurrent claim, completion or decision.
	row := s.db.WithContext(ctx).Model(&outboxEvent{}).Where("id = ?", id)
	changes := map[string]any{"state": state, "updated_at": gorm.Expr("now()"), "last_error": nil}
	switch state {
	case "cancelled":
		row = row.Where(canCancelJob)
		changes["payload"], changes["queued_at"] = nil, nil
	case "pending":
		row = row.Where(canRetryJob)
		changes["attempts"], changes["retried_at"], changes["available_at"] = 0, gorm.Expr("now()"), gorm.Expr("now()")
	default:
		return biz.JobChanged
	}
	res := row.Updates(changes)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return biz.JobChanged
	}
	return nil
}
