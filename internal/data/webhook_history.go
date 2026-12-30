package data

import (
	"context"
	"encoding/json"
	"errors"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// webhookViewer holds one person's grants for this snapshot. The size of
// the access table depends on current scopes and fields, never on history.
type webhookViewer struct {
	actor    biz.Actor
	state    biz.AccessState
	projects []string
	items    string
}

func (s *Store) webhookViewer(ctx context.Context, actor biz.Actor, workspaceID string, defined []biz.CustomField) (webhookViewer, error) {
	state, err := s.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return webhookViewer{}, err
	}
	if !state.Decide(actor.UserID, state.WorkspaceID).Allows(biz.UpdateWorkspace) {
		return webhookViewer{}, biz.Forbidden
	}
	items, err := json.Marshal(state.WebhookItems(actor.UserID, defined))
	if err != nil {
		return webhookViewer{}, err
	}
	v := webhookViewer{actor: actor, state: state, items: string(items)}
	for id, scope := range state.Scopes {
		if scope.Kind == biz.ProjectScope && state.Decide(actor.UserID, id).Allows(biz.ViewFolder) {
			v.projects = append(v.projects, id)
		}
	}
	return v, nil
}

// visible repeats WebhookEvent.requireVisible for the current resource.
// A move to a different project hides the old event even when both projects
// are visible. Run outcome visibility is applied separately in bounded batches.
func (v webhookViewer) visible(tx, events *gorm.DB) *gorm.DB {
	return tx.Raw(`WITH access AS MATERIALIZED (
			SELECT * FROM jsonb_to_recordset(?::jsonb) AS grant_row(
				"ScopeID" uuid, "Created" boolean, "Assigned" boolean, "Status" boolean,
				"OthersTime" boolean, "AllFields" boolean, "Fields" text[])
		)
		SELECT e.* FROM (?) AS e
		LEFT JOIN `+storedWorkItems+` AS i ON i.id = e.item_id AND i.workspace_id = e.workspace_id AND i.project_id = e.project_id
		LEFT JOIN access AS a ON a."ScopeID" = i.scope_id
			AND a."Created" = (i.created_by IS NOT DISTINCT FROM ?::uuid)
			AND a."Assigned" = EXISTS (SELECT FROM work_item_assignees WHERE item_id = i.id AND user_id = ?)
		WHERE CASE
			WHEN e.page_id IS NOT NULL THEN EXISTS (
				SELECT FROM pages AS p WHERE p.id = e.page_id
				AND p.project_id IS NOT DISTINCT FROM e.project_id AND p.id IN (?))
			WHEN e.item_id IS NULL THEN e.event_group = 'membership' OR e.project_id = ANY(?::uuid[])
			ELSE a."ScopeID" IS NOT NULL AND CASE
				WHEN e.event_group IN ('transition','approval') THEN a."Status"
				WHEN e.event_group = 'time_entry' THEN e.person_id = ? OR a."OthersTime"
				WHEN e.event_group = 'work_item' AND e.action = ? THEN a."AllFields" OR EXISTS (
					SELECT FROM work_item_activities WHERE id = e.activity_id AND fields && a."Fields")
				ELSE true END
		 END`, v.items, events, v.actor.UserID, v.actor.UserID, VisiblePages(tx, v.actor, v.state.WorkspaceID), anyOf(v.projects), v.actor.UserID, biz.ItemUpdated)
}

func (s *Store) webhookPage(ctx context.Context, actor biz.Actor, workspaceID, id, subscriber string, offset, limit int) (page []biz.WebhookHistory, total int64, err error) {
	tx := s.db.WithContext(ctx)
	defined, err := s.CustomFields(ctx, workspaceID)
	if err != nil {
		return nil, 0, err
	}
	manager, err := s.webhookViewer(ctx, actor, workspaceID, defined)
	if err != nil {
		return nil, 0, err
	}
	viewers := []webhookViewer{manager}
	if actor.UserID != subscriber {
		owner, err := s.webhookViewer(ctx, biz.Actor{UserID: subscriber, Identity: biz.StaffIdentity}, workspaceID, defined)
		if errors.Is(err, biz.Forbidden) || errors.Is(err, biz.NotFound) {
			return nil, 0, nil
		}
		if err != nil {
			return nil, 0, err
		}
		viewers = append(viewers, owner)
	}
	// Bound the run definitions held at once. Without automation events this
	// covers the entire subscription in a single SQL count and page.
	before := ""
	for {
		events := tx.Table("webhook_events").Where("webhook_id=? AND workspace_id=?", id, workspaceID)
		if before != "" {
			events = events.Where("id < ?", before)
		}
		var batch []struct{ ID, ResourceID string }
		if err = events.Session(&gorm.Session{}).Select("id,resource_id").Where("event_group='automation'").Order("id DESC").Limit(maxRunBatch).Scan(&batch).Error; err != nil {
			return nil, 0, err
		}
		if len(batch) == maxRunBatch {
			before = batch[len(batch)-1].ID
			events = events.Where("id >= ?", before)
		}
		runs := make([]string, len(batch))
		for i, event := range batch {
			runs[i] = event.ResourceID
		}
		for _, viewer := range viewers {
			if len(runs) == 0 {
				break
			}
			workspace, err := s.MemberWorkspace(ctx, workspaceID, viewer.actor.UserID)
			if err != nil {
				return nil, 0, err
			}
			runs, err = biz.VisibleWebhookRuns(ctx, s, viewer.state, viewer.actor, workspace, runs)
			if err != nil {
				return nil, 0, err
			}
		}
		events = events.Where("event_group <> 'automation' OR resource_id=ANY(?::uuid[])", anyOf(runs))
		for _, viewer := range viewers {
			events = viewer.visible(tx, events)
		}
		visible := tx.Table("(?) AS visible", events)
		var count int64
		if err = visible.Count(&count).Error; err != nil {
			return nil, 0, err
		}
		if len(page) < limit && total+count > int64(offset) {
			var rows []biz.WebhookEvent
			if err = visible.Order("id DESC").Offset(max(0, offset-int(total))).Limit(limit - len(page)).Scan(&rows).Error; err != nil {
				return nil, 0, err
			}
			for _, row := range rows {
				page = append(page, biz.WebhookHistory{WebhookEvent: row})
			}
		}
		total += count
		if len(batch) < maxRunBatch {
			return page, total, nil
		}
	}
}
