package migration_test

import (
	"os/exec"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// TestFormPublicationUpgrade takes a workspace with requests, one of a deleted account, from before forms could be public through the
// migration, its rollback with a published form and anonymous requests, and the migration again.
func TestFormPublicationUpgrade(t *testing.T) {
	const migration = "00048_form_publications.sql"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	migrate := olderMigrations(t, migration)
	rollBack := migrateAll(t, migration)
	startStorage(t)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	serve := func() (a identityAdmin, stop func() string) {
		t.Helper()
		addr, _, stop := startServer(t, generousLimits...)
		return newRoleAdmin(t, addr), stop
	}

	var s workplace
	var view itemTab
	var f intakeForm
	var viewLink, link string
	key, draftKey, roles := uuid.NewString(), uuid.NewString(), map[string]string{}
	func() {
		a, stop := serve()
		defer stop()
		s = a.newWorkplace(t, "form-legacy", "FORMER")
		a.allowPublic(t, true, 0)
		view = s.newTab(t, s.owner, "View", `"projectId":"`+s.project.ID+`","visibility":"shared"`)
		viewLink = s.publishTab(t, s.owner, view, 200, "")
		f = s.newForm(t, "Report", "optional")
		id, leaver := s.member(t, "form-legacy-leaver", s.roles(t)["Member"])
		s.sendRequest(t, leaver, f, "Orphan", "", 201, "")
		apiHTTP(t, a.base, "DELETE", "users/"+id, "", a.token, 204, "")
		link = s.publishForm(t, s.owner, f, 200, "")
		s.withdrawForm(t, s.owner, f, 200, "")
		link = s.publishForm(t, s.owner, f, 200, "")
		sendPublicForm(t, a.base, link, key, "Anonymous", "", 200, "")
		sendPublicForm(t, a.base, link, draftKey, "Draft", `"withAttachments":true`, 200, "")
		s.role(t, "Publisher", all("intake.view", "intake.publish")...)
		// A preset that lost the permission it is recognized by was customized.
		s.edit(t, s.owner, s.roles(t)["Admin"], `"grants":[{"permission":"page.view","condition":"ALL"}]`, 200, "")
		for name, r := range s.roles(t) {
			roles[name] = r.ID
		}
	}()

	requireHolders := func(when string, publishers ...string) {
		t.Helper()
		for name, id := range roles {
			if got, want := slices.Contains(state.RolePermissions(t, id), "intake.publish"), slices.Contains(publishers, name); got != want {
				t.Errorf("%s %s holds intake.publish = %t, want %t", when, name, got, want)
			}
		}
	}
	rollBack()
	migrate("down")
	requireHolders("after the rollback")
	migrate("up")
	requireHolders("after the second upgrade", "Owner")
	migrateAll(t, migration)

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "form-legacy").AccessToken
	// The view stays public, and no form is.
	a.allowPublic(t, true, 1)
	readPublicView(t, a.base, viewLink)
	requireNoForm(t, a.base, link)
	s.requireFormPublication(t, s.owner, f, "sharing may-publish")
	s.requireFormPublications(t, s.owner, f)
	// The requests stay, and the rollback forgot which was anonymous.
	s.requireQueue(t, s.owner, "", 2, "Anonymous through Report to List", "Orphan through Report to List")
	if s.queued(t, "Orphan").IsAnonymous || s.queued(t, "Anonymous").IsAnonymous {
		t.Error("a request from before the upgrade is anonymous")
	}
	sendPublicForm(t, a.base, s.publishForm(t, s.owner, f, 200, ""), key, "Again", "", 200, "")
	s.requireQueue(t, s.owner, "", 3, "Again through Report to List", "Anonymous through Report to List", "Orphan through Report to List")
}
