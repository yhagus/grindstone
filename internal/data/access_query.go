package data

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// RecordAccess describes a table of records, such as work items, to
// VisibleRecords. The table has the columns id, workspace_id and scope_id, the
// nearest scope that contains the record. The other members hold SQL in which
// "record" names the row, and keys that become names of columns. Write them in
// code and never take them from a client.
type RecordAccess struct {
	Table string
	// View is the permission to view a record.
	View string
	// Creator is the ID of the user who created the record, and Assignees a query
	// for the IDs of its assignees. Without them the condition never holds.
	Creator, Assignees string
	// List is the ID of the list with the record. Without it the identity of a rule of a list
	// views none.
	List string
	// ViewField is the permission to view a field. Its target is the key of the
	// field.
	ViewField string
	// Fields holds the value of each field by key.
	Fields map[string]string
	// InTrash includes the records of scopes in the Trash, for facts that outlive a deletion.
	// The rights are those that the scopes had there. Table has to include such records too.
	InTrash bool
	// Targets holds the key that ViewField names for each of Fields that has another one,
	// because its own is only the name of a column.
	Targets map[string]string
	// Open holds, by key, what everybody may know who may view the record.
	Open map[string]string
	// NeedsFields leaves out each record on which the actor may not view every one of Fields.
	NeedsFields bool
	// Where narrows the records, if it is not empty.
	Where string
	// Args are the parameters that the members above name, such as @project.
	Args map[string]any
}

// metConditions returns the conditions of grants that "record" meets for the actor.
func (a RecordAccess) metConditions() string {
	// A NULL among them matches no grant.
	met := "'ALL'"
	if a.Creator != "" {
		met += ", CASE WHEN " + a.Creator + " = @user THEN 'CREATED_BY_ME' END"
	}
	if a.Assignees != "" {
		met += ", CASE WHEN @user IN (" + a.Assignees + ") THEN 'ASSIGNED_TO_ME' END"
	}
	return "ARRAY[" + met + "]"
}

// visible returns whether id, which is SQL, belongs to a record that the actor may view. Use
// it in the values of a for VisibleRecords, to leave out a reference to any other record. It
// looks up one record at a time, because PostgreSQL misjudges how many a join would find.
func (a RecordAccess) visible(id string) string {
	return `EXISTS (SELECT FROM ` + a.Table + ` AS other
		JOIN rights ON rights.scope_id = other.scope_id
		WHERE other.id = ` + id + ` AND other.workspace_id = @workspace AND rights.view && ` + strings.ReplaceAll(a.metConditions()+a.confined(), "record.", "other.") + `)`
}

// confined returns the condition, after an AND, that keeps the identity of a rule of a list to the
// records in that list. It holds for everybody else.
func (a RecordAccess) confined() string {
	return " AND NOT EXISTS (SELECT FROM held WHERE held.list_id IS NOT NULL AND held.list_id IS DISTINCT FROM " + cmp.Or(a.List, "NULL") + ")"
}

// VisibleRecords selects the records of the workspace that the actor may view:
// id, scope_id and every one of a.Fields and a.Open, named by its key. Filter, sort,
// group, count and page the result, as in tx.Table("(?) AS item", visible), and
// nothing the actor may not view can have an influence. Read what belongs to one
// answer in one Store.WithAccessSnapshot.
//
// A field that the actor may not view on a record is NULL there, as if the record
// had no value. This is the rule for every use of the field: a filter by it does
// not find the record, a negated one finds it like an empty one, a sort puts it
// last in both directions (write NULLS LAST, then order by id), and grouping puts
// it in the group without a value. Do not tell such a record from an empty one,
// except by leaving the field out.
//
// It decides as biz.AccessState.DecideOn does, whose rules it repeats in SQL.
// Change both together. The recovery of an owner is no part of it, because that
// gives no access to records.
func VisibleRecords(tx *gorm.DB, actor biz.Actor, workspaceID string, a RecordAccess) *gorm.DB {
	from := holdingsOf(actor)
	args := map[string]any{"user": actor.UserID, "identity": actor.Identity, "workspace": workspaceID, "view": a.View, "view_field": a.ViewField}
	maps.Copy(args, from.args)
	maps.Copy(args, a.Args)
	columns := []string{"record.id", "record.scope_id"}
	for _, key := range slices.Sorted(maps.Keys(a.Open)) {
		columns = append(columns, fmt.Sprintf(`%s AS "%s"`, a.Open[key], key))
	}
	needed := ""
	rights := []string{"array_agg(condition) FILTER (WHERE permission = @view AND target = '') AS view"}
	for i, key := range slices.Sorted(maps.Keys(a.Fields)) {
		field := fmt.Sprintf("field_%d", i)
		args[field] = cmp.Or(a.Targets[key], key)
		rights = append(rights, fmt.Sprintf("array_agg(condition) FILTER (WHERE permission = @view_field AND target IN ('', @%[1]s)) AS %[1]s", field))
		columns = append(columns, fmt.Sprintf(`CASE WHEN rights.%s && met.conditions THEN %s END AS "%s"`, field, a.Fields[key], key))
		if a.NeedsFields {
			needed += fmt.Sprintf(" AND rights.%s && met.conditions", field)
		}
	}
	scopes := "SELECT id, parent_id, restricted FROM access_scopes WHERE workspace_id = @workspace"
	if !a.InTrash {
		scopes += " AND NOT trashed"
	}
	// scopes leaves out what is in the Trash, and with it the records there, unless a includes it.
	// decided leads from each scope to the nearest one with an assignment. It walks
	// down from the assignments and stops where another one or a restriction does.
	where := ""
	if a.Where != "" {
		where = " AND (" + a.Where + ")"
	}
	if from.confined {
		where += a.confined()
	}
	return tx.Raw(`WITH RECURSIVE `+scopedRights(from, scopes, strings.Join(rights, ", "))+`
		SELECT `+strings.Join(columns, ", ")+`
		FROM `+a.Table+` AS record
		JOIN rights ON rights.scope_id = record.scope_id
		CROSS JOIN LATERAL (SELECT `+a.metConditions()+` AS conditions) AS met
		WHERE record.workspace_id = @workspace AND rights.view && met.conditions`+needed+where, args)
}

// scopedRights returns the parts of a WITH RECURSIVE clause that end with rights: what the actor,
// whose grants are in from, holds at each of scopes, a query, where any assignment reaches them. columns are aggregates over
// the grants beside scope_id. It decides as biz.AccessState.DecideOn does and needs @user,
// @identity, @workspace and the arguments of from.
func scopedRights(from holdings, scopes, columns string) string {
	return `scopes AS (
			` + scopes + `
		), held AS (
			SELECT holding.scope_id, holding.role_id, holding.list_id FROM (` + from.held + `) AS holding
			JOIN scopes ON scopes.id = holding.scope_id
			WHERE ` + from.eligible + `
		), decided AS (
			SELECT scope_id, scope_id AS by_scope_id FROM held
			UNION
			SELECT below.id, decided.by_scope_id FROM scopes AS below
			JOIN decided ON below.parent_id = decided.scope_id
			WHERE NOT below.restricted AND NOT EXISTS (SELECT FROM held WHERE held.scope_id = below.id)
		), rights AS (
			SELECT decided.scope_id, ` + columns + `
			FROM decided
			JOIN held ON held.scope_id = decided.by_scope_id
			JOIN ` + from.grants + ` AS granted ON granted.role_id = held.role_id
			GROUP BY decided.scope_id
		)`
}
