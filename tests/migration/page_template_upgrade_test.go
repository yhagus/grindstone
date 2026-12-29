package migration_test

import (
	"os/exec"
	"testing"

	"grindstone/tests/support"
)

// TestPageTemplateUpgrade takes a workspace with a page from before pages had files through the
// migration, its rollback with files and a template, and the migration again.
func TestPageTemplateUpgrade(t *testing.T) {
	const migration = "00032_page_attachments_and_templates.sql"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	store := startStorage(t)
	migrate := olderMigrations(t, migration)
	rollBack := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	serve := func() (a identityAdmin, stop func() string) {
		t.Helper()
		addr, _, stop := startServer(t, append([]string{"STORAGE_ALLOWED_TYPES=text/plain", "STORAGE_CLEANUP_INTERVAL=1s"}, generousLimits...)...)
		return newRoleAdmin(t, addr), stop
	}

	var s workplace
	var plan wikiPage
	var item workItem
	var lost, kept string
	func() {
		a, stop := serve()
		defer stop()
		s = a.newWorkplace(t, "template-legacy", "OLD")
		plan = s.newPage(t, s.owner, "Plan", inProject(s.project))
		item = s.newItem(t, s.list.ID, "Ship", "")
		kept = state.ObjectKey(t, s.attach(t, s.owner, item.ID, "kept.txt", "kept").ID)
		lost = state.PageObjectKey(t, s.attachToPage(t, s.owner, plan, "lost.txt", "lost").ID)
		s.openEditor(t, a.base, s.owner, plan).save(t, paragraph("Goal"))
		s.newTemplate(t, s.owner, "Requirements", ofPage(plan))
	}()
	requireTables := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"page_attachments", "page_templates", "page_template_attachments"} {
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
	s.identityAdmin, s.owner = a, a.signIn(t, "template-legacy").AccessToken
	// The page and the files of work items are as they were. The file that nothing has any more goes.
	s.requireContent(t, plan, 1, "Goal")
	s.requirePageTemplates(t, s.owner, "")
	awaitGone(t, store, lost)
	s.requireAttached(t, s.owner, item.ID, "kept.txt")
	requireBytes(t, store, kept, "kept")
	file := s.attachToPage(t, s.owner, plan, "now.txt", "now")
	s.requirePageFile(t, s.owner, plan, file.ID, "now")
	s.requireContent(t, s.newPage(t, s.owner, "Copy", inProject(s.project)+fromTemplate(s.newTemplate(t, s.owner, "Again", ofPage(plan)))), 1, "Goal")
	support.Poll(t, reclaimLimit, "the record of the lost file", func() bool { return len(state.StoredFiles(t, s.w.ID)) == 2 })
}
