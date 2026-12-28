package migration_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

// testDeletedWorkItems takes work items to the Trash one by one, on a server of its own.
func testDeletedWorkItems(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("a subtree", func(t *testing.T) { testDeletedSubtree(t, a) })
	t.Run("lists in the Trash", func(t *testing.T) { testDeletedPlaces(t, a) })
	t.Run("a purged list", func(t *testing.T) { testItemsOfPurgedList(t, a) })
	t.Run("who may delete", func(t *testing.T) { testDeleters(t, a) })
	t.Run("who finds them", func(t *testing.T) { testTrashReaders(t, a) })
	t.Run("an archived project", func(t *testing.T) { testDeletedFromArchive(t, a) })
	t.Run("purging", func(t *testing.T) { testPurgedItems(t, a) })
	t.Run("a purged project", func(t *testing.T) { testPurgedProjectOfItems(t, a) })
	t.Run("the cleanup", func(t *testing.T) { testExpiredItem(t, a) })
	t.Run("in use", func(t *testing.T) { testDeletedItemsInUse(t, a) })
	t.Run("races", func(t *testing.T) { testDeletionRaces(t, a) })
	t.Run("failures midway", func(t *testing.T) { testFailedDeletions(t, a) })
	t.Run("a whole history", func(t *testing.T) { testWholeHistory(t, a) })
	t.Run("the history of a deleted field", func(t *testing.T) { testDeletedFieldHistory(t, a) })
	t.Run("a hierarchy around the Trash", func(t *testing.T) { testHierarchyAroundTrash(t, a) })
}

// requireAbsent requires that the work items answer like unknown ones.
func (s team) requireAbsent(t *testing.T, items ...workItem) {
	t.Helper()
	for _, i := range items {
		s.itemAt(t, s.owner, i.Key, 404, "NOT_FOUND")
		s.editItem(t, s.owner, i, `"title":"Changed"`, 404, "NOT_FOUND")
		s.shelve(t, s.owner, i, true, 404, "NOT_FOUND")
		for _, path := range []string{"", "/activities", "/sub-items", "/relationships"} {
			apiHTTP(t, s.base, "GET", s.path("work-items/"+i.ID+path), "", s.owner, 404, "NOT_FOUND")
		}
		apiHTTP(t, s.base, "DELETE", s.path("work-items/"+i.ID), "", s.owner, 404, "NOT_FOUND")
	}
}

// latest returns the newest entries of a history, as describe writes them.
func (s team) latest(t *testing.T, token, itemID string, count int) []string {
	t.Helper()
	entries, _ := s.history(t, token, itemID, "limit=100")
	found := []string{}
	for _, e := range entries[:min(count, len(entries))] {
		found = append(found, e.describe())
	}
	return found
}

func testDeletedSubtree(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "bin-tree", "ATL")
	other := s.team.list(t, s.project, "Other", "")
	top := s.newItem(t, s.list.ID, "Top", "")
	parent := s.newItem(t, s.list.ID, "Parent", childOf(top.ID))
	child := s.newItem(t, other.ID, "Child", childOf(parent.ID))
	aside := s.newItem(t, s.list.ID, "Aside", childOf(child.ID))
	earlier := s.newItem(t, s.list.ID, "Earlier", childOf(child.ID))
	under := s.newItem(t, s.list.ID, "Below", childOf(earlier.ID))
	blocks := s.kindNamed(t, "Blocks")
	s.link(t, s.owner, top.ID, blocks, "outward", child.ID, 201, "")
	s.shelve(t, s.owner, aside, true, 200, "")

	first := s.discard(t, s.owner, "work_item", earlier.ID)
	s.requireAbsent(t, earlier, under)
	s.requireSubItems(t, s.owner, child.ID, 0, 0, "Aside")
	seen, events := a.audited(t), a.state.CountEvents(t, "work_item.changed")
	second := s.discard(t, s.owner, "work_item", parent.ID)
	requireAudit(t, a, seen, "work_item.delete", "success "+s.w.ID+` {"item_id": "`+parent.ID+`", "project_id": "`+s.project.ID+`", "deletion_id": "`+second+`"}`)
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+3 {
		t.Errorf("the deletion left %d events, want one for each of the three", n-events)
	}
	s.requireAbsent(t, parent, child, aside)
	if got := titles(s.foundItems(t, s.owner, "")); !slices.Equal(got, []string{"Top"}) || s.itemCount(t, s.owner, "projects/"+s.project.ID) != 1 {
		t.Errorf("finds %q, want Top alone", got)
	}
	s.requireArchived(t)
	s.requireSubItems(t, s.owner, top.ID, 0, 0)
	s.requireLinks(t, s.owner, top.ID)
	s.requireTrash(t, s.owner, "work_item ATL-2 Parent in ATL restore purge", "work_item ATL-5 Earlier in ATL restore purge")
	i := s.trash(t, s.owner)[0]
	if i.ID != second || i.ResourceID != parent.ID || i.ProjectID != s.project.ID || i.DeletedBy == nil || i.DeletedBy.Name != "bin-tree" || i.PurgeAt.Sub(i.DeletedAt) != 30*24*time.Hour {
		t.Errorf("the Trash shows %+v, want Parent by the owner for 30 days", i)
	}

	// A list can be anywhere else, but a work item returns to its own.
	requireField(t, s.restore(t, s.owner, second, below(s.project.ID), 400, "VALIDATION_FAILED"), "parentId")
	seen, events = a.audited(t), a.state.CountEvents(t, "work_item.changed")
	s.restore(t, s.owner, second, "", 204, "")
	requireAudit(t, a, seen, "trash.restore", "success "+s.w.ID+` {"item_id": "`+parent.ID+`", "project_id": "`+s.project.ID+`", "deletion_id": "`+second+`"}`)
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+3 {
		t.Errorf("the restore left %d events, want one for each of the three", n-events)
	}
	s.restore(t, s.owner, second, "", 404, "NOT_FOUND")
	s.requireSubItems(t, s.owner, top.ID, 0, 0, "Parent")
	s.requireSubItems(t, s.owner, parent.ID, 0, 0, "Child")
	s.requireSubItems(t, s.owner, child.ID, 0, 0, "Aside")
	s.requireArchived(t, "Aside")
	s.requireLinks(t, s.owner, top.ID, "blocks outward Blocks: ATL-3")
	s.requireAbsent(t, earlier, under)
	s.requireTrash(t, s.owner, "work_item ATL-5 Earlier in ATL restore purge")
	for _, i := range []workItem{parent, child, aside} {
		if got := s.latest(t, s.owner, i.ID, 2); !slices.Equal(got, []string{"restored by bin-tree", "deleted by bin-tree"}) {
			t.Errorf("the history of %s says %q, want both", i.Title, got)
		}
		if got := s.readItem(t, s.owner, i.ID); !got.UpdatedAt.After(i.UpdatedAt) || got.ListID != i.ListID || got.Key != i.Key || got.StatusID != i.StatusID {
			t.Errorf("returned as %+v, want %+v with a later update", got, i)
		}
	}
	s.restore(t, s.owner, first, `{"parentId":""}`, 204, "")
	s.requireSubItems(t, s.owner, child.ID, 0, 0, "Aside", "Earlier")
	s.requireSubItems(t, s.owner, earlier.ID, 0, 0, "Below")
	s.requireTrash(t, s.owner)

	// One that returns while its parent is in the Trash shows none, until that returns too.
	first = s.discard(t, s.owner, "work_item", earlier.ID)
	second = s.discard(t, s.owner, "work_item", child.ID)
	s.restore(t, s.owner, first, "", 204, "")
	s.requireParent(t, s.owner, earlier.ID, nil)
	s.restore(t, s.owner, second, "", 204, "")
	s.requireParent(t, s.owner, earlier.ID, shownParent(child))
}

// testDeletedPlaces deletes and restores lists around work items with deletions of their own.
func testDeletedPlaces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "bin-places", "SPOT")
	folder := s.folder(t, s.project, "Folder", "")
	bin := s.team.list(t, s.project, "Bin", folder.ID)
	parent := s.newItem(t, s.list.ID, "Parent", "")
	child := s.newItem(t, bin.ID, "Child", childOf(parent.ID))
	alone, kept := s.newItem(t, bin.ID, "Alone", ""), s.newItem(t, bin.ID, "Kept", "")
	both, single := s.discard(t, s.owner, "work_item", parent.ID), s.discard(t, s.owner, "work_item", alone.ID)
	for _, c := range []struct{ kind, id, line string }{{"list", bin.ID, "list Bin"}, {"folder", folder.ID, "folder Folder"}, {"project", s.project.ID, "project SPOT"}} {
		place := s.discard(t, s.owner, c.kind, c.id)
		s.requireTrash(t, s.owner, c.line+" in SPOT restore purge", "work_item SPOT-3 Alone in SPOT restore purge", "work_item SPOT-1 Parent in SPOT restore purge")
		// Neither returns to a list that is not there, not even when only a sub-item was in it.
		s.restore(t, s.owner, single, "", 409, "RESTORE_PARENT_UNAVAILABLE")
		s.restore(t, s.owner, both, "", 409, "RESTORE_PARENT_UNAVAILABLE")
		s.restore(t, s.owner, place, "", 204, "")
		if got := titles(s.foundItems(t, s.owner, "")); !slices.Equal(got, []string{"Kept"}) {
			t.Errorf("after the restore of the %s there is %q, want Kept alone", c.kind, got)
		}
	}
	s.restore(t, s.owner, single, "", 204, "")
	s.restore(t, s.owner, both, "", 204, "")
	s.requireParent(t, s.owner, child.ID, shownParent(parent))
	// What went with its list says nothing about itself.
	if got := s.latest(t, s.owner, kept.ID, 9); len(got) != 1 {
		t.Errorf("the history of Kept says %q, want its creation alone", got)
	}
}

// testItemsOfPurgedList purges a list with work items that had a deletion of their own.
func testItemsOfPurgedList(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "bin-lists", "PART")
	bin := s.team.list(t, s.project, "Bin", "")
	parent := s.newItem(t, bin.ID, "Parent", "")
	one := s.newItem(t, s.list.ID, "One", childOf(parent.ID))
	inner := s.newItem(t, s.list.ID, "Inner", childOf(one.ID))
	two := s.newItem(t, s.list.ID, "Two", childOf(parent.ID))
	lost := s.newItem(t, bin.ID, "Lost", childOf(two.ID))
	alone := s.newItem(t, bin.ID, "Alone", "")
	single, whole := s.discard(t, s.owner, "work_item", alone.ID), s.discard(t, s.owner, "work_item", parent.ID)
	a.state.BackdateDeletion(t, whole, 24*time.Hour)
	was := s.trash(t, s.owner)[1]
	s.purge(t, s.owner, s.discard(t, s.owner, "list", bin.ID), 204, "")
	for _, id := range []string{single, whole} {
		s.restore(t, s.owner, id, "", 404, "NOT_FOUND")
	}
	// What the deletion took from other lists stays in the Trash, by itself and as long as
	// before.
	left := s.trash(t, s.owner)
	slices.SortFunc(left, func(a, b trashItem) int { return strings.Compare(a.Name, b.Name) })
	if len(left) != 2 || left[0].ResourceID != one.ID || left[1].ResourceID != two.ID || !left[0].DeletedAt.Equal(was.DeletedAt) || left[0].DeletedBy == nil || !left[0].CanRestore {
		t.Fatalf("the Trash holds %+v, want One and Two as deleted at %s", left, was.DeletedAt)
	}
	s.restore(t, s.owner, left[0].ID, "", 204, "")
	s.requireParent(t, s.owner, one.ID, nil)
	s.requireSubItems(t, s.owner, one.ID, 0, 0, "Inner")
	s.requireParent(t, s.owner, inner.ID, shownParent(one))
	s.requireAbsent(t, two, lost, parent, alone)
	s.restore(t, s.owner, left[1].ID, "", 204, "")
	s.requireSubItems(t, s.owner, two.ID, 0, 0)
	s.requireTrash(t, s.owner)
}

func testDeleters(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "bin-rights", "RITE")
	secret := s.folder(t, s.project, "Secret", "")
	inside := s.team.list(t, s.project, "Inside", secret.ID)
	id, token := s.member(t, "bin-author", s.role(t, "Author", append(all("folder.view", "work_item.view", "work_item.create"),
		grant("delete", "CREATED_BY_ME", ""), grant("delete", "ASSIGNED_TO_ME", ""))...))
	remove := func(token, itemID string, status int, code string) string {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "DELETE", s.path("work-items/"+itemID), "", token, status, code)
		return string(b)
	}
	own, _ := s.addItem(t, token, s.list.ID, "Own", "", 201, "")
	other := s.newItem(t, s.list.ID, "Other", "")
	seen := a.audited(t)
	remove(token, other.ID, 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "work_item.delete", "failure AUTH_FORBIDDEN "+s.w.ID+` {"item_id": "`+other.ID+`", "project_id": "`+s.project.ID+`"}`)

	foreign := s.newItem(t, s.list.ID, "Of the owner", childOf(own.ID))
	mine := s.newItem(t, s.list.ID, "Mine", `"assignees":["`+id+`"]`)
	s.newItem(t, inside.ID, "Concealed", childOf(mine.ID)+`,"assignees":["`+id+`"]`)
	s.restrict(t, s.owner, secret, true, 200, "")
	before := s.itemState(t, own.ID) + s.itemState(t, foreign.ID) + s.itemState(t, mine.ID)
	unowned, hidden := remove(token, own.ID, 409, "WORK_ITEM_HIDDEN_SUB_ITEMS"), remove(token, mine.ID, 409, "WORK_ITEM_HIDDEN_SUB_ITEMS")
	if hidden != unowned || strings.Contains(hidden, "Concealed") {
		t.Errorf("a hidden sub-item answers %s, want %s", hidden, unowned)
	}
	if after := s.itemState(t, own.ID) + s.itemState(t, foreign.ID) + s.itemState(t, mine.ID); after != before {
		t.Errorf("after the refusals the work items are\n%s\nwant\n%s", after, before)
	}
	s.requireTrash(t, s.owner)
	// Without it, the rest is enough. What is in the Trash already does not count.
	s.discard(t, s.owner, "work_item", foreign.ID)
	s.discard(t, token, "work_item", own.ID)

	_, member := s.member(t, "bin-member", s.roles(t)["Member"])
	remove(member, other.ID, 403, "AUTH_FORBIDDEN")
	_, neither := s.member(t, "bin-neither", s.role(t, "Neither", all("folder.view")...))
	if absent := remove(neither, unknownID, 404, "NOT_FOUND"); remove(neither, other.ID, 404, "NOT_FOUND") != absent {
		t.Errorf("a hidden work item answers unlike an unknown one, which is %s", absent)
	}
	remove(a.token, other.ID, 403, "AUTH_FORBIDDEN")
	remove("", other.ID, 401, "AUTH_UNAUTHENTICATED")
	remove(s.owner, "first", 400, "BAD_REQUEST")
	elsewhere := a.newWorkplace(t, "bin-rights-elsewhere", "ELSE")
	apiHTTP(t, a.base, "DELETE", elsewhere.path("work-items/"+other.ID), "", elsewhere.owner, 404, "NOT_FOUND")
	// The right needs no view of the work item.
	_, blind := s.member(t, "bin-blind", s.role(t, "Blind", all("folder.view", "work_item.delete")...))
	remove(blind, other.ID, 204, "")
	s.requireTrash(t, blind)
}

func testTrashReaders(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "bin-readers", "READ")
	folder, secret := s.folder(t, s.project, "Folder", ""), s.folder(t, s.project, "Secret", "")
	inside, concealing := s.team.list(t, s.project, "Inside", folder.ID), s.team.list(t, s.project, "Concealing", secret.ID)
	deleting := append(all("folder.view", "work_item.view"), grant("delete", "CREATED_BY_ME", ""), grant("delete", "ASSIGNED_TO_ME", ""))
	author := s.role(t, "Author", append(slices.Clone(deleting), all("work_item.create")...)...)
	id, token := s.member(t, "bin-readers-author", author)
	_, uncreative := s.member(t, "bin-readers-uncreative", s.role(t, "Uncreative", all("folder.view", "work_item.view", "work_item.delete")...))
	_, purger := s.member(t, "bin-readers-purger", s.role(t, "Purger", all("folder.view", "work_item.view", "trash.purge")...))
	_, member := s.member(t, "bin-readers-member", s.roles(t)["Member"])
	narrow, insider := s.member(t, "bin-readers-insider")
	s.assign(t, folder.ID, narrow, s.role(t, "Insider", all("folder.view", "work_item.view", "work_item.delete", "work_item.create")...))
	_, blind := s.member(t, "bin-readers-blind", s.role(t, "Blind", all("folder.view", "work_item.delete", "trash.purge", "work_item.create")...))

	own, _ := s.addItem(t, token, s.list.ID, "Own", "", 201, "")
	mine := s.newItem(t, s.list.ID, "Mine", `"assignees":["`+id+`"]`)
	s.newItem(t, concealing.ID, "Concealed", childOf(mine.ID))
	other := s.newItem(t, inside.ID, "Other", "")
	apart := s.newItem(t, concealing.ID, "Apart", "")
	s.restrict(t, s.owner, secret, true, 200, "")
	deletions := map[string]string{}
	for _, i := range []workItem{own, mine, other, apart} {
		deletions[i.Title] = s.discard(t, s.owner, "work_item", i.ID)
	}
	// Conditions count as they did before, and a sub-item out of reach keeps the whole there.
	s.requireTrash(t, s.owner, "work_item READ-5 Apart in READ restore purge", "work_item READ-4 Other in READ restore purge", "work_item READ-2 Mine in READ restore purge", "work_item READ-1 Own in READ restore purge")
	s.requireTrash(t, token, "work_item READ-2 Mine in READ", "work_item READ-1 Own in READ restore")
	s.requireTrash(t, uncreative, "work_item READ-4 Other in READ", "work_item READ-2 Mine in READ", "work_item READ-1 Own in READ")
	s.requireTrash(t, purger, "work_item READ-4 Other in READ purge", "work_item READ-2 Mine in READ", "work_item READ-1 Own in READ purge")
	s.requireTrash(t, insider, "work_item READ-4 Other in (project) restore")
	s.requireTrash(t, member)
	s.requireTrash(t, blind)

	seen := a.audited(t)
	s.restore(t, token, deletions["Other"], "", 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "trash.restore", "failure AUTH_FORBIDDEN "+s.w.ID+` {"item_id": "`+other.ID+`", "project_id": "`+s.project.ID+`", "deletion_id": "`+deletions["Other"]+`"}`)
	s.restore(t, uncreative, deletions["Own"], "", 403, "AUTH_FORBIDDEN")
	s.restore(t, purger, deletions["Own"], "", 403, "AUTH_FORBIDDEN")
	s.purge(t, token, deletions["Own"], 403, "AUTH_FORBIDDEN")
	for _, outsider := range []string{blind, insider} {
		s.restore(t, outsider, deletions["Own"], "", 404, "NOT_FOUND")
		s.purge(t, outsider, deletions["Own"], 404, "NOT_FOUND")
	}
	s.restore(t, token, deletions["Apart"], "", 404, "NOT_FOUND")
	if b := s.restore(t, token, deletions["Mine"], "", 409, "WORK_ITEM_HIDDEN_SUB_ITEMS"); strings.Contains(string(b), "Concealed") {
		t.Errorf("the refusal names the hidden sub-item: %s", b)
	}
	s.purge(t, purger, deletions["Mine"], 409, "WORK_ITEM_HIDDEN_SUB_ITEMS")
	if n := len(s.trash(t, s.owner)); n != 4 {
		t.Errorf("after the refusals the Trash holds %d, want all four", n)
	}
	s.restore(t, token, deletions["Own"], "", 204, "")
	s.purge(t, purger, deletions["Other"], 204, "")
}

func testDeletedFromArchive(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "bin-archive", "OLD")
	item, archived := s.newItem(t, s.list.ID, "Item", ""), s.newItem(t, s.list.ID, "Archived", "")
	s.shelve(t, s.owner, archived, true, 200, "")
	back := s.discard(t, s.owner, "work_item", archived.ID)
	p := s.archive(t, s.owner, s.refreshed(t, s.project), true, 200, "")
	other := s.discard(t, s.owner, "work_item", item.ID)
	s.restore(t, s.owner, other, "", 409, "PROJECT_ARCHIVED")
	s.archive(t, s.owner, p, false, 200, "")
	s.restore(t, s.owner, other, "", 204, "")
	s.restore(t, s.owner, back, "", 204, "")
	s.requireArchived(t, "Archived")
}

func testPurgedItems(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "bin-purge", "GONE")
	related := s.field(t, "related", "Related", "work_items", "")
	size := s.field(t, "size", "Size", "select", `{"options":[{"name":"Small","color":"#0091ff"}]}`)
	s.enable(t, "projects/"+s.project.ID, activation(related, true, false, ""), activation(size, true, false, ""))
	label, _ := s.label(t, s.owner, s.project.ID, `{"name":"Label","color":"#0091ff"}`, 201, "")
	ada, _ := s.member(t, "bin-purge-ada", s.roles(t)["Member"])
	blocks := s.kindNamed(t, "Blocks")
	top := s.newItem(t, s.list.ID, "Top", "")
	gone := s.newItem(t, s.list.ID, "Gone", childOf(top.ID)+`,"labelIds":["`+label.ID+`"],"assignees":["`+ada+`"],`+setting("size", `"`+size.option(t, "Small")+`"`))
	inner := s.newItem(t, s.list.ID, "Inner", childOf(gone.ID))
	earlier := s.newItem(t, s.list.ID, "Earlier", childOf(gone.ID))
	live := s.newItem(t, s.list.ID, "Live", childOf(gone.ID))
	witness := s.newItem(t, s.list.ID, "Witness", setting("related", `["`+gone.ID+`"]`))
	s.link(t, s.owner, witness.ID, blocks, "outward", gone.ID, 201, "")
	d := s.newDraft(t, s.owner, s.list.ID, `"title":"Drafted",`+childOf(gone.ID))
	first := s.discard(t, s.owner, "work_item", earlier.ID)
	// Live returns from a deletion of its own, so the later one of its parent leaves it alone.
	returning := s.discard(t, s.owner, "work_item", live.ID)
	deletion := s.discard(t, s.owner, "work_item", gone.ID)
	s.restore(t, s.owner, returning, "", 204, "")
	past := s.latest(t, s.owner, witness.ID, 9)
	stays := s.readItem(t, s.owner, witness.ID)

	seen, events := a.audited(t), a.state.CountEvents(t, "work_item.changed")
	s.purge(t, s.owner, deletion, 204, "")
	requireAudit(t, a, seen, "trash.purge", "success "+s.w.ID+` {"item_id": "`+gone.ID+`", "project_id": "`+s.project.ID+`", "deletion_id": "`+deletion+`"}`)
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+2 {
		t.Errorf("the purge left %d events, want one for each work item that lost its parent", n-events)
	}
	s.restore(t, s.owner, deletion, "", 404, "NOT_FOUND")
	s.purge(t, s.owner, deletion, 404, "NOT_FOUND")
	s.requireAbsent(t, gone, inner)
	s.requireTrash(t, s.owner, "work_item GONE-4 Earlier in GONE restore purge")
	s.restore(t, s.owner, first, "", 204, "")
	const ended = `parent_changed by bin-purge: parent {"isHidden":true} to null`
	s.requireParent(t, s.owner, live.ID, nil)
	s.requireParent(t, s.owner, earlier.ID, nil)
	if got := s.latest(t, s.owner, live.ID, 1); !slices.Equal(got, []string{ended}) {
		t.Errorf("the history of Live says %q, want the end of its parent", got)
	}
	if got := s.latest(t, s.owner, earlier.ID, 2); !slices.Equal(got, []string{"restored by bin-purge", ended}) {
		t.Errorf("the history of Earlier says %q, want the end of its parent and the return", got)
	}

	// Nothing refers to it any more, and the history of others is as it was.
	s.requireLinks(t, s.owner, witness.ID)
	s.requireValues(t, s.owner, witness.ID, map[string]string{"related": "null", "size": "null"})
	if got := s.latest(t, s.owner, witness.ID, 9); !slices.Equal(got, past) || !strings.Contains(got[0], `"item":{"isHidden":true}`) {
		t.Errorf("the history of Witness says %q, want %q", got, past)
	}
	if got := s.readItem(t, s.owner, witness.ID); !got.UpdatedAt.Equal(stays.UpdatedAt) {
		t.Errorf("the purge changed Witness at %s", got.UpdatedAt)
	}
	s.requireSubItems(t, s.owner, top.ID, 0, 0)
	s.requireStart(t, s.owner, s.list.ID, "draftId="+d.ID, `{"title":"Drafted","customFields":{}}`, "hidden")
	s.dropKind(t, s.owner, blocks.ID, 204, "")
	s.enable(t, "projects/"+s.project.ID)
	s.undefine(t, s.owner, size.ID, 204, "")
	s.undefine(t, s.owner, related.ID, 204, "")
	if next := s.newItem(t, s.list.ID, "Next", ""); next.Key != "GONE-7" {
		t.Errorf("the next key is %s, want GONE-7", next.Key)
	}
}

// testPurgedProjectOfItems requires that a key stays reserved through both purges.
func testPurgedProjectOfItems(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "bin-projects", "ONCE")
	purged, kept := s.newItem(t, s.list.ID, "Purged", ""), s.newItem(t, s.list.ID, "Kept", "")
	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", purged.ID), 204, "")
	s.discard(t, s.owner, "work_item", kept.ID)
	s.purge(t, s.owner, s.discard(t, s.owner, "project", s.project.ID), 204, "")
	s.requireTrash(t, s.owner)
	for _, key := range []string{"ONCE-1", "ONCE-2"} {
		s.itemAt(t, s.owner, key, 404, "NOT_FOUND")
	}
	s.team.project(t, s.owner, "ONCE", "", 409, "PROJECT_IDENTIFIER_TAKEN")
}

// testExpiredItem lets the cleanup remove a work item in the name of nobody.
func testExpiredItem(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "bin-cleanup", "LATE")
	parent := s.newItem(t, s.list.ID, "Parent", "")
	child := s.newItem(t, s.list.ID, "Child", childOf(parent.ID))
	young := s.newItem(t, s.list.ID, "Young", "")
	first := s.discard(t, s.owner, "work_item", child.ID)
	expired := s.discard(t, s.owner, "work_item", parent.ID)
	kept := s.discard(t, s.owner, "work_item", young.ID)
	s.restore(t, s.owner, first, "", 204, "")
	a.state.BackdateDeletion(t, expired, 30*24*time.Hour+time.Minute)
	a.state.BackdateDeletion(t, kept, 30*24*time.Hour-10*time.Minute)
	seen := support.AuditStart()
	startServer(t, append([]string{"TRASH_CLEANUP_INTERVAL=1s"}, generousLimits...)...)
	support.Poll(t, 30*time.Second, "the purge", func() bool { return len(s.trash(t, s.owner)) == 1 })
	details := []string{}
	for _, e := range a.state.AuditEvents(t, seen) {
		if e.Action == "trash.expire" && e.Target == s.w.ID {
			details = append(details, e.Outcome+" "+e.Actor+" "+e.Details)
		}
	}
	if want := `success  {"item_id": "` + parent.ID + `", "project_id": "` + s.project.ID + `", "deletion_id": "` + expired + `"}`; !slices.Equal(details, []string{want}) {
		t.Errorf("audited %q, want %q by nobody", details, want)
	}
	entries, _ := s.history(t, s.owner, child.ID, "limit=1")
	if got := entries[0]; got.describe() != `parent_changed by : parent {"isHidden":true} to null` || got.Actor.ID != "" {
		t.Errorf("the history says %s, want the end of the parent by nobody", got.describe())
	}
	s.restore(t, s.owner, kept, "", 204, "")
}

// testDeletedItemsInUse requires that a work item in the Trash still uses what it has.
func testDeletedItemsInUse(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "bin-using")
	former, next := s.staged(t, "Former"), s.staged(t, "Next")
	l := s.itemsIn(t, "USED", former)
	types, priorities := s.choices(t, typeCatalog), s.choices(t, priorityCatalog)
	size := s.field(t, "size", "Size", "select", `{"options":[{"name":"Small","color":"#0091ff"},{"name":"Large","color":"#0091ff"}]}`)
	s.enable(t, "projects/"+l.project.ID, activation(size, true, false, ""))
	blocks := s.kindNamed(t, "Blocks")
	other := s.newItem(t, l.list.ID, "Other", "")
	item := s.newItem(t, l.list.ID, "Item", `"typeId":"`+types[1].ID+`","priorityId":"`+priorities[0].ID+`",`+setting("size", `"`+size.option(t, "Small")+`"`))
	s.link(t, s.owner, item.ID, blocks, "outward", other.ID, 201, "")
	deletion := s.discard(t, s.owner, "work_item", item.ID)
	s.enable(t, "projects/"+l.project.ID)
	refuse := func() {
		t.Helper()
		s.dropChoice(t, typeCatalog, s.owner, types[1].ID, 409, "WORK_ITEM_TYPE_IN_USE")
		s.dropChoice(t, priorityCatalog, s.owner, priorities[0].ID, 409, "WORK_ITEM_PRIORITY_IN_USE")
		s.dropKind(t, s.owner, blocks.ID, 409, "RELATIONSHIP_KIND_IN_USE")
		s.undefine(t, s.owner, size.ID, 409, "CUSTOM_FIELD_IN_USE")
	}
	refuse()
	// Both count for another workflow, and the one in the Trash follows it.
	if got := s.foreseeChoice(t, s.owner, "projects/"+l.project.ID, next.ID).String(); !strings.Contains(got, "Pending 2") {
		t.Errorf("the impact is %q, want both work items in Pending", got)
	}
	s.patch(t, s.owner, s.refreshed(t, l.project), selects(next.ID), 409, "STATUS_REPLACEMENT_REQUIRED")
	s.patch(t, s.owner, s.refreshed(t, l.project), mapping(t, former, next, [2]string{"Pending", "Pending"}), 200, "")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireStatus(t, item.ID, next, "Pending")
	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", item.ID), 204, "")
	s.dropChoice(t, typeCatalog, s.owner, types[1].ID, 204, "")
	s.dropChoice(t, priorityCatalog, s.owner, priorities[0].ID, 204, "")
	s.dropKind(t, s.owner, blocks.ID, 204, "")
	s.undefine(t, s.owner, size.ID, 204, "")
}

func testDeletionRaces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "bin-racing", "RACE")
	bin := s.team.list(t, s.project, "Bin", "")
	item := s.newItem(t, bin.ID, "Item", "")
	deleting := sent{"DELETE", "work-items/" + item.ID, ""}
	if got := s.race(t, [2]sent{deleting, deleting}); got != [2]int{204, 404} {
		t.Errorf("two deletions = %v, want 204 and 404", got)
	}
	restoring := sent{"POST", "trash/" + s.trash(t, s.owner)[0].ID + "/restore", ""}
	// A restore finds the list gone, or goes to the Trash with it.
	if got := s.race(t, [2]sent{restoring, {"DELETE", "lists/" + bin.ID, ""}}); got != [2]int{204, 204} {
		t.Errorf("a restore and the deletion of the list = %v, want both", got)
	}
	s.requireAbsent(t, item)
	s.requireTrash(t, s.owner, "list Bin in RACE restore purge")
	// A new sub-item goes along, or finds no parent.
	parent := s.newItem(t, s.list.ID, "Parent", "")
	adding := sent{"POST", "work-items", `{"listId":"` + s.list.ID + `","title":"Late",` + childOf(parent.ID) + `}`}
	if got := s.race(t, [2]sent{adding, {"DELETE", "work-items/" + parent.ID, ""}}); got != [2]int{201, 204} {
		t.Errorf("a sub-item and the deletion of its parent = %v, want both", got)
	}
	if got := titles(s.foundItems(t, s.owner, "")); len(got) != 0 {
		t.Errorf("finds %q, want nothing outside the Trash", got)
	}
}

func testFailedDeletions(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "bin-failing", "FAIL")
	parent := s.newItem(t, s.list.ID, "Parent", "")
	child := s.newItem(t, s.list.ID, "Child", childOf(parent.ID))
	state := func() string { return s.itemState(t, parent.ID) + s.itemState(t, child.ID) }
	before := state()
	for _, table := range []string{"work_item_activities", "outbox_events"} {
		repair := a.state.FailRows(t, "INSERT", table)
		apiHTTP(t, a.base, "DELETE", s.path("work-items/"+parent.ID), "", s.owner, 500, "INTERNAL_ERROR")
		repair()
	}
	if after := state(); after != before {
		t.Errorf("after the failures the work items are\n%s\nwant\n%s", after, before)
	}
	s.requireTrash(t, s.owner)
	deletion := s.discard(t, s.owner, "work_item", parent.ID)
	repair := a.state.FailRows(t, "INSERT", "outbox_events")
	s.restore(t, s.owner, deletion, "", 500, "INTERNAL_ERROR")
	repair()
	repair = a.state.FailRows(t, "DELETE", "work_items")
	s.purge(t, s.owner, deletion, 500, "INTERNAL_ERROR")
	repair()
	s.requireAbsent(t, parent, child)
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireSubItems(t, s.owner, parent.ID, 0, 0, "Child")
}

// testHierarchyAroundTrash archives and deletes a work item with a sub-item in the Trash. What
// is below that one stays, because it shows no parent meanwhile.
func testHierarchyAroundTrash(t *testing.T, a identityAdmin) {
	l := a.newLineage(t, "bin-gap", "GAP")
	place := l.discard(t, l.owner, "list", l.bin.ID)
	top, _ := l.shelve(t, l.owner, l.readItem(t, l.owner, l.top.ID), true, 200, "")
	l.requireArchived(t, "Top")
	l.shelve(t, l.owner, top, false, 200, "")
	alone := l.discard(t, l.owner, "work_item", l.top.ID)
	l.requireAbsent(t, l.top)
	if got := l.readItem(t, l.owner, l.kept.ID); got.Parent != nil || got.ArchivedAt != nil || !got.UpdatedAt.Equal(l.kept.UpdatedAt) {
		t.Errorf("below the gap it is %+v, want it as it was without a parent", got)
	}
	l.restore(t, l.owner, alone, "", 204, "")
	l.restore(t, l.owner, place, "", 204, "")
	l.requireWhole(t)
}
