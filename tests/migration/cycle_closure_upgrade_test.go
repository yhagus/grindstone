package migration_test

import (
	"os/exec"
	"testing"
)

// TestCycleClosureUpgrade takes a project with an active cycle from before closures through
// the migration and closes the cycle, after a rollback that lost the results of another one.
func TestCycleClosureUpgrade(t *testing.T) {
	const migration = "00023_cycle_closure.sql"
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
	var past, january, february cycle
	func() {
		a, stop := serve()
		defer stop()
		s = a.newWorkplace(t, "closure-legacy", "OLD")
		p, points := s.project.ID, s.scales(t)[0]
		s.chooseScale(t, p, points.ID)
		done, left, late, dropped := s.newItem(t, s.list.ID, "Done", estimate(points.value(t, "3"))), s.newItem(t, s.list.ID, "Left", estimate(points.value(t, "5"))),
			s.newItem(t, s.list.ID, "Late", ""), s.newItem(t, s.list.ID, "Dropped", estimate(points.value(t, "8")))
		s.deliver(t, done, "Done")
		past = s.newCycle(t, p, "Past", "2026-12-01", "2026-12-31")
		s.commit(t, s.owner, p, past, itemIDs(done), 200, "")
		s.startCycle(t, s.owner, p, past.ID, 200, "")
		s.closeCycle(t, s.owner, p, past, "", 200, "")
		january, february = s.active(t, p, done, left, dropped), s.newCycle(t, p, "February", "2027-02-01", "2027-02-28")
		s.commit(t, s.owner, p, january, itemIDs(late), 200, "")
		s.withdraw(t, s.owner, p, january, dropped.ID, 204, "")
	}()

	requireTables := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"cycle_snapshots", "cycle_snapshot_items"} {
			if got := state.HasTable(t, table); got != migrated {
				t.Errorf("%s the table %s exists = %t, want %t", when, table, got, migrated)
			}
		}
	}
	rollBack()
	migrate("down")
	requireTables("after the rollback", false)
	migrate("up")
	requireTables("after the second upgrade", true)
	migrateAll(t, migration)

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "closure-legacy").AccessToken
	p := s.project.ID
	s.requireCycles(t, s.owner, p, "Past 2026-12-01..2026-12-31 CLOSED", "January 2027-01-01..2027-01-31 ACTIVE", "February 2027-02-01..2027-02-28 PLANNED")
	const progress, scope = "2 0 1 0, 3 of 8 POINTS, 1 without", "3 (16); 1 (0): Late; 1 (8): Dropped"
	s.requireTally(t, s.owner, p, january, progress)
	s.requireScope(t, s.owner, p, january, scope)
	closed, _ := s.closeCycle(t, s.owner, p, january, into(february), 200, "")
	requireClosure(t, closed, "CLOSED to February: 2 transferred, 0 hidden, 0 skipped")
	s.requireTally(t, s.owner, p, january, progress)
	s.requireScope(t, s.owner, p, january, scope)
	s.requireResults(t, s.owner, p, january, `Late Pending/Unstarted/not_started "" [] added transferred`, `Left Pending/Unstarted/not_started "5" [] transferred`, `Done Done/Completed/completed "3" []`)
	s.requireCommitted(t, s.owner, p, february, "Late", "Left")

	// The facts of a closure do not survive a rollback, and nothing invents them.
	s.requireResults(t, s.owner, p, past)
	again, _ := s.closeCycle(t, s.owner, p, past, "", 200, "")
	requireClosure(t, again, "CLOSED")
}
