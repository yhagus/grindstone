package migration_test

import (
	"os/exec"
	"testing"
)

// TestPublicationScopeUpgrade takes what members published before the place of a page was recorded through the migration.
func TestPublicationScopeUpgrade(t *testing.T) {
	const migration = "00049_publication_scopes.sql"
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
	var inside wikiPage
	var openLink, insideLink string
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
	}()
	rollBack()
	migrate("down")
	migrate("up")
	migrateAll(t, migration)

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "scope-legacy").AccessToken
	readPublic(t, a.base, openLink)
	// Nothing tells whether the folder was restricted when somebody published the page.
	requireClosed(t, a.base, insideLink)
	readPublic(t, a.base, s.publish(t, s.owner, inside, 200, ""))
}
