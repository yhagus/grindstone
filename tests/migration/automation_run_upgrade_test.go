package migration_test

import (
	"os/exec"
	"testing"
)

// TestAutomationRunUpgrade takes a workspace with rules, history, comments and notifications from
// before automation runs through the migration, its rollback with runs in use and the migration
// again.
func TestAutomationRunUpgrade(t *testing.T) {
	const migration = "00031_automation_runs.sql"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	migrate := olderMigrations(t, migration)
	rollBack := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	var h testDesk
	var bug workItem
	var created string
	func() {
		addr, _, stop := startServer(t, generousLimits...)
		defer stop()
		h = newRoleAdmin(t, addr).newDesk(t, "runs-legacy", "OLD")
		h.newHandoffRule(t)
		bug = h.newBug(t, "Existing")
		h.said(t, h.lead, bug.ID, "", "By hand")
		h.submit(t, h.developer, bug, h.edge, "", 200, "")
		h.settle(t)
		h.requireHistoryKinds(t, bug.ID, "updated", "commented", "updated", "transitioned", "commented", "created")
		created = h.requireHistoryStart(t, bug.ID)
	}()
	requireSchema := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"automation_runs", "automation_run_actions", "automation_run_attempts"} {
			if got := state.HasTable(t, table); got != migrated {
				t.Errorf("%s the table %s exists = %t, want %t", when, table, got, migrated)
			}
		}
	}
	rollBack()
	migrate("down")
	requireSchema("after the rollback", false)
	migrate("up")
	requireSchema("after the upgrade", true)
	migrateAll(t, migration)

	addr, _, _ := startServer(t, generousLimits...)
	h.base = "http://" + addr
	h.owner, h.developer, h.lead = h.signIn(t, "runs-legacy").AccessToken, h.signIn(t, "runs-legacy-dev").AccessToken, h.signIn(t, "runs-legacy-lead").AccessToken
	// What people did is there with their names. What the rule did stays without one, and only the
	// kind of notification that is new went.
	entries, _ := h.history(t, h.owner, bug.ID, "limit=100")
	if len(entries) != 6 || entries[0].Automation != nil || entries[0].Actor.Kind != "user" || entries[0].Actor.Name != "" || entries[3].Actor.Name != "runs-legacy-dev" || entries[5].describe() != created {
		t.Errorf("the history is %+v, want everything but the name of the rule", entries)
	}
	h.requireThreads(t, h.owner, bug.ID, "Ready for QA", "By hand")
	for _, e := range h.inbox(t, h.lead, "").Items {
		for _, n := range e.Notifications {
			if n.Kind == "automation" {
				t.Errorf("the lead has %s, want none of the kind that the former code did not know", n)
			}
		}
	}
	later := h.newBug(t, "New")
	h.submit(t, h.developer, later, h.edge, "", 200, "")
	h.settle(t)
	h.requireHistoryKinds(t, later.ID, "updated", "commented", "updated", "transitioned", "created")
	h.requireThreads(t, h.owner, later.ID, "Ready for QA")
}
