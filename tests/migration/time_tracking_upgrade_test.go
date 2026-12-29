package migration_test

import (
	"os/exec"
	"slices"
	"testing"
)

// TestTimeTrackingUpgrade takes a workspace from before time tracking through the migration, its
// rollback with recorded time and the migration again.
func TestTimeTrackingUpgrade(t *testing.T) {
	const migration = "00040_time_tracking.sql"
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
	var item workItem
	// roles are IDs by name. Those of the other workspace are as they were seeded.
	roles := map[string]string{}
	func() {
		a, stop := serve()
		defer stop()
		s = a.newTimedWorkplace(t, "time-legacy", "OLD")
		item = s.newItem(t, s.list.ID, "Ship", "")
		s.enterTime(t, s.owner, item.ID, "Call", span("2026-03-02T09:00:00Z", 30), 201, "")
		s.startTimer(t, s.owner, item.ID, "", 201, "")
		s.role(t, "Timekeeper", all("folder.view", "work_item.view", "time_entry.create", "time_entry.view_others", "time_entry.edit_others")...)
		// Presets that lost what decides were customized.
		s.edit(t, s.owner, s.roles(t)["Admin"], `"grants":[{"permission":"work_item.create","condition":"ALL"}]`, 200, "")
		s.edit(t, s.owner, s.roles(t)["Member"], `"grants":[{"permission":"work_item.view","condition":"ALL"}]`, 200, "")
		for name, r := range s.roles(t) {
			roles[name] = r.ID
		}
		for name, r := range a.newTeam(t, "time-legacy-other").roles(t) {
			roles["other "+name] = r.ID
		}
	}()

	own := func(id string) []string {
		return slices.DeleteFunc(state.RolePermissions(t, id), func(p string) bool {
			return !slices.Contains([]string{"time_entry.create", "time_entry.view_others", "time_entry.edit_others"}, p)
		})
	}
	requireTables := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"time_entries", "time_entry_intervals"} {
			if got := state.HasTable(t, table); got != migrated {
				t.Errorf("%s the table %s exists = %t, want %t", when, table, got, migrated)
			}
		}
	}
	rollBack()
	migrate("down")
	requireTables("after the rollback", false)
	for name, id := range roles {
		if held := own(id); len(held) != 0 {
			t.Errorf("after the rollback %s holds %q, want nothing about time", name, held)
		}
	}
	migrate("up")
	requireTables("after the second upgrade", true)
	migrateAll(t, migration)
	const create, view, edit = "time_entry.create", "time_entry.view_others", "time_entry.edit_others"
	for name, want := range map[string][]string{"Owner": {create, edit, view}, "Admin": {create}, "Member": {}, "Guest": {}, "Timekeeper": {},
		"other Owner": {create, edit, view}, "other Admin": {create, edit, view}, "other Member": {create}, "other Guest": {}} {
		held := own(roles[name])
		slices.Sort(held)
		if !slices.Equal(held, want) {
			t.Errorf("%s holds %q, want %q", name, held, want)
		}
	}

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "time-legacy").AccessToken
	// No project tracks time until somebody decides so, and the former time is gone.
	p := s.refreshed(t, s.project)
	if p.TimeTracking {
		t.Error("an upgraded project tracks time")
	}
	if page := s.time(t, s.owner, item.ID, ""); page.IsTracking || len(page.Items) != 0 {
		t.Errorf("the work item shows %+v, want no time", page)
	}
	s.patch(t, s.owner, p, `"timeTracking":true`, 200, "")
	s.clock(t, s.owner, "stop", item.ID, s.startTimer(t, s.owner, item.ID, "", 201, ""), 200, "")
}
