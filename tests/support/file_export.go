package support

import "testing"

// ExpireFileExport advances just this file past its retention deadline.
func (s *State) ExpireFileExport(t *testing.T, id string) {
	t.Helper()
	s.exec(t, "UPDATE file_exports SET expires_at = now() - interval '1 second' WHERE id = $1", id)
}

// MakeReportDue advances a running schedule to the point where its next report is due.
func (s *State) MakeReportDue(t *testing.T, id string) {
	t.Helper()
	s.exec(t, "UPDATE report_schedules SET next_at = now() - interval '1 minute' WHERE id = $1 AND next_at IS NOT NULL", id)
}
