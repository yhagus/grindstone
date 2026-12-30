package data

import (
	"context"
	"encoding/json"
	"time"

	"grindstone/internal/biz"
)

// FlowItems reads the same dated status changes as delivery reports. Require the
// caller's current access to both the item and the fields used by the filter.
func (s *Store) FlowItems(ctx context.Context, actor biz.Actor, workspaceID string, query biz.ResolvedQuery, before time.Time, withAssignees bool) ([]biz.FlowItem, error) {
	db := s.db.WithContext(ctx)
	people := ""
	visible, err := analyticsItems(db, actor, workspaceID, query, func(q *itemQuery) {
		q.access.Open["workspace_id"] = "record.workspace_id"
		q.access.Open["project_id"] = "record.project_id"
		q.access.Open["created_at"] = "record.created_at"
		q.access.Open["title"] = "record.title"
		if withAssignees {
			q.access.Fields[biz.AssigneesField] = "true"
			people = `, (SELECT COALESCE(jsonb_agg(jsonb_build_object('id', u.id, 'name', u.name)), '[]')
				FROM work_item_assignees a JOIN users u ON u.id = a.user_id WHERE a.item_id = fact.item_id) AS assignees`
		}
	})
	if err != nil {
		return nil, err
	}
	var rows []struct {
		ID, Key, Title, History, Assignees string
		CreatedAt                          time.Time
	}
	facts := visible.Select("item.id AS item_id, item.workspace_id, item.project_id, item.created_at, item.title").Where("item.created_at < ?", before)
	err = db.Table("(?) AS fact", facts).
		Joins("JOIN work_item_keys AS wk ON wk.item_id = fact.item_id AND wk.is_current").
		Joins("JOIN project_identifiers AS p ON p.project_id = fact.project_id AND p.is_current").
		Select(`fact.item_id AS id, p.identifier || '-' || wk.number AS key, fact.title, fact.created_at,
			(SELECT COALESCE(jsonb_agg(jsonb_build_object('at', a.at, 'name', step.name, 'effect', `+categoryEffect+`) ORDER BY a.at, a.id), '[]')`+statusChanges+` AND a.at < ?) AS history`+people, before).
		Order("fact.item_id").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	items := make([]biz.FlowItem, len(rows))
	for i, row := range rows {
		items[i] = biz.FlowItem{ItemReference: biz.ItemReference{ID: row.ID, Key: row.Key, Title: row.Title}, CreatedAt: row.CreatedAt}
		if withAssignees {
			if err := json.Unmarshal([]byte(row.Assignees), &items[i].Assignees); err != nil {
				return nil, err
			}
		}
		if err := json.Unmarshal([]byte(row.History), &items[i].History); err != nil {
			return nil, err
		}
	}
	return items, nil
}
