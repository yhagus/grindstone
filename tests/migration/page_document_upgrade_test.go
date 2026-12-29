package migration_test

import (
	"os/exec"
	"testing"
)

// TestPageDocumentUpgrade takes a workspace with pages from before they had content through the
// migration, its rollback with something written on them, and the migration again.
func TestPageDocumentUpgrade(t *testing.T) {
	const migration = "00031_page_documents.sql"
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

	var s pageTeam
	func() {
		a, stop := serve()
		defer stop()
		s = a.newPageTeam(t, "document-legacy")
		s.newPage(t, s.owner, "Below", inPage(s.page))
		s.openEditor(t, a.base, s.owner, s.page).save(t, paragraph("lost with the rollback"))
		s.awaitFound(t, s.owner, "rollback", "Plan")
	}()
	requireTables := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"page_documents", "page_updates", "page_clients", "page_texts"} {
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
	s.identityAdmin, s.owner = a, a.signIn(t, "document-legacy").AccessToken
	// The pages are as they were, without content until somebody writes.
	s.requirePageTree(t, s.owner, "WRITE: Plan", "WRITE:   Below")
	s.requireContent(t, s.page, 0, "")
	s.requireFound(t, s.owner, "rollback")
	s.openEditor(t, a.base, s.owner, s.page).save(t, paragraph("written now"))
	s.requireContent(t, s.page, 1, "written now")
	s.awaitFound(t, s.owner, "written", "Plan")
}
