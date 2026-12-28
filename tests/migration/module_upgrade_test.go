package migration_test

import (
	"os/exec"
	"slices"
	"testing"
)

// TestModuleUpgrade takes a workspace with work items and a custom field called modules from
// before modules through the migration, its rollback with everything in use and the migration
// again.
func TestModuleUpgrade(t *testing.T) {
	const migration = "00022_modules.sql"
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
		s = a.newWorkplace(t, "module-legacy", "OLD")
		legacy = s.addLegacyField(t, "modules_field")
		// What the migration has to take back.
		m, _ := s.module(t, s.owner, s.project.ID, "Former", `"memberIds":["`+s.w.OwnerID+`"],"links":[{"title":"Brief","url":"https://example.test"}]`, 201, "")
		s.group(t, s.owner, s.project.ID, m, itemIDs(legacy.item), 200, "")
		s.role(t, "Planner", append(all("folder.view", "work_item.view", "module.manage"), grant("view_field", "ALL", "modules"))...)
		// A preset that lost workspace.update was customized.
		s.edit(t, s.owner, s.roles(t)["Admin"], `"grants":[{"permission":"membership.invite","condition":"ALL"}]`, 200, "")
		for name, r := range s.roles(t) {
			roles[name] = r.ID
		}
		roles["Untouched"] = a.newTeam(t, "module-legacy-other").roles(t)["Admin"].ID
	}()

	requireTables := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"modules", "module_members", "module_links", "module_items"} {
			if got := state.HasTable(t, table); got != migrated {
				t.Errorf("%s the table %s exists = %t, want %t", when, table, got, migrated)
			}
		}
	}
	rollBack()
	migrate("down")
	requireTables("after the rollback", false)
	for _, name := range []string{"Owner", "Planner", "Untouched"} {
		if held := state.RolePermissions(t, roles[name]); len(held) == 0 || slices.Contains(held, "module.manage") {
			t.Errorf("after the rollback %s holds %q, want no right for modules", name, held)
		}
	}
	state.RenameCustomField(t, s.w.ID, "rounds", "modules")
	migrate("up")
	requireTables("after the second upgrade", true)
	migrateAll(t, migration)
	for name, want := range map[string]bool{"Owner": true, "Untouched": true, "Admin": false, "Member": false, "Guest": false, "Planner": false} {
		if held := state.RolePermissions(t, roles[name]); slices.Contains(held, "module.manage") != want {
			t.Errorf("%s holds %q, want module.manage = %t", name, held, want)
		}
	}

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "module-legacy").AccessToken
	s.requireRenamedField(t, legacy, "modules")
	s.requireGrouped(t, s.owner, legacy.item.ID, "")

	// An older project starts without modules.
	s.requireModules(t, s.owner, s.project.ID, "")
	m := s.newModule(t, s.project.ID, "First")
	s.group(t, s.owner, s.project.ID, m, itemIDs(legacy.item), 200, "")
	s.requireGrouped(t, s.owner, legacy.item.ID, "First")
}
