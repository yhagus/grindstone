package data

import (
	"context"
	"slices"
	"strings"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

func (s *Store) WithWebhookTransaction(ctx context.Context, fn func(biz.WebhookWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

func (w workspaceWriter) InsertWebhook(ctx context.Context, h biz.Webhook) error {
	tx := w.tx.WithContext(ctx)
	if h.StatusID != "" {
		var valid bool
		if err := tx.Raw("SELECT EXISTS(SELECT FROM workflow_statuses WHERE workspace_id=? AND id=?)", h.WorkspaceID, h.StatusID).Scan(&valid).Error; err != nil {
			return err
		}
		if !valid {
			return biz.InvalidWebhookStatus
		}
	}
	return tx.Exec(`INSERT INTO webhooks(id,workspace_id,user_id,origin,destination,signing_key,groups,project_id,status_id)
 VALUES(?,?,?,?,?,?,?,?,?)`, h.ID, h.WorkspaceID, h.UserID, h.Origin, h.Destination, h.SigningKey, strings.Join(h.Groups, ","), nullable(h.ProjectID), nullable(h.StatusID)).Error
}

type webhook struct {
	ID, WorkspaceID, UserID, Origin, Groups, ProjectID, StatusID string
	Enabled                                                      bool
}

func (s *Store) Webhooks(ctx context.Context, actor biz.Actor, workspaceID string, offset, limit int) (hooks []biz.Webhook, total int64, err error) {
	err = s.WithAccessSnapshot(ctx, func(_ *gorm.DB, r *Store) error {
		if err := biz.RequireActions(ctx, r, actor, workspaceID, biz.Resource{ID: workspaceID, ScopeID: workspaceID}, biz.Action{Permission: biz.UpdateWorkspace}); err != nil {
			return err
		}
		var err error
		hooks, total, err = r.webhooks(ctx, workspaceID, offset, limit)
		return err
	})
	return hooks, total, err
}

func (s *Store) webhooks(ctx context.Context, workspaceID string, offset, limit int) ([]biz.Webhook, int64, error) {
	q := s.db.WithContext(ctx).Model(&webhook{}).Where("workspace_id=?", workspaceID)
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	var rows []webhook
	if err := q.Select("id,user_id,origin,groups,project_id,status_id,enabled").Order("id DESC").Offset(offset).Limit(limit).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	hooks := make([]biz.Webhook, len(rows))
	for i, r := range rows {
		hooks[i] = biz.Webhook{ID: r.ID, WorkspaceID: workspaceID, UserID: r.UserID, Origin: r.Origin, Groups: strings.Split(r.Groups, ","), ProjectID: r.ProjectID, StatusID: r.StatusID, Enabled: r.Enabled}
	}
	return hooks, count, nil
}

func (w workspaceWriter) RotateWebhook(ctx context.Context, workspaceID, userID, id string, key []byte) error {
	res := w.tx.WithContext(ctx).Exec("UPDATE webhooks SET signing_key=? WHERE workspace_id=? AND user_id=? AND id=? AND enabled", key, workspaceID, userID, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return biz.NotFound
	}
	return nil
}

func (w workspaceWriter) DisableWebhook(ctx context.Context, workspaceID, id string) error {
	tx := w.tx.WithContext(ctx)
	res := tx.Exec("UPDATE webhooks SET enabled=false WHERE workspace_id=? AND id=? AND enabled", workspaceID, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return biz.NotFound
	}
	return tx.Exec("UPDATE webhook_events SET state='disabled' WHERE webhook_id=? AND state='pending'", id).Error
}

func (s *Store) ActivityVisible(ctx context.Context, id string, view biz.ActivityView) (bool, error) {
	if view.AllFields {
		return true, nil
	}
	var ok bool
	err := s.db.WithContext(ctx).Raw("SELECT EXISTS(SELECT FROM work_item_activities WHERE id=? AND fields && ?::text[])", id, anyOf(view.Fields)).Scan(&ok).Error
	return ok, err
}

func (s *Store) WebhookEvents(ctx context.Context, actor biz.Actor, workspaceID, id string, offset, limit int) (page []biz.WebhookHistory, total int64, err error) {
	err = s.WithAccessSnapshot(ctx, func(tx *gorm.DB, r *Store) error {
		state, err := r.ActorAccess(ctx, actor, workspaceID, workspaceID)
		if err != nil {
			return err
		}
		if !state.Decide(actor.UserID, workspaceID).Allows(biz.UpdateWorkspace) {
			return biz.Forbidden
		}
		var userID string
		if err := tx.Raw("SELECT user_id FROM webhooks WHERE workspace_id=? AND id=?", workspaceID, id).Scan(&userID).Error; err != nil {
			return err
		}
		if userID == "" {
			return biz.NotFound
		}
		page, total, err = r.webhookPage(ctx, actor, workspaceID, id, userID, offset, limit)
		if err != nil {
			return err
		}
		if len(page) == 0 {
			return nil
		}
		ids := make([]string, len(page))
		index := make(map[string]int, len(page))
		for i, e := range page {
			ids[i] = e.ID
			index[e.ID] = i
		}
		var attempts []biz.WebhookAttempt
		if err := tx.Raw("SELECT id,event_id,started_at,outcome,status_code,manual FROM webhook_attempts WHERE event_id IN ? ORDER BY id", ids).Scan(&attempts).Error; err != nil {
			return err
		}
		for _, a := range attempts {
			i := index[a.EventID]
			page[i].Attempts = append(page[i].Attempts, a)
		}
		return nil
	})
	return page, total, err
}

// Collect changes until just before commit so assignments, page audiences,
// fields and automation outcomes are final when deciding access.
type webhookBatch struct {
	tx     *gorm.DB
	events []biz.WebhookEvent
}

func noteWebhook(tx *gorm.DB, e biz.WebhookEvent) {
	if t, ok := tx.Statement.ConnPool.(*recordingTx); ok {
		t.hooks.tx = tx
		t.hooks.events = append(t.hooks.events, e)
	}
}

func (b webhookBatch) save() error {
	if len(b.events) == 0 {
		return nil
	}
	ctx := b.tx.Statement.Context
	s := &Store{db: b.tx}
	var hooks []webhook
	ids := map[string]bool{}
	var workspaces []string
	for _, e := range b.events {
		if !ids[e.WorkspaceID] {
			ids[e.WorkspaceID] = true
			workspaces = append(workspaces, e.WorkspaceID)
		}
	}
	if err := b.tx.Select("id,user_id,workspace_id,groups,project_id,status_id").Where("enabled AND workspace_id IN ?", workspaces).Find(&hooks).Error; err != nil {
		return err
	}
	if len(hooks) == 0 {
		return nil
	}
	for _, e := range b.events {
		for _, h := range hooks {
			if h.WorkspaceID != e.WorkspaceID || !slices.Contains(strings.Split(h.Groups, ","), e.EventGroup) {
				continue
			}
			if e.ItemID != "" && e.ProjectID == "" {
				var item struct{ ProjectID, StatusID string }
				if err := b.tx.Raw("SELECT project_id,status_id FROM work_items WHERE id=?", e.ItemID).Scan(&item).Error; err != nil {
					return err
				}
				if item.ProjectID == "" {
					continue
				}
				e.ProjectID = item.ProjectID
				if e.EventGroup == "transition" {
					e.StatusID = item.StatusID
				}
			}
			if e.PageID != "" && e.ProjectID == "" {
				if err := b.tx.Raw("SELECT project_id FROM pages WHERE id=?", e.PageID).Scan(&e.ProjectID).Error; err != nil {
					return err
				}
			}
			if h.ProjectID != "" && h.ProjectID != e.ProjectID || h.StatusID != "" && e.EventGroup == "transition" && h.StatusID != e.StatusID {
				continue
			}
			visible, err := e.Visible(ctx, s, h.UserID)
			if err != nil {
				return err
			}
			if !visible {
				continue
			}
			if err := b.tx.Exec(`INSERT INTO webhook_events(webhook_id,workspace_id,event_group,resource_id,project_id,status_id,item_id,page_id,person_id,activity_id,action)
 VALUES(?,?,?,?,?,?,?,?,?,?,?)`, h.ID, h.WorkspaceID, e.EventGroup, e.ResourceID, nullable(e.ProjectID), nullable(e.StatusID), nullable(e.ItemID), nullable(e.PageID), nullable(e.PersonID), nullable(e.ActivityID), e.Action).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func (w workspaceWriter) RedeliverWebhook(ctx context.Context, actor biz.Actor, workspaceID, id, eventID string) error {
	tx := w.tx.WithContext(ctx)
	var subscriber string
	if err := tx.Raw("SELECT user_id FROM webhooks WHERE workspace_id=? AND id=? AND enabled", workspaceID, id).Scan(&subscriber).Error; err != nil {
		return err
	}
	if subscriber == "" {
		return biz.NotFound
	}
	var event biz.WebhookEvent
	if err := tx.Raw("SELECT * FROM webhook_events WHERE webhook_id=? AND id=? FOR UPDATE", id, eventID).Scan(&event).Error; err != nil {
		return err
	}
	if event.ID == "" {
		return biz.NotFound
	}
	visible, err := visibleToBoth(ctx, &Store{db: tx}, event, subscriber, actor.UserID)
	if err != nil {
		return err
	}
	if !visible {
		return biz.NotFound
	}
	if event.State == "pending" {
		return biz.WebhookPending
	}
	return tx.Exec("UPDATE webhook_events SET state='pending',job_id=NULL,manual=true WHERE id=?", eventID).Error
}

func visibleToBoth(ctx context.Context, r *Store, e biz.WebhookEvent, subscriber, manager string) (bool, error) {
	visible, err := e.Visible(ctx, r, subscriber)
	if err != nil || !visible || subscriber == manager {
		return visible, err
	}
	return e.Visible(ctx, r, manager)
}
