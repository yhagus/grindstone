package support

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/google/uuid"

	"grindstone/internal/biz"
	"grindstone/internal/data"
)

// PlaceWorkItem puts a work item into another list of its project, or into another status,
// without the operations that decide about it.
func (s *State) PlaceWorkItem(t *testing.T, id, listID, statusID string) {
	t.Helper()
	s.exec(t, "UPDATE work_items SET list_id = $2, status_id = $3 WHERE id = $1", id, listID, statusID)
}

// DescribeWorkItem gives a work item another description without the operation that tells of it.
func (s *State) DescribeWorkItem(t *testing.T, id, description string) {
	t.Helper()
	s.exec(t, "UPDATE work_items SET description = $2 WHERE id = $1", id, description)
}

// InsertSubItems stores n sub-items of a work item without a history. Each is a copy of it
// with its assignees and custom fields, under the next key of the project. Archived ones went
// before anything that a test archives.
func (s *State) InsertSubItems(t *testing.T, parentID string, n int, archived bool) {
	t.Helper()
	// They come after their parent, whose ID the server made. The clock of the database can be
	// behind that of the server.
	ids := make([]string, n)
	for i := range ids {
		id, err := uuid.NewV7()
		if err != nil {
			t.Fatal(err)
		}
		ids[i] = id.String()
	}
	s.exec(t, `WITH parent AS (
			SELECT * FROM work_items WHERE id = $1
		), numbered AS (
			UPDATE projects SET next_item_number = next_item_number + $2::int FROM parent WHERE projects.id = parent.project_id
			RETURNING next_item_number - $2::int AS first
		), copies AS (
			SELECT id, numbered.first + place - 1 AS number FROM numbered, unnest($4::uuid[]) WITH ORDINALITY AS made(id, place)
		), stored AS (
			INSERT INTO work_items(id, workspace_id, project_id, list_id, status_id, type_id, priority_id, title, description, review_link, created_by, parent_id, archived_at)
			SELECT copies.id, workspace_id, project_id, list_id, status_id, type_id, priority_id, 'Copy ' || copies.number, description, review_link, created_by, parent.id,
				CASE WHEN $3::boolean THEN now() - interval '1 day' END
			FROM parent, copies
		), keyed AS (
			INSERT INTO work_item_keys(workspace_id, project_id, number, item_id, is_current)
			SELECT workspace_id, project_id, copies.number, copies.id, true FROM parent, copies
		), assigned AS (
			INSERT INTO work_item_assignees(workspace_id, item_id, user_id, is_primary)
			SELECT workspace_id, copies.id, user_id, is_primary FROM work_item_assignees, copies WHERE item_id = $1
		)
		INSERT INTO work_item_field_values(workspace_id, item_id, field_id, text_value, number_value, other_item_id)
		SELECT workspace_id, copies.id, field_id, text_value, number_value, other_item_id FROM work_item_field_values, copies WHERE item_id = $1`, parentID, n, archived, "{"+strings.Join(ids, ",")+"}")
	// Autovacuum does so soon after a table grew.
	s.exec(t, "ANALYZE work_items, work_item_keys, work_item_assignees, work_item_field_values")
}

// RenameCustomField gives a custom field another key everywhere, which no operation does, as if
// the workspace had defined it with that key.
func (s *State) RenameCustomField(t *testing.T, workspaceID, from, to string) {
	t.Helper()
	s.exec(t, "UPDATE custom_fields SET key = $3 WHERE workspace_id = $1 AND key = $2", workspaceID, from, to)
	s.exec(t, "UPDATE role_permissions SET target = $3 FROM roles WHERE roles.id = role_id AND workspace_id = $1 AND target = $2", workspaceID, from, to)
	for table, column := range map[string]string{"workflow_transitions": "requirements", "work_item_templates": "item_values", "work_item_drafts": "item_values",
		"work_item_displays": "property_order", "work_item_activities": "changes", "saved_views": "definition"} {
		s.exec(t, "UPDATE "+table+" SET "+column+" = replace("+column+`::text, '"' || $2 || '"', '"' || $3 || '"')::jsonb WHERE workspace_id = $1`, workspaceID, from, to)
	}
}

// CycleMemberships returns every time that the work item was in a cycle, by the dates of the
// cycles, as "Name open" or "Name ended".
func (s *State) CycleMemberships(t *testing.T, itemID string) []string {
	t.Helper()
	var list sql.NullString
	err := s.db.QueryRowContext(t.Context(), `SELECT string_agg(cycles.name || CASE WHEN removed_at IS NULL THEN ' open' ELSE ' ended' END, ',' ORDER BY cycles.start_date, added_at)
		FROM cycle_memberships JOIN cycles ON cycles.id = cycle_id WHERE item_id = $1`, itemID).Scan(&list)
	if err != nil {
		t.Fatal(err)
	}
	return split(list)
}

// WorkItems returns the operations on work items as a worker calls them, without HTTP. They
// can only read.
func (s *State) WorkItems(t *testing.T) biz.WorkItemUsecase {
	t.Helper()
	store, err := data.NewStore(s.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	return biz.WorkItemUsecase{Repo: store}
}
