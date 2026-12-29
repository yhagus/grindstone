package support

import "testing"

// ExpireTimesheetExport ends the time of an export, as if it had gone by.
func (s *State) ExpireTimesheetExport(t *testing.T, id string) {
	t.Helper()
	s.exec(t, "UPDATE timesheet_exports SET expires_at = now() - interval '1 second' WHERE id = $1", id)
}

// AgeTimesheetExport makes an export older, as if somebody had asked for it an hour and a minute
// earlier.
func (s *State) AgeTimesheetExport(t *testing.T, id string) {
	t.Helper()
	s.exec(t, "UPDATE timesheet_exports SET created_at = created_at - interval '61 minutes' WHERE id = $1", id)
}

// TimesheetObject returns the name of the bytes of an export that is ready.
func (s *State) TimesheetObject(t *testing.T, id string) string {
	t.Helper()
	var key string
	if err := s.db.QueryRowContext(t.Context(), "SELECT object_key FROM timesheet_exports WHERE id = $1", id).Scan(&key); err != nil {
		t.Fatal(err)
	}
	return key
}

// TimesheetExports counts the records of exports in a workspace.
func (s *State) TimesheetExports(t *testing.T, workspaceID string) int {
	t.Helper()
	var n int
	if err := s.db.QueryRowContext(t.Context(), "SELECT count(*) FROM timesheet_exports WHERE workspace_id = $1", workspaceID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TimesheetState returns the stored state of an export.
func (s *State) TimesheetState(t *testing.T, id string) string {
	t.Helper()
	var state string
	if err := s.db.QueryRowContext(t.Context(), "SELECT state FROM timesheet_exports WHERE id = $1", id).Scan(&state); err != nil {
		t.Fatal(err)
	}
	return state
}
