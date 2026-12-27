package support

import "testing"

// PlaceWorkItem puts a work item into another list of its project, or into another status,
// without the operations that decide about it.
func (s *State) PlaceWorkItem(t *testing.T, id, listID, statusID string) {
	t.Helper()
	s.exec(t, "UPDATE work_items SET list_id = $2, status_id = $3 WHERE id = $1", id, listID, statusID)
}

// ArchiveWorkItem sets a work item aside, which no operation does yet.
func (s *State) ArchiveWorkItem(t *testing.T, id string) {
	t.Helper()
	s.exec(t, "UPDATE work_items SET archived_at = now() WHERE id = $1", id)
}
