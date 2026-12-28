package data

import (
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
	// ViewField is the permission to view a field. Its target is the key of the
	// field.
	ViewField string
	// Fields holds the value of each field by key.
	Fields map[string]string
	// InTrash includes the records of scopes in the Trash, for facts that outlive a deletion.
	// The rights are those that the scopes had there. Table has to include such records too.
	InTrash bool
}

// VisibleRecords selects the records of the workspace that the actor may view:
// id, scope_id and every field of a, named by its key. Filter, sort, group, count
// and page the result, as in tx.Table("(?) AS item", visible), and nothing the
// actor may not view can have an influence. Read what belongs to one answer in
// one Store.WithAccessSnapshot.
//
// A field that the actor may not view on a record is NULL there, as if the record
// had no value. This is the rule for every use of the field: a filter by it does
// not find the record, a sort puts it last in both directions (write NULLS LAST,
// then order by id), and grouping puts it in the group without a value. Do not
// tell such a record from an empty one, except by leaving the field out.
//
// It decides as biz.AccessState.DecideOn does, whose rules it repeats in SQL.
// Change both together. The recovery of an owner is no part of it, because that
// gives no access to records.
func VisibleRecords(tx *gorm.DB, actor biz.Actor, workspaceID string, a RecordAccess) *gorm.DB {
	args := map[string]any{"user": actor.UserID, "identity": actor.Identity, "workspace": workspaceID, "view": a.View, "view_field": a.ViewField}
	columns := []string{"record.id", "record.scope_id"}
	rights := []string{"array_agg(condition) FILTER (WHERE permission = @view AND target = '') AS view"}
	for i, key := range slices.Sorted(maps.Keys(a.Fields)) {
		field := fmt.Sprintf("field_%d", i)
		args[field] = key
		rights = append(rights, fmt.Sprintf("array_agg(condition) FILTER (WHERE permission = @view_field AND target IN ('', @%[1]s)) AS %[1]s", field))
		columns = append(columns, fmt.Sprintf(`CASE WHEN rights.%s && met.conditions THEN %s END AS "%s"`, field, a.Fields[key], key))
	}
	// A NULL among these conditions matches no grant.
	met := "'ALL'"
	if a.Creator != "" {
		met += ", CASE WHEN " + a.Creator + " = @user THEN 'CREATED_BY_ME' END"
	}
	if a.Assignees != "" {
		met += ", CASE WHEN @user IN (" + a.Assignees + ") THEN 'ASSIGNED_TO_ME' END"
	}
	scopes := "SELECT id, parent_id, restricted FROM access_scopes WHERE workspace_id = @workspace"
	if !a.InTrash {
		scopes += " AND NOT trashed"
	}
	// scopes leaves out what is in the Trash, and with it the records there, unless a includes it.
	// decided leads from each scope to the nearest one with an assignment. It walks
	// down from the assignments and stops where another one or a restriction does.
	return tx.Raw(`WITH RECURSIVE scopes AS (
			`+scopes+`
		), held AS (
			SELECT scope_id, role_id FROM user_roles
			JOIN scopes ON scopes.id = user_roles.scope_id
			WHERE workspace_id = @workspace AND user_id = @user AND identity_type = 'staff' AND `+eligibleActor+`
		), decided AS (
			SELECT scope_id, scope_id AS by_scope_id FROM held
			UNION
			SELECT below.id, decided.by_scope_id FROM scopes AS below
			JOIN decided ON below.parent_id = decided.scope_id
			WHERE NOT below.restricted AND NOT EXISTS (SELECT FROM held WHERE held.scope_id = below.id)
		), rights AS (
			SELECT decided.scope_id, `+strings.Join(rights, ", ")+`
			FROM decided
			JOIN held ON held.scope_id = decided.by_scope_id
			JOIN role_permissions ON role_permissions.role_id = held.role_id
			GROUP BY decided.scope_id
		)
		SELECT `+strings.Join(columns, ", ")+`
		FROM `+a.Table+` AS record
		JOIN rights ON rights.scope_id = record.scope_id
		CROSS JOIN LATERAL (SELECT ARRAY[`+met+`] AS conditions) AS met
		WHERE record.workspace_id = @workspace AND rights.view && met.conditions`, args)
}
