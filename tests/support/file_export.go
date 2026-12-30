package support

import "testing"

// ExpireFileExport advances just this file past its retention deadline.
func (s *State) ExpireFileExport(t *testing.T, id string) {
	t.Helper()
	s.exec(t, "UPDATE file_exports SET expires_at = now() - interval '1 second' WHERE id = $1", id)
}
