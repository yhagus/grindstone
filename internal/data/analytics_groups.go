package data

import (
	"context"

	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

// AnalyticsGroups expands only the work behind a measure. Both dimensions
// require a grant on this particular item, including when the value is empty.
func (s *Store) AnalyticsGroups(ctx context.Context, actor biz.Actor, workspaceID string, ids []string, d biz.AnalyticsDimensions) (map[string][]biz.AnalyticsGroup, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	q := newItemQuery(biz.ResolvedQuery{ReachedScopes: d.ReachedScopes})
	selected := fragment{sql: "item.id"}
	var joins []string
	for i, field := range []biz.QueryField{d.Group, d.Segment} {
		if field.Key == "" {
			continue
		}
		c, err := q.column(field)
		if err != nil {
			return nil, err
		}
		alias := []string{"primary_value", "secondary_value"}[i]
		name := []string{"group", "breakdown"}[i]
		joins = append(joins, c.entriesAs(field, alias))
		value := alias + ".value"
		display := c.groupName(field, value)
		selected.sql += ", " + c.of.written(value) + " AS " + name + "_key, " + display.sql + ` AS "` + name + `"`
		selected.args = append(selected.args, display.args...)
	}
	if d.ClosedCycleID != "" {
		cycleAnalyticsAccess(d.ClosedCycleID, true)(&q)
	}
	q.requireAnalyticsFields()
	db := q.matches(s.db.WithContext(ctx), actor, workspaceID, fragment{sql: "item.id = ANY(?::uuid[])", args: []any{anyOf(ids)}})
	for _, join := range joins {
		db = db.Joins(join)
	}
	var values []struct {
		ID                 string
		biz.AnalyticsGroup `gorm:"embedded"`
	}
	err := db.Clauses(clause.Select{Expression: selected.expression()}).Scan(&values).Error
	if err != nil {
		return nil, err
	}
	out := map[string][]biz.AnalyticsGroup{}
	for _, row := range values {
		out[row.ID] = append(out[row.ID], row.AnalyticsGroup)
	}
	return out, nil
}

// Use the query's scope-aware names for references. A rank that conveys
// order instead of a name needs a separate display value.
func (c queryColumn) groupName(f biz.QueryField, value string) fragment {
	if c.of != sqlUUID {
		return fragment{sql: c.of.written(value)}
	}
	switch f.Key {
	case biz.PriorityItemField:
		return fragment{sql: "(SELECT name FROM work_item_priorities WHERE id = " + value + ")"}
	case biz.TypeItemField:
		return fragment{sql: "(SELECT name FROM work_item_types WHERE id = " + value + ")"}
	case biz.StatusItemField:
		return fragment{sql: "(SELECT name FROM workflow_statuses WHERE id = " + value + ")"}
	case biz.EstimateField:
		return fragment{sql: "(SELECT label FROM estimation_values WHERE id = " + value + ")"}
	}
	if f.Custom != nil && (f.Custom.Type == biz.SelectField || f.Custom.Type == biz.MultiSelectField) {
		return fragment{sql: "(SELECT choice->>'name' FROM custom_fields CROSS JOIN LATERAL jsonb_array_elements(config->'options') choice WHERE id = ? AND choice->>'id' = " + value + "::text)", args: []any{f.Custom.ID}}
	}
	return c.rankIn(value)
}
