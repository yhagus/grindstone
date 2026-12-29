package migration_test

import (
	"os/exec"
	"slices"
	"testing"
)

// TestApprovalEnforcementUpgrade takes reviews from before transitions could require them through the
// migration, and its rollback with a required one, an invalidated one and one that is used up.
func TestApprovalEnforcementUpgrade(t *testing.T) {
	const migration = "00034_approval_enforcement.sql"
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

	var g gate
	var free transition
	var changed, moved, still workItem
	var ended, used, approved, loose approvalRequest
	reviews := func(want ...string) {
		t.Helper()
		for i, r := range []struct {
			item workItem
			id   string
		}{{changed, ended.ID}, {moved, used.ID}, {still, approved.ID}, {still, loose.ID}} {
			g.requireReview(t, r.item.ID, r.id, want[i])
		}
	}
	const both = "approved (enforcement-legacy-ada approved), approved (enforcement-legacy-bob approved)"
	func() {
		a, stop := serve()
		defer stop()
		g = a.newGate(t, "enforcement-legacy", "OLD")
		changed, ended = g.approved(t, "Changed")
		moved, used = g.approved(t, "Moved")
		still, approved = g.approved(t, "Still")
		g.editItem(t, g.dev, changed, `"description":"Else"`, 200, "")
		g.submit(t, g.dev, moved, g.edge, "", 200, "")
		_, free = g.draw(t, g.reread(t, g.flow), "Pending", "Done")
		loose, _ = g.requestApproval(t, g.dev, still.ID, requesting(free, reviewStep(1, g.adaID)), 201, "")
		g.gate(t, needsReview, needsApproval([]string{reviewStep(1, g.adaID), reviewStep(1, g.bobID)}, "custom_field acceptance_criteria", "field description"))
		g.settle(t)
		reviews("1 invalidated: "+both, "1 approved: "+both, "1 approved: "+both, "1 pending: open")
		if news := g.arrived(t, g.ada); !slices.Contains(news, "approval_invalidated OLD-1") {
			t.Errorf("ada has %q, want the end of the first approval", news)
		}
	}()

	rollBack()
	migrate("down")
	migrate("up")
	migrateAll(t, migration)
	a, _ := serve()
	g.identityAdmin, g.owner, g.dev = a, a.signIn(t, "enforcement-legacy").AccessToken, a.signIn(t, "enforcement-legacy-dev").AccessToken
	g.ada, g.bob = a.signIn(t, "enforcement-legacy-ada").AccessToken, a.signIn(t, "enforcement-legacy-bob").AccessToken
	// The decisions stayed. Nothing requires an approval any more, and the other requirement is still there.
	reviews("1 withdrawn: "+both, "1 approved: "+both, "1 approved: "+both, "1 pending: open")
	if got := withoutIDs(t, g.reread(t, g.flow).Transitions[0].Requirements); len(got) != 1 || got[0].Kind != "review_link" {
		t.Errorf("the edge requires %+v, want a review link alone", got)
	}
	g.requireHistoryKinds(t, changed.ID, "updated", "approval_granted", "approval_requested", "created")
	if news := g.arrived(t, g.ada); slices.Contains(news, "approval_invalidated OLD-1") {
		t.Errorf("ada has %q, want nothing that the former code did not know", news)
	}

	// A review from before gates nothing, and does not count for the requirement.
	g.gate(t, needsApproval([]string{reviewStep(1, g.adaID), reviewStep(1, g.bobID)}, "field description"))
	still = g.readItem(t, g.dev, still.ID)
	g.refusesMove(t, g.dev, still, "", "approval missing")
	if old := g.approval(t, g.dev, still.ID, approved.ID).Submission; old.IsRequired || old.UsedAt != nil {
		t.Errorf("the former approval is %+v, want one that gates nothing", old)
	}
	next := g.asks(t, still)
	g.grants(t, still, next.ID, 1)
	g.submit(t, g.dev, still, g.edge, "", 200, "")
}
