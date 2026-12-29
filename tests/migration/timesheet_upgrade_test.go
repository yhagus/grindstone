package migration_test

import (
	"os/exec"
	"slices"
	"testing"
)

// TestTimesheetUpgrade takes a workspace with recorded time from before timesheets through the
// migration, its rollback with an export and the migration again.
func TestTimesheetUpgrade(t *testing.T) {
	const migration, permission = "00042_timesheets.sql", "timesheet.export"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	startStorage(t)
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
		s = a.newTimedWorkplace(t, "timesheet-legacy", "OLD")
		s.enterTime(t, s.owner, s.newItem(t, s.list.ID, "Ship", "").ID, "Work", span("2026-03-02T09:00:00Z", 30), 201, "")
		s.exported(t, s.owner, "csv", "")
		s.role(t, "Reviewer", all("folder.view", permission)...)
		// A preset that lost what decides was customized.
		s.edit(t, s.owner, s.roles(t)["Admin"], `"grants":[{"permission":"work_item.create","condition":"ALL"}]`, 200, "")
		for name, r := range s.roles(t) {
			roles[name] = r.ID
		}
		for name, r := range a.newTeam(t, "timesheet-legacy-other").roles(t) {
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
			t.Errorf("%s the roles %q export timesheets, want %q", when, got, want)
		}
	}
	rollBack()
	migrate("down")
	if state.HasTable(t, "timesheet_exports") || state.HasTable(t, "timesheet_export_items") {
		t.Error("the rollback kept the tables of the exports")
	}
	if n := state.CountEvents(t, "timesheet.generate"); n != 0 {
		t.Errorf("the rollback kept %d events that the former code does not know", n)
	}
	holds("after the rollback")
	migrate("up")
	holds("after the second upgrade", "Owner", "other Admin", "other Owner")
	migrateAll(t, migration)

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "timesheet-legacy").AccessToken
	if all := s.exports(t, s.owner); len(all) != 0 {
		t.Errorf("the exports are %+v, want none left", all)
	}
	requireTotal(t, "the time from before", s.timesheet(t, s.owner, march, 200, "").Total, "30 = 03-02 30; from 03-02 30")
	_, body := s.exported(t, s.owner, "csv", "")
	requireRows(t, "the new file", sheetContents(t, "csv", body), "OLD-1|Ship|OLD|0.5|0.5|||")
}
