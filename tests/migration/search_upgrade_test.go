package migration_test

import (
	"os/exec"
	"strings"
	"testing"
)

// TestWorkspaceSearchUpgrade rebuilds the full-text indexes over existing content.
// The phrase in the page straddles the end of one section of the index.
func TestWorkspaceSearchUpgrade(t *testing.T) {
	const migration = "00050_workspace_search.sql"
	startUpgrade(t, "admin@example.test", adminPassword)
	migrate := olderMigrations(t, migration)
	rollback := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	var s workplace
	var page wikiPage
	var item workItem
	func() {
		addr, _, stop := startServer(t, generousLimits...)
		defer stop()
		a := newRoleAdmin(t, addr)
		s = a.newWorkplace(t, "find-legacy", "BOOK")
		page = s.newPage(t, s.owner, "Brief", inProject(s.project))
		editor := s.openEditor(t, a.base, s.owner, page)
		editor.save(t, paragraph(strings.Repeat("abc ", 2046)+"rencana peluncuran minggu depan"))
		s.awaitFound(t, s.owner, "peluncuran", "Brief")
		editor.socket.Close()
		item = s.newItem(t, s.list.ID, "Original draft", "")
		s.said(t, s.owner, item.ID, "", "Published on Friday")
	}()
	rollback()
	migrate("down")
	migrate("up")
	migrateAll(t, migration)
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	s.identityAdmin, s.owner = a, a.signIn(t, "find-legacy").AccessToken
	if got := s.search(t, s.owner, "rencana peluncuran", 1)[0]; got.ID != page.ID || got.Title != "Brief" || !strings.Contains(got.Snippet, "rencana peluncuran") {
		t.Errorf("upgraded page found as %+v, want the original passage", got)
	}
	if got := s.search(t, s.owner, "published on", 1)[0]; got.ItemID != item.ID || got.Key != "BOOK-1" || got.Snippet != "Published on Friday" {
		t.Errorf("upgraded comment found as %+v, want the publication date on BOOK-1", got)
	}
	s.search(t, s.owner, "Original draft", 1)
}
