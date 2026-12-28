package migration_test

import (
	"os/exec"
	"slices"
	"testing"
)

// TestCycleUpgrade takes a workspace with work items and a custom field called cycles from
// before cycles through the migration, its rollback with everything in use and the migration
// again.
func TestCycleUpgrade(t *testing.T) {
	const migration = "00020_cycles.sql"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	migrate := olderMigrations(t, migration)
	rollBack := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	serve := func() (a identityAdmin, stop func() string) {
		t.Helper()
		addr, _, stop := startServer(t, generousLimits...)
		return newRoleAdmin(t, addr), stop
	}

	var s workplace
	var legacy legacyField
	// roles are IDs by name, and Untouched is the Admin of another workspace.
	roles := map[string]string{}
	func() {
		a, stop := serve()
		defer stop()
		s = a.newWorkplace(t, "cycle-legacy", "OLD")
		legacy = s.addLegacyField(t, "cycles_field")
		// What the migration has to take back.
		s.allowParallel(t, s.owner, s.project.ID, true, 200, "")
		c := s.newCycle(t, s.project.ID, "Former", "2027-01-01", "2027-01-31")
		s.commit(t, s.owner, s.project.ID, c, itemIDs(legacy.item), 200, "")
		s.startCycle(t, s.owner, s.project.ID, c.ID, 200, "")
		s.role(t, "Planner", append(all("folder.view", "work_item.view", "cycle.manage"), grant("view_field", "ALL", "cycles"))...)
		// A preset that lost workspace.update was customized.
		s.edit(t, s.owner, s.roles(t)["Admin"], `"grants":[{"permission":"membership.invite","condition":"ALL"}]`, 200, "")
		for name, r := range s.roles(t) {
			roles[name] = r.ID
		}
		roles["Untouched"] = a.newTeam(t, "cycle-legacy-other").roles(t)["Admin"].ID
	}()

	requireTables := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"cycles", "cycle_memberships"} {
			if got := state.HasTable(t, table); got != migrated {
				t.Errorf("%s the table %s exists = %t, want %t", when, table, got, migrated)
			}
		}
	}
	rollBack()
	migrate("down")
	requireTables("after the rollback", false)
	for _, name := range []string{"Owner", "Planner", "Untouched"} {
		if held := state.RolePermissions(t, roles[name]); len(held) == 0 || slices.Contains(held, "cycle.manage") {
			t.Errorf("after the rollback %s holds %q, want no right for cycles", name, held)
		}
	}
	state.RenameCustomField(t, s.w.ID, "rounds", "cycles")
	migrate("up")
	requireTables("after the second upgrade", true)
	migrateAll(t, migration)
	for name, want := range map[string]bool{"Owner": true, "Untouched": true, "Admin": false, "Member": false, "Guest": false, "Planner": false} {
		if held := state.RolePermissions(t, roles[name]); slices.Contains(held, "cycle.manage") != want {
			t.Errorf("%s holds %q, want cycle.manage = %t", name, held, want)
		}
	}

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "cycle-legacy").AccessToken
	s.requireRenamedField(t, legacy, "cycles")
	s.requireCycled(t, s.owner, legacy.item.ID, "")

	// An older project starts without cycles and without parallel ones.
	s.requireCycles(t, s.owner, s.project.ID)
	if s.cycleSettings(t, s.owner, s.project.ID).AllowsParallelCycles {
		t.Error("an older project allows parallel cycles")
	}
	c := s.newCycle(t, s.project.ID, "First", "2027-01-01", "2027-01-31")
	s.commit(t, s.owner, s.project.ID, c, itemIDs(legacy.item), 200, "")
	s.startCycle(t, s.owner, s.project.ID, c.ID, 200, "")
	s.requireCycled(t, s.owner, legacy.item.ID, "First ACTIVE")
}
