package support

import "testing"

// PlaceWorkItem puts a work item into another list of its project, or into another status,
// without the operations that decide about it.
func (s *State) PlaceWorkItem(t *testing.T, id, listID, statusID string) {
	t.Helper()
	s.exec(t, "UPDATE work_items SET list_id = $2, status_id = $3 WHERE id = $1", id, listID, statusID)
}

// InsertSubItems stores n sub-items of a work item without a history. Each is a copy of it
// with its assignees and custom fields, under the next key of the project. Archived ones went
// before anything that a test archives.
func (s *State) InsertSubItems(t *testing.T, parentID string, n int, archived bool) {
	t.Helper()
	s.exec(t, `WITH parent AS (
			SELECT * FROM work_items WHERE id = $1
		), numbered AS (
			UPDATE projects SET next_item_number = next_item_number + $2::int FROM parent WHERE projects.id = parent.project_id
			RETURNING next_item_number - $2::int AS first
		), copies AS (
			SELECT uuidv7() AS id, numbered.first + place - 1 AS number FROM numbered, generate_series(1, $2::int) AS place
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
		INSERT INTO work_item_field_values(workspace_id, item_id, field_id, text_value, number_value)
		SELECT workspace_id, copies.id, field_id, text_value, number_value FROM work_item_field_values, copies WHERE item_id = $1`, parentID, n, archived)
	// Autovacuum does so soon after a table grew.
	s.exec(t, "ANALYZE work_items, work_item_keys, work_item_assignees, work_item_field_values")
}
