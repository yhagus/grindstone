package migration_test

import (
	"reflect"
	"slices"
	"testing"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

// TestWorkspaceUpgrade takes the migrations that add workspaces and their
// invitations forward, back and forward again. The first runs on an empty
// installation and on one with accounts, the second on one with a workspace.
func TestWorkspaceUpgrade(t *testing.T) {
	db := support.StartDatabase(t)
	for key, value := range db.Env {
		t.Setenv(key, value)
	}
	for key, value := range map[string]string{
		"APP_ENV": "test", "JWT_SECRET": "test-only-generated-project-migration-suite",
		"OUTBOX_ENCRYPTION_KEY": "fff80767a763047985c08028be3f4c7a488a049aee555e67d098934c15933163",
	} {
		t.Setenv(key, value)
	}
	t.Chdir("../..")
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	state := support.OpenState(t, cfg)
	olderMigrations(t, "00010_invitations.sql")("up")
	migrate := olderMigrations(t, "00011_workspaces.sql")
	requireTables := func(want bool) {
		t.Helper()
		for _, table := range []string{"workspaces", "workspace_memberships", "workspace_slugs"} {
			if got := state.HasTable(t, table); got != want {
				t.Errorf("table %s exists = %t, want %t", table, got, want)
			}
		}
	}

	// Without the system roles of the seed there is nothing to grant.
	migrate("up")
	requireTables(true)
	migrate("down")
	requireTables(false)

	earlier := []string{"invitations:create", "users:read"}
	state.InsertSystemRole(t, legacyAdminRole, "admin")
	state.InsertRole(t, legacyLabelRole, "label")
	state.ReplaceGrants(t, "admin", earlier...)
	account := support.User{ID: "01930000-0000-7000-8000-0000000000b2", Email: "member@legacy.test", Name: "Member", PasswordDigest: "unused", EmailVerified: true}
	state.InsertUser(t, account)
	requireGrants := func(role string, want ...string) {
		t.Helper()
		if got, _ := state.Role(t, role); !slices.Equal(got.Permissions, want) {
			t.Errorf("role %s grants %v, want %v", role, got.Permissions, want)
		}
	}

	migrate("up")
	requireGrants("admin", "invitations:create", "users:read", "workspaces:create", "workspaces:read")
	requireGrants("label")
	if got := state.WorkspaceRows(t); got != (support.WorkspaceRows{}) {
		t.Errorf("the migration created %+v, want no workspace", got)
	}
	// Earlier code knows neither permission, so no role may keep one.
	state.ReplaceGrants(t, "label", "workspaces:create")
	migrate("down")
	requireTables(false)
	requireGrants("admin", earlier...)
	requireGrants("label")
	migrate("up")
	requireGrants("admin", "invitations:create", "users:read", "workspaces:create", "workspaces:read")
	if got, found := state.User(t, account.Email); !found || !reflect.DeepEqual(got, account) {
		t.Errorf("account = %+v, want it unchanged as %+v", got, account)
	}
	if got := state.Identities(t, account.ID); !slices.Equal(got, []string{"staff"}) {
		t.Errorf("identities = %v, want staff", got)
	}

	const workspaceID = "01930000-0000-7000-8000-0000000000c1"
	state.InsertWorkspace(t, workspaceID, "legacy", account.ID)
	migrate = olderMigrations(t, "00012_workspace_invitations.sql")
	for _, step := range []struct {
		command string
		want    bool
	}{{"up", true}, {"down", false}, {"up", true}} {
		migrate(step.command)
		if got := state.HasTable(t, "workspace_invitations"); got != step.want {
			t.Errorf("after %s: table workspace_invitations exists = %t, want %t", step.command, got, step.want)
		}
		if got := state.WorkspaceRows(t); got != (support.WorkspaceRows{Workspaces: 1, Memberships: 1, Slugs: 1}) {
			t.Errorf("after %s: records = %+v, want the workspace with its owner and address", step.command, got)
		}
	}
	// The schema keeps the owner a member, whatever the application does.
	if err := state.DeleteMembership(t, workspaceID, account.ID); err == nil {
		t.Error("the database removed the membership of the owner")
	}
	if state.MembershipID(t, workspaceID, account.ID) == "" {
		t.Error("the owner lost the membership")
	}
}
