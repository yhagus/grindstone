package migration_test

import (
	"os/exec"
	"testing"
)

// TestAutomationHistoryUpgrade takes runs from before the history through its migration, its
// rollback and the migration again.
func TestAutomationHistoryUpgrade(t *testing.T) {
	const migration = "00037_automation_history.sql"
	startUpgrade(t, "admin@example.test", adminPassword)
	migrate := olderMigrations(t, migration)
	rollBack := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	var h testDesk
	var inList, inProject automationRule
	func() {
		addr, _, stop := startServer(t, generousLimits...)
		defer stop()
		h = newRoleAdmin(t, addr).newDesk(t, "history-legacy", "OLD")
		inList = h.newRule(t, "Local", ofPlace("list", h.list.ID), `"enabled":true`, acting(onCreation, "", remarkingOn("Here"), dueTomorrow), handingOff())
		inProject = h.newRule(t, "Greeting", ofPlace("project", h.project.ID), `"enabled":true`, acting(onCreation, "", remarkingOn("Hello")), handingOff())
		gone := h.newRule(t, "Gone", `"enabled":true`, acting(onCreation, "", remarkingOn("Bye")), handingOff())
		h.newItem(t, h.list.ID, "Item", "")
		h.settle(t)
		apiHTTP(t, h.base, "DELETE", h.path("automation-rules/"+gone.ID), "", h.owner, 204, "")
	}()
	rollBack()
	migrate("down")
	migrate("up")
	migrateAll(t, migration)

	addr, _, _ := startServer(t, generousLimits...)
	h.base = "http://" + addr
	h.owner = h.signIn(t, "history-legacy").AccessToken
	run := h.requireRuns(t, h.owner, "automation-rules/"+inList.ID, "Local on OLD-1: done")[0]
	got, _ := h.readRun(t, h.owner, run.ID, 200, "")
	got.require(t, "Local on OLD-1: done", "1 done, 1 done", "finished")
	if got.Run.Rule.Place == nil || *got.Run.Rule.Place != (rulePlace{"list", h.list.ID, "List"}) {
		t.Errorf("the rule was at %+v, want its list", got.Run.Rule.Place)
	}
	// The place of the third rule went with it, so nobody can tell who may see it.
	found, _ := h.runs(t, h.owner, "work-items/"+run.WorkItem.ID, "", 200, "")
	seen := map[string]int{}
	for _, r := range found {
		seen[r.describe()]++
	}
	if len(found) != 3 || seen["Local on OLD-1: done"] != 1 || seen["Greeting on OLD-1: done"] != 1 || seen["hidden on OLD-1: withheld"] != 1 {
		t.Errorf("the runs are %v, want one hidden", seen)
	}
	// They have a place once rules are gone from now on.
	apiHTTP(t, h.base, "DELETE", h.path("automation-rules/"+inProject.ID), "", h.owner, 204, "")
	h.requireRuns(t, h.owner, "automation-rules/"+inProject.ID, "Greeting on OLD-1: done")
}
