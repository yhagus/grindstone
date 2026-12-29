package migration_test

import (
	"os/exec"
	"slices"
	"testing"

	"github.com/Deln0r/ygo"

	"grindstone/tests/support"
)

// TestPageDiscussionUpgrade takes the discussions, notifications and reminders of work items, and a page
// from before there were any on pages, through the migration, its rollback with a discussed page, and
// the migration again.
func TestPageDiscussionUpgrade(t *testing.T) {
	const migration = "00034_page_discussions.sql"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	migrate := olderMigrations(t, migration)
	rollBack := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	serve := func() (a identityAdmin, stop func() string) {
		t.Helper()
		addr, _, stop := startServer(t, append([]string{"PAGE_UPKEEP_INTERVAL=1s"}, generousLimits...)...)
		return newRoleAdmin(t, addr), stop
	}
	upkeep := func(s discussedPage, query string) {
		t.Helper()
		support.Poll(t, liveLimit, "the upkeep", func() bool { return slices.Equal(s.find(t, s.owner, query), []string{"Plan"}) })
		s.settle(t)
	}

	var s discussedPage
	var item, planned workItem
	var root comment
	var ada string
	const remindedOf = `"Ask" at 2031-05-01T00:00 UTC about a comment OLD-1 Ship "When @wiki-legacy-ada"`
	func() {
		a, stop := serve()
		defer stop()
		s = a.newDiscussedPage(t, "wiki-legacy", "OLD")
		var token string
		ada, token = s.member(t, "wiki-legacy-ada", s.roles(t)["Member"])
		item = s.newItem(t, s.list.ID, "Ship", "")
		root = s.said(t, s.owner, item.ID, "", "When [@Ada](mention:"+ada+")")
		s.said(t, token, item.ID, root.ID, "Monday")
		// The workers deliver in any order what waits at the same time.
		s.settle(t)
		s.charge(t, s.owner, item.ID, root.ID, ada, 200, "")
		planned, _ = s.convert(t, s.owner, item.ID, root.ID, firstKey, s.list.ID, `"description":""`, 201, "")
		s.remind(t, token, at("2031-05-01T00:00", "UTC")+`,"note":"Ask",`+about(item.ID, root.ID), 201, "")

		editor := s.openEditor(t, a.base, s.owner, s.page)
		editor.save(t, paragraph("Lost with the rollback"))
		editor.save(t, nodes(t, mentioning(ada)))
		s.remark(t, s.owner, editor.selection(t, spot{0, 0}, spot{0, 4}), "gone [@Ada](mention:"+ada+")", 201, "")
		s.remind(t, token, at("2031-05-02T00:00", "UTC")+`,"note":"Read","source":{"pageId":"`+s.page.ID+`"}`, 201, "")
		upkeep(s, "Lost%20with")
	}()
	rollBack()
	migrate("down")
	if state.HasTable(t, "page_passages") {
		t.Error("the rollback left the passages")
	}
	migrate("up")
	migrateAll(t, migration)

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "wiki-legacy").AccessToken
	token := a.signIn(t, "wiki-legacy-ada").AccessToken
	s.requireThreads(t, s.owner, item.ID, "When [@Ada](mention:"+ada+") [Monday]")
	s.requireFollowUp(t, token, item.ID, root.ID, "wiki-legacy-ada OLD-2 Planned +assign +complete +convert")
	if got := s.source(t, token, planned.ID); got == nil || got.ID != root.ID || got.ItemKey != "OLD-1" {
		t.Errorf("the source is %+v, want the comment", got)
	}
	s.requireInbox(t, token, "all", `assigned_comment by wiki-legacy on OLD-1: comment_assigned "When @wiki-legacy-ada" | mention by wiki-legacy on OLD-1: commented "When @wiki-legacy-ada"`)
	s.requireReminders(t, token, remindedOf, `"Read" at 2031-05-02T00:00 UTC`)

	// The page has no discussion, and its owner follows it. Who was mentioned before hears of new mentions only.
	s.requireThreads(t, s.owner, onPage(s.page))
	if !s.followsPage(t, s.owner) || s.followsPage(t, token) {
		t.Error("want only the owner to follow the page")
	}
	editor := s.openEditor(t, a.base, s.owner, s.page)
	editor.save(t, typed(0, 0, "Not "))
	upkeep(s, "Not%20Lost")
	s.requireInbox(t, token, "mentions", `mention by wiki-legacy on OLD-1: commented "When @wiki-legacy-ada"`)
	editor.save(t, func(txn *ygo.TransactionMut, f *ygo.XmlFragment) {
		nodes(t, mentioning(ada)+","+words("again"))(txn, f)
	})
	upkeep(s, "again")
	s.requireInbox(t, token, "mentions", `mention by wiki-legacy on the page Plan "Not Lost with the rollback @… @… again"`, `mention by wiki-legacy on OLD-1: commented "When @wiki-legacy-ada"`)
	s.said(t, token, onPage(s.page), "", "Here now")
	s.requireThreads(t, s.owner, onPage(s.page), "Here now")
}
