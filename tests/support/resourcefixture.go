package support

import (
	"testing"

	"github.com/google/uuid"
)

// CreateFixtureItems creates the tables of cmd/server/internal/resourcefixture
// and removes them when t ends. No migration knows them.
func (s *State) CreateFixtureItems(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		// t's context has ended.
		if _, err := s.db.Exec("DROP TABLE IF EXISTS fixture_item_links, fixture_item_assignees, fixture_items"); err != nil {
			t.Error(err)
		}
	})
	s.exec(t, `CREATE TABLE fixture_items (
		id uuid PRIMARY KEY,
		workspace_id uuid NOT NULL,
		scope_id uuid NOT NULL,
		creator_id uuid NOT NULL,
		title text NOT NULL DEFAULT 'Untouched',
		estimate integer NOT NULL DEFAULT 1,
		status text NOT NULL DEFAULT 'pending',
		FOREIGN KEY (workspace_id, scope_id) REFERENCES access_scopes (workspace_id, id) ON DELETE CASCADE)`)
	s.exec(t, `CREATE TABLE fixture_item_assignees (
		item_id uuid NOT NULL REFERENCES fixture_items ON DELETE CASCADE,
		user_id uuid NOT NULL,
		PRIMARY KEY (item_id, user_id))`)
	s.exec(t, `CREATE TABLE fixture_item_links (
		item_id uuid NOT NULL REFERENCES fixture_items ON DELETE CASCADE,
		kind text NOT NULL,
		other_id uuid NOT NULL,
		PRIMARY KEY (item_id, kind, other_id))`)
}

// InsertFixtureItem stores an item in the scope and returns its ID. It is
// titled "Untouched", estimated at 1, pending and without links.
func (s *State) InsertFixtureItem(t *testing.T, workspaceID, scopeID, creatorID string, assigneeIDs ...string) string {
	t.Helper()
	id, err := uuid.NewV7()
	if err != nil {
		t.Fatal(err)
	}
	s.exec(t, "INSERT INTO fixture_items(id, workspace_id, scope_id, creator_id) VALUES ($1, $2, $3, $4)", id, workspaceID, scopeID, creatorID)
	for _, user := range assigneeIDs {
		s.exec(t, "INSERT INTO fixture_item_assignees(item_id, user_id) VALUES ($1, $2)", id, user)
	}
	return id.String()
}

// ResetFixtureItem gives an item the content that InsertFixtureItem gave it, and
// the status.
func (s *State) ResetFixtureItem(t *testing.T, id, status string) {
	t.Helper()
	s.exec(t, "UPDATE fixture_items SET title = 'Untouched', estimate = 1, status = $2 WHERE id = $1", id, status)
	s.exec(t, "DELETE FROM fixture_item_links WHERE item_id = $1", id)
}

// MoveFixtureItem puts an item into another scope of its workspace.
func (s *State) MoveFixtureItem(t *testing.T, id, scopeID string) {
	t.Helper()
	s.exec(t, "UPDATE fixture_items SET scope_id = $2 WHERE id = $1", id, scopeID)
}

// FixtureItem describes what is stored of an item: its title, estimate, status
// and the kinds of its links.
func (s *State) FixtureItem(t *testing.T, id string) string {
	t.Helper()
	var content string
	err := s.db.QueryRowContext(t.Context(), `SELECT concat_ws(' ', title, estimate, status,
		(SELECT string_agg(kind, ' ' ORDER BY kind) FROM fixture_item_links WHERE item_id = fixture_items.id))
		FROM fixture_items WHERE id = $1`, id).Scan(&content)
	if err != nil {
		t.Fatal(err)
	}
	return content
}
