package migration_test

import (
	"os/exec"
	"slices"
	"testing"
)

// TestApprovalUpgrade takes a workspace with choices and an inbox from before approvals through the
// migration, its rollback with a review and the migration again.
func TestApprovalUpgrade(t *testing.T) {
	const migration = "00033_approvals.sql"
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
	var item workItem
	var edge transition
	var ada string
	// roles are IDs by name, and Untouched is the Admin of another workspace.
	roles := map[string]string{}
	func() {
		a, stop := serve()
		defer stop()
		s = a.newWorkplace(t, "approval-legacy", "OLD")
		var token string
		ada, token = s.member(t, "approval-legacy-ada", s.roles(t)["Member"])
		_, edge = s.draw(t, s.flow, "Pending", "Done")
		item = s.newItem(t, s.list.ID, "Ship", assignment("", ada))
		s.settings(t, token, `{"events":[`+chosen("mentions", "false", "off", "off")+`,`+chosen("approvals", "true", "daily", "off")+`]}`)
		r, _ := s.requestApproval(t, s.owner, item.ID, requesting(edge, reviewStep(1, ada)), 201, "")
		s.settle(t)
		s.requireArrived(t, token, "approval_requested OLD-1", "assigned_item OLD-1")
		s.decide(t, token, item.ID, r.ID, decision(1, 0, "No"), 201, "")
		s.role(t, "Requester", all("folder.view", "work_item.view", "approval.request")...)
		// A preset that lost work_item.create was customized.
		s.edit(t, s.owner, s.roles(t)["Admin"], `"grants":[{"permission":"membership.invite","condition":"ALL"}]`, 200, "")
		for name, r := range s.roles(t) {
			roles[name] = r.ID
		}
		roles["Untouched"] = a.newTeam(t, "approval-legacy-other").roles(t)["Admin"].ID
	}()

	requireTables := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"approval_requests", "approval_submissions", "approval_decisions"} {
			if got := state.HasTable(t, table); got != migrated {
				t.Errorf("%s the table %s exists = %t, want %t", when, table, got, migrated)
			}
		}
	}
	rollBack()
	migrate("down")
	requireTables("after the rollback", false)
	for name, id := range roles {
		if held := state.RolePermissions(t, id); len(held) == 0 || slices.Contains(held, "approval.request") {
			t.Errorf("after the rollback %s holds %q, want no right to request approvals", name, held)
		}
	}
	migrate("up")
	requireTables("after the second upgrade", true)
	migrateAll(t, migration)
	for name, want := range map[string]bool{"Owner": true, "Untouched": true, "Member": true, "Admin": false, "Guest": false, "Requester": false} {
		if held := state.RolePermissions(t, roles[name]); slices.Contains(held, "approval.request") != want {
			t.Errorf("%s holds %q, want approval.request = %t", name, held, want)
		}
	}

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "approval-legacy").AccessToken
	token := a.signIn(t, "approval-legacy-ada").AccessToken
	// The rest of the inbox, the history and the choices stayed.
	s.requireArrived(t, token, "assigned_item OLD-1")
	s.requireHistoryKinds(t, item.ID, "created")
	b, _ := apiHTTP(t, s.base, "GET", s.path("notification-settings"), "", token, 200, "")
	events := decoded[struct {
		Events []struct {
			Event string
			Inbox bool
			Email string
		}
	}](t, b).Events
	if len(events) != 7 || events[1].Event != "mentions" || events[1].Inbox || events[5].Event != "approvals" || !events[5].Inbox || events[5].Email != "off" {
		t.Errorf("the choices are %s, want mentions muted and the default for approvals", b)
	}
	r, _ := s.requestApproval(t, s.owner, item.ID, requesting(edge, reviewStep(1, ada)), 201, "")
	s.settle(t)
	s.requireArrived(t, token, "approval_requested OLD-1", "assigned_item OLD-1")
	s.decide(t, token, item.ID, r.ID, decision(1, 0, ""), 201, "")
	s.requireReview(t, item.ID, r.ID, "1 approved: approved (approval-legacy-ada approved)")
}
