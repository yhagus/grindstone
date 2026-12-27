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
		if _, err := s.db.Exec("DROP TABLE IF EXISTS fixture_item_history, fixture_item_jobs, fixture_item_links, fixture_item_assignees, fixture_items"); err != nil {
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
		list_id uuid,
		fields jsonb NOT NULL DEFAULT '{}',
		custom_fields jsonb NOT NULL DEFAULT '{}',
		relationships jsonb NOT NULL DEFAULT '[]',
		review_link text NOT NULL DEFAULT '',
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
	s.exec(t, `CREATE TABLE fixture_item_history (
		item_id uuid NOT NULL REFERENCES fixture_items ON DELETE CASCADE,
		from_status text NOT NULL,
		to_status text NOT NULL,
		actor_id uuid NOT NULL,
		changed_at timestamptz NOT NULL)`)
	s.exec(t, "CREATE TABLE fixture_item_jobs (id uuid PRIMARY KEY)")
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

// FillFixtureItem replaces the content of an item.
func (s *State) FillFixtureItem(t *testing.T, id, title string, estimate int, status string) {
	t.Helper()
	s.exec(t, "UPDATE fixture_items SET title = $2, estimate = $3, status = $4 WHERE id = $1", id, title, estimate, status)
}

// LinkFixtureItems makes other a related item or, as kind says, a sub-item of the
// item. kind is "relationship" or "sub_item".
func (s *State) LinkFixtureItems(t *testing.T, id, kind, other string) {
	t.Helper()
	s.exec(t, "INSERT INTO fixture_item_links(item_id, kind, other_id) VALUES ($1, $2, $3)", id, kind, other)
}

// HoldFixtureLinks keeps everybody from reading links until release is called.
func (s *State) HoldFixtureLinks(t *testing.T) (release func()) {
	t.Helper()
	tx, err := s.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback() }) // Does nothing after release.
	if _, err := tx.ExecContext(t.Context(), "LOCK TABLE fixture_item_links"); err != nil {
		t.Fatal(err)
	}
	return func() {
		t.Helper()
		if err := tx.Rollback(); err != nil {
			t.Fatal(err)
		}
	}
}

// CountEvents counts the outbox events of the kind, finished ones too.
func (s *State) CountEvents(t *testing.T, kind string) int {
	t.Helper()
	var n int
	if err := s.db.QueryRowContext(t.Context(), "SELECT count(*) FROM outbox_events WHERE kind = $1", kind).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// DelayEvents makes new outbox events of the kind wait, each until MakeOutboxDue,
// and stops when t ends.
func (s *State) DelayEvents(t *testing.T, kind string) {
	t.Helper()
	s.exec(t, `CREATE FUNCTION delay_event() RETURNS trigger LANGUAGE plpgsql AS
		$$ BEGIN NEW.available_at = now() + interval '1 hour'; RETURN NEW; END $$`)
	t.Cleanup(func() {
		// t's context has ended.
		if _, err := s.db.Exec("DROP FUNCTION delay_event CASCADE"); err != nil {
			t.Error(err)
		}
	})
	s.exec(t, "CREATE TRIGGER delay_event BEFORE INSERT ON outbox_events FOR EACH ROW WHEN (NEW.kind = '"+kind+"') EXECUTE FUNCTION delay_event()")
}

// PlaceFixtureItem puts an item into a list of its scope, in a status of a workflow.
func (s *State) PlaceFixtureItem(t *testing.T, id, listID, statusID string) {
	t.Helper()
	s.exec(t, "UPDATE fixture_items SET list_id = $2, status = $3 WHERE id = $1", id, listID, statusID)
}

// FixtureContent is what transitions can require of an item. The values are JSON.
type FixtureContent struct{ Fields, CustomFields, Relationships, ReviewLink string }

// DescribeFixtureItem replaces what transitions can require of an item.
func (s *State) DescribeFixtureItem(t *testing.T, id string, c FixtureContent) {
	t.Helper()
	s.exec(t, "UPDATE fixture_items SET fields = $2, custom_fields = $3, relationships = $4, review_link = $5 WHERE id = $1",
		id, c.Fields, c.CustomFields, c.Relationships, c.ReviewLink)
}
