package migration_test

import (
	"os/exec"
	"slices"
	"testing"
)

// TestRecurringWorkItemUpgrade takes a workspace from before schedules through the migration, its
// rollback with a schedule and the migration again.
func TestRecurringWorkItemUpgrade(t *testing.T) {
	const migration, permission = "00041_recurring_work_items.sql", "recurring_work_item.manage"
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
	// roles are IDs by name. Those of the other workspace are as they were seeded.
	roles := map[string]string{}
	func() {
		a, stop := serve()
		defer stop()
		s = a.newWorkplace(t, "recurring-legacy", "OLD")
		s.repeat(t, s.list.ID, "Before")
		s.role(t, "Planner", all("folder.view", permission)...)
		// A preset that lost what decides was customized.
		s.edit(t, s.owner, s.roles(t)["Admin"], `"grants":[{"permission":"work_item.create","condition":"ALL"}]`, 200, "")
		for name, r := range s.roles(t) {
			roles[name] = r.ID
		}
		for name, r := range a.newTeam(t, "recurring-legacy-other").roles(t) {
			roles["other "+name] = r.ID
		}
	}()

	holds := func(when string, want ...string) {
		t.Helper()
		got := []string{}
		for name, id := range roles {
			if slices.Contains(state.RolePermissions(t, id), permission) {
				got = append(got, name)
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, append([]string{}, want...)) {
			t.Errorf("%s the roles %q manage schedules, want %q", when, got, want)
		}
	}
	rollBack()
	migrate("down")
	if state.HasTable(t, "recurring_work_items") {
		t.Error("the rollback kept the table of the schedules")
	}
	holds("after the rollback")
	migrate("up")
	holds("after the second upgrade", "Owner", "other Admin", "other Owner")
	migrateAll(t, migration)

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "recurring-legacy").AccessToken
	s.requireRecurring(t, s.owner, "")
	s.repeat(t, s.list.ID, "After")
	s.requireRecurring(t, s.owner, "", "After")
}
