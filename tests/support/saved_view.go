package support

import "testing"

// CountSavedViews returns how many saved views and orders of them the workspace has, in
// whatever place, because nobody finds those of a place that is gone.
func (s *State) CountSavedViews(t *testing.T, workspaceID string) int {
	t.Helper()
	var n int
	err := s.db.QueryRowContext(t.Context(), `SELECT (SELECT count(*) FROM saved_views WHERE workspace_id = $1) + (SELECT count(*) FROM saved_view_orders WHERE workspace_id = $1)`, workspaceID).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}
