package data

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

func (s *Store) QueueWebhooks(ctx context.Context, outbox *biz.Outbox, limit int) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ids []string
		if err := tx.Raw("SELECT id FROM webhook_events WHERE state='pending' AND job_id IS NULL ORDER BY id LIMIT ? FOR UPDATE SKIP LOCKED", limit).Scan(&ids).Error; err != nil {
			return err
		}
		for _, id := range ids {
			job, err := outbox.Record(ctx, outboxWriter{tx}, biz.OutboxMessage{Kind: biz.WebhookJob, Payload: []byte(id)})
			if err != nil {
				return err
			}
			if err := tx.Exec("UPDATE webhook_events SET job_id=? WHERE id=?", job, id).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// BeginWebhook serializes authorization with disablement, key rotation and permission
// changes. Commit the attempt before calling the receiver, outside database locks.
func (s *Store) BeginWebhook(ctx context.Context, job biz.OutboxEvent) (event biz.WebhookEvent, hook biz.Webhook, attempt string, err error) {
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		id := string(job.Payload)
		if err := tx.Raw("SELECT h.id,h.workspace_id,h.user_id FROM webhooks h JOIN webhook_events e ON e.webhook_id=h.id WHERE e.id=? AND e.job_id=? AND e.state='pending' AND h.enabled", id, job.ID).Scan(&hook).Error; err != nil || hook.ID == "" {
			return err
		}
		_, err := biz.LockForChange(ctx, workspaceWriter{tx}, biz.Actor{UserID: hook.UserID, Identity: biz.StaffIdentity}, hook.WorkspaceID)
		if errors.Is(err, biz.Forbidden) || errors.Is(err, biz.NotFound) {
			return cancelWebhook(tx, job.ID)
		}
		if err != nil {
			return err
		}
		if err := tx.Raw("SELECT * FROM webhook_events WHERE id=? AND job_id=? AND state='pending' FOR UPDATE", id, job.ID).Scan(&event).Error; err != nil || event.ID == "" {
			return err
		}
		visible, err := event.Visible(ctx, &Store{db: tx}, hook.UserID)
		if err != nil {
			return err
		}
		if !visible {
			return cancelWebhook(tx, job.ID)
		}
		res := tx.Raw("SELECT id,destination,signing_key FROM webhooks WHERE id=? AND enabled", hook.ID).Scan(&hook)
		if res.Error != nil || res.RowsAffected == 0 {
			return res.Error
		}
		if err := tx.Exec("UPDATE webhook_attempts SET outcome='interrupted' WHERE event_id=? AND outcome='sending'", id).Error; err != nil {
			return err
		}
		return tx.Raw("INSERT INTO webhook_attempts(workspace_id,event_id,manual) SELECT workspace_id,id,manual FROM webhook_events WHERE id=? RETURNING id", id).Scan(&attempt).Error
	})
	return
}

func cancelWebhook(tx *gorm.DB, jobID string) error {
	return tx.Exec("UPDATE webhook_events SET state='withheld' WHERE job_id=? AND state='pending'", jobID).Error
}

func (s *Store) FinishWebhook(ctx context.Context, jobID, attemptID, state string, result biz.WebhookResult) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("UPDATE webhook_events SET state=? WHERE job_id=? AND state='pending'", state, jobID).Error; err != nil {
			return err
		}
		if attemptID == "" {
			return tx.Exec("UPDATE webhook_attempts SET outcome='interrupted' WHERE outcome='sending' AND event_id IN (SELECT id FROM webhook_events WHERE job_id=?)", jobID).Error
		}
		return tx.Exec("UPDATE webhook_attempts SET outcome=?,status_code=? WHERE id=? AND outcome='sending'", result.Outcome, result.StatusCode, attemptID).Error
	})
}
