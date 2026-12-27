package migration_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/alexedwards/argon2id"

	"grindstone/tests/support"
)

// TestProjectUpgrade takes a workspace with customized roles and a sidebar from
// before projects through the migration, its rollback with
// projects in use and the migration again, and then creates a project in it.
func TestProjectUpgrade(t *testing.T) {
	state := startUpgrade(t, "admin@example.test", adminPassword)
	// The names without the numbers, which may still change before a release.
	named := func(pattern string) string {
		t.Helper()
		found, err := filepath.Glob("migrations/" + pattern)
		if err != nil || len(found) != 1 {
			t.Fatalf("migrations %s = %v, want one", pattern, found)
		}
		return filepath.Base(found[0])
	}
	olderMigrations(t, named("*_preferences.sql"))("up")

	const workspaceID = "01930000-0000-7000-8000-0000000000c1"
	digest, err := argon2id.CreateHash(managedPassword, argon2id.DefaultParams)
	if err != nil {
		t.Fatal(err)
	}
	owner := support.User{ID: "01930000-0000-7000-8000-0000000000b1", Email: "legacy-owner@people.test", Name: "legacy-owner", PasswordDigest: digest, EmailVerified: true}
	member := support.User{ID: "01930000-0000-7000-8000-0000000000b2", Email: "legacy-member@people.test", Name: "legacy-member", PasswordDigest: digest, EmailVerified: true}
	state.InsertUser(t, owner)
	state.InsertUser(t, member)
	state.InsertRole(t, legacyLabelRole, "label")
	state.ReplaceGrants(t, "label", "users:read")
	state.InsertWorkspace(t, workspaceID, "legacy", owner.ID)
	state.InsertWorkspaceScope(t, workspaceID)
	state.AddMember(t, workspaceID, member.ID)
	state.InsertNavigation(t, workspaceID, owner.ID, 300)

	type upgraded struct {
		support.StoredRole
		after []string
	}
	roles := []upgraded{
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e1", Name: "Boss", Preset: "owner",
			Permissions: []string{"folder.create", "folder.delete", "folder.view", "membership.assign_roles", "workspace.manage_roles", "workspace.update"}},
			[]string{"folder.create", "folder.delete", "folder.update", "folder.view", "list.create", "list.delete", "list.update", "membership.assign_roles",
				"project.create", "project.delete", "project.update", "trash.purge", "workspace.manage_roles", "workspace.update"}},
		// A preset that lost workspace.update receives no projects.
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e2", Name: "Admin", Preset: "admin", Permissions: []string{"folder.delete", "membership.invite"}},
			[]string{"folder.delete", "list.delete", "membership.invite"}},
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e3", Name: "Member", Preset: "member", Permissions: []string{"folder.create", "folder.view"}},
			[]string{"folder.create", "folder.update", "folder.view", "list.create", "list.update"}},
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e4", Name: "Guest", Preset: "guest", Permissions: []string{"folder.view"}}, []string{"folder.view"}},
		// A custom role is no preset, whatever it grants.
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e5", Name: "Builder", Permissions: []string{"folder.create", "workspace.update"}},
			[]string{"folder.create", "folder.update", "list.create", "list.update", "workspace.update"}},
	}
	for _, r := range roles {
		state.InsertWorkspaceRole(t, workspaceID, r.StoredRole)
	}
	state.AssignRole(t, workspaceID, workspaceID, owner.ID, roles[0].ID)
	state.AssignRole(t, workspaceID, workspaceID, member.ID, roles[2].ID)

	migrate := olderMigrations(t, named("*_projects.sql"))
	requireState := func(when string, migrated bool) {
		t.Helper()
		for _, r := range roles {
			want := r.Permissions
			if migrated {
				want = r.after
			}
			if got := state.RolePermissions(t, r.ID); !slices.Equal(got, want) {
				t.Errorf("%s %s grants %v, want %v", when, r.Name, got, want)
			}
		}
		if got := state.RolePermissions(t, legacyLabelRole); !slices.Equal(got, []string{"users:read"}) {
			t.Errorf("%s the role label of the installation grants %v, want users:read", when, got)
		}
		for _, table := range []string{"projects", "project_identifiers", "project_nodes", "deletions"} {
			if got := state.HasTable(t, table); got != migrated {
				t.Errorf("%s table %s exists = %t, want %t", when, table, got, migrated)
			}
		}
		held := []string{"legacy-member " + workspaceID + " Member", "legacy-owner " + workspaceID + " Boss"}
		if got := state.ScopedRoles(t, workspaceID); !slices.Equal(got, held) {
			t.Errorf("%s the assignments are %q, want %q", when, got, held)
		}
		if got := state.WorkspaceRows(t); got != (support.WorkspaceRows{Workspaces: 1, Memberships: 2, Slugs: 1}) {
			t.Errorf("%s the records are %+v, want the workspace with two members", when, got)
		}
	}
	migrate("up")
	requireState("after the upgrade", true)
	if days, branches := state.MigratedDefaults(t, workspaceID, owner.ID); days != 30 || branches != "[]" {
		t.Errorf("the workspace keeps its Trash for %d days and the sidebar has the branches %s open, want 30 and []", days, branches)
	}

	rollBack := migrateAll(t, named("*_projects.sql"))
	// The former release knows neither private projects nor roles in one.
	func() {
		addr, _, stop := startServer(t, generousLimits...)
		defer stop()
		a := identityAdmin{base: "http://" + addr, state: state}
		s := team{identityAdmin: a, w: workspace{ID: workspaceID}, owner: a.signIn(t, "legacy-owner").AccessToken}
		s.project(t, s.owner, "GONE", `"visibility":"private"`, 201, "")
	}()
	rollBack()
	migrate("down")
	requireState("after the rollback", false)
	migrate("up")
	requireState("after the second upgrade", true)
	migrateAll(t, named("*_projects.sql"))

	addr, _, _ := startServer(t, generousLimits...)
	a := identityAdmin{base: "http://" + addr, state: state}
	s := team{identityAdmin: a, w: workspace{ID: workspaceID}, owner: a.signIn(t, "legacy-owner").AccessToken}
	if got := s.projects(t, s.owner); len(got) != 0 {
		t.Errorf("projects = %v, want none after the rollback", got)
	}
	p, _ := s.project(t, s.owner, "GONE", "", 201, "")
	b, _ := apiHTTP(t, a.base, "GET", s.path("projects/"+p.ID), "", a.signIn(t, "legacy-member").AccessToken, 200, "")
	if got := decoded[project](t, b); !slices.Equal(got.Permissions, []string{"folder.view", "folder.create", "folder.update", "list.create", "list.update"}) {
		t.Errorf("a member may %v, want what the role grants after the upgrade", got.Permissions)
	}
	b, _ = apiHTTP(t, a.base, "GET", s.path("navigation"), "", s.owner, 200, "")
	if got := decoded[struct {
		SidebarWidth    int
		CollapsedGroups []string
	}](t, b); got.SidebarWidth != 300 || !slices.Equal(got.CollapsedGroups, []string{"work"}) {
		t.Errorf("the sidebar is %s, want it as it was saved", b)
	}
}
