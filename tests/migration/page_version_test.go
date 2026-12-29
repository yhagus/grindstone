package migration_test

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

type pageVersion struct {
	ID           string
	Revision     int
	Kind, Name   string
	Authors      []struct{ ID, Name string }
	CreatedAt    time.Time
	ExpiresAt    *time.Time
	RestoredFrom *struct {
		ID        string
		CreatedAt time.Time
	}
}

type pageVersions struct {
	Items              []pageVersion
	Total, Page, Limit int
}

// testPageVersions keeps, compares and restores states of pages on a server of its own, which makes no automatic
// version while the tests run. Those that need one start another server.
func testPageVersions(t *testing.T) {
	startStorage(t)
	addr, _, _ := startServer(t, append([]string{"PAGE_VERSION_INTERVAL=1h", "PAGE_COMPACT_AFTER=5", "PAGE_UPKEEP_INTERVAL=1s"}, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	t.Run("restore", func(t *testing.T) { testRestoredPageVersion(t, a) })
	t.Run("repeated restores", func(t *testing.T) { testRepeatedPageRestores(t, a) })
	t.Run("edits during a restore", func(t *testing.T) { testEditsDuringPageRestore(t, a) })
	t.Run("late edits", func(t *testing.T) { testLatePageEdits(t, a) })
	t.Run("versions that no longer fit", func(t *testing.T) { testUnusablePageVersion(t, a) })
	t.Run("names", func(t *testing.T) { testNamedPageVersions(t, a) })
	t.Run("automatic versions", func(t *testing.T) { testAutomaticPageVersions(t, a) })
	t.Run("retention", func(t *testing.T) { testPageVersionRetention(t, a) })
	t.Run("compaction and restart", func(t *testing.T) { testPageVersionStorage(t, a) })
	t.Run("comparison", func(t *testing.T) { testPageComparison(t, a) })
	t.Run("references", func(t *testing.T) { testPageVersionReferences(t, a) })
	t.Run("access", func(t *testing.T) { testPageVersionAccess(t, a) })
	t.Run("trash", func(t *testing.T) { testTrashedPageVersions(t, a) })
	t.Run("live updates", func(t *testing.T) { testLivePageVersions(t, a) })
}

func versionPath(p wikiPage, rest string) string { return "pages/" + p.ID + "/versions" + rest }

// nameVersion names what is on the page.
func (s team) nameVersion(t *testing.T, token string, p wikiPage, name string, status int, code string) pageVersion {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path(versionPath(p, "")), `{"name":"`+name+`"}`, token, status, code)
	return decoded[pageVersion](t, b)
}

// restoreVersion restores a version. body can hold the revision.
func (s team) restoreVersion(t *testing.T, token string, p wikiPage, id, body string, status int, code string) pageVersion {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path(versionPath(p, "/"+id+"/restore")), body, token, status, code)
	return decoded[pageVersion](t, b)
}

func (s team) versions(t *testing.T, p wikiPage, query string) pageVersions {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path(versionPath(p, query)), "", s.owner, 200, "")
	return decoded[pageVersions](t, b)
}

// versionText returns what was on the page.
func (s team) versionText(t *testing.T, p wikiPage, id string) string {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path(versionPath(p, "/"+id)), "", s.owner, 200, "")
	return decoded[struct{ Text string }](t, b).Text
}

// describe returns how the version came about, its name, its revision and its authors.
func (v pageVersion) describe() string {
	names := make([]string, len(v.Authors))
	for i, author := range v.Authors {
		names[i] = author.Name
	}
	return fmt.Sprintf("%s %q %d by %s", v.Kind, v.Name, v.Revision, strings.Join(names, " and "))
}

// requireVersions compares all versions of the page, the latest first, with lines such as
// `named "First" 1 by ada: text`.
func (s team) requireVersions(t *testing.T, p wikiPage, want ...string) []pageVersion {
	t.Helper()
	found := s.versions(t, p, "?limit=100")
	got := make([]string, len(found.Items))
	for i, v := range found.Items {
		got[i] = v.describe() + ": " + s.versionText(t, p, v.ID)
	}
	if !slices.Equal(got, want) || found.Total != len(want) {
		t.Fatalf("the page has %d versions:\n%s\nwant:\n%s", found.Total, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	return found.Items
}

func testRestoredPageVersion(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "versions-restore")
	ada, bo := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, a.base, s.member, s.page)
	ada.save(t, block("heading", "Decision"))
	ada.save(t, paragraph("Plan A"))
	first := s.nameVersion(t, s.owner, s.page, "A", 201, "")
	bo.awaitText(t, "Decision\nPlan A")
	bo.save(t, erased(1, 5, 1))
	bo.save(t, typed(1, 5, "B"))
	ada.awaitText(t, "Decision\nPlan B")

	seen := a.audited(t)
	restored := s.restoreVersion(t, s.owner, s.page, first.ID, `{"revision":4}`, 200, "")
	if restored.RestoredFrom == nil || restored.RestoredFrom.ID != first.ID || !restored.RestoredFrom.CreatedAt.Equal(first.CreatedAt) || restored.ID == first.ID {
		t.Errorf("the restoration answers %+v, want a new version that names %s", restored, first.ID)
	}
	ada.awaitText(t, "Decision\nPlan A")
	bo.awaitText(t, "Decision\nPlan A")
	s.requireContent(t, s.page, 5, "Decision\nPlan A")
	versions := s.requireVersions(t, s.page,
		`restored "" 5 by versions-restore: Decision`+"\nPlan A",
		`automatic "" 4 by versions-restore-bo: Decision`+"\nPlan B",
		`named "A" 2 by versions-restore: Decision`+"\nPlan A")
	if versions[0].ExpiresAt != nil || versions[1].ExpiresAt == nil || versions[2].ExpiresAt != nil {
		t.Errorf("the versions are %+v, want only that of Plan B to expire", versions)
	}
	requireAudit(t, a, seen, "page.version_restore", "success "+s.w.ID+` {"page_id": "`+s.page.ID+`", "revision": 5, "project_id": "`+s.project.ID+`", "version_id": "`+restored.ID+`", "restored_id": "`+first.ID+`"}`)

	// Both go on from what was restored, and what it replaced comes back the same way.
	bo.save(t, typed(1, 6, "!"))
	ada.awaitText(t, "Decision\nPlan A!")
	s.restoreVersion(t, s.member, s.page, versions[1].ID, "", 200, "")
	ada.awaitText(t, "Decision\nPlan B")
	s.requireVersions(t, s.page,
		`restored "" 7 by versions-restore-bo: Decision`+"\nPlan B",
		`automatic "" 6 by versions-restore-bo: Decision`+"\nPlan A!",
		`restored "" 5 by versions-restore: Decision`+"\nPlan A",
		`automatic "" 4 by versions-restore-bo: Decision`+"\nPlan B",
		`named "A" 2 by versions-restore: Decision`+"\nPlan A")
}

func testRepeatedPageRestores(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "versions-repeat")
	ada := s.openEditor(t, a.base, s.owner, s.page)
	ada.save(t, paragraph("old"))
	old := s.nameVersion(t, s.owner, s.page, "Old", 201, "")
	// The page has this content already.
	if got := s.restoreVersion(t, s.owner, s.page, old.ID, "", 200, ""); got.ID != old.ID {
		t.Errorf("the restoration of what is there answers %+v, want the version itself", got)
	}
	ada.save(t, typed(0, 3, "er"))
	s.restoreVersion(t, s.owner, s.page, old.ID, `{"revision":1}`, 409, "PAGE_CHANGED")
	s.requireContent(t, s.page, 2, "older")
	s.requireVersions(t, s.page, `named "Old" 1 by versions-repeat: old`)

	first := s.restoreVersion(t, s.owner, s.page, old.ID, `{"revision":2}`, 200, "")
	for _, body := range []string{`{"revision":2}`, ""} {
		if again := s.restoreVersion(t, s.owner, s.page, old.ID, body, 200, ""); again.ID != first.ID {
			t.Errorf("the repeated request %s answers %+v, want the version %s", body, again, first.ID)
		}
	}
	s.requireVersions(t, s.page, `restored "" 3 by versions-repeat: old`, `automatic "" 2 by versions-repeat: older`, `named "Old" 1 by versions-repeat: old`)
	s.requireContent(t, s.page, 3, "old")

	const unknown = "00000000-0000-4000-8000-000000000000"
	s.restoreVersion(t, s.owner, s.page, unknown, "", 404, "NOT_FOUND")
	s.restoreVersion(t, s.owner, s.page, old.ID, `{"revision":-1}`, 400, "VALIDATION_FAILED")
	other := s.newPage(t, s.owner, "Other", inProject(s.project))
	s.restoreVersion(t, s.owner, other, old.ID, "", 404, "NOT_FOUND")
	s.requireContent(t, other, 0, "")

	// An empty page is a state like any other.
	empty := s.nameVersion(t, s.owner, other, "Empty", 201, "")
	s.openEditor(t, a.base, s.owner, other).save(t, paragraph("written"))
	s.restoreVersion(t, s.owner, other, empty.ID, "", 200, "")
	s.requireVersions(t, other, `restored "" 2 by versions-repeat: `, `automatic "" 1 by versions-repeat: written`, `named "Empty" 0 by : `)
}

func testEditsDuringPageRestore(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "versions-race")
	replicaAddr, _, _ := startServer(t, append([]string{"PAGE_VERSION_INTERVAL=1h"}, generousLimits...)...)
	ada, bo := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, "http://"+replicaAddr, s.member, s.page)
	for _, text := range []string{"first A", "middle", "second A", "end"} {
		ada.save(t, paragraph(text))
	}
	old := s.nameVersion(t, s.owner, s.page, "A", 201, "")
	ada.save(t, typed(0, 7, "B"))
	ada.save(t, typed(2, 8, "B"))
	bo.awaitText(t, "first AB\nmiddle\nsecond AB\nend")

	// Somebody writes offline in a block between the ones that the restoration replaces.
	bo.socket.Close()
	changed(t, bo.doc, typed(1, 6, " by Bo"))
	// Somebody else writes at the same time.
	restored := make(chan error, 1)
	go func() {
		status, _, err := tryHTTP(t.Context(), a.base, "POST", s.path(versionPath(s.page, "/"+old.ID+"/restore")), "{}", s.owner)
		if err == nil && status != 200 {
			err = fmt.Errorf("the restoration answers %d", status)
		}
		restored <- err
	}()
	for range 30 {
		ada.change(t, typed(3, 0, "x"))
	}
	for range 30 {
		ada.requireAnswer(t, "stored")
	}
	if err := <-restored; err != nil {
		t.Fatal(err)
	}
	bo = s.resumeEditor(t, "http://"+replicaAddr, s.member, s.page, bo.doc)
	// Every edit that was stored before the restoration is in the version before it, wherever between Ada's edits
	// that was. The page had revision 6 before she began.
	versions := s.versions(t, s.page, "").Items
	current := s.contentOf(t, s.owner, s.page).Text
	// The first letter changes the block, so the restoration replaces it. The letters after that are in a version of
	// their own, together with those before.
	if versions[0].Kind == "recovered" {
		if got, want := s.versionText(t, s.page, versions[0].ID), "first AB\nmiddle\nsecond AB\n"+strings.Repeat("x", 30)+"end"; got != want {
			t.Errorf("the recovered version has %q, want %q", got, want)
		}
		versions = versions[1:]
	} else if letters := strings.Count(s.versionText(t, s.page, versions[1].ID)+current, "x"); letters != 30 {
		t.Errorf("the page and the version before the restoration have %d letters of Ada, want 30", letters)
	}
	if len(versions) != 3 || versions[0].Kind != "restored" || versions[1].Revision != versions[0].Revision-1 {
		t.Fatalf("the page has %+v, want the restored version, the one before it and the first", versions)
	}
	if got, want := s.versionText(t, s.page, versions[1].ID), "first AB\nmiddle\nsecond AB\n"+strings.Repeat("x", versions[1].Revision-6)+"end"; got != want {
		t.Errorf("the version before the restoration has %q, want %q", got, want)
	}
	lines := strings.Split(current, "\n")
	if len(lines) < 4 || lines[0] != "first A" || lines[1] != "middle by Bo" || lines[2] != "second A" {
		t.Errorf("the page has %q, want both restored paragraphs and what Bo wrote between them", current)
	}
	ada.awaitText(t, current)
	bo.awaitText(t, current)
}

func testUnusablePageVersion(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "versions-large")
	ada := s.openEditor(t, a.base, s.owner, s.page)
	ada.save(t, paragraph(strings.Repeat("a", 20000)))
	long := s.nameVersion(t, s.owner, s.page, "Long", 201, "")
	ada.save(t, erased(0, 0, 19999))
	addr, _, _ := startServer(t, append([]string{"PAGE_MAX_SIZE_KB=16", "PAGE_VERSION_INTERVAL=1h"}, generousLimits...)...)
	apiHTTP(t, "http://"+addr, "POST", s.path(versionPath(s.page, "/"+long.ID+"/restore")), "", s.owner, 409, "PAGE_VERSION_UNUSABLE")
	s.requireContent(t, s.page, 2, "a")
	if got := s.versions(t, s.page, ""); got.Total != 1 {
		t.Errorf("the refused restoration left %d versions, want 1", got.Total)
	}
}

func testNamedPageVersions(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "versions-names")
	ada, bo := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, a.base, s.member, s.page)
	ada.save(t, paragraph("one"))
	bo.awaitText(t, "one")
	bo.save(t, typed(0, 3, " two"))

	seen := a.audited(t)
	draft := s.nameVersion(t, s.member, s.page, "Draft", 201, "")
	if got, want := draft.describe(), `named "Draft" 2 by versions-names and versions-names-bo`; got != want {
		t.Errorf("the new version is %s, want %s", got, want)
	}
	requireAudit(t, a, seen, "page.version_create", "success "+s.w.ID+` {"page_id": "`+s.page.ID+`", "revision": 2, "project_id": "`+s.project.ID+`", "version_id": "`+draft.ID+`"}`)
	if again := s.nameVersion(t, s.owner, s.page, "Draft", 201, ""); again.ID != draft.ID {
		t.Errorf("the repeated request made %+v, want the version %s", again, draft.ID)
	}
	s.nameVersion(t, s.owner, s.page, "Another", 409, "PAGE_VERSION_NAMED")
	for _, body := range []string{`{}`, `{"name":""}`, `{"name":"` + strings.Repeat("a", 201) + `"}`} {
		b, _ := apiHTTP(t, a.base, "POST", s.path(versionPath(s.page, "")), body, s.owner, 400, "VALIDATION_FAILED")
		requireField(t, b, "name")
	}
	s.requireVersions(t, s.page, `named "Draft" 2 by versions-names and versions-names-bo: one two`)

	rename := func(token, id, body string, status int, code string) pageVersion {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "PATCH", s.path(versionPath(s.page, "/"+id)), body, token, status, code)
		return decoded[pageVersion](t, b)
	}
	if got := rename(s.member, draft.ID, `{"name":"For review"}`, 200, ""); got.Name != "For review" || got.Kind != "named" || got.ID != draft.ID {
		t.Errorf("the renamed version is %+v", got)
	}
	// Without its name the latest version stays, and naming the page gives it another.
	if got := rename(s.owner, draft.ID, `{"name":""}`, 200, ""); got.Kind != "automatic" || got.ExpiresAt != nil {
		t.Errorf("the version without its name is %+v, want an automatic one that does not expire", got)
	}
	if got := s.nameVersion(t, s.owner, s.page, "Final", 201, ""); got.ID != draft.ID || got.Name != "Final" {
		t.Errorf("naming the same content again made %+v, want %s", got, draft.ID)
	}
	rename(s.owner, draft.ID, `{}`, 400, "VALIDATION_FAILED")
	rename(s.owner, "00000000-0000-4000-8000-000000000000", `{"name":"None"}`, 404, "NOT_FOUND")

	ada.awaitText(t, "one two")
	ada.save(t, typed(0, 7, " three"))
	latest := s.nameVersion(t, s.owner, s.page, "Later", 201, "")
	// The retention of an earlier version begins when it loses its name.
	before := time.Now()
	if got := rename(s.owner, draft.ID, `{"name":""}`, 200, ""); got.ExpiresAt == nil || got.ExpiresAt.Sub(before).Round(time.Hour) != 90*24*time.Hour {
		t.Errorf("the earlier version without its name is %+v, want it to expire in 90 days", got)
	}

	remove := func(token, id string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "DELETE", s.path(versionPath(s.page, "/"+id)), "", token, status, code)
	}
	remove(s.member, latest.ID, 403, "AUTH_FORBIDDEN")
	remove(s.owner, latest.ID, 204, "")
	remove(s.owner, latest.ID, 404, "NOT_FOUND")
	s.requireVersions(t, s.page, `automatic "" 2 by versions-names and versions-names-bo: one two`)
	s.requireContent(t, s.page, 3, "one two three")
	// Nobody wrote since the version that is gone.
	s.nameVersion(t, s.owner, s.page, "Again", 201, "")
	s.requireVersions(t, s.page, `named "Again" 3 by : one two three`, `automatic "" 2 by versions-names and versions-names-bo: one two`)

	page := s.versions(t, s.page, "?page=2&limit=1")
	if len(page.Items) != 1 || page.Items[0].ID != draft.ID || page.Total != 2 || page.Page != 2 || page.Limit != 1 {
		t.Errorf("the second page is %+v, want the earlier version of two", page)
	}
}

func testAutomaticPageVersions(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "versions-automatic")
	// Both look for pages and take tasks at the same time.
	keeping := append([]string{"PAGE_VERSION_AFTER=2s", "PAGE_VERSION_AFTER_EDITS=1000000", "PAGE_VERSION_INTERVAL=1s"}, generousLimits...)
	addr, _, stopFirst := startServer(t, keeping...)
	_, _, stopSecond := startServer(t, keeping...)
	base := "http://" + addr
	ada, bo := s.openEditor(t, base, s.owner, s.page), s.openEditor(t, a.base, s.member, s.page)
	ada.save(t, paragraph("one"))
	bo.awaitText(t, "one")
	bo.save(t, typed(0, 3, " two"))
	awaitVersions := func(p wikiPage, want int) {
		t.Helper()
		support.Poll(t, liveLimit, "a version", func() bool { return s.versions(t, p, "").Total >= want })
	}
	awaitVersions(s.page, 1)
	ada.awaitText(t, "one two")
	ada.save(t, typed(0, 7, " three"))
	awaitVersions(s.page, 2)
	want := []string{`automatic "" 3 by versions-automatic: one two three`, `automatic "" 2 by versions-automatic and versions-automatic-bo: one two`}
	s.requireVersions(t, s.page, want...)

	// What is as before gets no version. A page that is edited later shows that the workers had looked.
	ada.save(t, typed(0, 13, "!"))
	ada.save(t, erased(0, 13, 1))
	marker := s.newPage(t, s.owner, "Marker", inProject(s.project))
	s.openEditor(t, a.base, s.owner, marker).save(t, paragraph("marker"))
	awaitVersions(marker, 1)
	s.requireVersions(t, s.page, want...)
	s.requireContent(t, s.page, 5, "one two three")
	for _, stop := range []func() string{stopFirst, stopSecond} {
		if logs := stop(); strings.Contains(logs, "queued task failed") || strings.Contains(logs, "page versions failed") {
			t.Errorf("a worker failed:\n%s", logs)
		}
	}

	t.Run("after many edits", func(t *testing.T) {
		p := s.newPage(t, s.owner, "Busy", inProject(s.project))
		busy := s.openEditor(t, a.base, s.owner, p)
		busy.save(t, paragraph("a"))
		busy.save(t, typed(0, 1, "b"))
		_, _, stop := startServer(t, append([]string{"PAGE_VERSION_AFTER=24h", "PAGE_VERSION_AFTER_EDITS=3", "PAGE_VERSION_INTERVAL=1s"}, generousLimits...)...)
		quiet := s.newPage(t, s.owner, "Quiet", inProject(s.project))
		s.openEditor(t, a.base, s.owner, quiet).save(t, paragraph("quiet"))
		busy.save(t, typed(0, 2, "c"))
		awaitVersions(p, 1)
		stop()
		s.requireVersions(t, p, `automatic "" 3 by versions-automatic: abc`)
		s.requireVersions(t, quiet)
	})
}

func testPageVersionRetention(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "versions-retention")
	const day = 24 * time.Hour
	settings := func(token, method, body string, status int, code string) []byte {
		t.Helper()
		b, _ := apiHTTP(t, a.base, method, s.path("page-version-settings"), body, token, status, code)
		return b
	}
	requireDays := func(want string) {
		t.Helper()
		if b := settings(s.member, "GET", "", 200, ""); !sameJSON(t, b, want) {
			t.Errorf("the settings are %s, want %s", b, want)
		}
	}
	requireDays(`{"retentionDays":90}`)
	seen := a.audited(t)
	settings(s.member, "PATCH", `{"retentionDays":7}`, 403, "AUTH_FORBIDDEN")
	for _, body := range []string{`{"retentionDays":0}`, `{"retentionDays":3651}`, `{}`} {
		requireField(t, settings(s.owner, "PATCH", body, 400, "VALIDATION_FAILED"), "retentionDays")
	}
	stranger := a.newTeam(t, "versions-retention-elsewhere")
	settings(stranger.owner, "GET", "", 404, "NOT_FOUND")
	settings(stranger.owner, "PATCH", `{"retentionDays":7}`, 404, "NOT_FOUND")
	requireDays(`{"retentionDays":90}`)
	if b := settings(s.owner, "PATCH", `{"retentionDays":7}`, 200, ""); !sameJSON(t, b, `{"retentionDays":7}`) {
		t.Errorf("the change answers %s, want 7 days", b)
	}
	requireDays(`{"retentionDays":7}`)
	requireAudit(t, a, seen, "page.version_settings_update", "failure AUTH_FORBIDDEN "+s.w.ID+` {"retention_days": 7}`,
		"failure NOT_FOUND "+s.w.ID+` {"retention_days": 7}`, "success "+s.w.ID+` {"retention_days": 7}`)

	// Restorations make versions without a name: 2 states before them and 2 after them, of which one is the latest.
	ada := s.openEditor(t, a.base, s.owner, s.page)
	ada.save(t, paragraph("A"))
	named := s.nameVersion(t, s.owner, s.page, "A", 201, "")
	ada.save(t, typed(0, 1, "B"))
	s.restoreVersion(t, s.owner, s.page, named.ID, "", 200, "")
	ada.awaitText(t, "A")
	ada.save(t, typed(0, 1, "C"))
	s.restoreVersion(t, s.owner, s.page, named.ID, "", 200, "")
	versions := s.versions(t, s.page, "").Items
	if len(versions) != 5 {
		t.Fatalf("the page has %+v, want 5 versions", versions)
	}
	latest, beforeLatest, middle, first := versions[0], versions[1], versions[2], versions[3]
	for _, v := range []pageVersion{latest, beforeLatest, named} {
		a.state.BackdatePageVersion(t, v.ID, 400*day)
	}
	a.state.BackdatePageVersion(t, beforeLatest.ID, 7*day-10*time.Minute)
	a.state.BackdatePageVersion(t, middle.ID, 7*day+time.Minute)
	a.state.BackdatePageVersion(t, first.ID, 6*day)
	if got := s.versions(t, s.page, "").Items[1].ExpiresAt; got == nil || time.Until(*got).Round(time.Minute) != 10*time.Minute {
		t.Errorf("the version expires at %v, want in 10 minutes", got)
	}
	viewer := watch(t, a.base, s.member, s.w.ID)
	startServer(t, append([]string{"PAGE_VERSION_INTERVAL=1s"}, generousLimits...)...)
	viewer.expectPages(t, s.team, []wikiPage{s.page}, nil)
	support.Poll(t, liveLimit, "the cleanup", func() bool { return s.versions(t, s.page, "").Total < 5 })
	want := []string{`restored "" 5 by versions-retention: A`, `automatic "" 4 by versions-retention: AC`, `automatic "" 2 by versions-retention: AB`, `named "A" 1 by versions-retention: A`}
	s.requireVersions(t, s.page, want...)

	// A change counts for what exists already.
	settings(s.owner, "PATCH", `{"retentionDays":5}`, 200, "")
	support.Poll(t, liveLimit, "the cleanup after the change", func() bool { return s.versions(t, s.page, "").Total < 3 })
	s.requireVersions(t, s.page, want[0], want[3])
	s.requireContent(t, s.page, 5, "A")
	ada.awaitText(t, "A")
	ada.save(t, typed(0, 1, " goes on"))
	s.requireContent(t, s.page, 6, "A goes on")
}

func testPageVersionStorage(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "versions-storage")
	addr, _, server, _ := startProcess(t, "", append([]string{"PAGE_VERSION_INTERVAL=1h", "PAGE_COMPACT_AFTER=5"}, generousLimits...)...)
	ada := s.openEditor(t, "http://"+addr, s.owner, s.page)
	ada.save(t, block("heading", "Release"))
	ada.save(t, paragraph("Ship today or tomorrow"))
	named := s.nameVersion(t, s.owner, s.page, "Before", 201, "")
	ada.save(t, erased(1, 10, 12))
	s.restoreVersion(t, s.owner, s.page, named.ID, "", 200, "")
	ada.awaitText(t, "Release\nShip today or tomorrow")
	ada.save(t, erased(1, 0, 5))
	for range 5 {
		ada.save(t, typed(0, 0, "x"))
	}
	want := []string{`restored "" 4 by versions-storage: Release` + "\nShip today or tomorrow", `automatic "" 3 by versions-storage: Release` + "\nShip today",
		`named "Before" 2 by versions-storage: Release` + "\nShip today or tomorrow"}
	s.requireVersions(t, s.page, want...)
	read := func() string {
		b, _ := apiHTTP(t, s.base, "GET", s.path(versionPath(s.page, "/"+named.ID)), "", s.owner, 200, "")
		return string(b)
	}
	before, current := read(), s.contentOf(t, s.owner, s.page)
	support.Poll(t, liveLimit, "a compaction", func() bool { return a.state.PageUpdates(t, s.page.ID) == 0 })
	if err := server.Signal(os.Kill); err != nil {
		t.Fatal(err)
	}
	addr, _, _ = startServer(t, append([]string{"PAGE_VERSION_INTERVAL=1h"}, generousLimits...)...)
	s.base = "http://" + addr
	s.requireVersions(t, s.page, want...)
	if after := read(); after != before {
		t.Errorf("the version was %s and is %s", before, after)
	}
	s.requireContent(t, s.page, 10, "xxxxxRelease\ntoday or tomorrow")
	if after := s.contentOf(t, s.owner, s.page); compact(t, string(after.Content)) != compact(t, string(current.Content)) {
		t.Errorf("the page was %s and is %s", current.Content, after.Content)
	}
	// Text that the compaction dropped from the document comes back.
	s.restoreVersion(t, s.owner, s.page, named.ID, "", 200, "")
	s.requireContent(t, s.page, 11, "Release\nShip today or tomorrow")
}

// replaceContent gives the page other blocks, through a server at base that has the fixture for it.
func (s team) replaceContent(t *testing.T, base string, p wikiPage, blocks ...string) {
	t.Helper()
	apiHTTP(t, base, "PUT", "fixture/"+s.path("pages/"+p.ID+"/content"), `{"content":{"type":"doc","content":[`+strings.Join(blocks, ",")+`]}}`, s.owner, 200, "")
}

func testPageComparison(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "versions-comparison")
	addr, _, _ := startTaggedServer(t, "resourcefixture", append([]string{"PAGE_VERSION_INTERVAL=1h"}, generousLimits...)...)
	write := func(blocks ...string) {
		t.Helper()
		s.replaceContent(t, "http://"+addr, s.page, blocks...)
	}
	line := func(text string) string {
		return `{"type":"paragraph","content":[{"type":"text","text":"` + text + `"}]}`
	}
	item := func(blocks ...string) string {
		return `{"type":"listItem","content":[` + strings.Join(blocks, ",") + `]}`
	}
	list := func(items ...string) string {
		return `{"type":"bulletList","content":[` + strings.Join(items, ",") + `]}`
	}
	compare := func(query string) map[string]json.RawMessage {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", s.path("pages/"+s.page.ID+"/comparison?"+query), "", s.member, 200, "")
		return decoded[map[string]json.RawMessage](t, b)
	}
	kept := func(kind, node string) string {
		return `{"change":"` + kind + `","node":` + node + `,"children":[],"text":[]}`
	}
	piece := func(kind, text string) string {
		return `{"change":"` + kind + `","node":{"type":"text","text":"` + text + `"}}`
	}
	requireBlocks := func(got map[string]json.RawMessage, want ...string) {
		t.Helper()
		if !sameJSON(t, got["blocks"], "["+strings.Join(want, ",")+"]") {
			t.Errorf("the blocks are\n%s\nwant\n[%s]", got["blocks"], strings.Join(want, ","))
		}
	}

	write(line("Intro"), line("Ship the red car today to Oslo"), line("Dropped"), list(item(line("Keep")), item(line("Buy 5 apples"), list(item(line("green"))))), `{"type":"heading","attrs":{"level":2},"content":[{"type":"text","text":"End"}]}`)
	before := s.nameVersion(t, s.owner, s.page, "Before", 201, "")
	write(line("Intro"), `{"type":"paragraph","content":[{"type":"text","text":"Ship the blue bus today to "},{"type":"text","text":"Oslo","marks":[{"type":"bold"}]}]}`,
		list(item(line("New")), item(line("Keep")), item(line("Buy 7 apples"), list(item(line("green")), item(line("ripe"))))), `{"type":"heading","attrs":{"level":3},"content":[{"type":"text","text":"End"}]}`, `{"type":"horizontalRule"}`)
	after := s.nameVersion(t, s.owner, s.page, "After", 201, "")
	want := []string{
		kept("unchanged", line("Intro")),
		`{"change":"changed","node":{"type":"paragraph"},"children":[],"text":[` + strings.Join([]string{
			piece("unchanged", "Ship the "), piece("removed", "red car"), piece("added", "blue bus"), piece("unchanged", " today to "),
			`{"change":"changed","node":{"type":"text","text":"Oslo","marks":[{"type":"bold"}]},"former":{"type":"text","text":"Oslo"}}`,
		}, ",") + `]}`,
		kept("removed", line("Dropped")),
		`{"change":"changed","node":{"type":"bulletList"},"text":[],"children":[` + strings.Join([]string{
			kept("added", item(line("New"))), kept("unchanged", item(line("Keep"))),
			`{"change":"changed","node":{"type":"listItem"},"text":[],"children":[
				{"change":"changed","node":{"type":"paragraph"},"children":[],"text":[` + piece("unchanged", "Buy ") + `,` + piece("removed", "5") + `,` + piece("added", "7") + `,` + piece("unchanged", " apples") + `]},
				{"change":"changed","node":{"type":"bulletList"},"text":[],"children":[` + kept("unchanged", item(line("green"))) + `,` + kept("added", item(line("ripe"))) + `]}]}`,
		}, ",") + `]}`,
		`{"change":"changed","node":{"type":"heading","attrs":{"level":3}},"former":{"type":"heading","attrs":{"level":2}},"children":[],"text":[` + piece("unchanged", "End") + `]}`,
		kept("added", `{"type":"horizontalRule"}`),
	}
	got := compare("from=" + before.ID + "&to=" + after.ID)
	requireBlocks(got, want...)
	if from, to := decoded[pageVersion](t, got["from"]), decoded[pageVersion](t, got["to"]); from.ID != before.ID || to.ID != after.ID || string(got["toRevision"]) != "2" || string(got["simplified"]) != "false" {
		t.Errorf("the comparison names %+v and %+v at %s, simplified %s", from, to, got["toRevision"], got["simplified"])
	}
	// The same with the page as it is.
	got = compare("from=" + before.ID)
	requireBlocks(got, want...)
	if _, named := got["to"]; named || string(got["toRevision"]) != "2" {
		t.Errorf("the comparison with the page names %s at %s, want no version", got["to"], got["toRevision"])
	}
	// A table shows the row that is new and the cell with other words.
	cell := func(kind, text string) string { return `{"type":"` + kind + `","content":[` + line(text) + `]}` }
	row := func(cells ...string) string {
		return `{"type":"tableRow","content":[` + strings.Join(cells, ",") + `]}`
	}
	table := func(rows ...string) string {
		return `{"type":"table","content":[` + strings.Join(rows, ",") + `]}`
	}
	head := row(cell("tableHeader", "Task"), cell("tableHeader", "State"))
	write(table(head, row(cell("tableCell", "Write the plan"), cell("tableCell", "still open"))))
	tasks := s.nameVersion(t, s.owner, s.page, "Tasks", 201, "")
	write(table(head, row(cell("tableCell", "Write the plan"), cell("tableCell", "now done")), row(cell("tableCell", "Review budget"), cell("tableCell", "later"))))
	requireBlocks(compare("from="+tasks.ID), `{"change":"changed","node":{"type":"table"},"text":[],"children":[`+strings.Join([]string{
		kept("unchanged", head),
		`{"change":"changed","node":{"type":"tableRow"},"text":[],"children":[` + kept("unchanged", cell("tableCell", "Write the plan")) + `,
			{"change":"changed","node":{"type":"tableCell"},"text":[],"children":[
				{"change":"changed","node":{"type":"paragraph"},"children":[],"text":[` + piece("removed", "still open") + `,` + piece("added", "now done") + `]}]}]}`,
		kept("added", row(cell("tableCell", "Review budget"), cell("tableCell", "later"))),
	}, ",")+`]}`)
	// References are IDs in versions and comparisons, as on the page.
	mention := func(text string) string {
		return `{"type":"paragraph","content":[{"type":"text","text":"` + text + ` "},{"type":"mention","attrs":{"id":"` + s.memberID + `"}},{"type":"text","text":" "},{"type":"pageReference","attrs":{"id":"` + s.page.ID + `"}}]}`
	}
	write(mention("Ask"))
	asked := s.nameVersion(t, s.owner, s.page, "Asked", 201, "")
	if got := s.versionText(t, s.page, asked.ID); got != "Ask @… …" {
		t.Errorf("the version has the text %q, want no name of the person or the page", got)
	}
	write(line("Alone"), mention("Ask"))
	requireBlocks(compare("from="+asked.ID), kept("added", line("Alone")), kept("unchanged", mention("Ask")))

	// In the other direction, and with itself.
	write(line("Alpha"))
	short := s.nameVersion(t, s.owner, s.page, "Short", 201, "")
	write(line("Beta"))
	requireBlocks(compare("from="+short.ID), `{"change":"changed","node":{"type":"paragraph"},"children":[],"text":[`+piece("removed", "Alpha")+`,`+piece("added", "Beta")+`]}`)
	requireBlocks(compare("from="+short.ID+"&to="+short.ID), kept("unchanged", line("Alpha")))

	for query, field := range map[string]string{"": "from", "from=x": "from", "from=" + short.ID + "&to=x": "to"} {
		b, _ := apiHTTP(t, a.base, "GET", s.path("pages/"+s.page.ID+"/comparison?"+query), "", s.owner, 400, "VALIDATION_FAILED")
		requireField(t, b, field)
	}
	for _, query := range []string{"from=00000000-0000-4000-8000-000000000000", "from=" + short.ID + "&to=00000000-0000-4000-8000-000000000000"} {
		apiHTTP(t, a.base, "GET", s.path("pages/"+s.page.ID+"/comparison?"+query), "", s.owner, 404, "NOT_FOUND")
	}

	t.Run("a long page", func(t *testing.T) {
		// Blocks that repeat, in another order and with other words, are the hardest to compare.
		long := func(step int) []string {
			blocks := make([]string, 6000)
			for i := range blocks {
				blocks[i] = line("w" + strconv.Itoa(i*step%7) + " w" + strconv.Itoa(i*step%11) + " w" + strconv.Itoa(i*step%13))
			}
			return blocks
		}
		write(long(1)...)
		from := s.nameVersion(t, s.owner, s.page, "Long", 201, "")
		write(long(5)...)
		started := time.Now()
		got := compare("from=" + from.ID)
		if took := time.Since(started); took > 5*time.Second || string(got["simplified"]) != "true" {
			t.Errorf("the comparison took %v, simplified %s, want a simplified one within 5s", took, got["simplified"])
		}
	})
}

func testPageVersionReferences(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "versions-references", "VREF")
	addr, _, _ := startTaggedServer(t, "resourcefixture", append([]string{"PAGE_VERSION_INTERVAL=1h"}, generousLimits...)...)
	docs, internal := s.folder(t, s.project, "Docs", ""), s.folder(t, s.project, "Internal", "")
	guest := s.roles(t)["Guest"]
	readerID, reader := s.member(t, "versions-references-reader")
	s.assign(t, docs.ID, readerID, guest)
	plan := s.newPage(t, s.owner, "Plan", inFolder(docs))
	shown, secret := s.newPage(t, s.owner, "Shown", inFolder(docs)), s.newPage(t, s.owner, "Secret", inFolder(internal))
	item := s.newItem(t, s.list.ID, "Secret work", "")
	former, current := s.attachToPage(t, s.owner, plan, "former.txt", "hello"), s.attachToPage(t, s.owner, plan, "current.txt", "hi")
	foreign := s.attachToPage(t, s.owner, secret, "secret.txt", "hello")

	empty := s.nameVersion(t, s.owner, plan, "Empty", 201, "")
	s.replaceContent(t, "http://"+addr, plan, inLine(refer("mention", readerID), refer("pageReference", shown.ID), refer("pageReference", secret.ID), refer("workItemReference", item.ID)),
		media("file", former.ID), media("file", foreign.ID))
	before := s.nameVersion(t, s.owner, plan, "Before", 201, "")
	s.replaceContent(t, "http://"+addr, plan, inLine(refer("pageReference", shown.ID), refer("mention", s.w.OwnerID)), media("file", current.ID))
	after := s.nameVersion(t, s.owner, plan, "After", 201, "")
	s.replaceContent(t, "http://"+addr, plan, inLine(refer("pageReference", unknownID)))

	const comparison = "comparison?from="
	require := func(token, rest string, want ...string) {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", s.path("pages/"+plan.ID+"/"+rest), "", token, 200, "")
		got := decoded[struct{ References []pageReference }](t, b).References
		if got == nil || !slices.Equal(described(got), append([]string{}, want...)) {
			t.Errorf("the references of %s are %q, want %q", rest, described(got), want)
		}
	}
	require(reader, "versions/"+empty.ID)
	require(reader, comparison+empty.ID+"&to="+empty.ID)
	// The page names former.txt no more, which stays available for whoever may view the page.
	require(s.owner, "versions/"+before.ID, "user versions-references-reader", "page Shown", "page Secret", "work_item Secret work "+item.Key, "attachment former.txt text/plain 5", "attachment -")
	require(reader, "versions/"+before.ID, "user versions-references-reader", "page Shown", "page -", "work_item -", "attachment former.txt text/plain 5", "attachment -")
	require(reader, "versions/"+after.ID, "page Shown", "user versions-references", "attachment current.txt text/plain 2")
	// A comparison names what either side has, each once.
	require(s.owner, comparison+before.ID+"&to="+after.ID, "user versions-references-reader", "page Shown", "page Secret", "work_item Secret work "+item.Key, "attachment former.txt text/plain 5", "attachment -",
		"user versions-references", "attachment current.txt text/plain 2")
	require(reader, comparison+before.ID+"&to="+after.ID, "user versions-references-reader", "page Shown", "page -", "work_item -", "attachment former.txt text/plain 5", "attachment -",
		"user versions-references", "attachment current.txt text/plain 2")
	require(reader, comparison+after.ID, "page Shown", "user versions-references", "attachment current.txt text/plain 2", "page -")

	// The rights of this moment decide, not those of the time of the version.
	s.share(t, s.owner, shown, "private", nil, 200, "")
	s.assign(t, internal.ID, readerID, guest)
	require(reader, "versions/"+before.ID, "user versions-references-reader", "page -", "page Secret", "work_item -", "attachment former.txt text/plain 5", "attachment -")
	require(reader, comparison+before.ID+"&to="+after.ID, "user versions-references-reader", "page -", "page Secret", "work_item -", "attachment former.txt text/plain 5", "attachment -",
		"user versions-references", "attachment current.txt text/plain 2")
	require(s.owner, "versions/"+before.ID, "user versions-references-reader", "page Shown", "page Secret", "work_item Secret work "+item.Key, "attachment former.txt text/plain 5", "attachment -")
	// Whoever may no longer view the page is not named, and learns nothing.
	s.share(t, s.owner, plan, "private", nil, 200, "")
	require(s.owner, "versions/"+before.ID, "user -", "page Shown", "page Secret", "work_item Secret work "+item.Key, "attachment former.txt text/plain 5", "attachment -")
	for _, rest := range []string{"versions/" + before.ID, comparison + before.ID} {
		apiHTTP(t, a.base, "GET", s.path("pages/"+plan.ID+"/"+rest), "", reader, 404, "NOT_FOUND")
	}
}

func testPageVersionAccess(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "versions-access")
	_, guest := s.team.member(t, "versions-access-guest", s.roles(t)["Guest"])
	stranger := a.newTeam(t, "versions-access-elsewhere").owner
	s.openEditor(t, a.base, s.owner, s.page).save(t, paragraph("kept"))
	version := s.nameVersion(t, s.owner, s.page, "Kept", 201, "")
	one, comparison := versionPath(s.page, "/"+version.ID), "pages/"+s.page.ID+"/comparison?from="+version.ID
	try := func(token string, reading int, readingCode string, writing int, writingCode string) {
		t.Helper()
		for _, path := range []string{versionPath(s.page, ""), one, comparison} {
			apiHTTP(t, a.base, "GET", s.path(path), "", token, reading, readingCode)
		}
		apiHTTP(t, a.base, "POST", s.path(versionPath(s.page, "")), `{"name":"Refused"}`, token, writing, writingCode)
		apiHTTP(t, a.base, "PATCH", s.path(one), `{"name":"Refused"}`, token, writing, writingCode)
		apiHTTP(t, a.base, "POST", s.path(one+"/restore"), "", token, writing, writingCode)
		apiHTTP(t, a.base, "DELETE", s.path(one), "", token, writing, writingCode)
	}
	seen := a.audited(t)
	try(guest, 200, "", 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "page.version_delete", "failure AUTH_FORBIDDEN "+s.w.ID+` {"page_id": "`+s.page.ID+`", "version_id": "`+version.ID+`"}`)
	try(stranger, 404, "NOT_FOUND", 404, "NOT_FOUND")
	// The versions of a page that becomes private go with it, also what others wrote there.
	s.share(t, s.owner, s.page, "private", nil, 200, "")
	try(s.member, 404, "NOT_FOUND", 404, "NOT_FOUND")
	s.share(t, s.owner, s.page, "restricted", []string{selecting(s.memberID)}, 200, "")
	try(s.member, 200, "", 403, "AUTH_FORBIDDEN")

	s.archive(t, s.owner, s.project, true, 200, "")
	try(s.owner, 200, "", 409, "PROJECT_ARCHIVED")
	s.requireVersions(t, s.page, `named "Kept" 1 by versions-access: kept`)
	s.requireContent(t, s.page, 1, "kept")
}

func testTrashedPageVersions(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "versions-trash")
	ada := s.openEditor(t, a.base, s.owner, s.page)
	ada.save(t, paragraph("kept"))
	version := s.nameVersion(t, s.owner, s.page, "Kept", 201, "")
	ada.save(t, typed(0, 4, "!"))
	s.restoreVersion(t, s.owner, s.page, version.ID, "", 200, "")
	deletion := s.discard(t, s.owner, "page", s.page.ID)
	apiHTTP(t, a.base, "GET", s.path(versionPath(s.page, "")), "", s.owner, 404, "NOT_FOUND")
	s.restoreVersion(t, s.owner, s.page, version.ID, "", 404, "NOT_FOUND")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireVersions(t, s.page, `restored "" 3 by versions-trash: kept`, `automatic "" 2 by versions-trash: kept!`, `named "Kept" 1 by versions-trash: kept`)
	s.purge(t, s.owner, s.discard(t, s.owner, "page", s.page.ID), 204, "")
	if left := a.state.PageVersions(t, s.page.ID); left != 0 {
		t.Errorf("the purge left %d versions", left)
	}
}

func testLivePageVersions(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "versions-live")
	some := []wikiPage{s.page}
	hidden := s.newPage(t, s.owner, "Hidden", inProject(s.project)+`,"visibility":"private"`)
	replicaAddr, _, _ := startServer(t, append([]string{"PAGE_VERSION_AFTER=1s", "PAGE_VERSION_INTERVAL=1s"}, generousLimits...)...)
	replica := "http://" + replicaAddr
	viewer := watch(t, replica, s.member, s.w.ID)
	ada := s.openEditor(t, a.base, s.owner, s.page)
	ada.save(t, paragraph("text"))
	viewer.expectPages(t, s.team, some, nil) // The automatic version of the worker.
	version := s.nameVersion(t, s.owner, s.page, "Named", 201, "")
	viewer.expectPages(t, s.team, some, nil)
	// The viewer learns nothing of the versions of a page that they may not view.
	s.nameVersion(t, s.owner, hidden, "Hidden", 201, "")
	apiHTTP(t, a.base, "PATCH", s.path(versionPath(s.page, "/"+version.ID)), `{"name":""}`, s.owner, 200, "")
	viewer.expectPages(t, s.team, some, nil)
	apiHTTP(t, a.base, "DELETE", s.path(versionPath(s.page, "/"+version.ID)), "", s.owner, 204, "")
	viewer.expectPages(t, s.team, some, nil)
}
