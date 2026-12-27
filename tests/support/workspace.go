package support

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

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

// InsertWorkspace stores a workspace named slug, at that address, with its
// owner as the only member.
func (s *State) InsertWorkspace(t *testing.T, id, slug, ownerID string) {
	t.Helper()
	// One statement, because the workspace and the membership refer to each other.
	s.exec(t, `WITH created AS (INSERT INTO workspaces(id, name, owner_id) VALUES ($1, $2, $3)),
		joined AS (INSERT INTO workspace_memberships(id, workspace_id, user_id) VALUES (gen_random_uuid(), $1, $3))
		INSERT INTO workspace_slugs(slug, workspace_id, is_current) VALUES ($2, $1, true)`, id, slug, ownerID)
}

// SetWorkspaceUpdated dates the last change of the workspace.
func (s *State) SetWorkspaceUpdated(t *testing.T, id string, at time.Time) {
	t.Helper()
	s.exec(t, "UPDATE workspaces SET updated_at = $1 WHERE id = $2", at, id)
}

// ExpireWorkspaceInvitation ends the lifetime of an invitation to a workspace.
func (s *State) ExpireWorkspaceInvitation(t *testing.T, id string) {
	t.Helper()
	s.exec(t, "UPDATE workspace_invitations SET expires_at = now() - interval '1 minute' WHERE id = $1", id)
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

// InsertScope stores a scope of the workspace below the one with parentID and
// returns its ID. kind is "project" or "folder", and only a folder can be
// restricted. No operation creates projects or folders yet.
func (s *State) InsertScope(t *testing.T, workspaceID, parentID, kind string, restricted bool) string {
	t.Helper()
	id, err := uuid.NewV7()
	if err != nil {
		t.Fatal(err)
	}
	s.exec(t, "INSERT INTO access_scopes(id, workspace_id, kind, parent_id, restricted) VALUES ($1, $2, $3, $4, $5)", id, workspaceID, kind, parentID, restricted)
	return id.String()
}

// AddGrant gives a role of a workspace a grant that operations refuse until the
// product has the action.
func (s *State) AddGrant(t *testing.T, roleID, permission, condition, target string) {
	t.Helper()
	s.exec(t, "INSERT INTO role_permissions(role_id, permission, condition, target) VALUES ($1, $2, $3, $4)", roleID, permission, condition, target)
}

// AssignRole gives the user a role of the workspace at the scope. In a
// restricted folder nobody can make the first assignment through an operation.
func (s *State) AssignRole(t *testing.T, workspaceID, scopeID, userID, roleID string) {
	t.Helper()
	s.exec(t, "INSERT INTO user_roles(user_id, role_id, identity_type, workspace_id, scope_id) VALUES ($1, $2, 'staff', $3, $4)", userID, roleID, workspaceID, scopeID)
}

// ScopedRoles lists what everybody holds in the workspace, each as the name of
// the user, the ID of the scope and the names of the roles.
func (s *State) ScopedRoles(t *testing.T, workspaceID string) []string {
	t.Helper()
	var list sql.NullString
	err := s.db.QueryRowContext(t.Context(), `SELECT string_agg(held, '|' ORDER BY held COLLATE "C") FROM (
		SELECT users.name || ' ' || scope_id || ' ' || string_agg(roles.name, '+' ORDER BY roles.name) AS held
		FROM user_roles JOIN users ON users.id = user_id JOIN roles ON roles.id = role_id
		WHERE user_roles.workspace_id = $1 GROUP BY users.id, scope_id) AS assignments`, workspaceID).Scan(&list)
	if err != nil {
		t.Fatal(err)
	}
	if !list.Valid {
		return []string{}
	}
	return strings.Split(list.String, "|")
}

// InsertWorkspaceInvitation stores an open invitation into the workspace for an
// address, as it was before invitations conferred roles.
func (s *State) InsertWorkspaceInvitation(t *testing.T, id, workspaceID, email string) {
	t.Helper()
	s.exec(t, `INSERT INTO workspace_invitations(id, workspace_id, email, created_at, expires_at)
		VALUES ($1, $2, $3, now(), now() + interval '1 day')`, id, workspaceID, email)
}

// InsertInvitationRole lets an invitation confer the role of that name in its
// whole workspace.
func (s *State) InsertInvitationRole(t *testing.T, invitationID, role string) {
	t.Helper()
	s.exec(t, `INSERT INTO workspace_invitation_roles(invitation_id, workspace_id, scope_id, role_id)
		SELECT workspace_invitations.id, workspace_invitations.workspace_id, workspace_invitations.workspace_id, roles.id
		FROM workspace_invitations JOIN roles ON roles.workspace_id = workspace_invitations.workspace_id
		WHERE workspace_invitations.id = $1 AND roles.name = $2`, invitationID, role)
}
