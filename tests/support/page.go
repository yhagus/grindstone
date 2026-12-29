package support

import (
	"testing"
	"time"
)

// PageUpdates counts the updates of the page that no snapshot holds yet.
func (s *State) PageUpdates(t *testing.T, pageID string) int {
	t.Helper()
	return s.count(t, "SELECT count(*) FROM page_updates WHERE page_id = $1", pageID)
}

// PageDocuments counts the rows of what is on the page.
func (s *State) PageDocuments(t *testing.T, pageID string) int {
	t.Helper()
	return s.count(t, `SELECT (SELECT count(*) FROM page_documents WHERE page_id = $1) + (SELECT count(*) FROM page_updates WHERE page_id = $1)
		+ (SELECT count(*) FROM page_clients WHERE page_id = $1) + (SELECT count(*) FROM page_texts WHERE page_id = $1)`, pageID)
}

// PageVersions counts the versions of the page.
func (s *State) PageVersions(t *testing.T, pageID string) int {
	t.Helper()
	return s.count(t, "SELECT count(*) FROM page_versions WHERE page_id = $1", pageID)
}

// BackdatePageVersion makes the retention of a version that is not the latest begin that long ago.
func (s *State) BackdatePageVersion(t *testing.T, id string, age time.Duration) {
	t.Helper()
	s.exec(t, "UPDATE page_versions SET superseded_at = $1 WHERE id = $2 AND superseded_at IS NOT NULL", time.Now().UTC().Add(-age), id)
}

// PageReplacements counts the changes of the page after which late edits can be recovered.
func (s *State) PageReplacements(t *testing.T, pageID string) int {
	t.Helper()
	return s.count(t, "SELECT count(*) FROM page_replacements WHERE page_id = $1", pageID)
}

// BackdatePageReplacements makes them that old.
func (s *State) BackdatePageReplacements(t *testing.T, pageID string, age time.Duration) {
	t.Helper()
	s.exec(t, "UPDATE page_replacements SET replaced_at = $1 WHERE page_id = $2", time.Now().UTC().Add(-age), pageID)
}

func (s *State) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var count int
	if err := s.db.QueryRowContext(t.Context(), query, args...).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}
