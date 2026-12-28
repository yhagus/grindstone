package migration_test

import (
	"reflect"
	"testing"

	"github.com/alexedwards/argon2id"

	"grindstone/tests/support"
)

// TestSavedViewUpgrade takes a workspace with work from before saved views through the
// migration, its rollback with views in use and the migration again.
func TestSavedViewUpgrade(t *testing.T) {
	state := startUpgrade(t, "admin@example.test", adminPassword)
	olderMigrations(t, "00016_workflows.sql")("up")
	const workspaceID, ownerRoleID = "01930000-0000-7000-8000-0000000000c1", "01930000-0000-7000-8000-0000000000e1"
	const projectID, listID = "01930000-0000-7000-8000-0000000000d1", "01930000-0000-7000-8000-0000000000d2"
	digest, err := argon2id.CreateHash(managedPassword, argon2id.DefaultParams)
	if err != nil {
		t.Fatal(err)
	}
	owner := support.User{ID: "01930000-0000-7000-8000-0000000000b1", Email: "legacy-owner@people.test", Name: "legacy-owner", PasswordDigest: digest, EmailVerified: true}
	state.InsertUser(t, owner)
	state.InsertWorkspace(t, workspaceID, "legacy", owner.ID)
	state.InsertWorkspaceScope(t, workspaceID)
	state.MarkPresetsSeeded(t, workspaceID)
	state.InsertWorkspaceRole(t, workspaceID, support.StoredRole{ID: ownerRoleID, Name: "Boss", Preset: "owner", Permissions: []string{"folder.view", "work_item.view", "workspace.update"}})
	state.AssignRole(t, workspaceID, workspaceID, owner.ID, ownerRoleID)
	state.InsertProject(t, workspaceID, projectID, "LEGACY", listID, "Existing")

	const migration = "00018_saved_views.sql"
	migrate := olderMigrations(t, migration)
	requireTables := func(when string, want bool) {
		t.Helper()
		for _, table := range []string{"saved_views", "saved_view_orders"} {
			if got := state.HasTable(t, table); got != want {
				t.Errorf("%s the table %s exists = %t, want %t", when, table, got, want)
			}
		}
	}
	olderMigrations(t, "00017_work_items.sql")("up")
	requireTables("before the upgrade", false)
	migrate("up")
	requireTables("after the upgrade", true)
	// use adds views to the place that is older than they are.
	use := func() {
		t.Helper()
		addr, _, stop := startServer(t, generousLimits...)
		defer stop()
		a := identityAdmin{base: "http://" + addr, state: state}
		s := team{identityAdmin: a, w: workspace{ID: workspaceID}, owner: a.signIn(t, "legacy-owner").AccessToken}
		s.requireTabs(t, s.owner, "")
		s.requireTabs(t, s.owner, "listId="+listID)
		personal, team := s.newTab(t, s.owner, "Personal", `"listId":"`+listID+`"`), s.newTab(t, s.owner, "Team", shared+`"listId":"`+listID+`"`)
		s.arrangeTabs(t, s.owner, `"listId":"`+listID+`",`, team, personal)
		if got := s.tabsAt(t, s.owner, "listId="+listID); !reflect.DeepEqual(got, []itemTab{team, personal}) {
			t.Errorf("the list has the tabs %+v, want Team and Personal", got)
		}
	}
	rollBack := migrateAll(t, migration)
	use()
	rollBack()
	migrate("down")
	requireTables("after the rollback", false)
	migrate("up")
	requireTables("after the second upgrade", true)
	migrateAll(t, migration)
	use()
}
