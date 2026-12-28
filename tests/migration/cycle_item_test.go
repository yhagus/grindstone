package migration_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// itemCycle is a cycle as a work item shows it.
type itemCycle struct{ ID, Name, State string }

// cycled describes the cycles as the reader of i sees them, as "Name STATE; …".
func (i workItem) cycled() string {
	if i.Cycles == nil {
		return "absent"
	}
	names := make([]string, len(i.Cycles))
	for n, c := range i.Cycles {
		names[n] = c.Name + " " + c.State
	}
	return strings.Join(names, "; ")
}

func (s team) requireCycled(t *testing.T, token, itemID, want string) workItem {
	t.Helper()
	i := s.readItem(t, token, itemID)
	if got := i.cycled(); got != want {
		t.Errorf("%s is in the cycles %q, want %q", i.Title, got, want)
	}
	return i
}

func itemIDs(items ...workItem) []string {
	ids := make([]string, len(items))
	for n, i := range items {
		ids[n] = i.ID
	}
	return ids
}

// commit asks to add work items to the cycle.
func (s team) commit(t *testing.T, token, projectID string, c cycle, ids []string, status int, code string) (cycle, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.cyclePath(projectID, "/"+c.ID+"/items"), `{"itemIds":`+jsonList(ids)+`}`, token, status, code)
	return decoded[cycle](t, b), b
}

// withdraw asks to take a work item out of the cycle.
func (s team) withdraw(t *testing.T, token, projectID string, c cycle, itemID string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.cyclePath(projectID, "/"+c.ID+"/items/"+itemID), "", token, status, code)
}

// committed returns the titles of the work items that the owner of token finds in the cycle.
func (s team) committed(t *testing.T, token, projectID string, c cycle) []string {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.cyclePath(projectID, "/"+c.ID+"/items?limit=100"), "", token, 200, "")
	page := decoded[struct {
		Items              []workItem
		Total, Page, Limit int
	}](t, b)
	if page.Total != len(page.Items) || page.Page != 1 || page.Limit != 100 {
		t.Errorf("the page is %d of %d and holds %d of %d, want all on the first of 100", page.Page, page.Limit, len(page.Items), page.Total)
	}
	return titles(page.Items)
}

// requireCommitted requires the work items of the cycle, the newest first, and that its
// progress counts as many.
func (s team) requireCommitted(t *testing.T, token, projectID string, c cycle, want ...string) {
	t.Helper()
	if got := s.committed(t, token, projectID, c); !slices.Equal(got, want) {
		t.Errorf("%s has the work items %q, want %q", c.Name, got, want)
	}
	if got := decoded[struct{ Total int }](t, s.readCycle(t, token, projectID, c.ID, 200, "").Progress).Total; got != len(want) {
		t.Errorf("the progress of %s counts %d work items, want %d", c.Name, got, len(want))
	}
}

// requireConflict requires what a refusal tells about work items in another active cycle.
func requireConflict(t *testing.T, body []byte, hidden int, visible ...workItem) {
	t.Helper()
	named := []string{}
	for _, i := range visible {
		named = append(named, `{"id":"`+i.ID+`","key":"`+i.Key+`","title":"`+i.Title+`"}`)
	}
	details := decoded[struct{ Details []json.RawMessage }](t, body).Details
	want := fmt.Sprintf(`{"field":"cycleId","errors":["Take the work items out of their active cycle first"],"conflictingItems":{"items":[%s],"total":%d,"hiddenCount":%d}}`,
		strings.Join(named, ","), len(visible), hidden)
	if len(details) != 1 || !sameJSON(t, details[0], want) {
		t.Errorf("the refusal is %s, want the detail %s", body, want)
	}
}

func testCycleItems(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "cycle-items")
	categories := s.categories(t)
	w, _ := s.design(t, s.owner, `{"name":"Whole","statuses":[`+newStatus("Pending", "#8b8d98", categories[1].ID)+","+newStatus("Doing", "#0091ff", categories[2].ID)+","+
		newStatus("Done", "#30a46c", categories[3].ID)+`]}`, 201, "")
	place := s.itemsIn(t, "WORK", w)
	p := place.project
	hours := s.scales(t)[3]
	s.chooseScale(t, p.ID, hours.ID)
	api := s.list(t, p, "API", s.folder(t, p, "Backend", "").ID)
	screens := s.list(t, p, "Screens", s.folder(t, p, "Mobile", "").ID)
	first := s.newItem(t, api.ID, "Endpoint", estimate(hours.value(t, "8")))
	second := s.newItem(t, screens.ID, "Screen", estimate(hours.value(t, "2")))
	third := s.newItem(t, screens.ID, "Button", "")
	a.state.PlaceWorkItem(t, first.ID, api.ID, w.status(t, "Doing"))
	a.state.PlaceWorkItem(t, second.ID, screens.ID, w.status(t, "Done"))
	january, february := s.newCycle(t, p.ID, "January", "2027-01-01", "2027-01-31"), s.newCycle(t, p.ID, "February", "2027-02-01", "2027-02-28")
	if got := first.cycled(); got != "" {
		t.Errorf("a new work item is in the cycles %q, want none", got)
	}

	changes := a.state.CountEvents(t, "work_item.changed")
	planned, b := s.commit(t, s.owner, p.ID, january, []string{strings.ToUpper(second.ID), first.ID, first.ID}, 200, "")
	if !planned.UpdatedAt.Equal(january.UpdatedAt) || !sameJSON(t, planned.Progress, `{"total":2,"notStarted":0,"inProgress":1,"completed":1,"cancelled":0,"estimates":{"unit":"HOURS","total":"10","completed":"2","unestimatedCount":0}}`) {
		t.Errorf("after the choice the cycle is %s, want two work items and 10 hours", b)
	}
	// One that is there already is no error and no second entry in its history.
	s.commit(t, s.owner, p.ID, january, itemIDs(third, first), 200, "")
	s.requireCommitted(t, s.owner, p.ID, january, "Button", "Screen", "Endpoint")
	s.commit(t, s.owner, p.ID, february, itemIDs(first), 200, "")
	after := s.requireCycled(t, s.owner, first.ID, "January PLANNED; February PLANNED")
	if !after.UpdatedAt.After(first.UpdatedAt) || after.Cycles[0].ID != january.ID {
		t.Errorf("the work item is %+v, want a later update and the ID of January", after)
	}
	if listed := s.foundItems(t, s.owner, "query=Endpoint"); len(listed) != 1 || listed[0].cycled() != "January PLANNED; February PLANNED" {
		t.Errorf("listed as %+v, want both cycles", listed)
	}
	b, _ = apiHTTP(t, a.base, "GET", s.cyclePath(p.ID, "/"+january.ID+"/items?page=2&limit=2"), "", s.owner, 200, "")
	if page := decoded[struct {
		Items []workItem
		Total int
	}](t, b); page.Total != 3 || !slices.Equal(titles(page.Items), []string{"Endpoint"}) || page.Items[0].Description != nil {
		t.Errorf("the second page is %s, want the oldest of three without its description", b)
	}

	// An edit of the work item leaves its cycles alone, and so does another list.
	s.editItem(t, s.owner, after, `"title":"Endpoints"`, 200, "")
	s.moveOne(t, screens.ID, s.readItem(t, s.owner, first.ID))
	s.requireCycled(t, s.owner, first.ID, "January PLANNED; February PLANNED")

	s.withdraw(t, s.owner, p.ID, january, first.ID, 204, "")
	s.withdraw(t, s.owner, p.ID, january, first.ID, 404, "NOT_FOUND")
	s.requireCycled(t, s.owner, first.ID, "February PLANNED")
	s.requireCommitted(t, s.owner, p.ID, january, "Button", "Screen")
	s.commit(t, s.owner, p.ID, january, itemIDs(first), 200, "")
	s.requireCommitted(t, s.owner, p.ID, january, "Button", "Screen", "Endpoints")

	one, both := "["+reference(january.ID, "January")+"]", "["+reference(january.ID, "January")+","+reference(february.ID, "February")+"]"
	entries, _ := s.history(t, s.owner, first.ID, "limit=100")
	got := []string{}
	for _, e := range entries {
		if text := e.describe(); strings.Contains(text, "cycles") {
			got = append(got, text)
		}
	}
	if want := []string{"updated by cycle-items: cycles [" + reference(february.ID, "February") + "] to " + both, "updated by cycle-items: cycles " + both + " to [" + reference(february.ID, "February") + "]",
		"updated by cycle-items: cycles " + one + " to " + both, "updated by cycle-items: cycles null to " + one}; !slices.Equal(got, want) {
		t.Errorf("the history tells\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	// Three first choices, one of February, a title, a move, a removal and a return.
	if got := a.state.CountEvents(t, "work_item.changed") - changes; got != 8 {
		t.Errorf("%d changes were announced, want 8", got)
	}

	// The end of a planned cycle leaves the work items, and an archived one does not count.
	s.shelve(t, s.owner, s.readItem(t, s.owner, third.ID), true, 200, "")
	s.requireCommitted(t, s.owner, p.ID, january, "Screen", "Endpoints")
	s.requireCycled(t, s.owner, third.ID, "January PLANNED")
	s.dropCycle(t, s.owner, p.ID, january.ID, 204, "")
	s.requireCycled(t, s.owner, second.ID, "")
	s.requireCycled(t, s.owner, first.ID, "February PLANNED")
	// A closed cycle is no longer part of what the work item shows.
	s.startCycle(t, s.owner, p.ID, february.ID, 200, "")
	s.closeCycle(t, s.owner, p.ID, february, "", 200, "")
	s.requireCycled(t, s.owner, first.ID, "")
	s.commit(t, s.owner, p.ID, february, itemIDs(second), 409, "CYCLE_CLOSED")
	s.withdraw(t, s.owner, p.ID, february, first.ID, 409, "CYCLE_CLOSED")
	s.requireCommitted(t, s.owner, p.ID, february, "Endpoints")
}

func testOneActiveCycle(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "cycle-active", "ONE")
	p := s.project.ID
	closed := s.folder(t, s.project, "Closed", "")
	secret := s.team.list(t, s.project, "Secret", closed.ID)
	s.allowParallel(t, s.owner, p, true, 200, "")
	backend, mobile := s.newCycle(t, p, "Backend", "2027-01-01", "2027-01-31"), s.newCycle(t, p, "Mobile", "2027-01-15", "2027-02-15")
	shared, hidden, free := s.newItem(t, s.list.ID, "Shared", ""), s.newItem(t, secret.ID, "Hidden", ""), s.newItem(t, s.list.ID, "Free", "")
	s.commit(t, s.owner, p, backend, itemIDs(shared, hidden), 200, "")
	s.commit(t, s.owner, p, mobile, itemIDs(shared, hidden, free), 200, "")
	managerID, manager := s.member(t, "cycle-active-manager", s.roles(t)["Admin"])
	s.assign(t, closed.ID, managerID, s.role(t, "Blind", all("cycle.manage")...))

	s.startCycle(t, manager, p, backend.ID, 200, "")
	s.requireCycled(t, s.owner, shared.ID, "Backend ACTIVE; Mobile PLANNED")
	_, b := s.startCycle(t, manager, p, mobile.ID, 409, "WORK_ITEM_IN_ACTIVE_CYCLE")
	requireConflict(t, b, 1, shared)
	_, b = s.startCycle(t, s.owner, p, mobile.ID, 409, "WORK_ITEM_IN_ACTIVE_CYCLE")
	requireConflict(t, b, 0, shared, hidden)
	if got := s.readCycle(t, s.owner, p, mobile.ID, 200, ""); got.State != "PLANNED" || got.StartedAt != nil {
		t.Errorf("after the refusal the cycle is %+v, want it planned", got)
	}
	s.withdraw(t, s.owner, p, mobile, shared.ID, 204, "")
	s.withdraw(t, s.owner, p, mobile, hidden.ID, 204, "")
	s.startCycle(t, manager, p, mobile.ID, 200, "")

	// All of a choice or nothing.
	late := s.newItem(t, s.list.ID, "Late", "")
	_, b = s.commit(t, s.owner, p, mobile, itemIDs(late, shared), 409, "WORK_ITEM_IN_ACTIVE_CYCLE")
	requireConflict(t, b, 0, shared)
	s.requireCycled(t, s.owner, late.ID, "")
	s.requireCommitted(t, s.owner, p, mobile, "Free")
	s.withdraw(t, s.owner, p, backend, shared.ID, 204, "")
	s.commit(t, s.owner, p, mobile, itemIDs(late, shared), 200, "")
	s.requireCycled(t, s.owner, shared.ID, "Mobile ACTIVE")
	// A planned one can have it besides.
	next := s.newCycle(t, p, "Next", "2027-03-01", "2027-03-31")
	s.commit(t, s.owner, p, next, itemIDs(shared), 200, "")
	s.requireCycled(t, s.owner, shared.ID, "Mobile ACTIVE; Next PLANNED")
}

func testRefusedCycleItems(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "cycle-refused-items", "MINE")
	p := s.project.ID
	c := s.newCycle(t, p, "Cycle", "2027-01-01", "2027-01-31")
	other := s.itemsIn(t, "THEIRS", s.flow)
	good, foreign := s.newItem(t, s.list.ID, "Good", ""), s.newItem(t, other.list.ID, "Foreign", "")
	trashed, archived := s.newItem(t, s.list.ID, "Trashed", ""), s.newItem(t, s.list.ID, "Archived", "")
	kept := s.newItem(t, s.list.ID, "Kept", "")
	s.commit(t, s.owner, p, c, itemIDs(kept), 200, "")
	s.discard(t, s.owner, "work_item", trashed.ID)
	s.shelve(t, s.owner, archived, true, 200, "")
	s.shelve(t, s.owner, s.readItem(t, s.owner, kept.ID), true, 200, "")

	for _, bad := range []string{foreign.ID, trashed.ID, unknownID} {
		_, b := s.commit(t, s.owner, p, c, []string{good.ID, bad}, 400, "VALIDATION_FAILED")
		requireField(t, b, "itemIds")
		s.withdraw(t, s.owner, p, c, bad, 404, "NOT_FOUND")
	}
	s.commit(t, s.owner, p, c, itemIDs(good, archived), 409, "WORK_ITEM_ARCHIVED")
	s.withdraw(t, s.owner, p, c, kept.ID, 409, "WORK_ITEM_ARCHIVED")
	s.withdraw(t, s.owner, p, c, good.ID, 404, "NOT_FOUND")
	many := make([]string, 101)
	for i := range many {
		many[i] = good.ID
	}
	for _, ids := range [][]string{{}, many} {
		_, b := s.commit(t, s.owner, p, c, ids, 400, "VALIDATION_FAILED")
		requireField(t, b, "itemIds")
	}
	s.commit(t, s.owner, p, c, []string{"first"}, 400, "VALIDATION_FAILED")
	// The cycle of another project is not there.
	s.commit(t, s.owner, other.project.ID, c, itemIDs(foreign), 404, "NOT_FOUND")
	s.requireCycled(t, s.owner, good.ID, "")
	s.requireCycled(t, s.owner, foreign.ID, "")
	s.requireCommitted(t, s.owner, p, c)

	s.archive(t, s.owner, s.readProject(t, p), true, 200, "")
	s.commit(t, s.owner, p, c, itemIDs(good), 409, "PROJECT_ARCHIVED")
	s.withdraw(t, s.owner, p, c, kept.ID, 409, "PROJECT_ARCHIVED")
}

func testCycleItemAuthority(t *testing.T, a identityAdmin) {
	s, elsewhere := a.newWorkplace(t, "cycle-choosers", "PICK"), a.newTeam(t, "cycle-choosers-elsewhere")
	p := s.project.ID
	closed := s.folder(t, s.project, "Closed", "")
	secret := s.newItem(t, s.team.list(t, s.project, "Secret", closed.ID).ID, "Secret", "")
	open, inside := s.newItem(t, s.list.ID, "Open", ""), s.newItem(t, s.list.ID, "Inside", "")
	c := s.newCycle(t, p, "Cycle", "2027-01-01", "2027-01-31")
	s.commit(t, s.owner, p, c, itemIDs(inside, secret), 200, "")
	seen := a.audited(t)

	// To manage cycles is no right to choose work items, and the other way round.
	reading := all("folder.view", "work_item.view", "work_item.view_field")
	_, planner := s.member(t, "cycle-planner", s.role(t, "Planner", append(slices.Clone(reading), all("cycle.manage")...)...))
	_, titled := s.member(t, "cycle-titled", s.role(t, "Titled", append(slices.Clone(reading), grant("edit_field", "ALL", "title"))...))
	// Whoever may not see the cycles of a work item would learn them from the answer.
	_, blind := s.member(t, "cycle-blind", s.role(t, "Blind", append(all("folder.view", "work_item.view"), grant("edit_field", "ALL", "cycles"))...))
	for _, token := range []string{planner, titled, blind} {
		s.commit(t, token, p, c, itemIDs(open), 403, "AUTH_FORBIDDEN")
		s.withdraw(t, token, p, c, inside.ID, 403, "AUTH_FORBIDDEN")
	}
	for _, outsider := range []struct {
		token  string
		status int
		code   string
	}{{elsewhere.owner, 404, "NOT_FOUND"}, {a.token, 403, "AUTH_FORBIDDEN"}, {"", 401, "AUTH_UNAUTHENTICATED"}} {
		s.commit(t, outsider.token, p, c, itemIDs(open), outsider.status, outsider.code)
		s.withdraw(t, outsider.token, p, c, inside.ID, outsider.status, outsider.code)
	}

	chooserID, chooser := s.member(t, "cycle-chooser", s.role(t, "Chooser", append(slices.Clone(reading), grant("edit_field", "ALL", "cycles"))...))
	s.assign(t, closed.ID, chooserID, s.role(t, "Nothing", all("cycle.manage")...))
	if got := s.readItem(t, chooser, open.ID).EditableFields; !slices.Equal(got, []string{"cycles"}) {
		t.Errorf("the chooser can edit %q, want the cycles", got)
	}
	// One that they may not view is like one that does not exist.
	_, b := s.commit(t, chooser, p, c, itemIDs(open, secret), 400, "VALIDATION_FAILED")
	requireField(t, b, "itemIds")
	s.withdraw(t, chooser, p, c, secret.ID, 404, "NOT_FOUND")
	s.requireCycled(t, s.owner, open.ID, "")
	s.commit(t, chooser, p, c, itemIDs(open), 200, "")
	s.withdraw(t, chooser, p, c, inside.ID, 204, "")
	s.requireCommitted(t, chooser, p, c, "Open")
	s.requireCommitted(t, s.owner, p, c, "Open", "Secret")
	entries, _ := s.history(t, s.owner, open.ID, "limit=1")
	if got := entries[0].describe(); got != "updated by cycle-chooser: cycles null to ["+reference(c.ID, "Cycle")+"]" {
		t.Errorf("the entry is %s, want the choice", got)
	}
	// The histories tell the rest.
	choice := "failure AUTH_FORBIDDEN " + s.w.ID + ` {"cycle_id": "` + c.ID + `", "item_ids": ["` + open.ID + `"], "project_id": "` + p + `"}`
	requireAudit(t, a, seen, "cycle.add_items", slices.Repeat([]string{choice}, 3)...)
	removal := "failure AUTH_FORBIDDEN " + s.w.ID + ` {"item_id": "` + inside.ID + `", "cycle_id": "` + c.ID + `", "project_id": "` + p + `"}`
	requireAudit(t, a, seen, "cycle.remove_item", slices.Repeat([]string{removal}, 3)...)
}

// testHiddenCycles keeps the cycles of a work item from readers in every place that could tell
// them.
func testHiddenCycles(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "cycle-hidden", "HIDE")
	p := s.project.ID
	away := s.itemsIn(t, "AWAY", s.flow)
	c := s.newCycle(t, p, "Cycle", "2027-01-01", "2027-01-31")
	id, token := s.member(t, "cycle-hidden-reader", s.role(t, "Reader", append(all("folder.view", "work_item.view", "work_item.create"),
		grant("view_field", "ASSIGNED_TO_ME", "cycles"), grant("edit_field", "ALL", "list"))...))
	starterID, starter := s.member(t, "cycle-hidden-starter", s.role(t, "Starter", append(all("folder.view", "work_item.view", "cycle.manage"), grant("view_field", "ASSIGNED_TO_ME", "cycles"))...))
	item, mine := s.newItem(t, s.list.ID, "Item", ""), s.newItem(t, s.list.ID, "Mine", assignment(id, id, starterID))
	s.commit(t, s.owner, p, c, itemIDs(item, mine), 200, "")
	s.requireCycled(t, token, item.ID, "absent")
	s.requireCycled(t, token, mine.ID, "Cycle PLANNED")
	s.requireCommitted(t, token, p, c, "Mine")
	s.requireItemHistory(t, token, item.ID, `created by cycle-hidden: title null to "Item"; status null to `+reference(item.StatusID, "Pending"))
	if impact, b := s.foreseeMove(t, token, away.list.ID, 200, "", s.readItem(t, token, item.ID)); impact.String() != "hidden 1" {
		t.Errorf("the impact is %s, want one hidden loss", b)
	}

	// Who starts a cycle learns only how many of them are in its way.
	s.allowParallel(t, s.owner, p, true, 200, "")
	next := s.newCycle(t, p, "Next", "2027-02-01", "2027-02-28")
	s.commit(t, s.owner, p, next, itemIDs(item, mine), 200, "")
	s.startCycle(t, s.owner, p, c.ID, 200, "")
	_, b := s.startCycle(t, starter, p, next.ID, 409, "WORK_ITEM_IN_ACTIVE_CYCLE")
	requireConflict(t, b, 1, mine)
}

func testCyclesOfAGuest(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "cycle-guests", "PART")
	p := s.project.ID
	mobile, backend := s.folder(t, s.project, "Mobile", ""), s.folder(t, s.project, "Backend", "")
	screens, api := s.team.list(t, s.project, "Screens", mobile.ID), s.team.list(t, s.project, "API", backend.ID)
	empty := s.folder(t, s.project, "Empty", "")
	screen, button, endpoint := s.newItem(t, screens.ID, "Screen", ""), s.newItem(t, screens.ID, "Button", ""), s.newItem(t, api.ID, "Endpoint", "")
	c, _ := s.cycle(t, s.owner, p, "January", "2027-01-01", "2027-01-31", `"description":"Confidential"`, 201, "")
	theirs := s.newCycle(t, p, "February", "2027-02-01", "2027-02-28")
	s.commit(t, s.owner, p, c, itemIDs(screen, endpoint), 200, "")
	s.commit(t, s.owner, p, theirs, itemIDs(endpoint), 200, "")

	guestID, guest := s.member(t, "cycle-guest")
	s.assign(t, mobile.ID, guestID, s.roles(t)["Guest"])
	s.requireCycles(t, guest, p, "January 2027-01-01..2027-01-31 PLANNED limited")
	if got := s.readCycle(t, guest, p, c.ID, 200, ""); got.Description != nil || !got.IsLimited || !sameJSON(t, got.Progress, `{"total":1,"notStarted":1,"inProgress":0,"completed":0,"cancelled":0}`) {
		t.Errorf("the guest reads %+v, want one work item and no description", got)
	}
	s.requireCommitted(t, guest, p, c, "Screen")
	s.requireCommitted(t, s.owner, p, c, "Endpoint", "Screen")
	s.readCycle(t, guest, p, theirs.ID, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", s.cyclePath(p, "/"+theirs.ID+"/items"), "", guest, 404, "NOT_FOUND")
	s.commit(t, guest, p, c, itemIDs(button), 403, "AUTH_FORBIDDEN")
	s.commit(t, guest, p, theirs, itemIDs(button), 404, "NOT_FOUND")

	// The rights in the folder are enough for what is there.
	helperID, helper := s.member(t, "cycle-helper")
	s.assign(t, mobile.ID, helperID, s.roles(t)["Member"])
	if got, _ := s.commit(t, helper, p, c, itemIDs(button), 200, ""); got.Description != nil || !got.IsLimited {
		t.Errorf("the choice answers %+v, want the limited cycle", got)
	}
	s.withdraw(t, helper, p, c, screen.ID, 204, "")
	s.withdraw(t, helper, p, c, endpoint.ID, 404, "NOT_FOUND")
	s.requireCommitted(t, guest, p, c, "Button")
	s.withdraw(t, helper, p, c, button.ID, 204, "")
	s.requireCycles(t, guest, p)

	// Somebody can reach a part of the project where no work is, or only their own work.
	watcherID, watcher := s.member(t, "cycle-watcher")
	s.assign(t, empty.ID, watcherID, s.roles(t)["Guest"])
	s.requireCycles(t, watcher, p)
	ownID, own := s.member(t, "cycle-own", s.role(t, "Own", grant("view", "ASSIGNED_TO_ME", ""), grant("view_field", "ALL", "")))
	apiHTTP(t, a.base, "GET", s.cyclePath(p, ""), "", own, 404, "NOT_FOUND")
	assigned := s.newItem(t, api.ID, "Assigned", "")
	s.editItem(t, s.owner, assigned, assignment(ownID, ownID), 200, "")
	s.requireCycles(t, own, p)
	s.commit(t, s.owner, p, theirs, itemIDs(assigned), 200, "")
	s.requireCycles(t, own, p, "February 2027-02-01..2027-02-28 PLANNED limited")
	s.requireCommitted(t, own, p, theirs, "Assigned")
}

func testMovedCycleItems(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "cycle-moves", "FROM")
	p := s.project.ID
	to := s.itemsIn(t, "TO", s.flow)
	c, next := s.newCycle(t, p, "Cycle", "2027-01-01", "2027-01-31"), s.newCycle(t, p, "Next", "2027-02-01", "2027-02-28")
	moving, plain, staying := s.newItem(t, s.list.ID, "Moving", ""), s.newItem(t, s.list.ID, "Plain", ""), s.newItem(t, s.list.ID, "Staying", "")
	s.commit(t, s.owner, p, c, itemIDs(moving, plain, staying), 200, "")
	s.commit(t, s.owner, p, next, itemIDs(moving), 200, "")
	s.startCycle(t, s.owner, p, c.ID, 200, "")
	moving, plain = s.readItem(t, s.owner, moving.ID), s.readItem(t, s.owner, plain.ID)
	if impact, b := s.foreseeMove(t, s.owner, to.list.ID, 200, "", moving, plain); impact.String() != "lost cycles Cycle 2; lost cycles Next 1; hidden 0" {
		t.Errorf("the impact is %s, want the lost cycles", b)
	}
	requireFields(t, s.refuseMapping(t, s.owner, to.list.ID, "", 409, "MOVE_MAPPING_REQUIRED", moving), "acceptDiscarded")
	s.requireCommitted(t, s.owner, p, c, "Staying", "Plain", "Moving")
	s.relocate(t, s.owner, to.list.ID, acceptingLoss, 200, "", moving, plain)
	gone := s.requireCycled(t, s.owner, moving.ID, "")
	s.requireCommitted(t, s.owner, p, c, "Staying")
	s.requireCommitted(t, s.owner, p, next)
	entries, _ := s.history(t, s.owner, moving.ID, "limit=1")
	if got := entries[0].describe(); !strings.HasSuffix(got, "; cycles ["+reference(c.ID, "Cycle")+","+reference(next.ID, "Next")+"] to null") {
		t.Errorf("the entry is %s, want the lost cycles", got)
	}
	// Its new project can plan it at once, and it does not come back into the former cycles.
	there := s.newCycle(t, to.project.ID, "There", "2027-01-01", "2027-01-31")
	s.commit(t, s.owner, to.project.ID, there, itemIDs(moving), 200, "")
	s.startCycle(t, s.owner, to.project.ID, there.ID, 200, "")
	s.relocate(t, s.owner, s.list.ID, acceptingLoss, 200, "", s.requireCycled(t, s.owner, gone.ID, "There ACTIVE"))
	s.requireCycled(t, s.owner, moving.ID, "")
	s.commit(t, s.owner, p, c, itemIDs(moving), 200, "")
	s.requireCommitted(t, s.owner, p, c, "Staying", "Moving")
}

func testTrashedCycleItems(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "cycle-trash", "BIN")
	p := s.project.ID
	s.allowParallel(t, s.owner, p, true, 200, "")
	c, next := s.newCycle(t, p, "Cycle", "2027-01-01", "2027-01-31"), s.newCycle(t, p, "Next", "2027-02-01", "2027-02-28")
	item, other := s.newItem(t, s.list.ID, "Item", ""), s.newItem(t, s.list.ID, "Other", "")
	s.commit(t, s.owner, p, c, itemIDs(item, other), 200, "")
	s.commit(t, s.owner, p, next, itemIDs(item), 200, "")
	s.startCycle(t, s.owner, p, c.ID, 200, "")
	deletion := s.discard(t, s.owner, "work_item", item.ID)
	s.requireCommitted(t, s.owner, p, c, "Other")
	// It can return, so it still takes its place.
	_, b := s.startCycle(t, s.owner, p, next.ID, 409, "WORK_ITEM_IN_ACTIVE_CYCLE")
	requireConflict(t, b, 1)
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireCommitted(t, s.owner, p, c, "Other", "Item")
	s.requireCycled(t, s.owner, item.ID, "Cycle ACTIVE; Next PLANNED")
	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", item.ID), 204, "")
	s.startCycle(t, s.owner, p, next.ID, 200, "")
	s.requireCommitted(t, s.owner, p, next)
	s.purge(t, s.owner, s.discard(t, s.owner, "project", p), 204, "")
	apiHTTP(t, a.base, "GET", s.cyclePath(p, ""), "", s.owner, 404, "NOT_FOUND")
}

// testCycleRaces lets two changes that would put one work item into two active cycles wait for
// the same workspace, and requires that one of them wins.
func testCycleRaces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "cycle-races", "RACE")
	p := s.project.ID
	s.allowParallel(t, s.owner, p, true, 200, "")
	for _, r := range []struct {
		name string
		// started are the cycles that are active before the race, and holding those that have the
		// work item.
		started, holding [2]bool
		// starts says which side starts its cycle instead of adding the work item.
		starts [2]bool
	}{
		{"two additions", [2]bool{true, true}, [2]bool{}, [2]bool{}},
		{"an addition and a start", [2]bool{true, false}, [2]bool{false, true}, [2]bool{false, true}},
		{"two starts", [2]bool{}, [2]bool{true, true}, [2]bool{true, true}},
	} {
		t.Run(r.name, func(t *testing.T) {
			for round := range 3 {
				item := s.newItem(t, s.list.ID, "Contested", "")
				var requests [2][2]string
				for side := range 2 {
					c := s.newCycle(t, p, fmt.Sprintf("Side %d of round %d", side, round), "2027-01-01", "2027-01-31")
					if r.holding[side] {
						s.commit(t, s.owner, p, c, itemIDs(item), 200, "")
					}
					if r.started[side] {
						s.startCycle(t, s.owner, p, c.ID, 200, "")
					}
					requests[side] = [2]string{s.cyclePath(p, "/"+c.ID+"/items"), `{"itemIds":["` + item.ID + `"]}`}
					if r.starts[side] {
						requests[side] = [2]string{s.cyclePath(p, "/"+c.ID+"/start"), ""}
					}
				}
				release := a.state.HoldRow(t, "workspaces", s.w.ID)
				statuses := make(chan int, 2)
				for n, request := range requests {
					go func() {
						status, _, err := tryHTTP(t.Context(), s.base, "POST", request[0], request[1], s.owner)
						if err != nil {
							t.Error(err)
						}
						statuses <- status
					}()
					a.state.AwaitBlocked(t, n+1)
				}
				release()
				if x, y := <-statuses, <-statuses; min(x, y) != 200 || max(x, y) != 409 {
					t.Errorf("the changes answer %d and %d, want one 200 and one 409", x, y)
				}
				active := slices.DeleteFunc(s.readItem(t, s.owner, item.ID).Cycles, func(c itemCycle) bool { return c.State != "ACTIVE" })
				if len(active) != 1 {
					t.Errorf("the work item is in the active cycles %+v, want one", active)
				}
			}
		})
	}
}
