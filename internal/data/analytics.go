package data

import (
	"context"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

func (s *Store) WithAnalyticsReader(ctx context.Context, fn func(biz.AnalyticsReader) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// analyticsItems selects the matching work items as "item". The filters share the typed
// query used by views. A hidden field must not contribute even to a negated condition.
// Measures may require more fields or supply the facts of a closure before access is checked.
func analyticsItems(db *gorm.DB, actor biz.Actor, workspaceID string, asked biz.ResolvedQuery, configure ...func(*itemQuery)) (*gorm.DB, error) {
	q := newItemQuery(asked)
	where, err := q.wanted(asked)
	if err != nil {
		return nil, err
	}
	q.access.NeedsFields = true
	for _, apply := range configure {
		apply(&q)
	}
	return q.matches(db, actor, workspaceID, where), nil
}

// AnalyticsPlaces bounds field choices by the records available to the caller in the
// chosen project or cycle. Neither the fields' values nor their contents are read here.
func (s *Store) AnalyticsPlaces(ctx context.Context, actor biz.Actor, workspaceID, projectID, cycleID string) ([]biz.AnalyticsPlace, error) {
	db := s.db.WithContext(ctx)
	q := biz.ResolvedQuery{WorkItemFilter: biz.WorkItemFilter{ProjectID: projectID}}
	visible, err := analyticsItems(db, actor, workspaceID, q, func(query *itemQuery) {
		a := &query.access
		a.Open = map[string]string{"project_id": "record.project_id", "list_id": "record.list_id", "created": "record.created_by = @user", "assigned": "@user IN (" + a.Assignees + ")"}
		if cycleID != "" {
			a.Fields[biz.CyclesField] = "true"
			a.Args["cycle"] = cycleID
			a.Where += ` AND EXISTS(SELECT FROM cycle_memberships AS m JOIN cycles AS c ON c.id = m.cycle_id
                WHERE m.cycle_id = @cycle AND m.item_id = record.id AND c.project_id = record.project_id
                AND (m.removed_at IS NULL OR m.removed_at > c.started_at))`
		}
	})
	if err != nil {
		return nil, err
	}
	var places []biz.AnalyticsPlace
	err = visible.Select("DISTINCT item.scope_id, item.project_id, item.list_id, item.created, item.assigned").Scan(&places).Error
	return places, err
}
