package data

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"grindstone/internal/biz"
)

// DetailedWorkItems implements biz.WorkItemSnapshot.
func (s *Store) DetailedWorkItems(ctx context.Context, workspaceID string, ids []string) ([]biz.WorkItem, error) {
	db := s.db.WithContext(ctx)
	items, err := findWorkItems(db, "record.workspace_id = ? AND record.id = ANY(?::uuid[])", workspaceID, anyOf(ids))
	if err != nil {
		return nil, err
	}
	slices.Reverse(items)
	return items, fillCustomFields(db, items, nil)
}

func (w workspaceWriter) DetailedWorkItems(ctx context.Context, workspaceID string, ids []string) ([]biz.WorkItem, error) {
	return (&Store{db: w.tx}).DetailedWorkItems(ctx, workspaceID, ids)
}

func (w workspaceWriter) LeaveSubItems(ctx context.Context, workspaceID string, ids []string, actorID string, at time.Time) ([]biz.RecordedActivity, error) {
	return endParents(w.tx.WithContext(ctx), "parent.id = ANY(CAST(@ids AS uuid[])) AND child.id <> ALL(CAST(@ids AS uuid[]))",
		map[string]any{"ids": anyOf(ids)}, workspaceID, actorID, at)
}

func (w workspaceWriter) MoveWorkItems(ctx context.Context, to biz.Node, items []biz.WorkItem) error {
	tx := w.tx.WithContext(ctx)
	type place struct {
		ID       string  `json:"id"`
		StatusID string  `json:"status_id"`
		TypeID   string  `json:"type_id"`
		ParentID *string `json:"parent_id"`
		// Assignees are IDs.
		Assignees []string `json:"assignees"`
	}
	places, ids := make([]place, len(items)), make([]string, len(items))
	for n, i := range items {
		places[n], ids[n] = place{i.ID, i.Status.ID, i.Type.ID, nullable(i.Parent.ID), make([]string, len(i.Assignees))}, i.ID
		for a, assignee := range i.Assignees {
			places[n].Assignees[a] = assignee.ID
		}
	}
	if err := noteItemsBefore(ctx, tx, ids...); err != nil {
		return err
	}
	if err := noteItemsShowing(tx, to.WorkspaceID, ids...); err != nil {
		return err
	}
	document, err := json.Marshal(places)
	if err != nil {
		return err
	}
	args := map[string]any{"workspace": to.WorkspaceID, "project": to.ProjectID, "list": to.ID, "ids": anyOf(ids), "places": string(document), "at": time.Now().UTC()}
	for _, statement := range []string{
		"DELETE FROM work_item_labels WHERE item_id = ANY(CAST(@ids AS uuid[])) AND project_id <> @project",
		"DELETE FROM module_items WHERE item_id = ANY(CAST(@ids AS uuid[])) AND project_id <> @project",
		// An estimate comes along when both projects have its scale. The others, of which nobody
		// sees anything now, end here, or one could appear in a project that never gave it.
		`DELETE FROM work_item_estimates USING work_items, projects AS origin, projects AS destination
		WHERE work_items.id = work_item_estimates.item_id AND origin.id = work_items.project_id AND destination.id = @project
			AND work_items.id = ANY(CAST(@ids AS uuid[])) AND work_items.project_id <> @project
			AND (work_item_estimates.scale_id IS DISTINCT FROM origin.estimation_scale_id OR work_item_estimates.scale_id IS DISTINCT FROM destination.estimation_scale_id)`,
		`DELETE FROM work_item_assignees USING jsonb_to_recordset(CAST(@places AS jsonb)) AS place(id uuid, assignees jsonb)
		WHERE item_id = place.id AND NOT place.assignees @> to_jsonb(user_id::text)`,
		// One statement, because a sub-item and its parent have to be in the same project.
		`UPDATE work_items SET project_id = @project, list_id = @list, status_id = place.status_id, type_id = place.type_id, parent_id = place.parent_id, ` + laterUpdate + `
		FROM jsonb_to_recordset(CAST(@places AS jsonb)) AS place(id uuid, status_id uuid, type_id uuid, parent_id uuid)
		WHERE work_items.workspace_id = @workspace AND work_items.id = place.id`,
		"UPDATE work_item_keys SET is_current = false WHERE item_id = ANY(CAST(@ids AS uuid[])) AND is_current AND project_id <> @project",
		// The former key in this project can belong to nobody else.
		"UPDATE work_item_keys SET is_current = true WHERE item_id = ANY(CAST(@ids AS uuid[])) AND NOT is_current AND project_id = @project",
		`WITH fresh AS (
			SELECT id, row_number() OVER (ORDER BY id) AS place FROM work_items
			WHERE id = ANY(CAST(@ids AS uuid[])) AND NOT EXISTS (SELECT FROM work_item_keys WHERE item_id = work_items.id AND is_current)
		), given AS (
			UPDATE projects SET next_item_number = next_item_number + (SELECT count(*) FROM fresh)
			WHERE workspace_id = @workspace AND id = @project AND EXISTS (SELECT FROM fresh)
			RETURNING next_item_number - (SELECT count(*) FROM fresh) AS first
		)
		INSERT INTO work_item_keys(workspace_id, project_id, number, item_id, is_current)
		SELECT @workspace, @project, given.first + fresh.place - 1, fresh.id, true FROM fresh, given`,
	} {
		if err := tx.Exec(statement, args).Error; err != nil {
			return err
		}
	}
	return pauseTimers(tx, onItems+" AND NOT (SELECT time_tracking FROM projects WHERE id = @project)", map[string]any{"ids": anyOf(ids), "project": to.ProjectID})
}
