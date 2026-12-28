package migration_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// testArchivedWorkItems sets work items aside on a server of its own.
func testArchivedWorkItems(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("a hierarchy", func(t *testing.T) { testArchivedHierarchy(t, a) })
	t.Run("a very large hierarchy", func(t *testing.T) { testLargeArchive(t, a) })
	t.Run("read only", func(t *testing.T) { testReadOnlyItems(t, a) })
	t.Run("another workflow", func(t *testing.T) { testArchivedReplacement(t, a) })
	t.Run("rights", func(t *testing.T) { testArchiveRights(t, a) })
	t.Run("refused", func(t *testing.T) { testRefusedArchives(t, a) })
	t.Run("failures midway", func(t *testing.T) { testFailedArchives(t, a) })
}

// shelve sets a work item aside or ends that, as the owner of token last saw it in from.
func (s team) shelve(t *testing.T, token string, from workItem, archived bool, status int, code string) (workItem, []byte) {
	t.Helper()
	action := "unarchive"
	if archived {
		action = "archive"
	}
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-items/"+from.ID+"/"+action), `{"updatedAt":"`+written(from.UpdatedAt)+`"}`, token, status, code)
	return decoded[workItem](t, b), b
}

// requireArchived requires the titles of the archived work items, the newest first.
func (s team) requireArchived(t *testing.T, want ...string) {
	t.Helper()
	if got := titles(s.foundItems(t, s.owner, "archived=true")); !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("archived are %q, want %q", got, want)
	}
}

func testArchivedHierarchy(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "shelf-tree", "ATL")
	other := s.team.list(t, s.project, "Other", "")
	parent := s.newItem(t, s.list.ID, "Parent", "")
	child := s.newItem(t, other.ID, "Child", childOf(parent.ID))
	earlier := s.newItem(t, s.list.ID, "Earlier", childOf(child.ID))
	below := s.newItem(t, s.list.ID, "Below", childOf(earlier.ID))
	s.newItem(t, s.list.ID, "Beside", "")
	s.shelve(t, s.owner, s.readItem(t, s.owner, below.ID), true, 200, "")
	first, _ := s.shelve(t, s.owner, s.readItem(t, s.owner, earlier.ID), true, 200, "")
	seen, events := s.readItem(t, s.owner, parent.ID), a.state.CountEvents(t, "work_item.changed")

	archived, b := s.shelve(t, s.owner, seen, true, 200, "")
	want := seen
	want.ArchivedAt, want.UpdatedAt = archived.ArchivedAt, archived.UpdatedAt
	if !reflect.DeepEqual(archived, want) || archived.ArchivedAt == nil || time.Since(*archived.ArchivedAt).Abs() > time.Minute || !archived.UpdatedAt.After(seen.UpdatedAt) {
		t.Errorf("archived as %s, want %+v from now on", b, want)
	}
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+2 {
		t.Errorf("archiving left %d events, want one for each of the two", n-events)
	}
	if got := s.readItem(t, s.owner, child.ID); got.ArchivedAt == nil || !got.ArchivedAt.Equal(*archived.ArchivedAt) || !got.UpdatedAt.After(child.UpdatedAt) {
		t.Errorf("the sub-item is %+v, want it archived at the same time", got)
	}
	if got := s.readItem(t, s.owner, earlier.ID); !got.ArchivedAt.Equal(*first.ArchivedAt) || !got.UpdatedAt.Equal(first.UpdatedAt) {
		t.Errorf("the one archived earlier is %+v, want it as before", got)
	}
	// In no list unless asked for, but still at its address and below its parent.
	if got := titles(s.foundItems(t, s.owner, "")); !slices.Equal(got, []string{"Beside"}) || s.itemCount(t, s.owner, "projects/"+s.project.ID) != 1 {
		t.Errorf("at work are %q, want Beside alone", got)
	}
	if got := titles(s.foundItems(t, s.owner, "archived=false&query=parent")); len(got) != 0 {
		t.Errorf("finds %q among the work, want nothing", got)
	}
	s.requireArchived(t, "Below", "Earlier", "Child", "Parent")
	for query, want := range map[string][]string{"listId=" + other.ID: {"Child"}, "query=atl-1": {"Parent"}, "projectId=" + unknownID: {}} {
		if got := titles(s.foundItems(t, s.owner, "archived=true&"+query)); !slices.Equal(got, want) {
			t.Errorf("%s finds %q among the archived, want %q", query, got, want)
		}
	}
	s.itemAt(t, s.owner, "ATL-1", 200, "")
	s.requireSubItems(t, s.owner, parent.ID, 0, 0, "Child")
	s.requireParent(t, s.owner, child.ID, shownParent(parent))

	// Each deletion of the mark brings back what was marked with it.
	back, _ := s.shelve(t, s.owner, archived, false, 200, "")
	if back.ArchivedAt != nil || !back.UpdatedAt.After(archived.UpdatedAt) {
		t.Errorf("returned as %+v, want no archive date and a later update", back)
	}
	s.requireArchived(t, "Below", "Earlier")
	const by = " by shelf-tree"
	for _, i := range []workItem{parent, child} {
		entries, _ := s.history(t, s.owner, i.ID, "limit=2")
		if got := []string{entries[0].describe(), entries[1].describe()}; !slices.Equal(got, []string{"unarchived" + by, "archived" + by}) {
			t.Errorf("the history of %s says %q, want both", i.Title, got)
		}
	}
	if again, _ := s.shelve(t, s.owner, back, false, 200, ""); !reflect.DeepEqual(again, back) {
		t.Errorf("returned again as %+v, want %+v", again, back)
	}
	// One of them alone can return as well, and the rest stays.
	s.shelve(t, s.owner, back, true, 200, "")
	s.shelve(t, s.owner, s.readItem(t, s.owner, child.ID), false, 200, "")
	s.requireArchived(t, "Below", "Earlier", "Parent")
	s.shelve(t, s.owner, s.readItem(t, s.owner, child.ID), true, 200, "")
	s.shelve(t, s.owner, s.readItem(t, s.owner, parent.ID), false, 200, "")
	s.requireArchived(t, "Below", "Earlier", "Child")
}

func testReadOnlyItems(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "shelf-closed", "SHUT")
	other := s.team.list(t, s.project, "Other", "")
	next, _ := s.team.project(t, s.owner, "NEXT", selects(s.flow.ID), 201, "")
	there := s.team.list(t, next, "There", "")
	w, edge := s.draw(t, s.flow, "Pending", "Ready to Test")
	s.permit(t, s.owner, w, []matrixChange{allow(s.roles(t)["Owner"], edge)}, 200, "")
	blocks, relates := s.kindNamed(t, "Blocks"), s.kindNamed(t, "Relates to")
	top := s.newItem(t, s.list.ID, "Top", "")
	parent := s.newItem(t, s.list.ID, "Parent", childOf(top.ID))
	child := s.newItem(t, s.list.ID, "Child", childOf(parent.ID))
	free := s.newItem(t, s.list.ID, "Free", "")
	made, _ := s.link(t, s.owner, parent.ID, blocks, "outward", free.ID, 201, "")
	s.shelve(t, s.owner, s.readItem(t, s.owner, parent.ID), true, 200, "")
	child, _ = s.shelve(t, s.owner, s.readItem(t, s.owner, child.ID), false, 200, "")
	top, parent, free = s.readItem(t, s.owner, top.ID), s.readItem(t, s.owner, parent.ID), s.readItem(t, s.owner, free.ID)

	state := func() string {
		return s.itemState(t, top.ID) + s.itemState(t, parent.ID) + s.itemState(t, child.ID) + s.itemState(t, free.ID)
	}
	before := state()
	const code = "WORK_ITEM_ARCHIVED"
	s.editItem(t, s.owner, parent, `"title":"Late"`, 409, code)
	s.submit(t, s.owner, parent, edge, "", 409, code)
	s.shelve(t, s.owner, parent, true, 409, code)
	s.nest(t, s.owner, parent, "", 409, code)
	s.nest(t, s.owner, free, parent.ID, 409, code)
	s.nest(t, s.owner, child, top.ID, 409, code)
	s.addItem(t, s.owner, s.list.ID, "Late", childOf(parent.ID), 409, code)
	s.link(t, s.owner, parent.ID, relates, "outward", free.ID, 409, code)
	s.link(t, s.owner, free.ID, relates, "outward", parent.ID, 409, code)
	s.unlink(t, s.owner, free.ID, made.ID, 409, code)
	s.refuseMove(t, s.owner, other.ID, 409, code, parent)
	s.refuseMove(t, s.owner, there.ID, 409, code, parent)
	// A conflict comes first, and what is wrong with the change last.
	stale := parent
	stale.UpdatedAt = parent.CreatedAt
	s.editItem(t, s.owner, stale, `"title":"Late"`, 409, "WORK_ITEM_CHANGED")
	s.shelve(t, s.owner, stale, true, 409, "WORK_ITEM_CHANGED")
	s.editItem(t, s.owner, parent, `"typeId":"`+unknownID+`"`, 409, code)
	if after := state(); after != before {
		t.Errorf("after the refusals the work items are\n%s\nwant\n%s", after, before)
	}
	s.requireLinks(t, s.owner, free.ID, "blocked_by inward Blocked by: SHUT-2")
	// A draft that names it starts without it.
	d := s.newDraft(t, s.owner, s.list.ID, `"title":"Below",`+childOf(parent.ID))
	s.requireStart(t, s.owner, s.list.ID, "draftId="+d.ID, `{"title":"Below","customFields":{}}`, "parent Parent")

	// Within the project nothing takes it along.
	s.relocate(t, s.owner, other.ID, "", 200, "", top)
	parent, _ = s.shelve(t, s.owner, parent, false, 200, "")
	parent, _ = s.editItem(t, s.owner, parent, `"title":"In time"`, 200, "")
	s.submit(t, s.owner, parent, edge, "", 200, "")
}

// testArchivedReplacement lets a status follow another workflow while the work item is
// archived.
func testArchivedReplacement(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "shelf-mapping")
	former, next := s.staged(t, "Former"), s.staged(t, "Next")
	l := s.itemsIn(t, "MAPPED", former)
	item := l.newItem(t, l.list.ID, "Aside", "")
	item, _ = s.shelve(t, s.owner, item, true, 200, "")
	if got := s.foreseeChoice(t, s.owner, "projects/"+l.project.ID, next.ID).String(); !strings.Contains(got, "Pending 1") {
		t.Errorf("the impact is %q, want the archived work item", got)
	}
	s.patch(t, s.owner, s.refreshed(t, l.project), mapping(t, former, next, [2]string{"Pending", "Pending"}), 200, "")
	s.requireStatus(t, item.ID, next, "Pending")
	if got := s.readItem(t, s.owner, item.ID); !got.ArchivedAt.Equal(*item.ArchivedAt) {
		t.Errorf("the work item is %+v, want it still archived", got)
	}
}

func testArchiveRights(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "shelf-rights", "RITE")
	secret := s.folder(t, s.project, "Secret", "")
	inside := s.team.list(t, s.project, "Inside", secret.ID)
	id, token := s.member(t, "shelf-keeper", s.role(t, "Keeper", append(all("folder.view", "work_item.view", "work_item.create"),
		grant("archive", "CREATED_BY_ME", ""), grant("archive", "ASSIGNED_TO_ME", ""))...))
	own, _ := s.addItem(t, token, s.list.ID, "Own", "", 201, "")
	other := s.newItem(t, s.list.ID, "Other", "")
	seen := a.audited(t)
	s.shelve(t, token, other, true, 403, "AUTH_FORBIDDEN")
	stale := other
	stale.UpdatedAt = other.CreatedAt.AddDate(-1, 0, 0)
	s.shelve(t, token, stale, false, 403, "AUTH_FORBIDDEN")
	refusal := "failure AUTH_FORBIDDEN " + s.w.ID + ` {"item_id": "` + other.ID + `"}`
	requireAudit(t, a, seen, "work_item.archive", refusal)
	requireAudit(t, a, seen, "work_item.unarchive", refusal)

	// Everything that goes along needs the right. The answer does not tell what lacks it.
	s.newItem(t, s.list.ID, "Of the owner", childOf(own.ID))
	own = s.readItem(t, s.owner, own.ID)
	before := s.itemState(t, own.ID)
	_, unowned := s.shelve(t, token, own, true, 409, "WORK_ITEM_HIDDEN_SUB_ITEMS")
	mine := s.newItem(t, s.list.ID, "Mine", `"assignees":["`+id+`"]`)
	concealed := s.newItem(t, inside.ID, "Concealed", childOf(mine.ID)+`,"assignees":["`+id+`"]`)
	s.restrict(t, s.owner, secret, true, 200, "")
	mine = s.readItem(t, s.owner, mine.ID)
	if _, hidden := s.shelve(t, token, mine, true, 409, "WORK_ITEM_HIDDEN_SUB_ITEMS"); string(hidden) != string(unowned) || strings.Contains(string(hidden), "Concealed") {
		t.Errorf("a hidden sub-item answers %s, want %s", hidden, unowned)
	}
	if after := s.itemState(t, own.ID); after != before {
		t.Errorf("after the refusal the work item is\n%s\nwant\n%s", after, before)
	}
	// What is archived already does not count, and what went along does on the way back.
	s.shelve(t, s.owner, s.readItem(t, s.owner, concealed.ID), true, 200, "")
	mine, _ = s.shelve(t, token, mine, true, 200, "")
	s.shelve(t, token, mine, false, 200, "")
	own, _ = s.shelve(t, s.owner, own, true, 200, "")
	s.shelve(t, token, own, false, 409, "WORK_ITEM_HIDDEN_SUB_ITEMS")

	// The preset for members has the right, and that for guests does not.
	_, member := s.member(t, "shelf-member", s.roles(t)["Member"])
	_, guest := s.member(t, "shelf-guest", s.roles(t)["Guest"])
	s.shelve(t, guest, other, true, 403, "AUTH_FORBIDDEN")
	other, _ = s.shelve(t, member, other, true, 200, "")
	// The right needs no view of the work item itself.
	_, blind := s.member(t, "shelf-blind", s.role(t, "Blind", all("folder.view", "work_item.archive")...))
	_, b := s.shelve(t, blind, other, false, 200, "")
	requireBareItem(t, b, other.ID)
	_, neither := s.member(t, "shelf-neither", s.role(t, "Neither", all("folder.view")...))
	other = s.readItem(t, s.owner, other.ID)
	s.shelve(t, neither, other, true, 404, "NOT_FOUND")
	s.shelve(t, a.token, other, true, 403, "AUTH_FORBIDDEN")
	s.shelve(t, "", other, true, 401, "AUTH_UNAUTHENTICATED")
}

func testRefusedArchives(t *testing.T, a identityAdmin) {
	s, foreign := a.newWorkplace(t, "shelf-refusing", "NO"), a.newWorkplace(t, "shelf-refusing-elsewhere", "ELSE")
	item := s.newItem(t, s.list.ID, "Item", "")
	aside, _ := s.shelve(t, s.owner, s.newItem(t, s.list.ID, "Aside", ""), true, 200, "")
	for _, action := range []string{"archive", "unarchive"} {
		b, _ := apiHTTP(t, a.base, "POST", s.path("work-items/"+item.ID+"/"+action), `{}`, s.owner, 400, "VALIDATION_FAILED")
		requireFields(t, b, "updatedAt")
		apiHTTP(t, a.base, "POST", s.path("work-items/first/"+action), `{"updatedAt":"`+written(item.UpdatedAt)+`"}`, s.owner, 400, "BAD_REQUEST")
	}
	unknown := item
	unknown.ID = unknownID
	s.shelve(t, s.owner, unknown, true, 404, "NOT_FOUND")
	foreign.shelve(t, foreign.owner, item, true, 404, "NOT_FOUND")
	s.archive(t, s.owner, s.refreshed(t, s.project), true, 200, "")
	s.shelve(t, s.owner, item, true, 409, "PROJECT_ARCHIVED")
	s.shelve(t, s.owner, aside, false, 409, "PROJECT_ARCHIVED")
}

func testFailedArchives(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "shelf-failing", "FAIL")
	parent := s.newItem(t, s.list.ID, "Parent", "")
	child := s.newItem(t, s.list.ID, "Child", childOf(parent.ID))
	parent = s.readItem(t, s.owner, parent.ID)
	before := s.itemState(t, parent.ID) + s.itemState(t, child.ID)
	for _, table := range []string{"work_item_activities", "outbox_events"} {
		repair := a.state.FailRows(t, "INSERT", table)
		s.shelve(t, s.owner, parent, true, 500, "INTERNAL_ERROR")
		repair()
	}
	if after := s.itemState(t, parent.ID) + s.itemState(t, child.ID); after != before {
		t.Errorf("after the failures the work items are\n%s\nwant\n%s", after, before)
	}
}

// testLargeArchive archives a work item above more sub-items than a statement can have
// parameters, and looks at what a move of all of them would take. They are archived already, so that only the look at them is large.
func testLargeArchive(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "shelf-large", "MANY")
	parent := s.newItem(t, s.list.ID, "Parent", "")
	a.state.InsertSubItems(t, parent.ID, 65536, true)
	events := a.state.CountEvents(t, "work_item.changed")
	archived, _ := s.shelve(t, s.owner, parent, true, 200, "")
	s.shelve(t, s.owner, archived, false, 200, "")
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+2 {
		t.Errorf("the two changes left %d events, want one of the parent for each", n-events)
	}
	lab, _ := s.team.project(t, s.owner, "LAB", selects(s.flow.ID), 201, "")
	s.foreseeMove(t, s.owner, s.team.list(t, lab, "There", "").ID, 200, "", parent)
}
