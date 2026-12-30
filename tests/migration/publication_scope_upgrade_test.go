package migration_test

import (
	"os/exec"
	"testing"
)

// TestPublicationScopeUpgrade takes what members published before the place of a page was recorded through the migration.
func TestPublicationScopeUpgrade(t *testing.T) {
	const migration = "00049_publication_scopes.sql"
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
	var inside wikiPage
	var report, plain intakeForm
	var impact itemTab
	var openLink, insideLink, reportLink, plainLink, impactLink, itemsLink string
	func() {
		a, stop := serve()
		defer stop()
		s = a.newWorkplace(t, "scope-legacy", "FORMER")
		a.allowPublic(t, true, 0)
		vault, _ := s.restrict(t, s.owner, s.folder(t, s.project, "Vault", ""), true, 200, "")
		inside = s.newPage(t, s.owner, "Inside", inFolder(vault))
		openLink = s.publish(t, s.owner, s.newPage(t, s.owner, "Open", inProject(s.project)), 200, "")
		insideLink = s.publish(t, s.owner, inside, 200, "")
		readPublic(t, a.base, insideLink)
		severity := s.field(t, "severity", "Severity", "select", `{"options":[{"name":"High","color":"#ff0000"}]}`)
		s.enable(t, "projects/"+s.project.ID, activation(severity, true, false, ""))
		report, plain = s.newForm(t, "Report", "none", `{"fieldId":"`+severity.ID+`","label":"How bad"}`), s.newForm(t, "Plain", "none", `{"type":"text","label":"What"}`)
		reportLink, plainLink = s.publishForm(t, s.owner, report, 200, ""), s.publishForm(t, s.owner, plain, 200, "")
		in := `"projectId":"` + s.project.ID + `","visibility":"shared"`
		impact = s.newTab(t, s.owner, "Impact", in+`,"definition":{"properties":["status","severity"]}`)
		impactLink, itemsLink = s.publishTab(t, s.owner, impact, 200, ""), s.publishTab(t, s.owner, s.newTab(t, s.owner, "Items", in), 200, "")
	}()
	rollBack()
	migrate("down")
	state.ForgetFormFields(t)
	migrate("up")
	migrateAll(t, migration)

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "scope-legacy").AccessToken
	readPublic(t, a.base, openLink)
	// Nothing tells whether the folder was restricted when somebody published the page.
	requireClosed(t, a.base, insideLink)
	readPublic(t, a.base, s.publish(t, s.owner, inside, 200, ""))
	// Neither does anything tell what the custom field said then.
	readPublicForm(t, a.base, plainLink)
	requireNoForm(t, a.base, reportLink)
	readPublicForm(t, a.base, s.publishForm(t, s.owner, report, 200, ""))
	readPublicView(t, a.base, itemsLink)
	requireNoView(t, a.base, impactLink)
	readPublicView(t, a.base, s.publishTab(t, s.owner, impact, 200, ""))
}
