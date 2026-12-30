package data

import (
	"context"
	"encoding/json"

	"grindstone/internal/biz"
)

// The same status may have different effects today and when a cycle closed. Capture the
// sequence in the closing transaction. Later status changes never enter that snapshot.
const deliveryHistory = `(SELECT COALESCE(jsonb_agg(jsonb_build_object('at', a.at, 'effect', ` + categoryEffect + `) ORDER BY a.at, a.id), '[]')` + statusChanges + `)`

const statusChanges = `
    FROM work_item_activities AS a
    CROSS JOIN LATERAL jsonb_array_elements(a.changes) AS change
    JOIN workflow_statuses AS step ON step.id = CASE WHEN change ->> 'field' = 'status' THEN (change #>> '{after,id}')::uuid END
    JOIN status_categories AS category ON category.id = step.category_id
    WHERE a.workspace_id = fact.workspace_id AND a.item_id = fact.item_id
        AND 'status' = ANY(a.fields) AND change ->> 'field' = 'status'`

const deliveryMemberships = `(SELECT jsonb_agg(jsonb_build_object('added', m.added_at, 'removed', m.removed_at) ORDER BY m.added_at)
    FROM cycle_memberships AS m WHERE m.cycle_id = fact.cycle_id AND m.item_id = fact.item_id)`

// A moved or archived work item still counts for its former cycle. For a closed one,
// apply today's rights to the snapshot. A filter on its title, assignees or effect sees
// the same values as the closure.
func cycleAnalyticsAccess(cycleID string, closed bool) func(*itemQuery) {
	return func(q *itemQuery) {
		q.access.Fields[biz.CyclesField] = "true"
		if !closed {
			return
		}
		q.access.Where = ""
		q.access.InTrash = true
		q.access.Args["cycle"] = cycleID
		q.access.Table = `(SELECT current_item.*, frozen.effect AS frozen_effect, frozen.title AS frozen_title, frozen.assignees AS frozen_assignees
            FROM (` + placedWorkItems + `) AS current_item JOIN cycle_snapshot_items AS frozen ON frozen.item_id = current_item.id WHERE frozen.cycle_id = @cycle)`
		if col, ok := q.columns["title"]; ok {
			q.access.Open[col.name] = "record.frozen_title"
		}
		if col, ok := q.columns[biz.StatusEffectField]; ok {
			q.access.Open[col.name] = "record.frozen_effect"
		}
		if col, ok := q.columns[biz.AssigneesField]; ok {
			q.access.Fields[col.name] = `(SELECT array_agg((person ->> 'id')::uuid) FROM jsonb_array_elements(record.frozen_assignees) AS person)`
		}
	}
}

func (s *Store) DeliveryItems(ctx context.Context, actor biz.Actor, c biz.Cycle, query biz.ResolvedQuery) ([]biz.DeliveryItem, error) {
	db := s.db.WithContext(ctx)
	// Membership in this cycle determines the project even for work that since moved away.
	query.ProjectID = ""
	visible, err := analyticsItems(db, actor, c.WorkspaceID, query, cycleAnalyticsAccess(c.ID, c.Snapshot != nil))
	if err != nil {
		return nil, err
	}
	facts, history, carried := presentFacts(db, c.ID), deliveryHistory, "false"
	if c.Snapshot != nil {
		facts = db.Table("cycle_snapshot_items").Where("workspace_id = ? AND cycle_id = ?", c.WorkspaceID, c.ID)
		history = "COALESCE(fact.delivery_history, '[]')"
		if c.Snapshot.TransferredTo.ID != "" {
			carried = "fact.is_transferred"
		}
	}
	var rows []struct {
		ID, Key, Title, History, Memberships string
		Effect                               biz.CategoryEffect
		Carried                              bool
	}
	err = db.Table("(?) AS fact", facts).Joins("JOIN (?) AS visible ON visible.id = fact.item_id", visible.Select("item.id")).
		Select("fact.item_id AS id, fact.item_key AS key, fact.title, fact.effect, " + carried + " AS carried, " + history + " AS history, " + deliveryMemberships + " AS memberships").
		Order("fact.item_id").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	items := make([]biz.DeliveryItem, len(rows))
	for n, row := range rows {
		items[n] = biz.DeliveryItem{ItemReference: biz.ItemReference{ID: row.ID, Key: row.Key, Title: row.Title}, Effect: row.Effect, Carried: row.Carried}
		if err := json.Unmarshal([]byte(row.History), &items[n].History); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(row.Memberships), &items[n].Memberships); err != nil {
			return nil, err
		}
	}
	return items, nil
}
