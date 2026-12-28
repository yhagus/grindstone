package migration_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

// parentItem is the parent of a work item as one reader sees it.
type parentItem struct {
	ID, Key, Title string
	IsHidden       bool
}

// subItemPage is a page of the direct sub-items that one reader sees.
type subItemPage struct {
	pageOf[workItem]
	HiddenCount, FinishedCount int
}

// testSubItems nests work items on a server of its own.
func testSubItems(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("three levels", func(t *testing.T) { testThreeLevels(t, a) })
	t.Run("the history", func(t *testing.T) { testParentHistory(t, a) })
	t.Run("pages", func(t *testing.T) { testSubItemPages(t, a) })
	t.Run("cycles", func(t *testing.T) { testParentCycles(t, a) })
	t.Run("rights", func(t *testing.T) { testParentRights(t, a) })
	t.Run("hidden work items", func(t *testing.T) { testHiddenParents(t, a) })
	t.Run("refused parents", func(t *testing.T) { testRefusedParents(t, a) })
	t.Run("an archived project", func(t *testing.T) { testArchivedParents(t, a) })
	t.Run("failures midway", func(t *testing.T) { testFailedParents(t, a) })
	t.Run("the policy of a parent", func(t *testing.T) { testParentPolicies(t, a) })
	t.Run("required sub-items", func(t *testing.T) { testRequiredSubItems(t, a) })
	t.Run("what counts as unfinished", func(t *testing.T) { testCountedSubItems(t, a) })
	t.Run("many unfinished", func(t *testing.T) { testManyUnfinished(t, a) })
	t.Run("a parent in the Trash", func(t *testing.T) { testTrashedParents(t, a) })
	t.Run("another parent meanwhile", func(t *testing.T) { testParentsBesideTrash(t, a) })
	t.Run("a purged parent", func(t *testing.T) { testPurgedParents(t, a) })
	t.Run("an expired parent", func(t *testing.T) { testExpiredParent(t, a) })
}

// childOf writes the parent as a JSON member of a creation.
func childOf(parentID string) string { return `"parentId":"` + parentID + `"` }

// nest asks for another parent, empty for none, of the work item that the owner of token
// last saw in from.
func (s team) nest(t *testing.T, token string, from workItem, parentID string, status int, code string) (workItem, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PUT", s.path("work-items/"+from.ID+"/parent"), nesting(from, parentID), token, status, code)
	return decoded[workItem](t, b), b
}

func nesting(from workItem, parentID string) string {
	return `{"updatedAt":"` + written(from.UpdatedAt) + `",` + childOf(parentID) + `}`
}

func (s team) subItems(t *testing.T, token, itemID, query string) (subItemPage, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+itemID+"/sub-items?"+query), "", token, 200, "")
	return decoded[subItemPage](t, b), b
}

// requireSubItems requires these titles in order, how many of them are finished and how many
// more are hidden.
func (s team) requireSubItems(t *testing.T, token, itemID string, hidden, finished int, want ...string) {
	t.Helper()
	got, b := s.subItems(t, token, itemID, "limit=100")
	if !slices.Equal(titles(got.Items), append([]string{}, want...)) || got.Total != len(want) || got.HiddenCount != hidden || got.FinishedCount != finished {
		t.Errorf("the sub-items are %s, want %q with %d hidden and %d finished", b, want, hidden, finished)
	}
}

// requireParent requires that the owner of token reads parent, nil for none.
func (s team) requireParent(t *testing.T, token, itemID string, want *parentItem) {
	t.Helper()
	if got := s.readItem(t, token, itemID).Parent; !reflect.DeepEqual(got, want) {
		t.Errorf("the parent is %+v, want %+v", got, want)
	}
}

func shownParent(i workItem) *parentItem { return &parentItem{ID: i.ID, Key: i.Key, Title: i.Title} }

func testThreeLevels(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "nest-levels", "ATL")
	other := s.team.list(t, s.project, "Other", "")
	ada, _ := s.member(t, "nest-ada", s.roles(t)["Member"])
	bob, _ := s.member(t, "nest-bob", s.roles(t)["Member"])
	cleo, _ := s.member(t, "nest-cleo", s.roles(t)["Member"])
	priorities := s.choices(t, priorityCatalog)
	top := s.newItem(t, s.list.ID, "Release", `"priorityId":"`+priorities[0].ID+`","dueDate":"2026-03-31","assignees":["`+cleo+`"]`)
	events := a.state.CountEvents(t, "work_item.changed")
	middle := s.newItem(t, other.ID, "Sign in", childOf(strings.ToUpper(top.ID))+`,"priorityId":"`+priorities[1].ID+`","dueDate":"2026-03-20","assignees":["`+ada+`"]`)
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+2 {
		t.Errorf("the creation left %d events, want one for each work item", n-events)
	}
	if got := s.readItem(t, s.owner, top.ID); !got.UpdatedAt.After(top.UpdatedAt) || got.Parent != nil {
		t.Errorf("the parent is %+v, want only a later update than %+v", got, top)
	}
	a.state.PlaceWorkItem(t, middle.ID, other.ID, s.flow.status(t, "Ready to Test"))
	bottom := s.newItem(t, s.list.ID, "Button", `"priorityId":"`+priorities[2].ID+`","dueDate":"2026-03-10","assignees":["`+bob+`"]`)
	a.state.PlaceWorkItem(t, bottom.ID, s.list.ID, s.flow.status(t, "Done"))
	middleBefore, events := s.readItem(t, s.owner, middle.ID), a.state.CountEvents(t, "work_item.changed")
	nested, b := s.nest(t, s.owner, bottom, middle.ID, 200, "")
	if !reflect.DeepEqual(nested.Parent, shownParent(middle)) || !nested.UpdatedAt.After(bottom.UpdatedAt) || nested.ListID != bottom.ListID || nested.Key != "ATL-3" {
		t.Errorf("nested as %s, want the same work item below ATL-2", b)
	}
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+2 || !s.readItem(t, s.owner, middle.ID).UpdatedAt.After(middleBefore.UpdatedAt) {
		t.Errorf("the change left %d events, want one for each work item and an update of the parent", n-events)
	}

	s.requireParent(t, s.owner, top.ID, nil)
	s.requireParent(t, s.owner, middle.ID, shownParent(top))
	s.requireSubItems(t, s.owner, top.ID, 0, 0, "Sign in")
	s.requireSubItems(t, s.owner, middle.ID, 0, 1, "Button")
	s.requireSubItems(t, s.owner, bottom.ID, 0, 0)
	// Each level has its own fields, whatever the others have.
	for _, want := range []struct{ id, key, status, priority, due, people, list string }{
		{top.ID, "ATL-1", "Pending", priorities[0].ID, "2026-03-31", "nest-cleo", s.list.ID},
		{middle.ID, "ATL-2", "Ready to Test", priorities[1].ID, "2026-03-20", "nest-ada", other.ID},
		{bottom.ID, "ATL-3", "Done", priorities[2].ID, "2026-03-10", "nest-bob", s.list.ID},
	} {
		if got := s.readItem(t, s.owner, want.id); got.Key != want.key || got.Status.Name != want.status || *got.PriorityID != want.priority || *got.DueDate != want.due ||
			got.people() != want.people || got.ListID != want.list {
			t.Errorf("reads %+v, want %+v", got, want)
		}
	}
	// A list of work items shows the parents too.
	parents := map[string]*parentItem{}
	for _, i := range s.foundItems(t, s.owner, "") {
		parents[i.Key] = i.Parent
	}
	if want := map[string]*parentItem{"ATL-1": nil, "ATL-2": shownParent(top), "ATL-3": shownParent(middle)}; !reflect.DeepEqual(parents, want) {
		t.Errorf("the list shows the parents %+v, want %+v", parents, want)
	}

	// The present parent is no change, and nothing below comes along when one moves.
	if same, _ := s.nest(t, s.owner, nested, strings.ToUpper(middle.ID), 200, ""); !same.UpdatedAt.Equal(nested.UpdatedAt) {
		t.Errorf("the present parent changed the work item at %s", same.UpdatedAt)
	}
	if freed, b := s.nest(t, s.owner, s.readItem(t, s.owner, middle.ID), "", 200, ""); freed.Parent != nil {
		t.Errorf("the work item is %s, want no parent", b)
	}
	s.requireSubItems(t, s.owner, top.ID, 0, 0)
	s.requireParent(t, s.owner, bottom.ID, shownParent(middle))
}

func testParentHistory(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "nest-history", "PAST")
	first, second := s.newItem(t, s.list.ID, "First", ""), s.newItem(t, s.list.ID, "Second", "")
	child := s.newItem(t, s.list.ID, "Child", childOf(first.ID))
	created := s.creation(t, child)
	if !strings.HasSuffix(created, "; parent null to "+itemReference(first)) || !strings.HasPrefix(created, `created by nest-history: title null to "Child"`) {
		t.Errorf("the history says %s, want the creation below First", created)
	}
	child, _ = s.nest(t, s.owner, child, second.ID, 200, "")
	s.nest(t, s.owner, child, "", 200, "")
	const by = "parent_changed by nest-history: "
	s.requireItemHistory(t, s.owner, child.ID, by+"parent "+itemReference(second)+" to null", by+"parent "+itemReference(first)+" to "+itemReference(second), created)
	for _, parent := range []workItem{first, second} {
		s.requireItemHistory(t, s.owner, parent.ID, by+"sub_items "+itemReference(child)+" to null", by+"sub_items null to "+itemReference(child), s.creation(t, parent))
	}
}

func testSubItemPages(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "nest-paging", "PAGE")
	parent := s.newItem(t, s.list.ID, "Parent", "")
	last := s.newItem(t, s.list.ID, "One", "")
	for _, title := range []string{"Two", "Three"} {
		s.newItem(t, s.list.ID, title, childOf(parent.ID)+`,"description":"Long"`)
	}
	s.nest(t, s.owner, last, parent.ID, 200, "")
	// The order is that of the creation, whatever was nested last.
	s.requireSubItems(t, s.owner, parent.ID, 0, 0, "One", "Two", "Three")
	page, b := s.subItems(t, s.owner, parent.ID, "page=2&limit=2")
	if !slices.Equal(titles(page.Items), []string{"Three"}) || page.Total != 3 || page.Page != 2 || page.Limit != 2 {
		t.Errorf("the second page is %s, want Three", b)
	}
	if page.Items[0].Description != nil || !slices.Equal(page.Items[0].EditableFields, everyItemField) || !reflect.DeepEqual(page.Items[0].Parent, shownParent(parent)) {
		t.Errorf("the sub-item is %s, want what a list of work items shows", b)
	}
	if page, b := s.subItems(t, s.owner, parent.ID, "page=9"); len(page.Items) != 0 || page.Total != 3 {
		t.Errorf("a page after the last is %s, want none of three", b)
	}
	b, _ = apiHTTP(t, a.base, "GET", s.path("work-items/"+parent.ID+"/sub-items?limit=101"), "", s.owner, 400, "VALIDATION_FAILED")
	requireFields(t, b, "limit")
	for _, id := range []string{unknownID, s.list.ID} {
		apiHTTP(t, a.base, "GET", s.path("work-items/"+id+"/sub-items"), "", s.owner, 404, "NOT_FOUND")
	}
	apiHTTP(t, a.base, "GET", s.path("work-items/first/sub-items"), "", s.owner, 400, "BAD_REQUEST")
	apiHTTP(t, a.base, "GET", s.path("work-items/"+parent.ID+"/sub-items"), "", a.token, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "GET", s.path("work-items/"+parent.ID+"/sub-items"), "", "", 401, "AUTH_UNAUTHENTICATED")
}

func testParentCycles(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "nest-cycles", "LOOP")
	top := s.newItem(t, s.list.ID, "Top", "")
	middle := s.newItem(t, s.list.ID, "Middle", childOf(top.ID))
	bottom := s.newItem(t, s.list.ID, "Bottom", childOf(middle.ID))
	top = s.readItem(t, s.owner, top.ID)
	before := s.itemState(t, top.ID) + s.itemState(t, bottom.ID)
	for _, id := range []string{top.ID, strings.ToUpper(top.ID), middle.ID, bottom.ID} {
		s.nest(t, s.owner, top, id, 409, "WORK_ITEM_CYCLE")
	}
	if after := s.itemState(t, top.ID) + s.itemState(t, bottom.ID); after != before {
		t.Errorf("after the refusals the work items are\n%s\nwant\n%s", after, before)
	}
	// Two changes that would close one together.
	one, two := s.newItem(t, s.list.ID, "One", ""), s.newItem(t, s.list.ID, "Two", "")
	inner := s.newItem(t, s.list.ID, "Inner", childOf(two.ID))
	two = s.readItem(t, s.owner, two.ID)
	if got := s.race(t, [2]sent{{"PUT", "work-items/" + one.ID + "/parent", nesting(one, inner.ID)}, {"PUT", "work-items/" + two.ID + "/parent", nesting(two, one.ID)}}); got != [2]int{200, 409} {
		t.Errorf("the two changes = %v, want 200 and 409", got)
	}
	s.requireParent(t, s.owner, one.ID, shownParent(inner))
	s.requireParent(t, s.owner, two.ID, nil)
	// The same once more, so that it is not the revision that refuses.
	s.nest(t, s.owner, s.readItem(t, s.owner, two.ID), one.ID, 409, "WORK_ITEM_CYCLE")
}

func testParentRights(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "nest-rights", "RITE")
	id, token := s.member(t, "nest-planner", s.role(t, "Planner", append(all("folder.view", "work_item.view", "work_item.create"),
		grant("edit_sub_items", "CREATED_BY_ME", ""), grant("edit_sub_items", "ASSIGNED_TO_ME", ""))...))
	own, _ := s.addItem(t, token, s.list.ID, "Own", "", 201, "")
	mine := s.newItem(t, s.list.ID, "Mine", `"assignees":["`+id+`"]`)
	other := s.newItem(t, s.list.ID, "Other", "")
	seen := a.audited(t)
	s.nest(t, token, own, other.ID, 403, "AUTH_FORBIDDEN")
	s.nest(t, token, other, own.ID, 403, "AUTH_FORBIDDEN")
	// A right that is missing comes before a conflict and before what is wrong.
	stale := other
	stale.UpdatedAt = stale.CreatedAt.AddDate(-1, 0, 0)
	s.nest(t, token, stale, unknownID, 403, "AUTH_FORBIDDEN")
	refusal := func(itemID, parentID string) string {
		return "failure AUTH_FORBIDDEN " + s.w.ID + ` {"item_id": "` + itemID + `", "parent_id": "` + parentID + `"}`
	}
	requireAudit(t, a, seen, "work_item.change_parent", refusal(own.ID, other.ID), refusal(other.ID, own.ID), refusal(other.ID, unknownID))
	s.addItem(t, token, s.list.ID, "Refused", childOf(other.ID), 403, "AUTH_FORBIDDEN")
	below, _ := s.addItem(t, token, s.list.ID, "Below", childOf(own.ID), 201, "")
	s.requireParent(t, token, below.ID, shownParent(own))
	below, _ = s.nest(t, token, below, mine.ID, 200, "")

	// The former parent counts too, also for leaving it.
	below, _ = s.nest(t, s.owner, below, other.ID, 200, "")
	s.nest(t, token, below, mine.ID, 403, "AUTH_FORBIDDEN")
	s.nest(t, token, below, "", 403, "AUTH_FORBIDDEN")
	s.requireSubItems(t, s.owner, other.ID, 0, 0, "Below")

	// The right to edit sub-items needs no view of the work item itself.
	_, blind := s.member(t, "nest-blind", s.role(t, "Blind", all("folder.view", "work_item.edit_sub_items")...))
	if _, b := s.nest(t, blind, below, "", 200, ""); len(decoded[map[string]any](t, b)) != 2 || strings.Contains(string(b), "Below") {
		t.Errorf("the reply is %s, want only the ID and the update", b)
	}
	s.requireParent(t, s.owner, below.ID, nil)
	_, b := s.nest(t, blind, s.readItem(t, s.owner, below.ID), other.ID, 400, "VALIDATION_FAILED")
	requireFields(t, b, "parentId")
	_, neither := s.member(t, "nest-neither", s.role(t, "Neither", all("folder.view", "work_item.create")...))
	s.nest(t, neither, below, "", 404, "NOT_FOUND")
	s.nest(t, a.token, below, "", 403, "AUTH_FORBIDDEN")
	s.nest(t, "", below, "", 401, "AUTH_UNAUTHENTICATED")
}

func testHiddenParents(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "nest-hiding", "HIDE")
	secret := s.folder(t, s.project, "Secret", "")
	inside := s.team.list(t, s.project, "Inside", secret.ID)
	hidden := s.newItem(t, inside.ID, "Hidden plan", "")
	child := s.newItem(t, s.list.ID, "Child", childOf(hidden.ID))
	parent := s.newItem(t, s.list.ID, "Parent", "")
	concealed := s.newItem(t, inside.ID, "Concealed step", childOf(parent.ID))
	a.state.PlaceWorkItem(t, concealed.ID, inside.ID, s.flow.status(t, "Done"))
	s.newItem(t, s.list.ID, "Open step", childOf(parent.ID))
	finished := s.newItem(t, s.list.ID, "Finished step", childOf(parent.ID))
	a.state.PlaceWorkItem(t, finished.ID, s.list.ID, s.flow.status(t, "Done"))
	s.restrict(t, s.owner, secret, true, 200, "")
	_, token := s.member(t, "nest-hiding-member", s.roles(t)["Member"])

	s.requireParent(t, token, child.ID, &parentItem{IsHidden: true})
	s.requireParent(t, s.owner, child.ID, shownParent(hidden))
	// Nothing tells whether the hidden one is finished.
	s.requireSubItems(t, token, parent.ID, 1, 1, "Open step", "Finished step")
	s.requireSubItems(t, s.owner, parent.ID, 0, 2, "Concealed step", "Open step", "Finished step")
	alone, _ := apiHTTP(t, a.base, "GET", s.path("work-items/"+child.ID), "", token, 200, "")
	list, _ := apiHTTP(t, a.base, "GET", s.path("work-items"), "", token, 200, "")
	_, below := s.subItems(t, token, parent.ID, "")
	past, _ := apiHTTP(t, a.base, "GET", s.path("work-items/"+child.ID+"/activities"), "", token, 200, "")
	history, _ := apiHTTP(t, a.base, "GET", s.path("work-items/"+parent.ID+"/activities"), "", token, 200, "")
	for _, b := range [][]byte{alone, list, below, past, history} {
		for _, leak := range []string{hidden.ID, "Hidden plan", `HIDE-1"`, concealed.ID, "Concealed step", "HIDE-4"} {
			if strings.Contains(string(b), leak) {
				t.Errorf("the answer discloses %s: %s", leak, b)
			}
		}
	}
	entries, _ := s.history(t, token, child.ID, "")
	if got := entries[0].describe(); !strings.HasSuffix(got, `; parent null to {"isHidden":true}`) {
		t.Errorf("the entry reads %s, want a hidden parent", got)
	}
	apiHTTP(t, a.base, "GET", s.path("work-items/"+hidden.ID+"/sub-items"), "", token, 404, "NOT_FOUND")

	// A hidden work item answers like one that does not exist, also when it is the parent.
	child = s.readItem(t, token, child.ID)
	free := s.newItem(t, s.list.ID, "Free", "")
	_, absent := s.nest(t, token, free, unknownID, 400, "VALIDATION_FAILED")
	requireFields(t, absent, "parentId")
	if _, b := s.nest(t, token, free, hidden.ID, 400, "VALIDATION_FAILED"); string(b) != string(absent) {
		t.Errorf("a hidden parent answers %s, want %s", b, absent)
	}
	_, absent = s.addItem(t, token, s.list.ID, "Refused", childOf(unknownID), 400, "VALIDATION_FAILED")
	if _, b := s.addItem(t, token, s.list.ID, "Refused", childOf(hidden.ID), 400, "VALIDATION_FAILED"); string(b) != string(absent) {
		t.Errorf("a hidden parent of a new work item answers %s, want %s", b, absent)
	}
	// Leaving it needs the right there. Another one than the hidden parent does too.
	s.nest(t, token, child, "", 403, "AUTH_FORBIDDEN")
	s.nest(t, token, child, hidden.ID, 403, "AUTH_FORBIDDEN")
}

func testRefusedParents(t *testing.T, a identityAdmin) {
	s, foreign := a.newWorkplace(t, "nest-refusing", "NO"), a.newWorkplace(t, "nest-refusing-elsewhere", "ELSE")
	next, _ := s.team.project(t, s.owner, "NEXT", selects(s.flow.ID), 201, "")
	item, parent := s.newItem(t, s.list.ID, "Item", ""), s.newItem(t, s.list.ID, "Parent", "")
	there := s.newItem(t, s.team.list(t, next, "Next", "").ID, "There", "")
	// One person in both workspaces cannot connect them.
	a.state.AddMember(t, foreign.w.ID, s.w.OwnerID)
	foreign.assign(t, foreign.w.ID, s.w.OwnerID, foreign.roles(t)["Admin"])
	outside := foreign.newItem(t, foreign.list.ID, "Outside", "")
	for _, id := range []string{there.ID, outside.ID, unknownID, s.list.ID, "NO-2"} {
		_, b := s.nest(t, s.owner, item, id, 400, "VALIDATION_FAILED")
		requireFields(t, b, "parentId")
		_, b = s.addItem(t, s.owner, s.list.ID, "Refused", childOf(id), 400, "VALIDATION_FAILED")
		requireFields(t, b, "parentId")
	}
	// Everything that is wrong with a new work item comes at once.
	_, b := s.addItem(t, s.owner, s.list.ID, "Refused", childOf(there.ID)+`,"typeId":"`+unknownID+`"`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "parentId", "typeId")
	b, _ = apiHTTP(t, a.base, "PUT", s.path("work-items/"+item.ID+"/parent"), `{}`, s.owner, 400, "VALIDATION_FAILED")
	requireFields(t, b, "parentId", "updatedAt")
	apiHTTP(t, a.base, "PUT", s.path("work-items/first/parent"), nesting(item, ""), s.owner, 400, "BAD_REQUEST")
	apiHTTP(t, a.base, "PUT", foreign.path("work-items/"+item.ID+"/parent"), nesting(item, ""), s.owner, 404, "NOT_FOUND")
	missing := item
	missing.ID = unknownID
	s.nest(t, s.owner, missing, parent.ID, 404, "NOT_FOUND")
	s.editItem(t, s.owner, item, `"title":"Renamed"`, 200, "")
	s.nest(t, s.owner, item, there.ID, 409, "WORK_ITEM_CHANGED")
	if top := s.newItem(t, s.list.ID, "Top", childOf("")); top.Parent != nil || top.Key != "NO-3" {
		t.Errorf("created %+v, want NO-3 without a parent", top)
	}
	s.requireParent(t, s.owner, item.ID, nil)
	s.requireSubItems(t, s.owner, parent.ID, 0, 0)
}

func testArchivedParents(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "nest-archiving", "OLD")
	parent := s.newItem(t, s.list.ID, "Parent", "")
	child := s.newItem(t, s.list.ID, "Child", childOf(parent.ID))
	s.archive(t, s.owner, s.refreshed(t, s.project), true, 200, "")
	s.nest(t, s.owner, child, "", 409, "PROJECT_ARCHIVED")
	s.requireSubItems(t, s.owner, parent.ID, 0, 0, "Child")
}

// testFailedParents lets the database fail a change after its first statements.
func testFailedParents(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "nest-failing", "FAIL")
	parent, next := s.newItem(t, s.list.ID, "Parent", ""), s.newItem(t, s.list.ID, "Next", "")
	child := s.newItem(t, s.list.ID, "Child", childOf(parent.ID))
	state := func() string { return s.itemState(t, parent.ID) + s.itemState(t, next.ID) + s.itemState(t, child.ID) }
	before := state()
	for _, table := range []string{"work_item_activities", "outbox_events"} {
		repair := a.state.FailRows(t, "INSERT", table)
		s.nest(t, s.owner, child, next.ID, 500, "INTERNAL_ERROR")
		s.addItem(t, s.owner, s.list.ID, "Refused", childOf(parent.ID), 500, "INTERNAL_ERROR")
		repair()
	}
	if after := state(); after != before {
		t.Errorf("after the failures the work items are\n%s\nwant\n%s", after, before)
	}
	s.requireSubItems(t, s.owner, parent.ID, 0, 0, "Child")
}

// unfinishedDetail is one entry about unfinished sub-items.
type unfinishedDetail struct {
	Field              string
	Errors             []string
	Requirement        *requirement
	UnfinishedSubItems *struct {
		Items              []struct{ ID, Key, Title string }
		Total, HiddenCount int
	}
}

// requireUnfinished requires one entry about these visible sub-items and the number of
// hidden ones. need is the requirement, or nil for a question.
func requireUnfinished(t *testing.T, body []byte, need *requirement, hidden int, visible ...workItem) {
	t.Helper()
	want := unfinishedDetail{Field: "confirmed", Errors: []string{"Accept the unfinished sub-items"}}
	if need != nil {
		want = unfinishedDetail{Field: "statusId", Errors: []string{"Finish all sub-items"}, Requirement: need}
	}
	want.UnfinishedSubItems = &struct {
		Items              []struct{ ID, Key, Title string }
		Total, HiddenCount int
	}{Items: []struct{ ID, Key, Title string }{}, Total: len(visible), HiddenCount: hidden}
	for _, i := range visible {
		want.UnfinishedSubItems.Items = append(want.UnfinishedSubItems.Items, struct{ ID, Key, Title string }{i.ID, i.Key, i.Title})
	}
	if got := decoded[struct{ Details []unfinishedDetail }](t, body).Details; !reflect.DeepEqual(got, []unfinishedDetail{want}) {
		t.Errorf("the answer is %s, want %+v about %+v", body, want, want.UnfinishedSubItems)
	}
	if err := checkValue("body", decoded[any](t, body), *problem); err != nil {
		t.Error(err)
	}
}

// household is a parent in Ready to Test with a visible and a hidden sub-item in Pending. The
// worker and the owner may move it to Done, and only the owner sees the hidden one.
type household struct {
	stockedList
	w                       workflow
	edge                    transition
	inside                  node
	worker                  string
	parent, visible, hidden workItem
}

func (a identityAdmin) newHousehold(t *testing.T, slug, identifier string) household {
	t.Helper()
	s := a.newTeam(t, slug)
	w, edge := s.draw(t, s.release(t, "Delivery"), "Ready to Test", "Done")
	s.permit(t, s.owner, w, []matrixChange{allow(s.roles(t)["Owner"], edge)}, 200, "")
	h := household{stockedList: s.itemsIn(t, identifier, w), w: w, edge: edge}
	secret := s.folder(t, h.project, "Secret", "")
	h.inside = s.list(t, h.project, "Inside", secret.ID)
	_, h.worker = s.worker(t, slug+"-worker", w, edge)
	h.parent = h.placed(t, w, "Ready to Test", "")
	h.visible = s.newItem(t, h.list.ID, "Visible", childOf(h.parent.ID))
	h.hidden = s.newItem(t, h.inside.ID, "Hidden", childOf(h.parent.ID))
	s.restrict(t, s.owner, secret, true, 200, "")
	return h
}

func (h *household) policy(t *testing.T, name string) {
	t.Helper()
	h.w, _ = h.alter(t, h.owner, "PATCH", "", h.reread(t, h.w), `"childrenPolicy":"`+name+`"`, 200, "")
}

// put stores a work item of the list in the status with that name.
func (h household) put(t *testing.T, i workItem, status string) {
	t.Helper()
	h.state.PlaceWorkItem(t, i.ID, i.ListID, h.w.status(t, status))
}

// refuse submits the parent, which has to stay as it is.
func (h household) refuse(t *testing.T, token, members, code string) []byte {
	t.Helper()
	return h.refuseSubmission(t, token, h.readItem(t, h.owner, h.parent.ID), h.edge, members, 409, code)
}

// accept submits the parent, requires that it is done, and puts it back.
func (h household) accept(t *testing.T, members string) {
	t.Helper()
	if moved, _ := h.submit(t, h.worker, h.readItem(t, h.owner, h.parent.ID), h.edge, members, 200, ""); moved.Status.Name != "Done" {
		t.Errorf("the parent is in %s, want Done", moved.Status.Name)
	}
	h.put(t, h.parent, "Ready to Test")
}

const accepting = `"confirmed":true`

func testParentPolicies(t *testing.T, a identityAdmin) {
	h := a.newHousehold(t, "nest-policies", "RULE")
	// A new workflow warns.
	b := h.refuse(t, h.worker, "", "TRANSITION_CONFIRMATION_REQUIRED")
	requireUnfinished(t, b, nil, 1, h.visible)
	for _, leak := range []string{h.hidden.ID, "Hidden", h.hidden.Key} {
		if strings.Contains(strings.ReplaceAll(string(b), "hiddenCount", ""), leak) {
			t.Errorf("the question discloses %s: %s", leak, b)
		}
	}
	h.refuse(t, h.worker, `"confirmed":false`, "TRANSITION_CONFIRMATION_REQUIRED")
	requireUnfinished(t, h.refuse(t, h.owner, "", "TRANSITION_CONFIRMATION_REQUIRED"), nil, 0, h.visible, h.hidden)
	h.accept(t, accepting)
	h.policy(t, "block")
	needed := requirement{Kind: "children_finished"}
	requireUnfinished(t, h.refuse(t, h.worker, "", "TRANSITION_REQUIREMENTS_UNMET"), &needed, 1, h.visible)
	requireUnfinished(t, h.refuse(t, h.worker, accepting, "TRANSITION_REQUIREMENTS_UNMET"), &needed, 1, h.visible)
	// The check of the same case answers alike.
	h.requireCheck(t, h.owner, h.w, "Ready to Test", "Done", "", h.w.with(t, "Pending"), "refused; policy block; unfinished Pending")
	// The hidden one alone still blocks.
	h.put(t, h.visible, "Done")
	requireUnfinished(t, h.refuse(t, h.worker, accepting, "TRANSITION_REQUIREMENTS_UNMET"), &needed, 1)
	h.put(t, h.hidden, "Dropped")
	h.accept(t, "")
	h.put(t, h.visible, "Pending")
	h.policy(t, "allow")
	h.accept(t, "")

	// Whoever moves the parent without a view of it learns nothing about what is below.
	h.policy(t, "warn")
	mover := h.role(t, "Mover", all("folder.view")...)
	h.permit(t, h.owner, h.w, []matrixChange{allow(mover, h.edge)}, 200, "")
	_, blind := h.member(t, "nest-policies-mover", mover)
	requireUnfinished(t, h.refuse(t, blind, "", "TRANSITION_CONFIRMATION_REQUIRED"), nil, 1)
}

// testRequiredSubItems holds a requirement against every policy and a confirmation.
func testRequiredSubItems(t *testing.T, a identityAdmin) {
	h := a.newHousehold(t, "nest-required", "MUST")
	h.w = h.require(t, h.w, h.edge, needsChildren)
	needed := h.w.Transitions[0].Requirements[0]
	for _, policy := range []string{"allow", "warn", "block"} {
		h.policy(t, policy)
		requireUnfinished(t, h.refuse(t, h.worker, "", "TRANSITION_REQUIREMENTS_UNMET"), &needed, 1, h.visible)
		requireUnfinished(t, h.refuse(t, h.worker, accepting, "TRANSITION_REQUIREMENTS_UNMET"), &needed, 1, h.visible)
	}
	h.put(t, h.visible, "Released")
	requireUnfinished(t, h.refuse(t, h.worker, accepting, "TRANSITION_REQUIREMENTS_UNMET"), &needed, 1)
	h.put(t, h.hidden, "Done")
	h.accept(t, "")
}

func testCountedSubItems(t *testing.T, a identityAdmin) {
	h := a.newHousehold(t, "nest-counting", "SUM")
	h.put(t, h.visible, "Done")
	h.put(t, h.hidden, "Done")
	// Only direct ones count.
	below := h.newItem(t, h.list.ID, "Below", childOf(h.visible.ID))
	h.accept(t, "")
	// Each counts by the category of its status in the workflow of its own list, whatever the
	// status is called.
	categories := h.categories(t)
	other, _ := h.design(t, h.owner, `{"name":"Other","statuses":[`+newStatus("Done", "#8b8d98", categories[1].ID)+","+newStatus("Pending", "#30a46c", categories[3].ID)+`]}`, 201, "")
	elsewhere, _ := h.change(t, h.owner, h.team.list(t, h.project, "Elsewhere", ""), selects(other.ID), 200, "")
	foreign := h.newItem(t, elsewhere.ID, "Foreign", childOf(h.parent.ID))
	requireUnfinished(t, h.refuse(t, h.worker, "", "TRANSITION_CONFIRMATION_REQUIRED"), nil, 0, foreign)
	h.state.PlaceWorkItem(t, foreign.ID, elsewhere.ID, other.status(t, "Pending"))
	h.accept(t, "")
	h.state.PlaceWorkItem(t, foreign.ID, elsewhere.ID, other.status(t, "Done"))
	// An archived one counts, and one in the Trash does not until it returns.
	h.shelve(t, h.owner, h.readItem(t, h.owner, foreign.ID), true, 200, "")
	h.requireSubItems(t, h.owner, h.parent.ID, 0, 2, "Visible", "Hidden", "Foreign")
	requireUnfinished(t, h.refuse(t, h.worker, "", "TRANSITION_CONFIRMATION_REQUIRED"), nil, 0, foreign)
	deletion := h.discard(t, h.owner, "list", elsewhere.ID)
	h.requireSubItems(t, h.owner, h.parent.ID, 0, 2, "Visible", "Hidden")
	h.accept(t, "")
	h.restore(t, h.owner, deletion, "", 204, "")
	h.refuse(t, h.worker, "", "TRANSITION_CONFIRMATION_REQUIRED")
	// A sub-item that leaves counts no longer.
	h.shelve(t, h.owner, h.readItem(t, h.owner, foreign.ID), false, 200, "")
	h.nest(t, h.owner, h.readItem(t, h.owner, foreign.ID), below.ID, 200, "")
	h.accept(t, "")
}

// testManyUnfinished requires that a refusal names the first fifty and counts the rest.
func testManyUnfinished(t *testing.T, a identityAdmin) {
	h := a.newHousehold(t, "nest-many", "MANY")
	last := ""
	for n := range 50 {
		last = h.newItem(t, h.list.ID, fmt.Sprintf("Step %d", n+1), childOf(h.parent.ID)).Title
	}
	b := h.refuse(t, h.worker, "", "TRANSITION_CONFIRMATION_REQUIRED")
	got := decoded[struct{ Details []unfinishedDetail }](t, b).Details[0].UnfinishedSubItems
	if len(got.Items) != 50 || got.Items[0].Title != "Visible" || got.Items[49].Title != "Step 49" || got.Total != 51 || got.HiddenCount != 1 || last != "Step 50" {
		t.Errorf("the question is %s, want Visible to Step 49 of 51 and a hidden one", b)
	}
}

// lineage is a chain of work items with a parent and a sub-item around the one that goes to
// the Trash: Top in the list, Gone in Bin within a folder, and Kept in the list again. Inner
// is below Gone in Bin too.
type lineage struct {
	workplace
	folder, bin            node
	top, gone, kept, inner workItem
}

func (a identityAdmin) newLineage(t *testing.T, slug, identifier string) lineage {
	t.Helper()
	l := lineage{workplace: a.newWorkplace(t, slug, identifier)}
	l.folder = l.team.folder(t, l.project, "Folder", "")
	l.bin = l.team.list(t, l.project, "Bin", l.folder.ID)
	l.top = l.newItem(t, l.list.ID, "Top", "")
	l.gone = l.newItem(t, l.bin.ID, "Gone", childOf(l.top.ID))
	l.kept = l.newItem(t, l.list.ID, "Kept", childOf(l.gone.ID))
	l.inner = l.newItem(t, l.bin.ID, "Inner", childOf(l.gone.ID))
	return l
}

func (l lineage) requireWhole(t *testing.T) {
	t.Helper()
	l.requireSubItems(t, l.owner, l.top.ID, 0, 0, "Gone")
	l.requireSubItems(t, l.owner, l.gone.ID, 0, 0, "Kept", "Inner")
	l.requireParent(t, l.owner, l.gone.ID, shownParent(l.top))
	l.requireParent(t, l.owner, l.kept.ID, shownParent(l.gone))
	l.requireParent(t, l.owner, l.inner.ID, shownParent(l.gone))
}

func testTrashedParents(t *testing.T, a identityAdmin) {
	l := a.newLineage(t, "nest-trashing", "BIN")
	l.requireWhole(t)
	for _, c := range []struct{ kind, id string }{{"list", l.bin.ID}, {"folder", l.folder.ID}} {
		before := l.itemState(t, l.top.ID)
		deletion := l.discard(t, l.owner, c.kind, c.id)
		l.requireSubItems(t, l.owner, l.top.ID, 0, 0)
		l.requireParent(t, l.owner, l.kept.ID, nil)
		entries, _ := l.history(t, l.owner, l.kept.ID, "")
		if got := entries[0].describe(); len(entries) != 1 || !strings.HasSuffix(got, `; parent null to {"isHidden":true}`) {
			t.Errorf("the history says %s, want only the creation below something hidden", got)
		}
		// It can return, so it still stands between the two.
		l.nest(t, l.owner, l.readItem(t, l.owner, l.top.ID), l.kept.ID, 409, "WORK_ITEM_CYCLE")
		_, b := l.nest(t, l.owner, l.kept, l.gone.ID, 400, "VALIDATION_FAILED")
		requireFields(t, b, "parentId")
		_, b = l.addItem(t, l.owner, l.list.ID, "Refused", childOf(l.gone.ID), 400, "VALIDATION_FAILED")
		requireFields(t, b, "parentId")
		l.restore(t, l.owner, deletion, "", 204, "")
		l.requireWhole(t)
		if l.itemState(t, l.top.ID) != before {
			t.Errorf("the restored %s changed the parent", c.kind)
		}
	}
	l.restore(t, l.owner, l.discard(t, l.owner, "project", l.project.ID), "", 204, "")
	l.requireWhole(t)
}

// testParentsBesideTrash changes a parent while the present one is in the Trash.
func testParentsBesideTrash(t *testing.T, a identityAdmin) {
	l := a.newLineage(t, "nest-beside", "SIDE")
	second := l.newItem(t, l.list.ID, "Second", childOf(l.gone.ID))
	_, planner := l.member(t, "nest-beside-planner", l.role(t, "Planner", all("folder.view", "work_item.view", "work_item.edit_sub_items")...))
	deletion := l.discard(t, l.owner, "folder", l.folder.ID)
	l.nest(t, planner, l.kept, l.top.ID, 200, "")
	l.nest(t, planner, second, "", 200, "")
	l.restore(t, l.owner, deletion, "", 204, "")
	l.requireParent(t, l.owner, l.kept.ID, shownParent(l.top))
	l.requireParent(t, l.owner, second.ID, nil)
	l.requireSubItems(t, l.owner, l.top.ID, 0, 0, "Gone", "Kept")
	l.requireSubItems(t, l.owner, l.gone.ID, 0, 0, "Inner")
	// The one that returned knows what left it.
	entries, _ := l.history(t, l.owner, l.gone.ID, "limit=2")
	const by = "parent_changed by nest-beside-planner: sub_items "
	if got, want := []string{entries[0].describe(), entries[1].describe()}, []string{by + itemReference(second) + " to null", by + itemReference(l.kept) + " to null"}; !slices.Equal(got, want) {
		t.Errorf("the history says %q, want %q", got, want)
	}
}

func testPurgedParents(t *testing.T, a identityAdmin) {
	l := a.newLineage(t, "nest-purging", "GONE")
	aside := l.team.list(t, l.project, "Aside", "")
	apart := l.newItem(t, aside.ID, "Apart", childOf(l.gone.ID))
	below := l.newItem(t, l.list.ID, "Below", childOf(l.kept.ID))
	kept := l.readItem(t, l.owner, l.kept.ID)
	// What is in the Trash because of another deletion loses its parent too.
	earlier := l.discard(t, l.owner, "list", aside.ID)
	deletion := l.discard(t, l.owner, "folder", l.folder.ID)
	events := a.state.CountEvents(t, "work_item.changed")
	l.purge(t, l.owner, deletion, 204, "")
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+2 {
		t.Errorf("the purge left %d events, want one for each work item that lost its parent", n-events)
	}
	l.restore(t, l.owner, earlier, "", 204, "")
	for _, i := range []workItem{l.kept, apart} {
		l.requireParent(t, l.owner, i.ID, nil)
		entries, _ := l.history(t, l.owner, i.ID, "")
		if got := entries[0].describe(); got != `parent_changed by nest-purging: parent {"isHidden":true} to null` || entries[len(entries)-1].Kind != "created" {
			t.Errorf("the history says %s, want the end of the parent", got)
		}
	}
	if got := l.readItem(t, l.owner, l.kept.ID); !got.UpdatedAt.After(kept.UpdatedAt) || got.Title != "Kept" || got.ListID != kept.ListID {
		t.Errorf("the work item is %+v, want only a later update than %+v", got, kept)
	}
	l.requireParent(t, l.owner, below.ID, shownParent(l.kept))
	l.requireSubItems(t, l.owner, l.top.ID, 0, 0)
	// Nothing stands between the two any more.
	l.nest(t, l.owner, l.readItem(t, l.owner, l.top.ID), l.kept.ID, 200, "")
	l.purge(t, l.owner, l.discard(t, l.owner, "project", l.project.ID), 204, "")
	apiHTTP(t, a.base, "GET", l.path("work-items/"+l.kept.ID), "", l.owner, 404, "NOT_FOUND")
}

// testExpiredParent lets the cleanup of the Trash end a parent in the name of nobody.
func testExpiredParent(t *testing.T, a identityAdmin) {
	l := a.newLineage(t, "nest-expiring", "LATE")
	a.state.BackdateDeletion(t, l.discard(t, l.owner, "list", l.bin.ID), 31*24*time.Hour)
	startServer(t, append([]string{"TRASH_CLEANUP_INTERVAL=1s"}, generousLimits...)...)
	var entries []activityEntry
	support.Poll(t, 30*time.Second, "the end of the parent", func() bool {
		entries, _ = l.history(t, l.owner, l.kept.ID, "")
		return len(entries) > 1
	})
	if got := entries[0]; got.describe() != `parent_changed by : parent {"isHidden":true} to null` || got.Actor.ID != "" {
		t.Errorf("the history says %s, want the end of the parent by nobody", got.describe())
	}
	l.requireParent(t, l.owner, l.kept.ID, nil)
}
