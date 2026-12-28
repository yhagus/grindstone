package migration_test

import (
	"os/exec"
	"testing"
)

// TestMyWorkUpgrade takes assignments and saved views from before My Work through the migration,
// its rollback with views in My Work, and the migration again.
func TestMyWorkUpgrade(t *testing.T) {
	const migration = "00029_my_work.sql"
	startUpgrade(t, "admin@example.test", adminPassword)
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
	func() {
		a, stop := serve()
		defer stop()
		s = a.newWorkplace(t, "planner", "OLD")
		member := s.roles(t)["Member"]
		ada, adaToken := s.member(t, "planner-ada", member)
		bob, bobToken := s.member(t, "planner-bob", member)
		s.newItem(t, s.list.ID, "Created", assignment("", ada))
		edited := s.newItem(t, s.list.ID, "Edited", assignment("", bob))
		s.editItem(t, adaToken, edited, `"title":"Renamed",`+assignment("", ada, bob), 200, "")
		// Ada gets it back from Bob, after the owner had assigned it.
		returned := s.newItem(t, s.list.ID, "Returned", assignment("", ada))
		returned, _ = s.editItem(t, s.owner, returned, assignment(""), 200, "")
		s.editItem(t, bobToken, returned, assignment("", ada), 200, "")
		s.newTab(t, adaToken, "Everywhere", "")
		s.newTab(t, adaToken, "Mine", `"inMyWork":true`)
	}()

	// What the rollback takes away, the history gives back.
	rollBack()
	migrate("down")
	migrate("up")
	migrateAll(t, migration)
	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "planner").AccessToken
	for name, want := range map[string][]string{"planner": {"Renamed", "Created"}, "planner-ada": nil, "planner-bob": {"Returned"}} {
		s.requireMatches(t, s.signIn(t, name).AccessToken, `"myWork":"delegated"`, want...)
	}
	ada := a.signIn(t, "planner-ada").AccessToken
	s.requireTabs(t, ada, "", "Everywhere")
	s.requireTabs(t, ada, "inMyWork=true")
}
