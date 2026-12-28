package migration_test

import (
	"os/exec"
	"testing"
)

// TestInboxUpgrade takes work items from before subscriptions through the migration, its rollback
// with a filled inbox and the migration again.
func TestInboxUpgrade(t *testing.T) {
	const migration = "00025_inbox.sql"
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
	var item, left workItem
	func() {
		a, stop := serve()
		defer stop()
		s = a.newWorkplace(t, "inbox-legacy", "OLD")
		member := s.roles(t)["Member"]
		ada, _ := s.member(t, "inbox-legacy-ada", member)
		s.member(t, "inbox-legacy-bob", member)
		gone, goneToken := s.member(t, "inbox-legacy-gone", member)
		item = s.newItem(t, s.list.ID, "Ship", assignment("", ada))
		s.said(t, s.owner, item.ID, "", "[@Ada](mention:"+ada+")")
		// The creator of this one is no member any more.
		left, _ = s.addItem(t, goneToken, s.list.ID, "Left", assignment("", ada), 201, "")
		apiHTTP(t, s.base, "DELETE", s.path("members/"+gone), "", s.owner, 204, "")
		s.settle(t)
	}()

	requireTables := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"work_item_subscriptions", "notifications"} {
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
	s.identityAdmin, s.owner = a, a.signIn(t, "inbox-legacy").AccessToken
	ada, bob := a.signIn(t, "inbox-legacy-ada").AccessToken, a.signIn(t, "inbox-legacy-bob").AccessToken
	s.requireFollowing(t, s.owner, item.ID, true)
	s.requireFollowing(t, ada, item.ID, true)
	s.requireFollowing(t, bob, item.ID, false)
	s.requireFollowing(t, s.owner, left.ID, false)
	s.requireFollowing(t, ada, left.ID, true)
	// The former notifications are gone, and new ones arrive.
	s.requireInbox(t, ada, "all")
	s.editItem(t, s.owner, s.readItem(t, s.owner, item.ID), `"title":"Shipped"`, 200, "")
	s.settle(t)
	s.requireInbox(t, ada, "all", "subscribed by inbox-legacy on OLD-1: updated title")
	s.requireInbox(t, bob, "all")
}
