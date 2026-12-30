package data

import (
	"cmp"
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
		q.access.Fields[c.name], q.access.Targets[c.name] = c.value, cmp.Or(c.target, f.Key)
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

// entries joins an item with each of its values in c, the column of f, as "entry.value". An
// item without a value has one entry, which is NULL.
func (c queryColumn) entries(f biz.QueryField) string {
	return c.entriesAs(f, "entry")
}

func (c queryColumn) entriesAs(f biz.QueryField, alias string) string {
	if f.Several {
		return "LEFT JOIN LATERAL unnest(item." + c.name + ") AS " + alias + "(value) ON true"
	}
	return "CROSS JOIN LATERAL (SELECT item." + c.name + ") AS " + alias + "(value)"
}

// wanted returns the condition that the expression and the schedule of asked put on an item.
func (q *itemQuery) wanted(asked biz.ResolvedQuery) (fragment, error) {
	var parts []fragment
	if asked.Expression != nil {
		matching, err := q.expression(*asked.Expression)
		if err != nil {
			return fragment{}, err
		}
		parts = append(parts, matching)
	}
	if asked.Schedule != nil {
		scheduled, err := q.scheduled(*asked.Schedule)
		if err != nil {
			return fragment{}, err
		}
		parts = append(parts, scheduled)
	}
	return combined(parts, " AND ", "true"), nil
}

// scheduled returns whether an item has the place in the calendar that s describes. It reads
// the dates as the viewer sees them, so a hidden one is missing, also for somebody who may
// view it nowhere.
func (q *itemQuery) scheduled(s biz.WorkItemSchedule) (fragment, error) {
	start, err := q.column(biz.QueryField{Key: biz.StartDateField})
	if err != nil {
		return fragment{}, err
	}
	due, err := q.column(biz.QueryField{Key: biz.DueDateField})
	if err != nil {
		return fragment{}, err
	}
	first, last := "item."+start.name, "item."+due.name
	if s.Undated {
		return fragment{sql: first + " IS NULL AND " + last + " IS NULL"}, nil
	}
	return fragment{"(COALESCE(" + first + ", " + last + ") <= ?::date AND COALESCE(" + last + ", " + first + ") >= ?::date) IS TRUE", []any{s.To, s.From}}, nil
}

// personalWorkItems narrows the records to those in which the viewer has a part. Every group of
// their work is among them, and they are few in a workspace with many work items.
const personalWorkItems = ` AND record.id IN (
		SELECT item_id FROM work_item_assignees WHERE workspace_id = @workspace AND user_id = @user
		UNION SELECT item_id FROM work_item_assignees WHERE workspace_id = @workspace AND assigned_by = @user
		UNION SELECT item_id FROM work_item_subscriptions WHERE workspace_id = @workspace AND user_id = @user AND is_following
		UNION SELECT id FROM work_items WHERE workspace_id = @workspace AND created_by = @user
	)`

func newItemQuery(asked biz.ResolvedQuery) itemQuery {
	access := accessTo(asked.WorkItemFilter)
	if asked.ItemIDs != nil {
		access.Where += " AND record.id = ANY(@items ::uuid[])"
		access.Args["items"] = anyOf(asked.ItemIDs)
	}
	if asked.Personal {
		access.Where += personalWorkItems
	}
	access.ViewField = biz.ViewWorkItemField
	access.Fields, access.Targets, access.Open = map[string]string{}, map[string]string{}, map[string]string{}
	return itemQuery{access: access, columns: map[string]queryColumn{}, reached: asked.ReachedScopes}
}

// matches selects the visible work items for which where holds as "item", with the columns
// that the query asked for before.
func (q *itemQuery) matches(db *gorm.DB, actor biz.Actor, workspaceID string, where fragment) *gorm.DB {
	return db.Table("(?) AS item", VisibleRecords(db, actor, workspaceID, q.access)).Where(where.expression()).Session(&gorm.Session{})
}

// itemOrder is the order of a query over rows, called "placed", with the ID of a work item
// and a column place_<n> for each sort.
type itemOrder struct {
	sorts   []biz.ResolvedSort
	columns []queryColumn
	// places selects the columns of an item, each after a comma.
	places fragment
	// by is the order in SQL.
	by string
	// position is SQL for biz.ItemPosition.Values as a JSON text.
	position string
}

func (q *itemQuery) order(sorts []biz.ResolvedSort) (itemOrder, error) {
	o := itemOrder{sorts: sorts}
	written := make([]string, len(sorts))
	for i, sort := range sorts {
		place, column, err := q.place(sort.Field)
		if err != nil {
			return itemOrder{}, err
		}
		o.columns = append(o.columns, column)
		name := fmt.Sprintf("place_%d", i)
		o.places.sql += ", " + place.sql + " AS " + name
		o.places.args = append(o.places.args, place.args...)
		written[i] = column.rankOf.written("placed." + name)
		direction := "ASC"
		if sort.Descending {
			direction = "DESC"
		}
		o.by += "placed." + name + " " + direction + " NULLS LAST, "
	}
	// IDs are UUIDv7, so they sort in the order of creation.
	o.by += "placed.id DESC"
	o.position = "json_build_array(" + strings.Join(written, ", ") + ")::text"
	return o, nil
}

// placedItem is a row of a query in an itemOrder.
type placedItem struct {
	ID string
	// Place is a result of itemOrder.position.
	Place string
}

// firstItems returns the first limit of rows, and the position of the last one unless none
// follows.
func firstItems(rows []placedItem, limit int) ([]placedItem, *biz.ItemPosition, error) {
	if len(rows) <= limit {
		return rows, nil, nil
	}
	rows = rows[:limit]
	last := rows[limit-1]
	next := &biz.ItemPosition{ID: last.ID}
	return rows, next, json.Unmarshal([]byte(last.Place), &next.Values)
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

// findQueriedItems returns the work items with ids, with their values in the custom fields.
func findQueriedItems(db *gorm.DB, ids []string, fields []biz.CustomField) ([]biz.WorkItem, error) {
	items, err := findWorkItems(db, "record.id = ANY(?::uuid[])", anyOf(ids))
	if err != nil || len(fields) == 0 {
		return items, err
	}
	return items, fillCustomFields(db, items, fields)
}

// MatchingWorkItems implements biz.WorkItemSnapshot.
func (s *Store) MatchingWorkItems(ctx context.Context, actor biz.Actor, workspaceID string, asked biz.ResolvedQuery) ([]biz.WorkItem, *biz.ItemPosition, error) {
	if asked.Limit < 1 {
		return nil, nil, nil
	}
	db := s.db.WithContext(ctx)
	q := newItemQuery(asked)
	where, err := q.wanted(asked)
	if err != nil {
		return nil, nil, err
	}
	if asked.GroupBy != nil && asked.Group != nil {
		grouped, err := q.ofGroup(*asked.GroupBy, *asked.Group)
		if err != nil {
			return nil, nil, err
		}
		where = combined([]fragment{where, grouped}, " AND ", "true")
	}
	order, err := q.order(asked.Sorts)
	if err != nil {
		return nil, nil, err
	}
	selected := fragment{sql: "item.id" + order.places.sql, args: order.places.args}
	placed := q.matches(db, actor, workspaceID, where).Clauses(clause.Select{Expression: selected.expression()})
	page := db.Table("(?) AS placed", placed).Select("placed.id, " + order.position + " AS place")
	if asked.After != nil {
		where, err := order.after(*asked.After)
		if err != nil {
			return nil, nil, err
		}
		page = page.Where(clause.Expr{SQL: "(" + where.sql + ")", Vars: where.args})
	}
	var rows []placedItem
	if err := page.Order(order.by).Offset(asked.Offset).Limit(asked.Limit + 1).Scan(&rows).Error; err != nil || len(rows) == 0 {
		return nil, nil, err
	}
	rows, next, err := firstItems(rows, asked.Limit)
	if err != nil {
		return nil, nil, err
	}
	places, ids := make(map[string]int, len(rows)), make([]string, len(rows))
	for i, row := range rows {
		places[row.ID], ids[i] = i, row.ID
	}
	items, err := findQueriedItems(db, ids, asked.Fields)
	slices.SortFunc(items, func(a, b biz.WorkItem) int { return places[a.ID] - places[b.ID] })
	return items, next, err
}

// GroupedWorkItems implements biz.WorkItemSnapshot.
func (s *Store) GroupedWorkItems(ctx context.Context, actor biz.Actor, workspaceID string, asked biz.ResolvedQuery, groups []string) ([]biz.WorkItem, map[string]biz.GroupedItems, error) {
	if asked.Limit < 1 || len(groups) == 0 {
		return nil, nil, nil
	}
	db := s.db.WithContext(ctx)
	q := newItemQuery(asked)
	where, err := q.wanted(asked)
	if err != nil {
		return nil, nil, err
	}
	column, err := q.column(*asked.GroupBy)
	if err != nil {
		return nil, nil, err
	}
	order, err := q.order(asked.Sorts)
	if err != nil {
		return nil, nil, err
	}
	values := slices.DeleteFunc(slices.Clone(groups), func(value string) bool { return value == "" })
	among := fragment{"entry.value = ANY(?::" + string(column.of) + "[])", []any{anyOf(values)}}
	if len(values) < len(groups) {
		among.sql += " OR entry.value IS NULL"
	}
	selected := fragment{sql: "item.id, " + column.of.written("entry.value") + " AS value" + order.places.sql, args: order.places.args}
	placed := q.matches(db, actor, workspaceID, combined([]fragment{where, among}, " AND ", "true")).
		Joins(column.entries(*asked.GroupBy)).Clauses(clause.Select{Expression: selected.expression()})
	numbered := db.Table("(?) AS placed", placed).
		Select("placed.id, placed.value, " + order.position + " AS place, row_number() OVER (PARTITION BY placed.value ORDER BY " + order.by + ") AS number")
	var rows []struct {
		Item  placedItem `gorm:"embedded"`
		Value *string
	}
	if err := db.Table("(?) AS numbered", numbered).Where("numbered.number <= ?", asked.Limit+1).Order("numbered.number").Scan(&rows).Error; err != nil {
		return nil, nil, err
	}
	ofGroups := map[string][]placedItem{}
	for _, row := range rows {
		value := valueOf(row.Value)
		ofGroups[value] = append(ofGroups[value], row.Item)
	}
	starts := make(map[string]biz.GroupedItems, len(ofGroups))
	var ids []string
	for value, rows := range ofGroups {
		rows, next, err := firstItems(rows, asked.Limit)
		if err != nil {
			return nil, nil, err
		}
		start := biz.GroupedItems{Next: next}
		for _, row := range rows {
			start.IDs = append(start.IDs, row.ID)
		}
		starts[value], ids = start, append(ids, start.IDs...)
	}
	slices.Sort(ids)
	items, err := findQueriedItems(db, slices.Compact(ids), asked.Fields)
	return items, starts, err
}

// CountMatchingWorkItems implements biz.WorkItemSnapshot.
func (s *Store) CountMatchingWorkItems(ctx context.Context, actor biz.Actor, workspaceID string, asked biz.ResolvedQuery) (int, []biz.ItemGroup, error) {
	db := s.db.WithContext(ctx)
	q := newItemQuery(asked)
	where, err := q.wanted(asked)
	if err != nil {
		return 0, nil, err
	}
	var total int64
	if err := q.matches(db, actor, workspaceID, where).Count(&total).Error; err != nil || asked.GroupBy == nil {
		return int(total), nil, err
	}
	column, err := q.column(*asked.GroupBy)
	if err != nil {
		return 0, nil, err
	}
	grouped := q.matches(db, actor, workspaceID, where).Joins(column.entries(*asked.GroupBy)).Select("entry.value, count(*) AS items").Group("entry.value")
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

// CountPersonalWorkItems implements biz.WorkItemSnapshot.
func (s *Store) CountPersonalWorkItems(ctx context.Context, actor biz.Actor, workspaceID string, groups []biz.ResolvedExpression) ([]int, error) {
	q := newItemQuery(biz.ResolvedQuery{Personal: true})
	var counted fragment
	numbers := make([]string, len(groups))
	for i, g := range groups {
		in, err := q.expression(g)
		if err != nil {
			return nil, err
		}
		numbers[i] = "count(*) FILTER (WHERE " + in.sql + ")"
		counted.args = append(counted.args, in.args...)
	}
	counted.sql = "json_build_array(" + strings.Join(numbers, ", ") + ")::text"
	var document string
	err := q.matches(s.db.WithContext(ctx), actor, workspaceID, fragment{sql: "true"}).Clauses(clause.Select{Expression: counted.expression()}).Scan(&document).Error
	if err != nil {
		return nil, err
	}
	var counts []int
	return counts, json.Unmarshal([]byte(document), &counts)
}
