package data

import (
	"fmt"
	"math/big"
	"strings"
	"time"
	"unicode/utf8"

	"grindstone/internal/biz"
)

// sqlType is the type of an SQL expression, as a cast names it.
type sqlType string

const (
	sqlUUID    sqlType = "uuid"
	sqlText    sqlType = "text"
	sqlNumeric sqlType = "numeric"
	sqlDate    sqlType = "date"
	sqlTime    sqlType = "timestamptz"
	sqlBoolean sqlType = "boolean"
)

// written returns SQL for the value of an expression as a text, which accepts recognizes and
// a cast reads again.
func (t sqlType) written(expression string) string {
	switch t {
	case sqlDate:
		return "to_char(" + expression + ", 'YYYY-MM-DD')"
	case sqlTime:
		return "to_char(" + expression + ` AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"')`
	default:
		return "(" + expression + ")::text"
	}
}

// accepts reports whether text could be a result of written for a sqlText, sqlNumeric,
// sqlDate or sqlTime. PostgreSQL fails on a cast of any other.
func (t sqlType) accepts(text string) bool {
	switch t {
	case sqlText:
		return utf8.ValidString(text) && !strings.ContainsRune(text, 0)
	case sqlNumeric:
		_, valid := new(big.Rat).SetString(text)
		return valid && len(text) <= 40 && !strings.ContainsAny(text, "/eEpPxXoObB_")
	case sqlDate:
		day, err := time.Parse(time.DateOnly, text)
		return err == nil && day.Year() > 0
	case sqlTime:
		at, err := time.Parse(time.RFC3339, text)
		return err == nil && at.UTC().Year() > 0
	default:
		return false
	}
}

// queryColumn is the SQL of a biz.QueryField.
type queryColumn struct {
	// name is that of the column in a query, set by itemQuery.column.
	name string
	// value is the value on "record" as VisibleRecords describes it, an array of them for a
	// field with several. An array is NULL and never empty.
	value string
	of    sqlType
	// rank gives the place of a value, which %s stands for, in the order of the field. It is
	// empty when that is the value itself. rankArgs are for each ? in it.
	rank     string
	rankArgs []any
	rankOf   sqlType
	// target is the key of the field that decides who may view the value, when that is another
	// one than its own.
	target string
	// placed is set by the function placed. itemQuery.column sets the rankArgs then.
	placed bool
}

// named orders the IDs of a table by a name. Everybody who sees a value has to be able to find
// the name elsewhere, because the order tells it and a cursor holds it. Members are such, whom
// every other member can list.
func named(value, table, name string) queryColumn {
	return queryColumn{value: value, of: sqlUUID, rank: "(SELECT " + name + " FROM " + table + " WHERE id = %s)", rankOf: sqlText}
}

// placed is named for what is in the scope that the SQL scope returns for a row of the table.
// Only who reaches that scope finds the name elsewhere. For anybody else the value has no
// rank, so it comes last.
func placed(value, table, scope string) queryColumn {
	return queryColumn{value: value, of: sqlUUID, rank: "(SELECT name FROM " + table + " WHERE id = %s AND " + scope + " = ANY(?::uuid[]))", rankOf: sqlText, placed: true}
}

// plain is a value that is its own place.
func plain(value string, of sqlType) queryColumn {
	return queryColumn{value: value, of: of, rankOf: of}
}

// standardColumns are those of the standard fields that biz lets a query name, by key.
var standardColumns = map[string]queryColumn{
	"title":              plain("record.title", sqlText),
	biz.DescriptionField: plain("NULLIF(record.description, '')", sqlText),
	// Several workflows have a status at the same place, so its name decides next.
	biz.StatusItemField: {value: "record.status_id", of: sqlUUID, rank: "(SELECT to_char(position, 'FM0000000000') || ' ' || name FROM workflow_statuses WHERE id = %s)", rankOf: sqlText},
	biz.StatusEffectField: {value: "(SELECT " + categoryEffect + `
		FROM workflow_statuses JOIN status_categories AS category ON category.id = workflow_statuses.category_id WHERE workflow_statuses.id = record.status_id)`,
		of: sqlText, rank: "array_position(ARRAY['not_started', 'in_progress', 'completed', 'cancelled'], %s)", rankOf: sqlNumeric},
	biz.TypeItemField:     {value: "record.type_id", of: sqlUUID, rank: "(SELECT position FROM work_item_types WHERE id = %s)", rankOf: sqlNumeric},
	biz.PriorityItemField: {value: "record.priority_id", of: sqlUUID, rank: "(SELECT position FROM work_item_priorities WHERE id = %s)", rankOf: sqlNumeric},
	// Only the present scale of the project counts. Every member can read the scales.
	biz.EstimateField: {value: "(SELECT work_item_estimates.value_id FROM projects " + joinEstimate("record.id") + " WHERE projects.id = record.project_id)",
		of: sqlUUID, rank: `(SELECT to_char(scale.position, 'FM0000000000') || ' ' || to_char(estimated.position, 'FM0000000000')
			FROM estimation_values AS estimated JOIN estimation_scales AS scale ON scale.id = estimated.scale_id WHERE estimated.id = %s)`, rankOf: sqlText},
	// Whoever may view this field of a work item finds its cycles and modules in the project
	// where it is now, as biz.reachItemSets decides, so the names tell nothing new. A closed
	// cycle keeps work items that moved to another project. It is no value there, because its
	// name would tell about the former project.
	biz.CyclesField: named(`(SELECT array_agg(cycle_id) FROM cycle_memberships JOIN cycles ON cycles.id = cycle_id AND cycles.project_id = record.project_id
		WHERE cycle_memberships.workspace_id = record.workspace_id AND item_id = record.id AND removed_at IS NULL)`, "cycles", "name"),
	biz.ModulesField:        named("(SELECT array_agg(module_id) FROM module_items WHERE item_id = record.id)", "modules", "name"),
	biz.LabelsField:         placed("(SELECT array_agg(label_id) FROM work_item_labels WHERE item_id = record.id)", "project_labels", "project_id"),
	biz.AssigneesField:      named("(SELECT array_agg(user_id) FROM work_item_assignees WHERE item_id = record.id)", "users", "name"),
	biz.PrimaryField:        named("(SELECT user_id FROM work_item_assignees WHERE item_id = record.id AND is_primary)", "users", "name"),
	biz.StartDateField:      plain("record.start_date", sqlDate),
	biz.DueDateField:        plain("record.due_date", sqlDate),
	biz.ReviewLinkItemField: plain("NULLIF(record.review_link, '')", sqlText),
	biz.ProjectField:        placed("record.project_id", "projects", "id"),
	biz.ListField:           placed("record.list_id", "project_nodes", "COALESCE(parent_id, project_id)"),
	biz.ParentField:         named("CASE WHEN "+workItemAccess.visible("record.parent_id")+" THEN record.parent_id END", "work_items", "title"),
	// The table work_item_subscriptions says who follows, and only the viewer learns it here.
	biz.FollowedField: plain("EXISTS (SELECT FROM work_item_subscriptions WHERE item_id = record.id AND user_id = @user AND is_following)", sqlBoolean),
	biz.DelegatedField: {value: "EXISTS (SELECT FROM work_item_assignees WHERE item_id = record.id AND assigned_by = @user AND user_id <> @user )",
		of: sqlBoolean, rankOf: sqlBoolean, target: biz.AssigneesField},
	"created_by": named("record.created_by", "users", "name"),
	"created_at": plain("record.created_at", sqlTime),
	"updated_at": plain("record.updated_at", sqlTime),
}

// customColumn returns the column of a custom field. field is the name of the parameter that
// holds its ID.
func customColumn(f biz.CustomField, field string) (queryColumn, error) {
	stored := func(selected string) string {
		return "(SELECT " + selected + " FROM work_item_field_values WHERE item_id = record.id AND field_id = @" + field + " )"
	}
	options := func(selected string) queryColumn {
		ids := make([]string, len(f.Config.Options))
		for i, o := range f.Config.Options {
			ids[i] = o.ID
		}
		return queryColumn{value: stored(selected), of: sqlUUID, rank: "array_position(?::uuid[], %s)", rankArgs: []any{anyOf(ids)}, rankOf: sqlNumeric}
	}
	switch f.Type {
	case biz.TextField, biz.LongTextField, biz.URLField, biz.EmailField:
		return plain(stored("text_value"), sqlText), nil
	case biz.NumberField, biz.CurrencyField, biz.PercentageField:
		return plain(stored("number_value"), sqlNumeric), nil
	case biz.DateField:
		return plain(stored("date_value"), sqlDate), nil
	case biz.DateTimeField:
		return plain(stored("time_value"), sqlTime), nil
	case biz.CheckboxField:
		return queryColumn{value: stored("boolean_value"), of: sqlBoolean, rank: "(%s)::integer", rankOf: sqlNumeric}, nil
	case biz.SelectField:
		return options("option_id"), nil
	case biz.MultiSelectField:
		return options("array_agg(option_id)"), nil
	case biz.UserField:
		return named(stored("user_id"), "users", "name"), nil
	case biz.UsersField:
		return named(stored("array_agg(user_id)"), "users", "name"), nil
	case biz.WorkItemsField:
		return named(`(SELECT array_agg(other_item_id) FROM work_item_field_values WHERE item_id = record.id AND field_id = @`+field+`
			AND `+workItemAccess.visible("other_item_id")+`)`, "work_items", "title"), nil
	default:
		return queryColumn{}, fmt.Errorf("custom field %s of the type %s has no column", f.Key, f.Type)
	}
}
