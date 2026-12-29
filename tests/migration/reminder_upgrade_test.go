package migration_test

import (
	"os/exec"
	"testing"
)

// TestReminderUpgrade takes a filled inbox from before reminders through the migration, its
// rollback with reminders of every state and the migration again.
func TestReminderUpgrade(t *testing.T) {
	const migration = "00027_reminders.sql"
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
	requireTable := func(when string, want bool) {
		t.Helper()
		if got := state.HasTable(t, "reminders"); got != want {
			t.Errorf("%s the table exists = %t, want %t", when, got, want)
		}
	}

	var s workplace
	var item workItem
	const assigned = "assigned_item by reminder-legacy on OLD-1: created assignees"
	func() {
		a, stop := serve()
		defer stop()
		s = a.newWorkplace(t, "reminder-legacy", "OLD")
		ada, token := s.member(t, "reminder-legacy-ada", s.roles(t)["Member"])
		item = s.newItem(t, s.list.ID, "Ship", assignment("", ada))
		s.settle(t)
		arrived, _ := s.remind(t, token, at("2031-05-01T09:00", "UTC")+","+about(item.ID, ""), 201, "")
		s.arrive(t, token, 1, arrived.ID)
		s.remind(t, token, at("2031-05-02T09:00", "UTC"), 201, "")
		s.requireInbox(t, token, "all", `reminder "" at 2031-05-01T09:00 UTC about a work_item OLD-1 Ship`, assigned)
	}()

	rollBack()
	migrate("down")
	requireTable("after the rollback", false)
	migrate("up")
	requireTable("after the second upgrade", true)
	migrateAll(t, migration)

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "reminder-legacy").AccessToken
	token := a.signIn(t, "reminder-legacy-ada").AccessToken
	// The rollback took the reminders with their notifications, and nothing else.
	s.requireInbox(t, token, "all", assigned)
	s.requireReminders(t, token)
	again, _ := s.remind(t, token, at("2031-05-03T09:00", "UTC")+","+about(item.ID, ""), 201, "")
	s.arrive(t, token, 1, again.ID)
	s.requireInbox(t, token, "reminders", `reminder "" at 2031-05-03T09:00 UTC about a work_item OLD-1 Ship`)
}
