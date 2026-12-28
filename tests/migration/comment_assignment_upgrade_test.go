package migration_test

import (
	"os/exec"
	"testing"
)

// TestCommentAssignmentUpgrade takes comments from before assignments through the migration, its
// rollback with an assignment and a conversion, and the migration again.
func TestCommentAssignmentUpgrade(t *testing.T) {
	const migration = "00026_comment_assignments.sql"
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
	var item, planned workItem
	var root comment
	var ada string
	func() {
		a, stop := serve()
		defer stop()
		s = a.newWorkplace(t, "charge-legacy", "OLD")
		ada, _ = s.member(t, "charge-legacy-ada", s.roles(t)["Member"])
		item = s.newItem(t, s.list.ID, "Ship", "")
		root = s.said(t, s.owner, item.ID, "", "[@Ada](mention:"+ada+")")
		s.charge(t, s.owner, item.ID, root.ID, ada, 200, "")
		s.complete(t, s.owner, "PUT", item.ID, root.ID, 200, "")
		s.charge(t, s.owner, item.ID, root.ID, "", 200, "")
		s.charge(t, s.owner, item.ID, root.ID, ada, 200, "")
		planned, _ = s.convert(t, s.owner, item.ID, root.ID, firstKey, s.list.ID, "", 201, "")
		s.settle(t)
	}()

	requireTables := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"comment_assignments", "comment_conversions"} {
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
	s.identityAdmin, s.owner = a, a.signIn(t, "charge-legacy").AccessToken
	adaToken := a.signIn(t, "charge-legacy-ada").AccessToken
	// The comment, the new work item and the notifications of the mentions are left.
	s.requireInbox(t, adaToken, "all", `mention by charge-legacy on OLD-2: created description "@charge-legacy-ada"`, `mention by charge-legacy on OLD-1: commented "@charge-legacy-ada"`)
	s.requireFollowUp(t, s.owner, item.ID, root.ID, "nobody +assign +convert")
	s.requireItemHistory(t, s.owner, item.ID, "commented by charge-legacy", s.createdLine(t, item.ID))
	if got := s.source(t, s.owner, planned.ID); got != nil {
		t.Errorf("the source is %+v, want none after the rollback", got)
	}
	s.charge(t, s.owner, item.ID, root.ID, ada, 200, "")
	s.convert(t, s.owner, item.ID, root.ID, firstKey, s.list.ID, "", 201, "")
	s.requireFollowUp(t, s.owner, item.ID, root.ID, "charge-legacy-ada OLD-3 Planned +assign +complete +convert")
}
