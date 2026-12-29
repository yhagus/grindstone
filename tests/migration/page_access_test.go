package migration_test

import (
	"strings"
	"testing"
)

// testKeptPageOwners moves pages of other people, which must not end the view of whoever owns them.
func testKeptPageOwners(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-owners")
	member := s.roles(t)["Member"]
	p, _ := s.project(t, s.owner, "KEEP", "", 201, "")
	shut, _ := s.restrict(t, s.owner, s.folder(t, p, "Shut", ""), true, 200, "")
	adaID, ada := s.member(t, "page-owners-ada", member)
	private := s.newPage(t, s.owner, "Private", inProject(p)+`,"visibility":"private"`)
	chosen := s.newPage(t, s.owner, "Chosen", inProject(p))
	s.share(t, s.owner, chosen, "restricted", nil, 200, "")
	work := s.newPage(t, ada, "Work", inProject(p))

	// Wherever its owner could not follow, the page stays.
	seen := a.audited(t)
	s.shift(t, s.owner, work, inPage(private), 409, "PAGE_OWNER_EXCLUDED")
	requireAudit(t, a, seen, "page.move", "failure PAGE_OWNER_EXCLUDED "+s.w.ID+` {"page_id": "`+work.ID+`", "parent_id": "`+private.ID+`", "project_id": "`+p.ID+`", "parent_kind": "page", "former_parent_id": "`+p.ID+`"}`)
	s.shift(t, s.owner, work, inPage(chosen), 409, "PAGE_OWNER_EXCLUDED")
	s.shift(t, s.owner, work, inFolder(shut), 409, "PAGE_OWNER_EXCLUDED")
	if got := s.open(t, ada, work, 200, ""); got.where() != "KEEP / Work" || !got.UpdatedAt.Equal(work.UpdatedAt) {
		t.Errorf("the refusals left the page at %q since %v, want KEEP / Work since %v", got.where(), got.UpdatedAt, work.UpdatedAt)
	}
	s.share(t, s.owner, chosen, "restricted", []string{selecting(adaID)}, 200, "")
	work, _ = s.shift(t, s.owner, work, inPage(chosen), 200, "")
	if got := s.open(t, ada, work, 200, "").may(); got != everyPageRight {
		t.Errorf("the owner may %q, want %q", got, everyPageRight)
	}

	// The same holds for a page below, also for one in the Trash, unless it chose its audience.
	top := s.newPage(t, s.owner, "Top", inProject(p))
	note := s.newPage(t, ada, "Note", inPage(s.newPage(t, s.owner, "Middle", inPage(top))))
	s.shift(t, s.owner, top, inPage(private), 409, "PAGE_OWNER_EXCLUDED")
	s.open(t, ada, note, 200, "")
	gone := s.discard(t, s.owner, "page", note.ID)
	s.shift(t, s.owner, top, inPage(private), 409, "PAGE_OWNER_EXCLUDED")
	s.restore(t, ada, gone, "", 204, "")
	s.share(t, ada, note, "private", nil, 200, "")
	top, _ = s.shift(t, s.owner, top, inPage(private), 200, "")
	s.open(t, ada, note, 200, "")
	s.open(t, ada, top, 404, "NOT_FOUND")

	// The owner can hide their own page, but not what somebody else has below it.
	diary := s.newPage(t, ada, "Diary", inProject(p)+`,"visibility":"private"`)
	plan := s.newPage(t, ada, "Plan", inProject(p))
	remark := s.newPage(t, s.owner, "Remark", inPage(plan))
	s.shift(t, ada, plan, inPage(diary), 409, "PAGE_OWNER_EXCLUDED")
	s.open(t, s.owner, remark, 200, "")
	s.discard(t, s.owner, "page", remark.ID)
	s.purge(t, s.owner, s.trash(t, s.owner)[0].ID, 204, "")
	s.shift(t, ada, plan, inPage(diary), 200, "")

	// Whoever left the workspace had no view that a move could take, also not of what is below a private page of theirs.
	bobID, bob := s.member(t, "page-owners-bob", member)
	left := s.newPage(t, bob, "Left", inProject(p))
	apiHTTP(t, a.base, "DELETE", s.path("members/"+bobID), "", s.owner, 204, "")
	s.shift(t, s.owner, left, inPage(private), 200, "")
	carolID, carol := s.member(t, "page-owners-carol", member)
	hers := s.newPage(t, carol, "Hers", inProject(p))
	s.share(t, carol, hers, "restricted", []string{selecting(adaID, "page.edit", "page.share", "page.comment", "page.delete")}, 200, "")
	inside := s.newPage(t, carol, "Inside", inPage(hers))
	own := s.newPage(t, ada, "Own", inProject(p)+`,"visibility":"private"`)
	s.shift(t, ada, inside, inPage(own), 409, "PAGE_OWNER_EXCLUDED")
	apiHTTP(t, a.base, "DELETE", s.path("members/"+carolID), "", s.owner, 204, "")
	s.shift(t, ada, inside, inPage(own), 200, "")
}

// testRestoredPageOwners is testKeptPageOwners for what returns from the Trash.
func testRestoredPageOwners(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-returns")
	p, _ := s.project(t, s.owner, "BACK", "", 201, "")
	adaID, ada := s.member(t, "page-returns-ada", s.roles(t)["Member"])
	private := s.newPage(t, s.owner, "Private", inProject(p)+`,"visibility":"private"`)
	top := s.newPage(t, s.owner, "Top", inProject(p))
	work := s.newPage(t, ada, "Work", inPage(top))
	workGone := s.discard(t, s.owner, "page", work.ID)
	s.restore(t, s.owner, workGone, below(private.ID), 409, "PAGE_OWNER_EXCLUDED")
	s.requireTrash(t, ada, "page Work in BACK restore")
	s.restore(t, s.owner, workGone, "", 204, "")
	s.open(t, ada, work, 200, "")
	topGone := s.discard(t, s.owner, "page", top.ID)
	s.restore(t, s.owner, topGone, below(private.ID), 409, "PAGE_OWNER_EXCLUDED")
	s.share(t, s.owner, private, "restricted", []string{selecting(adaID)}, 200, "")
	s.restore(t, s.owner, topGone, below(private.ID), 204, "")
	if got := s.open(t, ada, work, 200, ""); got.where() != "BACK / Private / Top / Work" {
		t.Errorf("restored to %q, want BACK / Private / Top / Work", got.where())
	}
}

// testPageAudienceByPlace takes pages between places that differ in who has a role there.
func testPageAudienceByPlace(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-places")
	roles := s.roles(t)
	editor := s.role(t, "Editor", all("folder.view", "page.view", "page.create", "page.comment", "page.edit", "page.delete")...)
	sharer := s.role(t, "Sharer", all("folder.view", "page.view", "page.create", "page.comment", "page.edit", "page.share")...)
	mute := s.role(t, "Mute", all("folder.view", "page.view", "page.create", "page.edit", "page.share")...)
	p, _ := s.project(t, s.owner, "HERE", "", 201, "")
	other, _ := s.project(t, s.owner, "THERE", "", 201, "")
	salaries := s.folder(t, p, "Salaries", "")
	salaries, _ = s.restrict(t, s.owner, salaries, true, 200, "")
	_, bob := s.member(t, "page-places-bob", roles["Member"])
	colleague := func(name string, role workspaceRole) (id, token string) {
		id, token = s.member(t, "page-places-"+name, role)
		s.assign(t, salaries.ID, id, role)
		return id, token
	}
	adaID, ada := colleague("ada", editor)
	_, sam := colleague("sam", sharer)
	_, mae := colleague("mae", mute)
	page := s.newPage(t, s.owner, "Pay", inFolder(salaries))

	// Out of a restricted folder and back into it.
	s.shift(t, ada, page, inProject(p), 403, "AUTH_FORBIDDEN")
	s.shift(t, mae, page, inProject(p), 403, "DELEGATION_EXCEEDED")
	s.open(t, bob, page, 404, "NOT_FOUND")
	if got := s.open(t, ada, page, 200, ""); got.where() != "HERE / Salaries / Pay" || !got.UpdatedAt.Equal(page.UpdatedAt) {
		t.Errorf("the refusals left the page at %q since %v", got.where(), got.UpdatedAt)
	}
	page, _ = s.shift(t, sam, page, inProject(p), 200, "")
	s.open(t, bob, page, 200, "")
	s.shift(t, ada, page, inFolder(salaries), 403, "AUTH_FORBIDDEN")
	page, _ = s.shift(t, sam, page, inFolder(salaries), 200, "")
	s.open(t, bob, page, 404, "NOT_FOUND")

	// The Trash is no way around that.
	gone := s.discard(t, ada, "page", page.ID)
	s.restore(t, ada, gone, below(""), 403, "AUTH_FORBIDDEN")
	s.requireTrash(t, ada, "page Pay in HERE restore")
	s.restore(t, ada, gone, "", 204, "")
	s.open(t, bob, page, 404, "NOT_FOUND")

	// The owner of a page may share it, and what chose its audience takes it along.
	mine := s.newPage(t, ada, "Mine", inFolder(salaries))
	s.shift(t, ada, mine, inProject(p), 200, "")
	s.open(t, bob, mine, 200, "")
	fixed := s.newPage(t, s.owner, "Fixed", inFolder(salaries))
	s.share(t, s.owner, fixed, "restricted", []string{selecting(adaID, "page.edit")}, 200, "")
	s.shift(t, ada, s.open(t, ada, fixed, 200, ""), inProject(p), 200, "")
	s.open(t, bob, fixed, 404, "NOT_FOUND")

	// Places with the same readers are alike, whatever else these may do there.
	near, quiet := s.folder(t, p, "Near", ""), s.folder(t, p, "Quiet", "")
	readerID, reader := s.member(t, "page-places-reader", roles["Member"])
	s.assign(t, quiet.ID, readerID, roles["Guest"])
	note := s.newPage(t, s.owner, "Note", inProject(p))
	for _, place := range []string{inFolder(near), inFolder(quiet), inProject(other), inProject(p)} {
		note, _ = s.shift(t, ada, note, place, 200, "")
		s.open(t, reader, note, 200, "")
	}

	// Somebody with a role in the other project alone makes the difference.
	guestID, guest := s.member(t, "page-places-guest")
	s.assign(t, other.ID, guestID, roles["Guest"])
	s.shift(t, ada, note, inProject(other), 403, "AUTH_FORBIDDEN")
	s.open(t, guest, note, 404, "NOT_FOUND")
	s.shift(t, sam, note, inProject(other), 200, "")
	s.open(t, guest, note, 200, "")
}

// testPagesBelowDeleted deletes pages with others below that the caller may not take along.
func testPagesBelowDeleted(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-below")
	p, _ := s.project(t, s.owner, "BELOW", "", 201, "")
	folder := s.folder(t, p, "Docs", "")
	_, ada := s.member(t, "page-below-ada", s.roles(t)["Member"])
	top := s.newPage(t, s.owner, "Top", inFolder(folder))
	note := s.newPage(t, ada, "Secret note", inPage(s.newPage(t, s.owner, "Middle", inPage(top)))+`,"visibility":"private"`)
	remove := func(token string, p wikiPage, status int, code string) string {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "DELETE", s.path("pages/"+p.ID), "", token, status, code)
		return string(b)
	}

	seen := a.audited(t)
	if body := remove(s.owner, top, 409, "PAGE_HIDDEN_SUB_PAGES"); strings.Contains(body, note.ID) || strings.Contains(body, "Secret") {
		t.Errorf("the refusal %s names the hidden page", body)
	}
	requireAudit(t, a, seen, "page.delete", "failure PAGE_HIDDEN_SUB_PAGES "+s.w.ID+` {"page_id": "`+top.ID+`", "project_id": "`+p.ID+`"}`)
	s.requirePageTree(t, s.owner, "Docs: Top", "Docs:   Middle")
	s.requireTrash(t, s.owner)
	s.open(t, ada, note, 200, "")

	// The view of a page below is not enough to delete it.
	hers := s.newPage(t, ada, "Hers", inFolder(folder))
	reply := s.newPage(t, s.owner, "Reply", inPage(hers))
	remove(ada, hers, 409, "PAGE_HIDDEN_SUB_PAGES")
	s.open(t, s.owner, reply, 200, "")
	remove(ada, reply, 403, "AUTH_FORBIDDEN")
	// What is in the Trash already does not go along.
	s.discard(t, s.owner, "page", reply.ID)
	remove(ada, hers, 204, "")

	// A folder still takes everything.
	s.restore(t, s.owner, s.discard(t, s.owner, "folder", folder.ID), "", 204, "")
	s.discard(t, ada, "page", note.ID)
	remove(s.owner, top, 204, "")
	s.requirePageTree(t, s.owner)
}
