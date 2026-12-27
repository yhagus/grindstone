package support

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/google/uuid"
)

// WorkspaceRows counts the stored records of all workspaces.
type WorkspaceRows struct{ Workspaces, Memberships, Slugs int }

// WorkspaceRows returns the counts at this moment, to show that a refused
// change left nothing behind.
func (s *State) WorkspaceRows(t *testing.T) WorkspaceRows {
	t.Helper()
	var n WorkspaceRows
	err := s.db.QueryRowContext(t.Context(), `SELECT (SELECT count(*) FROM workspaces),
		(SELECT count(*) FROM workspace_memberships), (SELECT count(*) FROM workspace_slugs)`).Scan(&n.Workspaces, &n.Memberships, &n.Slugs)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// AddMember makes the user a member of the workspace without an invitation.
func (s *State) AddMember(t *testing.T, workspaceID, userID string) {
	t.Helper()
	id, err := uuid.NewV7()
	if err != nil {
		t.Fatal(err)
	}
	s.exec(t, "INSERT INTO workspace_memberships(id, workspace_id, user_id) VALUES ($1, $2, $3)", id, workspaceID, userID)
}

// MembershipID returns the ID of the user's membership of the workspace, empty
// when there is none.
func (s *State) MembershipID(t *testing.T, workspaceID, userID string) string {
	t.Helper()
	var id string
	err := s.db.QueryRowContext(t.Context(), "SELECT id FROM workspace_memberships WHERE workspace_id = $1 AND user_id = $2", workspaceID, userID).Scan(&id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	return id
}

// DeleteMembership removes the user from the workspace behind the back of the
// application and returns the refusal of the database, nil when it allows it.
func (s *State) DeleteMembership(t *testing.T, workspaceID, userID string) error {
	t.Helper()
	_, err := s.db.ExecContext(t.Context(), "DELETE FROM workspace_memberships WHERE workspace_id = $1 AND user_id = $2", workspaceID, userID)
	return err
}

// HasTable reports whether the schema holds a table with this name.
func (s *State) HasTable(t *testing.T, name string) bool {
	t.Helper()
	var found bool
	if err := s.db.QueryRowContext(t.Context(), "SELECT to_regclass($1) IS NOT NULL", name).Scan(&found); err != nil {
		t.Fatal(err)
	}
	return found
}
