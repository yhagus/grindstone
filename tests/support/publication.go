package support

import "testing"

// CurrentPublication returns the ID of the publication of the page that nobody withdrew.
func (s *State) CurrentPublication(t *testing.T, pageID string) string {
	t.Helper()
	var id string
	if err := s.db.QueryRowContext(t.Context(), "SELECT id FROM publications WHERE page_id = $1 AND withdrawn_at IS NULL", pageID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}
