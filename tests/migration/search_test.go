package migration_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

type searchResult struct {
	ID, Kind, Title, Key, Snippet, ProjectID, ItemID, PageID, ListID string
}

func (s team) search(t *testing.T, token, query string, total int, recent ...string) []searchResult {
	t.Helper()
	body, err := json.Marshal(map[string]any{"query": query, "recentIds": recent})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := apiHTTP(t, s.base, "POST", s.path("search"), string(body), token, 200, "")
	got := decoded[struct {
		Results []searchResult
		Total   int
	}](t, b)
	if got.Total != total || len(got.Results) != total {
		t.Fatalf("search for %q returned %s, want %d matches", query, b, total)
	}
	return got.Results
}

func testWorkspaceSearch(t *testing.T) {
	addr, _, _ := startServer(t, append([]string{"PAGE_UPKEEP_INTERVAL=1s"}, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	t.Run("conditional access", func(t *testing.T) { testSearchAssignment(t, a) })
	t.Run("places", func(t *testing.T) { testSearchPlaces(t, a) })
	t.Run("keys", func(t *testing.T) { testFoundKeys(t, a) })
	t.Run("pages and discussions", func(t *testing.T) { testFoundDiscussions(t, a) })
}

func testFoundKeys(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "finder", "OLD")
	item := s.newItem(t, s.list.ID, "Final release notes", "")
	s.patch(t, s.owner, s.project, `"identifier":"NEW"`, 200, "")
	for _, q := range []string{"OLD-1", "new-1", "release notes", "RELEASE not"} {
		if got := s.search(t, s.owner, q, 1)[0]; got.Kind != "work_item" || got.ID != item.ID || got.Key != "NEW-1" || got.Title != "Final release notes" {
			t.Errorf("%q found %+v, want NEW-1 Final release notes", q, got)
		}
	}
	s.search(t, s.owner, "OLD-01", 0)
	s.search(t, s.owner, "OLD-10", 0)
	guest := s.roles(t)["Guest"]
	user, reader := s.member(t, "find-origin")
	s.assign(t, s.project.ID, user, guest)
	comment := s.said(t, s.owner, item.ID, "", "Planning meeting")
	s.search(t, reader, "OLD-1", 1)
	s.search(t, reader, "planning meet", 1)
	lab, _ := s.team.project(t, s.owner, "LAB", selects(s.flow.ID), 201, "")
	dest := s.team.list(t, lab, "Destination", "")
	item = s.moveOne(t, dest.ID, item)
	s.search(t, reader, "OLD-1", 0)
	s.search(t, reader, "planning meet", 0)
	s.search(t, reader, "", 0, item.ID, comment.ID)
	item, _ = s.editItem(t, s.owner, item, `"title":"New plan"`, 200, "")
	s.search(t, s.owner, "release notes", 0)
	s.assign(t, lab.ID, user, guest)
	for _, query := range []string{"OLD-1", "NEW-1", "LAB-1", "New plan"} {
		if got := s.search(t, reader, query, 1)[0]; got.Key != "LAB-1" || got.Title != "New plan" {
			t.Errorf("%q found %+v, want LAB-1 New plan", query, got)
		}
	}
	s.discard(t, s.owner, "work_item", item.ID)
	s.search(t, reader, "OLD-1", 0)
	s.search(t, reader, "planning", 0)
	s.search(t, reader, "", 0, item.ID, comment.ID)
}

func testFoundDiscussions(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "find-text", "TEXT")
	_, reader := s.member(t, "find-reader", s.roles(t)["Member"])
	page := s.newPage(t, s.owner, "Catatan keputusan", inProject(s.project))
	editor := s.openEditor(t, a.base, s.owner, page)
	editor.save(t, paragraph("Keputusan rapat hari ini tentang jadwal peluncuran"))
	s.awaitFound(t, reader, "jadwal", "Catatan keputusan")
	found := s.search(t, reader, "rapat hari ini", 1)[0]
	if found.Kind != "page" || found.Title != "Catatan keputusan" || !strings.Contains(found.Snippet, "rapat hari ini") {
		t.Errorf("found %+v, want the page with an excerpt of the meeting", found)
	}
	s.search(t, reader, "rapat ini", 0)
	editor.save(t, erased(0, 10, 15))
	s.search(t, reader, "rapat hari", 0)
	s.awaitFound(t, reader, "rapat")
	s.awaitFound(t, reader, "jadwal", "Catatan keputusan")
	root := s.said(t, s.owner, onPage(page), "", "Please review")
	reply := s.said(t, s.owner, onPage(page), root.ID, "Jadwal peluncuran disetujui")
	s.search(t, reader, "jadwal pelunc", 2)
	recent := s.search(t, reader, "", 2, reply.ID, page.ID)
	if recent[0].Kind != "comment" || recent[0].PageID != page.ID || recent[0].Snippet != "Jadwal peluncuran disetujui" || recent[1].Kind != "page" {
		t.Errorf("recent results are %+v, want the reply followed by the page", recent)
	}
	s.share(t, s.owner, page, "private", nil, 200, "")
	for _, q := range []string{"Catatan", "jadwal", "disetuj", "Please review"} {
		s.search(t, reader, q, 0)
	}
	s.search(t, reader, "", 0, page.ID, root.ID, reply.ID)
	s.search(t, s.owner, "Catatan kep", 1)
	s.rephrase(t, s.owner, onPage(page), reply, "Decision withdrawn", 200, "")
	s.search(t, s.owner, "disetujui", 0)
	s.search(t, s.owner, "decision withdrawn", 1)
	s.unsay(t, s.owner, onPage(page), reply.ID, 204, "")
	s.search(t, s.owner, "decision withdrawn", 0)
	s.search(t, s.owner, "", 0, reply.ID)
}

func testSearchPlaces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "find-places", "LOG")
	guest := s.roles(t)["Guest"]
	id, reader := s.member(t, "needle")
	s.assign(t, s.project.ID, id, guest)
	folder := s.folder(t, s.project, "Needle folder", "")
	list := s.team.list(t, s.project, "Needle list", folder.ID)
	s.newModule(t, s.project.ID, "Needle module")
	s.newCycle(t, s.project.ID, "Needle cycle", "2026-01-01", "2026-01-10")
	s.newTab(t, s.owner, "Needle view", `"listId":"`+list.ID+`","visibility":"shared"`)
	s.newTab(t, s.owner, "Needle personal", "")
	s.patch(t, s.owner, s.project, `"name":"Needle project","identifier":"LAB"`, 200, "")
	if got := s.search(t, reader, "LOG", 1)[0]; got.Kind != "project" || got.Key != "LAB" || got.Title != "Needle project" {
		t.Errorf("old project identifier shows %+v, want LAB Needle project", got)
	}
	check := func(token string, want ...string) {
		t.Helper()
		var kinds []string
		for _, result := range s.search(t, token, "Needl", len(want)) {
			kinds = append(kinds, result.Kind)
			if result.Kind == "view" && result.Title == "Needle view" && result.ListID != list.ID {
				t.Errorf("view leads to %q, want Needle list", result.ListID)
			}
		}
		if !slices.Equal(kinds, want) {
			t.Errorf("found %q, want %q", kinds, want)
		}
	}
	check(s.owner, "member", "cycle", "folder", "list", "module", "view", "project", "view")
	check(reader, "member", "cycle", "folder", "list", "module", "project", "view")
	s.replace(t, s.owner, s.project.ID, id, nil, []workspaceRole{guest}, 200, "")
	check(reader, "member")
	s.search(t, reader, "LOG", 0)
	other := a.newTeam(t, "find-other")
	other.search(t, other.owner, "Needle", 0)
	apiHTTP(t, a.base, "POST", s.path("search"), `{"query":"needle"}`, other.owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "POST", s.path("search"), `{"query":"needle"}`, a.token, 403, "AUTH_FORBIDDEN")
}

func testSearchAssignment(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "find-assignment", "TEAM")
	role := s.role(t, "Only assigned", grant("view", "ASSIGNED_TO_ME", ""), grant("view_field", "ALL", "modules"))
	id, reader := s.member(t, "find-assignee", role)
	item := s.newItem(t, s.list.ID, "Select colors", assignment(id, id))
	s.newItem(t, s.list.ID, "Select fonts", "")
	m := s.newModule(t, s.project.ID, "Selection dialog")
	c := s.newCycle(t, s.project.ID, "Selection review", "2027-01-01", "2027-01-15")
	s.group(t, s.owner, s.project.ID, m, itemIDs(item), 200, "")
	s.commit(t, s.owner, s.project.ID, c, itemIDs(item), 200, "")
	got := s.search(t, reader, "select", 2)
	if got[0].Title != "Select colors" || got[1].Title != "Selection dialog" {
		t.Errorf("found %+v, want the assigned work item and its module only", got)
	}
	s.search(t, reader, "", 0, c.ID)
	s.editItem(t, s.owner, s.readItem(t, s.owner, item.ID), assignment(""), 200, "")
	s.search(t, reader, "select", 0)
	s.search(t, reader, "", 0, item.ID, m.ID, c.ID)
}
