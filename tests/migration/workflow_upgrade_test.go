package migration_test

import (
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/alexedwards/argon2id"

	"grindstone/tests/support"
)

// TestWorkflowUpgrade takes a workspace with customized roles from before status
// categories through the migration, its rollback and the migration again, and then
// seeds it.
func TestWorkflowUpgrade(t *testing.T) {
	state := startUpgrade(t, "admin@example.test", adminPassword)
	olderMigrations(t, "00015_projects.sql")("up")

	const workspaceID = "01930000-0000-7000-8000-0000000000c1"
	digest, err := argon2id.CreateHash(managedPassword, argon2id.DefaultParams)
	if err != nil {
		t.Fatal(err)
	}
	owner := support.User{ID: "01930000-0000-7000-8000-0000000000b1", Email: "legacy-owner@people.test", Name: "legacy-owner", PasswordDigest: digest, EmailVerified: true}
	state.InsertUser(t, owner)
	state.InsertWorkspace(t, workspaceID, "legacy", owner.ID)
	state.InsertWorkspaceScope(t, workspaceID)
	state.MarkPresetsSeeded(t, workspaceID)
	roles := []support.StoredRole{
		{ID: "01930000-0000-7000-8000-0000000000e1", Name: "Boss", Preset: "owner", Permissions: []string{"workspace.manage_roles", "workspace.update"}},
		{ID: "01930000-0000-7000-8000-0000000000e2", Name: "Admin", Preset: "admin", Permissions: []string{"workspace.update"}},
		{ID: "01930000-0000-7000-8000-0000000000e3", Name: "Member", Preset: "member", Permissions: []string{"folder.view", "workspace.update"}},
		// A custom role is no preset, whatever it grants.
		{ID: "01930000-0000-7000-8000-0000000000e4", Name: "Editor", Permissions: []string{"workspace.update"}},
	}
	upgraded := map[string][]string{
		"Boss": {"workflow.manage", "workspace.manage_roles", "workspace.update"}, "Admin": {"workflow.manage", "workspace.update"},
		"Member": {"folder.view", "workspace.update"}, "Editor": {"workspace.update"},
	}
	for _, r := range roles {
		state.InsertWorkspaceRole(t, workspaceID, r)
	}
	state.AssignRole(t, workspaceID, workspaceID, owner.ID, roles[0].ID)
	// The preset of a second workspace lost workspace.update.
	const customizedID, customizedRole = "01930000-0000-7000-8000-0000000000c2", "01930000-0000-7000-8000-0000000000e5"
	state.InsertWorkspace(t, customizedID, "legacy-customized", owner.ID)
	state.InsertWorkspaceScope(t, customizedID)
	state.MarkPresetsSeeded(t, customizedID)
	state.InsertWorkspaceRole(t, customizedID, support.StoredRole{ID: customizedRole, Name: "Admin", Preset: "admin", Permissions: []string{"membership.invite"}})

	migrate := olderMigrations(t, "00016_workflows.sql")
	requireState := func(when string, migrated bool) {
		t.Helper()
		for _, r := range roles {
			want := r.Permissions
			if migrated {
				want = upgraded[r.Name]
			}
			if got := state.RolePermissions(t, r.ID); !slices.Equal(got, want) {
				t.Errorf("%s %s grants %v, want %v", when, r.Name, got, want)
			}
		}
		if got := state.RolePermissions(t, customizedRole); !slices.Equal(got, []string{"membership.invite"}) {
			t.Errorf("%s the customized preset grants %v, want membership.invite", when, got)
		}
		if got := state.HasTable(t, "status_categories"); got != migrated {
			t.Errorf("%s the table status_categories exists = %t, want %t", when, got, migrated)
		}
		if got := state.WorkspaceRows(t); got != (support.WorkspaceRows{Workspaces: 2, Memberships: 2, Slugs: 2}) {
			t.Errorf("%s the records are %+v, want both workspaces with their owner", when, got)
		}
	}
	migrate("up")
	requireState("after the upgrade", true)
	// The former release would not know the permission in a custom role either.
	state.AddGrant(t, roles[3].ID, "workflow.manage", "ALL", "")
	migrate("down")
	requireState("after the rollback", false)
	migrate("up")
	requireState("after the second upgrade", true)
	// The server needs the later migrations too.
	if out, err := exec.CommandContext(t.Context(), "make", "db-migrate").CombinedOutput(); err != nil {
		t.Fatalf("migrate: %v\n%s", err, out)
	}

	addr, _, _ := startServer(t, generousLimits...)
	a := identityAdmin{base: "http://" + addr, state: state}
	s := team{identityAdmin: a, w: workspace{ID: workspaceID}, owner: a.signIn(t, "legacy-owner").AccessToken}
	seed := func() {
		t.Helper()
		if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
			t.Fatalf("seed: %v\n%s", err, out)
		}
	}
	if got := s.categories(t); len(got) != 0 {
		t.Errorf("categories = %+v, want none before the seed", got)
	}
	// Somebody can be faster than the seed, which then keeps their category.
	early, _ := s.category(t, s.owner, `{"name":"Started","color":"#123abc","isCompleted":true}`, 201, "")
	seed()
	// The presets came long ago, so the seed adds none.
	if got := s.roles(t); len(got) != 4 {
		t.Errorf("roles = %+v, want the four from before", got)
	}
	got := s.categories(t)
	if len(got) != 5 || got[0] != early || !reflect.DeepEqual(withoutIdentity(got[1:]), []statusCategory{
		{Name: "Backlog", Color: "#8b8d98", Effect: "not_started"},
		{Name: "Unstarted", Color: "#3e63dd", Effect: "not_started"},
		{Name: "Completed", Color: "#30a46c", IsCompleted: true, Effect: "completed"},
		{Name: "Cancelled", Color: "#e5484d", IsCancelled: true, Effect: "cancelled"},
	}) {
		t.Errorf("categories = %+v, want the four others after %+v", got, early)
	}
	other := team{identityAdmin: a, w: workspace{ID: customizedID}, owner: s.owner}
	if got := withoutIdentity(other.categories(t)); !reflect.DeepEqual(got, seededCategories) {
		t.Errorf("the other workspace has %+v, want the five categories", got)
	}
	apiHTTP(t, a.base, "DELETE", s.path("status-categories/"+got[4].ID), "", s.owner, 204, "")
	renamed, _ := s.recategorize(t, s.owner, got[1], `"name":"`+strings.ToUpper(got[1].Name)+`"`, 200, "")
	seed()
	s.requireCategories(t, got[0], renamed, got[2], got[3])
}
