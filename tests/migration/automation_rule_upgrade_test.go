package migration_test

import (
	"os/exec"
	"slices"
	"testing"
)

// TestAutomationRuleUpgrade takes a workspace with work from before automation rules through the
// migration, its rollback with rules in use and the migration again.
func TestAutomationRuleUpgrade(t *testing.T) {
	const migration = "00030_automation_rules.sql"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	migrate := olderMigrations(t, migration)
	rollBack := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	var s workplace
	roles := map[string]string{}
	func() {
		addr, _, stop := startServer(t, generousLimits...)
		defer stop()
		a := newRoleAdmin(t, addr)
		s = a.newWorkplace(t, "automation-legacy", "OLD")
		s.newItem(t, s.list.ID, "Existing", "")
		folder := s.folder(t, s.project, "Folder", "")
		s.newRule(t, "Lost", acting(onCreation, "", remark), granting(remarking()...), `"exclusions":[{`+ofPlace("folder", folder.ID)+`}]`)
		s.role(t, "Automator", all("folder.view", "automation.view", "automation.manage")...)
		// A preset that lost workspace.update was customized.
		s.edit(t, s.owner, s.roles(t)["Admin"], `"grants":[{"permission":"membership.invite","condition":"ALL"}]`, 200, "")
		for name, r := range s.roles(t) {
			roles[name] = r.ID
		}
		roles["Untouched"] = a.newTeam(t, "automation-legacy-other").roles(t)["Admin"].ID
	}()
	requireSchema := func(when string, migrated bool, holders ...string) {
		t.Helper()
		for _, table := range []string{"automation_identities", "automation_grants", "automation_rules", "automation_exclusions"} {
			if got := state.HasTable(t, table); got != migrated {
				t.Errorf("%s the table %s exists = %t, want %t", when, table, got, migrated)
			}
		}
		for name, id := range roles {
			held := state.RolePermissions(t, id)
			for _, permission := range []string{"automation.view", "automation.manage"} {
				if want := slices.Contains(holders, name); len(held) == 0 || slices.Contains(held, permission) != want {
					t.Errorf("%s %s holds %q, want %s = %t", when, name, held, permission, want)
				}
			}
		}
	}
	rollBack()
	migrate("down")
	requireSchema("after the rollback", false)
	migrate("up")
	requireSchema("after the upgrade", true, "Owner", "Untouched")
	migrateAll(t, migration)

	addr, _, _ := startServer(t, generousLimits...)
	s.base = "http://" + addr
	s.owner = s.signIn(t, "automation-legacy").AccessToken
	s.requireRules(t, s.owner, "")
	r := s.remarkingRule(t, "New", ofPlace("project", s.project.ID))
	s.matchesOf(t, s.owner, r.ID).require(t, "Existing")
}
