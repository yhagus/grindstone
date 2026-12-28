package data

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

// fragment is a part of a statement with an argument for each ? in it.
type fragment struct {
	sql  string
	args []any
}

func (f fragment) expression() clause.Expr { return clause.Expr{SQL: f.sql, Vars: f.args} }

// combined returns the parts with separator between them, and otherwise when there are none.
func combined(parts []fragment, separator, otherwise string) fragment {
	if len(parts) == 0 {
		return fragment{sql: otherwise}
	}
	var whole fragment
	texts := make([]string, len(parts))
	for i, p := range parts {
		texts[i] = "(" + p.sql + ")"
		whole.args = append(whole.args, p.args...)
	}
	whole.sql = strings.Join(texts, separator)
	return whole
}

// itemQuery collects the columns that a biz.ResolvedQuery needs of each work item. Its
// methods write SQL about "item", a row of matches.
type itemQuery struct {
	access  RecordAccess
	columns map[string]queryColumn
	// reached is biz.ResolvedQuery.ReachedScopes.
	reached []string
}

// column returns the column of f. The first time it becomes one of the work items.
func (q *itemQuery) column(f biz.QueryField) (queryColumn, error) {
	if c, known := q.columns[f.Key]; known {
		return c, nil
	}
	n := len(q.columns)
	c, known := standardColumns[f.Key]
	if f.Custom != nil {
		field := fmt.Sprintf("custom_%d", n)
		var err error
		if c, err = customColumn(*f.Custom, field); err != nil {
			return queryColumn{}, err
		}
		q.access.Args[field] = f.Custom.ID
	} else if !known {
		return queryColumn{}, fmt.Errorf("work item field %s has no column", f.Key)
	}
	// The key of a custom field can be longer than a name in PostgreSQL.
	c.name = fmt.Sprintf("value_%d", n)
	if c.placed {
		c.rankArgs = []any{anyOf(q.reached)}
	}
	if f.Open() {
		q.access.Open[c.name] = c.value
	} else {
		q.access.Fields[c.name], q.access.Targets[c.name] = c.value, f.Key
	}
	q.columns[f.Key] = c
	return c, nil
}

// rankIn returns the place of value, which is SQL, in the order of c.
func (c queryColumn) rankIn(value string) fragment {
	if c.rank == "" {
		return fragment{sql: value}
	}
	return fragment{sql: fmt.Sprintf(c.rank, value), args: c.rankArgs}
}

// place returns where a work item is in the order of f, which is where the first of several
// values is.
func (q *itemQuery) place(f biz.QueryField) (fragment, queryColumn, error) {
	c, err := q.column(f)
	if err != nil {
		return fragment{}, queryColumn{}, err
	}
	if !f.Several {
		return c.rankIn("item." + c.name), c, nil
	}
	rank := c.rankIn("entry.value")
	rank.sql = "(SELECT min(" + rank.sql + ") FROM unnest(item." + c.name + ") AS entry(value))"
	return rank, c, nil
}

// expression returns the condition that e puts on an item. It is never NULL.
func (q *itemQuery) expression(e biz.ResolvedExpression) (fragment, error) {
	if e.Condition != nil {
		return q.condition(*e.Condition)
	}
	nodes, separator := e.All, " AND "
	if len(e.Any) > 0 {
		nodes, separator = e.Any, " OR "
	}
	parts := make([]fragment, len(nodes))
	for i, node := range nodes {
		var err error
		if parts[i], err = q.expression(node); err != nil {
			return fragment{}, err
		}
	}
	return combined(parts, separator, "true"), nil
}

// opposites are the operators that hold where another one does not, also for a work item
// without a value.
var opposites = map[biz.ConditionOperator]biz.ConditionOperator{
	biz.IsNoneOf: biz.IsAnyOf, biz.DoesNotContain: biz.Contains, biz.DoesNotEqual: biz.Equals,
}

func (q *itemQuery) condition(c biz.ResolvedCondition) (fragment, error) {
	column, err := q.column(c.Field)
	if err != nil {
		return fragment{}, err
	}
	operator, negated := opposites[c.Operator]
	if !negated {
		operator = c.Operator
	}
	compared, err := column.compared("item."+column.name, operator, c)
	if err != nil {
		return fragment{}, err
	}
	if negated {
		compared.sql = "(" + compared.sql + ") IS NOT TRUE"
	} else {
		compared.sql = "(" + compared.sql + ") IS TRUE"
	}
	return compared, nil
}

// compared returns whether value, which is SQL, stands to the operands of c as operator says.
func (c queryColumn) compared(value string, operator biz.ConditionOperator, with biz.ResolvedCondition) (fragment, error) {
	switch operator {
	case biz.IsEmpty:
		return fragment{sql: value + " IS NULL"}, nil
	case biz.IsNotEmpty:
		return fragment{sql: value + " IS NOT NULL"}, nil
	}
	operand := "?::" + string(c.of)
	if periods := with.Periods; len(periods) > 0 {
		first, last := periods[0], periods[len(periods)-1]
		from, before := value+" >= "+operand, value+" < "+operand
		switch operator {
		case biz.Equals, biz.IsBetween:
			return fragment{from + " AND " + before, []any{first.From, last.To}}, nil
		case biz.IsBefore:
			return fragment{before, []any{first.From}}, nil
		case biz.IsAfter:
			return fragment{from, []any{first.To}}, nil
		case biz.IsOnOrBefore:
			return fragment{before, []any{first.To}}, nil
		case biz.IsOnOrAfter:
			return fragment{from, []any{first.From}}, nil
		}
	}
	if values := with.Values; len(values) > 0 {
		switch operator {
		case biz.IsAnyOf:
			if with.Field.Several {
				return fragment{value + " && " + operand + "[]", []any{anyOf(values)}}, nil
			}
			return fragment{value + " = ANY(" + operand + "[])", []any{anyOf(values)}}, nil
		case biz.Contains:
			return fragment{value + " ILIKE ?", []any{likePattern(values[0])}}, nil
		case biz.Equals:
			if c.of == sqlText {
				return fragment{"lower(" + value + ") = lower(" + operand + ")", []any{values[0]}}, nil
			}
			return fragment{value + " = " + operand, []any{values[0]}}, nil
		case biz.IsLessThan:
			return fragment{value + " < " + operand, []any{values[0]}}, nil
		case biz.IsLessThanOrEqual:
			return fragment{value + " <= " + operand, []any{values[0]}}, nil
		case biz.IsGreaterThan:
			return fragment{value + " > " + operand, []any{values[0]}}, nil
		case biz.IsGreaterThanOrEqual:
			return fragment{value + " >= " + operand, []any{values[0]}}, nil
		case biz.IsBetween:
			return fragment{value + " BETWEEN " + operand + " AND " + operand, []any{values[0], values[1]}}, nil
		}
	}
	return fragment{}, fmt.Errorf("field %s cannot be compared with %s", with.Field.Key, operator)
}

// ofGroup returns whether an item is in the group with value, empty for the one without.
func (q *itemQuery) ofGroup(f biz.QueryField, value string) (fragment, error) {
	c, err := q.column(f)
	switch {
	case err != nil:
		return fragment{}, err
	case value == "":
		return fragment{sql: "item." + c.name + " IS NULL"}, nil
	case f.Several:
		return fragment{"?::" + string(c.of) + " = ANY(item." + c.name + ")", []any{value}}, nil
	default:
		return fragment{"item." + c.name + " = ?::" + string(c.of), []any{value}}, nil
	}
}

func newItemQuery(asked biz.ResolvedQuery) itemQuery {
	access := accessTo(asked.WorkItemFilter)
	access.ViewField = biz.ViewWorkItemField
	access.Fields, access.Targets, access.Open = map[string]string{}, map[string]string{}, map[string]string{}
	return itemQuery{access: access, columns: map[string]queryColumn{}, reached: asked.ReachedScopes}
}

// matches selects the visible work items for which where holds as "item", with the columns
// that the query asked for before.
func (q *itemQuery) matches(db *gorm.DB, actor biz.Actor, workspaceID string, where fragment) *gorm.DB {
	return db.Table("(?) AS item", VisibleRecords(db, actor, workspaceID, q.access)).Where(where.expression()).Session(&gorm.Session{})
}

// itemOrder is the order of a query over rows with a column place_<n> for each sort.
type itemOrder struct {
	sorts   []biz.ResolvedSort
	columns []queryColumn
}

// after returns the condition for the rows that follow position, or biz.UnknownCursor when
// this order has no such position.
func (o itemOrder) after(position biz.ItemPosition) (fragment, error) {
	if len(position.Values) != len(o.sorts) {
		return fragment{}, biz.UnknownCursor
	}
	// From the last criterion to the first: what follows is behind here, or level and behind
	// in the next ones.
	following := fragment{"placed.id < ?::uuid", []any{position.ID}}
	for i, value := range slices.Backward(position.Values) {
		place := fmt.Sprintf("placed.place_%d", i)
		if value == nil {
			following.sql = place + " IS NULL AND (" + following.sql + ")"
			continue
		}
		of := o.columns[i].rankOf
		if !of.accepts(*value) {
			return fragment{}, biz.UnknownCursor
		}
		direction, operand := " > ", "?::"+string(of)
		if o.sorts[i].Descending {
			direction = " < "
		}
		following.sql = place + direction + operand + " OR " + place + " IS NULL OR " + place + " = " + operand + " AND (" + following.sql + ")"
		following.args = append([]any{*value, *value}, following.args...)
	}
	return following, nil
}

// MatchingWorkItems implements biz.WorkItemSnapshot.
func (s *Store) MatchingWorkItems(ctx context.Context, actor biz.Actor, workspaceID string, asked biz.ResolvedQuery) ([]biz.WorkItem, *biz.ItemPosition, error) {
	if asked.Limit < 1 {
		return nil, nil, nil
	}
	db := s.db.WithContext(ctx)
	q := newItemQuery(asked)
	var wanted []fragment
	if asked.Expression != nil {
		where, err := q.expression(*asked.Expression)
		if err != nil {
			return nil, nil, err
		}
		wanted = append(wanted, where)
	}
	if asked.GroupBy != nil && asked.Group != nil {
		where, err := q.ofGroup(*asked.GroupBy, *asked.Group)
		if err != nil {
			return nil, nil, err
		}
		wanted = append(wanted, where)
	}
	order := itemOrder{sorts: asked.Sorts}
	selected, written, by := fragment{sql: "item.id"}, make([]string, len(asked.Sorts)), ""
	for i, sort := range asked.Sorts {
		place, column, err := q.place(sort.Field)
		if err != nil {
			return nil, nil, err
		}
		order.columns = append(order.columns, column)
		name := fmt.Sprintf("place_%d", i)
		selected.sql += ", " + place.sql + " AS " + name
		selected.args = append(selected.args, place.args...)
		written[i] = column.rankOf.written("placed." + name)
		direction := "ASC"
		if sort.Descending {
			direction = "DESC"
		}
		by += "placed." + name + " " + direction + " NULLS LAST, "
	}
	placed := q.matches(db, actor, workspaceID, combined(wanted, " AND ", "true")).Clauses(clause.Select{Expression: selected.expression()})
	page := db.Table("(?) AS placed", placed).Select("placed.id, json_build_array(" + strings.Join(written, ", ") + ")::text AS place")
	if asked.After != nil {
		where, err := order.after(*asked.After)
		if err != nil {
			return nil, nil, err
		}
		page = page.Where(clause.Expr{SQL: "(" + where.sql + ")", Vars: where.args})
	}
	// IDs are UUIDv7, so they sort in the order of creation.
	var rows []struct{ ID, Place string }
	if err := page.Order(by + "placed.id DESC").Limit(asked.Limit + 1).Scan(&rows).Error; err != nil || len(rows) == 0 {
		return nil, nil, err
	}
	var next *biz.ItemPosition
	if len(rows) > asked.Limit {
		rows = rows[:asked.Limit]
		last := rows[len(rows)-1]
		next = &biz.ItemPosition{ID: last.ID}
		if err := json.Unmarshal([]byte(last.Place), &next.Values); err != nil {
			return nil, nil, err
		}
	}
	places, ids := make(map[string]int, len(rows)), make([]string, len(rows))
	for i, row := range rows {
		places[row.ID], ids[i] = i, row.ID
	}
	items, err := findWorkItems(db, "record.id = ANY(?::uuid[])", anyOf(ids))
	slices.SortFunc(items, func(a, b biz.WorkItem) int { return places[a.ID] - places[b.ID] })
	return items, next, err
}

// CountMatchingWorkItems implements biz.WorkItemSnapshot.
func (s *Store) CountMatchingWorkItems(ctx context.Context, actor biz.Actor, workspaceID string, asked biz.ResolvedQuery) (int, []biz.ItemGroup, error) {
	db := s.db.WithContext(ctx)
	q := newItemQuery(asked)
	where := fragment{sql: "true"}
	if asked.Expression != nil {
		var err error
		if where, err = q.expression(*asked.Expression); err != nil {
			return 0, nil, err
		}
	}
	var total int64
	if err := q.matches(db, actor, workspaceID, where).Count(&total).Error; err != nil || asked.GroupBy == nil {
		return int(total), nil, err
	}
	column, err := q.column(*asked.GroupBy)
	if err != nil {
		return 0, nil, err
	}
	// A list that is empty has one entry, without a value.
	entries := "CROSS JOIN LATERAL (SELECT item." + column.name + ") AS entry(value)"
	if asked.GroupBy.Several {
		entries = "LEFT JOIN LATERAL unnest(item." + column.name + ") AS entry(value) ON true"
	}
	grouped := q.matches(db, actor, workspaceID, where).Joins(entries).Select("entry.value, count(*) AS items").Group("entry.value")
	place := column.rankIn("counted.value")
	place.sql = column.of.written("counted.value") + " AS value, counted.items AS count, " + place.sql + " AS place"
	var rows []struct {
		Value *string
		Count int
	}
	err = db.Table("(?) AS counted", grouped).Clauses(clause.Select{Expression: place.expression()}).
		Order("counted.value IS NULL, place NULLS LAST, counted.value").Scan(&rows).Error
	groups := make([]biz.ItemGroup, len(rows))
	for i, row := range rows {
		groups[i] = biz.ItemGroup{Value: valueOf(row.Value), Count: row.Count}
	}
	return int(total), groups, err
}
