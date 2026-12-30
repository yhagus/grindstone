package data

import (
	"context"
	"maps"
	"slices"
	"strings"
	"time"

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
	for _, field := range asked.RequiredFields {
		if _, err := q.column(field); err != nil {
			return nil, err
		}
	}
	for _, apply := range configure {
		apply(&q)
	}
	q.requireAnalyticsFields()
	return q.matches(db, actor, workspaceID, where), nil
}

// A field can be enabled elsewhere and disabled on this list. Inactive
// values must not count as missing or satisfy a negative condition.
func (q *itemQuery) requireAnalyticsFields() {
	q.access.NeedsFields = true
	for _, arg := range slices.Sorted(maps.Keys(q.access.Args)) {
		if !strings.HasPrefix(arg, "custom_") {
			continue
		}
		if q.access.Where != "" {
			q.access.Where += " AND "
		}
		q.access.Where += `(SELECT is_enabled FROM field_activations
			WHERE project_id = record.project_id AND field_id = @` + arg + `
			AND (list_id = record.list_id OR list_id IS NULL)
			ORDER BY list_id NULLS LAST LIMIT 1)`
	}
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

// CreatedItems applies the date window to creation in the viewer's time zone.
func (s *Store) CreatedItems(ctx context.Context, actor biz.Actor, workspaceID string, query biz.ResolvedQuery, from, before time.Time) ([]biz.ItemReference, error) {
	db := s.db.WithContext(ctx)
	visible, err := analyticsItems(db, actor, workspaceID, query, func(q *itemQuery) {
		q.access.Open["title"] = "record.title"
		q.access.Open["project_id"] = "record.project_id"
		q.access.Open["created_at"] = "record.created_at"
	})
	if err != nil {
		return nil, err
	}
	var rows []biz.ItemReference
	err = visible.Where("item.created_at >= ? AND item.created_at < ?", from, before).
		Joins("JOIN work_item_keys wk ON wk.item_id = item.id AND wk.is_current").
		Joins("JOIN project_identifiers p ON p.project_id = item.project_id AND p.is_current").
		Select("item.id, item.title, p.identifier || '-' || wk.number AS key").
		Order("item.created_at, item.id").Scan(&rows).Error
	return rows, err
}
