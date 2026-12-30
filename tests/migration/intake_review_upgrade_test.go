package migration_test

import (
	"os/exec"
	"slices"
	"testing"
)

// TestIntakeReviewUpgrade takes requests from before their review through the migration, its rollback with a
// review in use, and the migration again.
func TestIntakeReviewUpgrade(t *testing.T) {
	const migration = "00046_intake_triage.sql"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	startStorage(t)
	migrate := olderMigrations(t, migration)
	rollBack := migrateAll(t, migration)
	seed := func() {
		t.Helper()
		if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
			t.Fatalf("seed: %v\n%s", err, out)
		}
	}
	seed()
	serve := func() (a identityAdmin, stop func() string) {
		t.Helper()
		addr, _, stop := startServer(t, generousLimits...)
		return newRoleAdmin(t, addr), stop
	}
	requireTables := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"triage_statuses", "intake_request_messages", "intake_request_events"} {
			if got := state.HasTable(t, table); got != migrated {
				t.Errorf("%s the table %s exists = %t, want %t", when, table, got, migrated)
			}
		}
	}
	requireHeld := func(when, role, id string, want bool) {
		t.Helper()
		if got := slices.Contains(state.RolePermissions(t, id), "intake.triage"); got != want {
			t.Errorf("%s %s holds intake.triage = %t, want %t", when, role, got, want)
		}
	}

	var s intakeTeam
	var reviewed, untouched, waiting intakeRequest
	custom, roles := "", map[string]string{}
	func() {
		a, stop := serve()
		defer stop()
		s = a.newIntakeTeam(t, "review-legacy", "OLD")
		reviewed, untouched = s.asked(t, "Reviewed"), s.asked(t, "Untouched")
		files := s.newForm(t, "Files", "optional")
		waiting, _ = s.sendRequest(t, s.asker, files, "Waiting", `"withAttachments":true`, 201, "")
		q, _ := s.triage(t, s.owner, reviewed, "needs_information", `"message":"Which?"`, 200, "")
		s.reply(t, s.asker, q.ID, "This", 201, "")
		accepted, _, _ := s.accept(t, s.owner, s.readRequest(t, s.owner, q.ID, 200, ""), "", 200, "")
		s.triage(t, s.owner, untouched, "duplicate", `"duplicateItemId":"`+accepted.WorkItem.ID+`"`, 200, "")
		s.settle(t)
		custom = s.role(t, "Reviewer", all("intake.view", "intake.triage")...).ID
		for name, r := range s.roles(t) {
			roles[name] = r.ID
		}
	}()

	rollBack()
	migrate("down")
	requireTables("after the rollback", false)
	requireHeld("after the rollback", "Owner", roles["Owner"], false)
	requireHeld("after the rollback", "Reviewer", custom, false)
	migrate("up")
	requireTables("after the second upgrade", true)
	migrateAll(t, migration)
	for name, want := range map[string]bool{"Owner": true, "Admin": true, "Member": false, "Guest": false} {
		requireHeld("after the second upgrade", name, roles[name], want)
	}
	requireHeld("after the second upgrade", "Reviewer", custom, false)

	a, _ := serve()
	s.identityAdmin, s.owner, s.asker = a, a.signIn(t, "review-legacy").AccessToken, a.signIn(t, "review-legacy-asker").AccessToken
	// A workspace from before has the statuses without a seed, and a seed keeps what its members renamed.
	s.requireTriageStatuses(t, seededTriage...)
	s.restyle(t, s.owner, s.triageStatuses(t, s.owner)[0], `"name":"New"`, 200, "")
	seed()
	s.requireTriageStatuses(t, append([]string{"submitted New #0091ff"}, seededTriage[1:]...)...)
	// Its requests wait for a review.
	for _, id := range []string{reviewed.ID, untouched.ID} {
		if q := s.readRequest(t, s.owner, id, 200, ""); q.Status.Kind != "submitted" || q.Status.Name != "New" || !q.UpdatedAt.Equal(*q.SubmittedAt) || q.WorkItem != nil || q.DuplicateOf != nil {
			t.Errorf("the older request is %+v, want it Submitted", q)
		}
		s.requireReviewed(t, s.owner, id)
	}
	if q := s.readRequest(t, s.asker, waiting.ID, 200, ""); q.SubmittedAt != nil || q.Status.Kind != "submitted" {
		t.Errorf("the unsubmitted request is %+v, want it to wait", q)
	}
	if accepted, created, _ := s.accept(t, s.owner, s.readRequest(t, s.owner, untouched.ID, 200, ""), "", 200, ""); !created || accepted.WorkItem.Key != "OLD-2" {
		t.Errorf("accepted as %+v, want OLD-2", accepted.WorkItem)
	}
}
