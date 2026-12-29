package migration_test

import (
	"os/exec"
	"testing"
)

// TestOccurrenceUpgrade takes a schedule from before occurrences through the migration, its
// rollback with a work item of the schedule, and the migration again.
func TestOccurrenceUpgrade(t *testing.T) {
	const migration = "00043_occurrences.sql"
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
	var schedule recurringItem
	var itemID string
	func() {
		a, stop := serve()
		defer stop()
		s = a.newWorkplace(t, "occurring-legacy", "OLD")
		ada, _ := s.member(t, "occurring-legacy-ada", s.roles(t)["Member"])
		schedule, _ = s.recur(t, s.owner, s.list.ID, "Daily", everyDay+`,"values":{"title":"Daily","assignees":["`+ada+`"]}`, 201, "")
		s.state.MakeOccurrenceDueAt(t, schedule.ID, dueDate)
		s.awaitOccurrences(t, schedule.ID, 1)
		itemID = s.requireOccurrences(t, s.owner, schedule.ID, onDue+"created OLD-1 Daily")[0].Item.ID
		s.requireHistoryKinds(t, itemID, "created_by_schedule")
		s.settle(t)
	}()

	requireTables := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"recurring_work_item_occurrences", "work_item_schedules"} {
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
	s.identityAdmin, s.owner = a, a.signIn(t, "occurring-legacy").AccessToken
	// The work item is left as if somebody had created it, and the schedule goes on.
	s.requireHistoryKinds(t, itemID, "created")
	s.requireInbox(t, a.signIn(t, "occurring-legacy-ada").AccessToken, "all", "assigned_item by occurring-legacy on OLD-1: created assignees")
	if got := s.sourceSchedule(t, s.owner, itemID); got != nil {
		t.Errorf("the source is %+v, want none after the rollback", got)
	}
	s.requireOccurrences(t, s.owner, schedule.ID)
	s.state.MakeOccurrenceDueAt(t, schedule.ID, "2026-03-02T09:00:00Z")
	s.awaitOccurrences(t, schedule.ID, 1)
	s.requireOccurrences(t, s.owner, schedule.ID, "2026-03-02T09:00+00:00 created OLD-2 Daily")
}
