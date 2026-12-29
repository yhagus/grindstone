package migration_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Deln0r/ygo"

	"grindstone/tests/support"
)

// testLatePageEdits writes into blocks that a restoration has replaced, without knowing of it: at the same
// moment, which here means before the client reads what the server sent, and offline.
func testLatePageEdits(t *testing.T, a identityAdmin) {
	t.Run("of several people", func(t *testing.T) { testGatheredLateEdits(t, a) })
	t.Run("after several restorations and a restart", func(t *testing.T) { testLateEditsAfterRestart(t, a) })
	t.Run("retention", func(t *testing.T) { testLateEditRetention(t, a) })
	t.Run("deletions by people", func(t *testing.T) { testEditsInDeletedBlocks(t, a) })
	t.Run("refused edits", func(t *testing.T) { testRefusedLateEdits(t, a) })
	t.Run("a smaller limit", func(t *testing.T) { testLateEditsOfLargePage(t, a) })
	t.Run("other replacements", func(t *testing.T) { testLateEditsAfterOtherWrites(t, a) })
}

// planPage has a page with the version "Plan A\nShared" and the present text "Plan A or B\nShared", which
// takes 3 revisions. Restoring that version replaces the first block and leaves the second alone.
func (a identityAdmin) planPage(t *testing.T, name string) (s pageTeam, ada *editor, planA pageVersion) {
	t.Helper()
	s = a.newPageTeam(t, name)
	ada = s.openEditor(t, a.base, s.owner, s.page)
	ada.save(t, paragraph("Plan A"))
	ada.save(t, paragraph("Shared"))
	planA = s.nameVersion(t, s.owner, s.page, "A", 201, "")
	ada.save(t, typed(0, 6, " or B"))
	return s, ada, planA
}

// returnTo connects again for somebody who was offline. Like the web application, the client sends what it wrote
// before it takes in anything: its document forgets what is in a block that is gone.
func (s team) returnTo(t *testing.T, base, token string, p wikiPage, e *editor) *editor {
	t.Helper()
	back := s.connectPage(t, base, token, p, e.doc)
	back.answer(t)
	back.requireAnswer(t, "stored")
	back.synchronize(t)
	return back
}

func testGatheredLateEdits(t *testing.T, a identityAdmin) {
	s, ada, planA := a.planPage(t, "late-edits")
	replicaAddr, _, _ := startServer(t, append([]string{"PAGE_VERSION_INTERVAL=1h"}, generousLimits...)...)
	replica := "http://" + replicaAddr
	bo := s.openEditor(t, replica, s.member, s.page)
	bo.socket.Close()
	changed(t, bo.doc, typed(0, 11, " by Bo"))
	changed(t, bo.doc, typed(1, 6, " too"))
	s.restoreVersion(t, s.owner, s.page, planA.ID, "", 200, "")
	history := []string{
		`restored "" 4 by late-edits: ` + "Plan A\nShared",
		`automatic "" 3 by late-edits: ` + "Plan A or B\nShared",
		`named "A" 2 by late-edits: ` + "Plan A\nShared",
	}
	s.requireVersions(t, s.page, history...)

	// One letter after the other, and one of them in the block that stays.
	viewer := watch(t, replica, s.member, s.w.ID)
	ada.change(t, typed(0, 0, "M"))
	ada.change(t, typed(1, 0, "!"))
	ada.change(t, typed(0, 1, "y"))
	ada.change(t, typed(0, 2, " "))
	for range 4 {
		ada.requireAnswer(t, "stored")
	}
	viewer.expectPages(t, s.team, []wikiPage{s.page}, nil)
	s.requireContent(t, s.page, 8, "Plan A\n!Shared")
	ada.awaitText(t, "Plan A\n!Shared")
	first := s.requireVersions(t, s.page, append([]string{`recovered "" 8 by late-edits: ` + "My Plan A or B\n!Shared"}, history...)...)[0]
	if first.ExpiresAt == nil || time.Until(*first.ExpiresAt).Round(24*time.Hour) != 90*24*time.Hour || first.RestoredFrom != nil {
		t.Errorf("the recovered version is %+v, want one that expires in 90 days", first)
	}

	bo = s.returnTo(t, replica, s.member, s.page, bo)
	bo.awaitText(t, "Plan A\n!Shared too")
	s.requireContent(t, s.page, 9, "Plan A\n!Shared too")
	second := s.requireVersions(t, s.page, append([]string{`recovered "" 9 by late-edits and late-edits-bo: ` + "My Plan A or B by Bo\n!Shared too"}, history...)...)[0]
	if second.ID != first.ID {
		t.Errorf("the edits of Bo are in the version %s, want them with those of Ada in %s", second.ID, first.ID)
	}

	// Who knows of the restoration writes on the page alone.
	bo.save(t, typed(0, 6, "!"))
	s.requireContent(t, s.page, 10, "Plan A!\n!Shared too")
	if got := s.versions(t, s.page, ""); got.Total != 4 || got.Items[0].Revision != 9 {
		t.Errorf("the page has %+v, want the 4 versions from before", got)
	}
	// The next version of the page follows the restored one, and the recovered one is like any other.
	s.nameVersion(t, s.owner, s.page, "Now", 201, "")
	got := s.restoreVersion(t, s.member, s.page, second.ID, "", 200, "")
	if got.RestoredFrom == nil || got.RestoredFrom.ID != second.ID {
		t.Errorf("the restoration answers %+v, want one of the recovered version", got)
	}
	s.requireContent(t, s.page, 11, "My Plan A or B by Bo\n!Shared too")
	bo.awaitText(t, "My Plan A or B by Bo\n!Shared too")
}

func testLateEditsAfterRestart(t *testing.T, a identityAdmin) {
	s, ada, planA := a.planPage(t, "late-restart")
	addr, _, server, _ := startProcess(t, "", append([]string{"PAGE_VERSION_INTERVAL=1h", "PAGE_COMPACT_AFTER=5"}, generousLimits...)...)
	bo, early := s.openEditor(t, a.base, s.member, s.page), s.openEditor(t, a.base, s.owner, s.page)
	bo.socket.Close()
	early.socket.Close()
	changed(t, bo.doc, typed(0, 11, " by Bo"))
	changed(t, early.doc, typed(0, 0, "Early "))
	s.restoreVersion(t, s.owner, s.page, planA.ID, "", 200, "")
	between := s.openEditor(t, a.base, s.member, s.page)
	between.socket.Close()
	changed(t, between.doc, typed(0, 6, " in between"))
	ada.awaitText(t, "Plan A\nShared")
	ada.save(t, typed(0, 0, "Now "))
	s.nameVersion(t, s.owner, s.page, "Now", 201, "")
	ada = s.openEditor(t, "http://"+addr, s.owner, s.page)
	s.restoreVersion(t, s.owner, s.page, s.versions(t, s.page, "").Items[2].ID, "", 200, "")
	ada.awaitText(t, "Plan A or B\nShared")
	for range 5 {
		ada.save(t, typed(1, 0, "x"))
	}
	// The snapshot then holds both restorations, which made the revisions 4 and 6.
	support.Poll(t, liveLimit, "a compaction", func() bool { return a.state.PageUpdates(t, s.page.ID) < 5 })
	if err := server.Signal(os.Kill); err != nil {
		t.Fatal(err)
	}
	addr, _, _ = startServer(t, append([]string{"PAGE_VERSION_INTERVAL=1h"}, generousLimits...)...)
	base := "http://" + addr
	history := []string{
		`restored "" 6 by late-restart: ` + "Plan A or B\nShared",
		`named "Now" 5 by late-restart: ` + "Now Plan A\nShared",
		`restored "" 4 by late-restart: ` + "Plan A\nShared",
		`automatic "" 3 by late-restart: ` + "Plan A or B\nShared",
		`named "A" 2 by late-restart: ` + "Plan A\nShared",
	}
	// Each edit finds the text in which it was written.
	s.returnTo(t, base, s.member, s.page, bo).awaitText(t, "Plan A or B\nxxxxxShared")
	s.returnTo(t, base, s.member, s.page, between).awaitText(t, "Plan A or B\nxxxxxShared")
	ofBetween, ofBo := `recovered "" 13 by late-restart-bo: `+"Now Plan A in between\nShared", ` 12 by late-restart-bo: `+"Plan A or B by Bo\nShared"
	recovered := s.requireVersions(t, s.page, append([]string{ofBetween, `recovered ""` + ofBo}, history...)...)

	// A version that somebody chose stays as it is. What comes later gets another one.
	apiHTTP(t, s.base, "PATCH", s.path(versionPath(s.page, "/"+recovered[1].ID)), `{"name":"Keep"}`, s.owner, 200, "")
	s.returnTo(t, base, s.owner, s.page, early)
	s.requireVersions(t, s.page, append([]string{`recovered "" 14 by late-restart: ` + "Early Plan A or B by Bo\nShared", ofBetween, `recovered "Keep"` + ofBo}, history...)...)
	s.requireContent(t, s.page, 14, "Plan A or B\nxxxxxShared")
}

func testLateEditRetention(t *testing.T, a identityAdmin) {
	s, ada, planA := a.planPage(t, "late-retention")
	var offline []*editor
	for range 2 {
		bo := s.openEditor(t, a.base, s.member, s.page)
		bo.socket.Close()
		offline = append(offline, bo)
	}
	changed(t, offline[0].doc, typed(0, 11, " in time"))
	changed(t, offline[1].doc, typed(0, 11, " after months"))
	s.restoreVersion(t, s.owner, s.page, planA.ID, "", 200, "")
	ada.save(t, typed(0, 0, "My "))
	history := []string{
		`restored "" 4 by late-retention: ` + "Plan A\nShared",
		`automatic "" 3 by late-retention: ` + "Plan A or B\nShared",
		`named "A" 2 by late-retention: ` + "Plan A\nShared",
	}
	expired := s.requireVersions(t, s.page, append([]string{`recovered "" 5 by late-retention: ` + "My Plan A or B\nShared"}, history...)...)[0]
	a.state.BackdatePageVersion(t, expired.ID, 91*24*time.Hour)
	startServer(t, append([]string{"PAGE_VERSION_INTERVAL=1s"}, generousLimits...)...)
	support.Poll(t, liveLimit, "the cleanup", func() bool { return s.versions(t, s.page, "").Total < 4 })
	s.requireVersions(t, s.page, history...)

	// The replacement is younger, so what it took away can still come back.
	s.returnTo(t, a.base, s.member, s.page, offline[0])
	want := append([]string{`recovered "" 6 by late-retention-bo: ` + "My Plan A or B in time\nShared"}, history...)
	s.requireVersions(t, s.page, want...)

	// After the retention there is nothing left to compare with, and the edit is stored like any other.
	a.state.BackdatePageReplacements(t, s.page.ID, 91*24*time.Hour)
	support.Poll(t, liveLimit, "the cleanup of the replacement", func() bool { return a.state.PageReplacements(t, s.page.ID) == 0 })
	s.returnTo(t, a.base, s.member, s.page, offline[1])
	s.requireContent(t, s.page, 7, "Plan A\nShared")
	s.requireVersions(t, s.page, want...)
}

// testEditsInDeletedBlocks has a restoration on the page, but people deleted the blocks: one that the
// restoration kept, and one that was gone before.
func testEditsInDeletedBlocks(t *testing.T, a identityAdmin) {
	s, ada, planA := a.planPage(t, "late-deletion")
	ada.save(t, paragraph("Gone before"))
	bo := s.openEditor(t, a.base, s.member, s.page)
	bo.socket.Close()
	changed(t, bo.doc, typed(1, 6, " by Bo"))
	changed(t, bo.doc, typed(2, 0, "Not "))
	without := func(block uint64) func(*ygo.TransactionMut, *ygo.XmlFragment) {
		return func(txn *ygo.TransactionMut, f *ygo.XmlFragment) { f.Delete(txn, block, 1) }
	}
	ada.save(t, without(2))
	s.restoreVersion(t, s.owner, s.page, planA.ID, "", 200, "")
	ada.awaitText(t, "Plan A\nShared")
	ada.save(t, without(1))
	bo = s.returnTo(t, a.base, s.member, s.page, bo)
	bo.awaitText(t, "Plan A")
	// Somebody who types and deletes at once lost nothing either.
	bo.save(t, func(txn *ygo.TransactionMut, f *ygo.XmlFragment) {
		typed(0, 0, "typo")(txn, f)
		erased(0, 0, 4)(txn, f)
	})
	s.requireContent(t, s.page, 9, "Plan A")
	s.requireVersions(t, s.page,
		`restored "" 6 by late-deletion: `+"Plan A\nShared",
		`automatic "" 5 by late-deletion: `+"Plan A or B\nShared",
		`named "A" 2 by late-deletion: `+"Plan A\nShared")
}

func testRefusedLateEdits(t *testing.T, a identityAdmin) {
	s, ada, planA := a.planPage(t, "late-refused")
	bo := s.openEditor(t, a.base, s.member, s.page)
	bo.socket.Close()
	late := changed(t, bo.doc, typed(0, 0, "Bo: "))
	s.restoreVersion(t, s.owner, s.page, planA.ID, "", 200, "")
	requireUnchanged := func() {
		t.Helper()
		s.requireContent(t, s.page, 4, "Plan A\nShared")
		s.requireVersions(t, s.page,
			`restored "" 4 by late-refused: `+"Plan A\nShared",
			`automatic "" 3 by late-refused: `+"Plan A or B\nShared",
			`named "A" 2 by late-refused: `+"Plan A\nShared")
	}
	// The page would show nothing of this, but the version would.
	ada.change(t, func(txn *ygo.TransactionMut, f *ygo.XmlFragment) {
		f.Get(0).(*ygo.XmlElement).InsertXmlElement(txn, 0, "unknown")
	})
	ada.requireAnswer(t, "INVALID_CONTENT")
	requireUnchanged()
	s.share(t, s.owner, s.page, "restricted", []string{selecting(s.memberID)}, 200, "")
	bo = s.connectPage(t, a.base, s.member, s.page, bo.doc)
	bo.awaitScope(t, "readonly")
	bo.sendUpdate(t, late)
	bo.requireAnswer(t, "READ_ONLY")
	requireUnchanged()
}

func testLateEditsOfLargePage(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "late-large")
	empty := s.nameVersion(t, s.owner, s.page, "Empty", 201, "")
	s.openEditor(t, a.base, s.owner, s.page).save(t, paragraph(strings.Repeat("a", 20000)))
	addr, _, _ := startServer(t, append([]string{"PAGE_MAX_SIZE_KB=16", "PAGE_VERSION_INTERVAL=1h"}, generousLimits...)...)
	small := "http://" + addr
	ada, bo := s.openEditor(t, small, s.owner, s.page), s.openEditor(t, small, s.member, s.page)
	bo.socket.Close()
	changed(t, bo.doc, typed(0, 0, strings.Repeat("b", 17000)))
	s.restoreVersion(t, s.owner, s.page, empty.ID, "", 200, "")
	ada.save(t, typed(0, 0, "late "))
	recovered := s.versions(t, s.page, "").Items[0]
	require := func() {
		t.Helper()
		if got := s.versionText(t, s.page, recovered.ID); recovered.Kind != "recovered" || got != "late "+strings.Repeat("a", 20000) {
			t.Errorf("the version %+v has a text of %d characters, want the 20005 with the late ones first", recovered, len(got))
		}
		s.requireContent(t, s.page, 3, "")
	}
	require()
	// It is larger than the page may be, so people can only read it.
	apiHTTP(t, small, "POST", s.path(versionPath(s.page, "/"+recovered.ID+"/restore")), "", s.owner, 409, "PAGE_VERSION_UNUSABLE")
	// The late edits themselves have the limit of a page.
	bo = s.connectPage(t, small, s.member, s.page, bo.doc)
	bo.answer(t)
	bo.requireAnswer(t, "PAGE_TOO_LARGE")
	require()
}

func testLateEditsAfterOtherWrites(t *testing.T, a identityAdmin) {
	s, ada, _ := a.planPage(t, "late-write")
	addr, _, _ := startTaggedServer(t, "resourcefixture", append([]string{"PAGE_VERSION_INTERVAL=1h"}, generousLimits...)...)
	apiHTTP(t, "http://"+addr, "PUT", "fixture/"+s.path("pages/"+s.page.ID+"/content"), `{"content":{"type":"doc","content":[{"type":"paragraph"}]}}`, s.owner, 200, "")
	ada.save(t, typed(0, 0, "My "))
	s.requireContent(t, s.page, 5, "")
	s.requireVersions(t, s.page, `recovered "" 5 by late-write: `+"My Plan A or B\nShared", `named "A" 2 by late-write: `+"Plan A\nShared")
}
