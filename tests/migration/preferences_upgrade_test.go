package migration_test

import (
	"path/filepath"
	"reflect"
	"testing"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

// TestPreferencesUpgrade takes the migration that adds personal settings
// forward, back and forward again, first on an empty installation and then on
// one with a member, whose records must survive. TestIdentityUpgrade reads and
// saves the settings of an account that is older than the migration. At the end
// the migration before it, which adds the roles of workspaces, goes back too.
func TestPreferencesUpgrade(t *testing.T) {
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
	// The name without the number, which may still change before a release.
	found, err := filepath.Glob("migrations/*_preferences.sql")
	if err != nil || len(found) != 1 {
		t.Fatalf("migrations that add preferences = %v, want one", found)
	}
	migrate := olderMigrations(t, filepath.Base(found[0]))
	requireTables := func(want bool) {
		t.Helper()
		for _, table := range []string{"user_preferences", "workspace_navigations"} {
			if got := state.HasTable(t, table); got != want {
				t.Errorf("table %s exists = %t, want %t", table, got, want)
			}
		}
	}
	migrate("up")
	requireTables(true)
	migrate("down")
	requireTables(false)

	const workspaceID = "01930000-0000-7000-8000-0000000000c1"
	member := support.User{ID: "01930000-0000-7000-8000-0000000000b2", Email: "member@legacy.test", Name: "Member", PasswordDigest: "unused", EmailVerified: true}
	state.InsertUser(t, member)
	state.InsertWorkspace(t, workspaceID, "legacy", member.ID)
	for _, command := range []string{"up", "down", "up"} {
		migrate(command)
		requireTables(command == "up")
		if got, found := state.User(t, member.Email); !found || !reflect.DeepEqual(got, member) {
			t.Errorf("after %s: account = %+v, want it unchanged as %+v", command, got, member)
		}
		if got := state.WorkspaceRows(t); got != (support.WorkspaceRows{Workspaces: 1, Memberships: 1, Slugs: 1}) {
			t.Errorf("after %s: records = %+v, want the workspace with its owner and address", command, got)
		}
	}
	if !state.HasTable(t, "access_scopes") {
		t.Error("the schema has no scopes below the preferences")
	}
	migrate("down")
	requireTables(false)
	migrate("down")
	if state.HasTable(t, "access_scopes") {
		t.Error("the second rollback left the scopes")
	}
	migrate("up")
	requireTables(true)
}
