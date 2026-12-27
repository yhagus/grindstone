package support

import (
	"database/sql"
	"testing"
	"time"
)

// ProjectRows counts the stored records of all projects.
type ProjectRows struct{ Projects, Identifiers, Nodes, Scopes int }

// ProjectRows returns the counts at this moment, to show that a refused change
// left nothing behind. Scopes are those of projects and folders.
func (s *State) ProjectRows(t *testing.T) ProjectRows {
	t.Helper()
	var n ProjectRows
	err := s.db.QueryRowContext(t.Context(), `SELECT (SELECT count(*) FROM projects), (SELECT count(*) FROM project_identifiers),
		(SELECT count(*) FROM project_nodes), (SELECT count(*) FROM access_scopes WHERE kind <> 'workspace')`).
		Scan(&n.Projects, &n.Identifiers, &n.Nodes, &n.Scopes)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// ProjectNodes lists the folders and lists of a project in the order of their
// creation, each as its kind, its parent and its name. The parent is "root" at
// the top.
func (s *State) ProjectNodes(t *testing.T, projectID string) []string {
	t.Helper()
	rows, err := s.db.QueryContext(t.Context(), `SELECT kind || ' ' || COALESCE(parent_id::text, 'root') || ' ' || name
		FROM project_nodes WHERE project_id = $1 ORDER BY id`, projectID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	nodes := []string{}
	for rows.Next() {
		var node string
		if err := rows.Scan(&node); err != nil {
			t.Fatal(err)
		}
		nodes = append(nodes, node)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return nodes
}

// BackdateDeletion makes something in the Trash as old as if it had been deleted
// that long ago.
func (s *State) BackdateDeletion(t *testing.T, id string, age time.Duration) {
	t.Helper()
	s.exec(t, "UPDATE deletions SET deleted_at = $1 WHERE id = $2", time.Now().UTC().Add(-age), id)
}

// BackdateArchive makes the archiving of a project as old as if it had happened
// that long ago.
func (s *State) BackdateArchive(t *testing.T, projectID string, age time.Duration) {
	t.Helper()
	s.exec(t, "UPDATE projects SET archived_at = $1 WHERE id = $2", time.Now().UTC().Add(-age), projectID)
}

// InsertWorkspaceScope stores the scope of a whole workspace, which
// InsertWorkspace leaves out because the oldest schemas have none.
func (s *State) InsertWorkspaceScope(t *testing.T, workspaceID string) {
	t.Helper()
	s.exec(t, "INSERT INTO access_scopes(id, workspace_id, kind) VALUES ($1, $1, 'workspace')", workspaceID)
}

// MarkPresetsSeeded records that the workspace received its presets, which
// InsertWorkspace leaves out because the oldest schemas have none.
func (s *State) MarkPresetsSeeded(t *testing.T, workspaceID string) {
	t.Helper()
	s.exec(t, "UPDATE workspaces SET presets_seeded_at = now() WHERE id = $1", workspaceID)
}

// StoredRole is a role of a workspace as an earlier release left it.
type StoredRole struct {
	ID, Name string
	// Preset is empty for a custom role.
	Preset string
	// Permissions are granted without a condition.
	Permissions []string
}

// InsertWorkspaceRole stores a role with exactly these grants.
func (s *State) InsertWorkspaceRole(t *testing.T, workspaceID string, r StoredRole) {
	t.Helper()
	s.exec(t, "INSERT INTO roles(id, workspace_id, name, preset) VALUES ($1, $2, $3, NULLIF($4, ''))", r.ID, workspaceID, r.Name, r.Preset)
	for _, permission := range r.Permissions {
		s.AddGrant(t, r.ID, permission, "ALL", "")
	}
}

// RolePermissions lists what a role grants, whatever the condition.
func (s *State) RolePermissions(t *testing.T, roleID string) []string {
	t.Helper()
	var list sql.NullString
	err := s.db.QueryRowContext(t.Context(), `SELECT string_agg(permission, ',' ORDER BY permission COLLATE "C")
		FROM role_permissions WHERE role_id = $1`, roleID).Scan(&list)
	if err != nil {
		t.Fatal(err)
	}
	return split(list)
}

// InsertProject stores a project with one list at its root, as they were before
// projects had workflows.
func (s *State) InsertProject(t *testing.T, workspaceID, id, identifier, listID, listName string) {
	t.Helper()
	s.exec(t, "INSERT INTO access_scopes(id, workspace_id, kind, parent_id) VALUES ($1, $2, 'project', $2)", id, workspaceID)
	s.exec(t, "INSERT INTO projects(id, workspace_id, name, time_zone) VALUES ($1, $2, $3, 'UTC')", id, workspaceID, identifier)
	s.exec(t, "INSERT INTO project_identifiers(workspace_id, identifier, project_id, is_current) VALUES ($1, $2, $3, true)", workspaceID, identifier, id)
	s.exec(t, `INSERT INTO project_nodes(id, workspace_id, project_id, kind, position, name)
		VALUES ($1, $2, $3, 'list', 0, $4)`, listID, workspaceID, id, listName)
}

// InsertNavigation stores a sidebar of the member that is width pixels wide, as
// it was before members could leave branches open.
func (s *State) InsertNavigation(t *testing.T, workspaceID, userID string, width int) {
	t.Helper()
	s.exec(t, `INSERT INTO workspace_navigations(workspace_id, user_id, sidebar_width, collapsed, collapsed_groups, hidden_sections, section_order, favorites)
		VALUES ($1, $2, $3, false, '["work"]', '[]', '[]', '[]')`, workspaceID, userID, width)
}

// MigratedDefaults returns what existing records received: the days that a
// workspace keeps its Trash and the open branches of a member's sidebar.
func (s *State) MigratedDefaults(t *testing.T, workspaceID, userID string) (days int, branches string) {
	t.Helper()
	err := s.db.QueryRowContext(t.Context(), `SELECT trash_retention_days, expanded_branches FROM workspaces
		JOIN workspace_navigations ON workspace_id = id AND user_id = $2 WHERE id = $1`, workspaceID, userID).Scan(&days, &branches)
	if err != nil {
		t.Fatal(err)
	}
	return days, branches
}
