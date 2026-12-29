package support

import "testing"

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

func (s *State) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var count int
	if err := s.db.QueryRowContext(t.Context(), query, args...).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}
