package migration_test

import (
	"slices"
	"strings"
	"testing"
)

// itemModule is a module as a work item shows it.
type itemModule struct{ ID, Name string }

// grouped describes the modules as the reader of i sees them, as "Name; …".
func (i workItem) grouped() string {
	if i.Modules == nil {
		return "absent"
	}
	names := make([]string, len(i.Modules))
	for n, m := range i.Modules {
		names[n] = m.Name
	}
	return strings.Join(names, "; ")
}

func (s team) requireGrouped(t *testing.T, token, itemID, want string) workItem {
	t.Helper()
	i := s.readItem(t, token, itemID)
	if got := i.grouped(); got != want {
		t.Errorf("%s is in the modules %q, want %q", i.Title, got, want)
	}
	return i
}

// group asks to add work items to the module.
func (s team) group(t *testing.T, token, projectID string, m module, ids []string, status int, code string) (module, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.modulePath(projectID, "/"+m.ID+"/items"), `{"itemIds":`+jsonList(ids)+`}`, token, status, code)
	return decoded[module](t, b), b
}

// ungroup asks to take a work item out of the module.
func (s team) ungroup(t *testing.T, token, projectID string, m module, itemID string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.modulePath(projectID, "/"+m.ID+"/items/"+itemID), "", token, status, code)
}

// requireGroup requires the work items that the owner of token finds in the module, the newest
// first, and that its progress counts as many.
func (s team) requireGroup(t *testing.T, token, projectID string, m module, want ...string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.modulePath(projectID, "/"+m.ID+"/items?limit=100"), "", token, 200, "")
	page := decoded[struct {
		Items              []workItem
		Total, Page, Limit int
	}](t, b)
	if got := titles(page.Items); !slices.Equal(got, want) || page.Total != len(want) || page.Page != 1 || page.Limit != 100 {
		t.Errorf("%s has the work items %q of %d on page %d of %d, want %q", m.Name, got, page.Total, page.Page, page.Limit, want)
	}
	if got := decoded[struct{ Total int }](t, s.readModule(t, token, projectID, m.ID, 200, "").Progress).Total; got != len(want) {
		t.Errorf("the progress of %s counts %d work items, want %d", m.Name, got, len(want))
	}
}

func testModuleItems(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "module-items")
	categories := s.categories(t)
	w, _ := s.design(t, s.owner, `{"name":"Whole","statuses":[`+newStatus("Pending", "#8b8d98", categories[1].ID)+","+newStatus("Doing", "#0091ff", categories[2].ID)+","+
		newStatus("Done", "#30a46c", categories[3].ID)+`]}`, 201, "")
	p := s.itemsIn(t, "WORK", w).project
	hours := s.scales(t)[3]
	s.chooseScale(t, p.ID, hours.ID)
	api := s.list(t, p, "API", s.folder(t, p, "Backend", "").ID)
	screens := s.list(t, p, "Screens", s.folder(t, p, "Mobile", "").ID)
	shared := s.newItem(t, api.ID, "Checkout", estimate(hours.value(t, "8")))
	refund := s.newItem(t, api.ID, "Refund", estimate(hours.value(t, "2")))
	login := s.newItem(t, screens.ID, "Login", "")
	a.state.PlaceWorkItem(t, shared.ID, api.ID, w.status(t, "Doing"))
	a.state.PlaceWorkItem(t, refund.ID, api.ID, w.status(t, "Done"))
	payments, accounts := s.newModule(t, p.ID, "Payments"), s.newModule(t, p.ID, "Accounts")
	if got := shared.grouped(); got != "" {
		t.Errorf("a new work item is in the modules %q, want none", got)
	}

	// One work item counts in both modules.
	changes := a.state.CountEvents(t, "work_item.changed")
	filled, b := s.group(t, s.owner, p.ID, payments, []string{strings.ToUpper(refund.ID), shared.ID, shared.ID}, 200, "")
	if !filled.UpdatedAt.Equal(payments.UpdatedAt) || !sameJSON(t, filled.Progress, `{"total":2,"notStarted":0,"inProgress":1,"completed":1,"cancelled":0,"estimates":{"unit":"HOURS","total":"10","completed":"2","unestimatedCount":0}}`) {
		t.Errorf("after the choice the module is %s, want two work items and 10 hours", b)
	}
	filled, b = s.group(t, s.owner, p.ID, accounts, itemIDs(login, shared), 200, "")
	if !sameJSON(t, filled.Progress, `{"total":2,"notStarted":1,"inProgress":1,"completed":0,"cancelled":0,"estimates":{"unit":"HOURS","total":"8","completed":"0","unestimatedCount":1}}`) {
		t.Errorf("after the choice the module is %s, want two work items and 8 hours", b)
	}
	// One that is there already is no error and no second entry in its history.
	s.group(t, s.owner, p.ID, payments, itemIDs(shared), 200, "")
	s.requireGroup(t, s.owner, p.ID, payments, "Refund", "Checkout")
	s.requireGroup(t, s.owner, p.ID, accounts, "Login", "Checkout")
	after := s.requireGrouped(t, s.owner, shared.ID, "Accounts; Payments")
	if !after.UpdatedAt.After(shared.UpdatedAt) || after.Modules[0].ID != accounts.ID {
		t.Errorf("the work item is %+v, want a later update and the ID of Accounts", after)
	}
	if listed := s.foundItems(t, s.owner, "query=Checkout"); len(listed) != 1 || listed[0].grouped() != "Accounts; Payments" {
		t.Errorf("listed as %+v, want both modules", listed)
	}
	b, _ = apiHTTP(t, a.base, "GET", s.modulePath(p.ID, "/"+payments.ID+"/items?page=2&limit=1"), "", s.owner, 200, "")
	if page := decoded[struct {
		Items []workItem
		Total int
	}](t, b); page.Total != 2 || !slices.Equal(titles(page.Items), []string{"Checkout"}) || page.Items[0].Description != nil {
		t.Errorf("the second page is %s, want the older of two without its description", b)
	}

	// A cycle is apart from the modules, in both directions.
	january := s.newCycle(t, p.ID, "January", "2027-01-01", "2027-01-31")
	s.commit(t, s.owner, p.ID, january, itemIDs(shared), 200, "")
	s.requireGrouped(t, s.owner, shared.ID, "Accounts; Payments")
	// The end of one association leaves the other, the cycle, the key and the list.
	s.ungroup(t, s.owner, p.ID, payments, shared.ID, 204, "")
	s.ungroup(t, s.owner, p.ID, payments, shared.ID, 404, "NOT_FOUND")
	s.requireGroup(t, s.owner, p.ID, payments, "Refund")
	s.requireGroup(t, s.owner, p.ID, accounts, "Login", "Checkout")
	left := s.requireGrouped(t, s.owner, shared.ID, "Accounts")
	if left.Key != "WORK-1" || left.ListID != api.ID || left.cycled() != "January PLANNED" || left.StatusID != w.status(t, "Doing") {
		t.Errorf("after the removal the work item is %+v, want everything else as before", left)
	}
	s.withdraw(t, s.owner, p.ID, january, shared.ID, 204, "")

	// An edit of the work item leaves its modules alone, and so does another list.
	s.editItem(t, s.owner, s.readItem(t, s.owner, shared.ID), `"title":"Pay"`, 200, "")
	s.moveOne(t, screens.ID, s.readItem(t, s.owner, shared.ID))
	if moved := s.requireGrouped(t, s.owner, shared.ID, "Accounts"); moved.ListID != screens.ID {
		t.Errorf("the work item is in the list %s, want %s", moved.ListID, screens.ID)
	}
	s.requireGroup(t, s.owner, p.ID, accounts, "Login", "Pay")

	inPayments, inAccounts := reference(payments.ID, "Payments"), reference(accounts.ID, "Accounts")
	entries, _ := s.history(t, s.owner, shared.ID, "limit=100")
	got := []string{}
	for _, e := range entries {
		if text := e.describe(); strings.Contains(text, "modules") {
			got = append(got, text)
		}
	}
	if want := []string{"updated by module-items: modules [" + inAccounts + "," + inPayments + "] to [" + inAccounts + "]",
		"updated by module-items: modules [" + inPayments + "] to [" + inAccounts + "," + inPayments + "]",
		"updated by module-items: modules null to [" + inPayments + "]"}; !slices.Equal(got, want) {
		t.Errorf("the history tells\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	// Two choices for each module, a removal, a cycle and its end, a title and a move.
	if got := a.state.CountEvents(t, "work_item.changed") - changes; got != 9 {
		t.Errorf("%d changes were announced, want 9", got)
	}

	// An archived work item does not count, and the end of a module leaves its work items.
	s.shelve(t, s.owner, s.readItem(t, s.owner, login.ID), true, 200, "")
	s.requireGroup(t, s.owner, p.ID, accounts, "Pay")
	s.requireGrouped(t, s.owner, login.ID, "Accounts")
	s.dropModule(t, s.owner, p.ID, accounts.ID, 204, "")
	if kept := s.requireGrouped(t, s.owner, shared.ID, ""); kept.Key != "WORK-1" || kept.ListID != screens.ID {
		t.Errorf("after the end of the module the work item is %+v, want it as before", kept)
	}
	s.requireGrouped(t, s.owner, refund.ID, "Payments")
}

func testArchivedModuleItems(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "module-shelf", "SHELF")
	p := s.project.ID
	old, current := s.newModule(t, p, "Old"), s.newModule(t, p, "Current")
	first, second, third := s.newItem(t, s.list.ID, "First", ""), s.newItem(t, s.list.ID, "Second", ""), s.newItem(t, s.list.ID, "Third", "")
	s.group(t, s.owner, p, old, itemIDs(first, second), 200, "")
	s.group(t, s.owner, p, current, itemIDs(first), 200, "")
	archived := s.shelveModule(t, s.owner, p, old, true, 200, "")
	s.group(t, s.owner, p, old, itemIDs(third), 409, "MODULE_ARCHIVED")
	s.group(t, s.owner, p, old, itemIDs(first), 409, "MODULE_ARCHIVED")
	s.ungroup(t, s.owner, p, old, first.ID, 409, "MODULE_ARCHIVED")

	// The module stays readable, and its work items stay as useful as others.
	s.requireGroup(t, s.owner, p, old, "Second", "First")
	s.requireGrouped(t, s.owner, second.ID, "")
	if got := titles(s.foundItems(t, s.owner, "listId="+s.list.ID)); !slices.Equal(got, []string{"Third", "Second", "First"}) {
		t.Errorf("the list has %q, want every work item", got)
	}
	usable := s.requireGrouped(t, s.owner, first.ID, "Current")
	s.editItem(t, s.owner, usable, `"title":"Renamed"`, 200, "")
	s.group(t, s.owner, p, current, itemIDs(second), 200, "")
	entries, _ := s.history(t, s.owner, second.ID, "limit=1")
	if got, want := entries[0].describe(), "updated by module-shelf: modules ["+reference(old.ID, "Old")+"] to ["+reference(current.ID, "Current")+","+reference(old.ID, "Old")+"]"; got != want {
		t.Errorf("the entry is %s, want %s", got, want)
	}

	s.shelveModule(t, s.owner, p, archived, false, 200, "")
	s.requireGrouped(t, s.owner, first.ID, "Current; Old")
	s.requireGrouped(t, s.owner, second.ID, "Current; Old")
	s.requireGroup(t, s.owner, p, old, "Second", "Renamed")
	s.group(t, s.owner, p, old, itemIDs(third), 200, "")
	s.ungroup(t, s.owner, p, old, first.ID, 204, "")
	s.requireGroup(t, s.owner, p, old, "Third", "Second")
}

func testRefusedModuleItems(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "module-refused-items", "MINE")
	p := s.project.ID
	m := s.newModule(t, p, "Module")
	other := s.itemsIn(t, "THEIRS", s.flow)
	good, foreign := s.newItem(t, s.list.ID, "Good", ""), s.newItem(t, other.list.ID, "Foreign", "")
	trashed, archived := s.newItem(t, s.list.ID, "Trashed", ""), s.newItem(t, s.list.ID, "Archived", "")
	kept := s.newItem(t, s.list.ID, "Kept", "")
	s.group(t, s.owner, p, m, itemIDs(kept), 200, "")
	s.discard(t, s.owner, "work_item", trashed.ID)
	s.shelve(t, s.owner, archived, true, 200, "")
	s.shelve(t, s.owner, s.readItem(t, s.owner, kept.ID), true, 200, "")

	// All of a choice or nothing.
	for _, bad := range []string{foreign.ID, trashed.ID, unknownID} {
		_, b := s.group(t, s.owner, p, m, []string{good.ID, bad}, 400, "VALIDATION_FAILED")
		requireField(t, b, "itemIds")
		s.ungroup(t, s.owner, p, m, bad, 404, "NOT_FOUND")
	}
	s.group(t, s.owner, p, m, itemIDs(good, archived), 409, "WORK_ITEM_ARCHIVED")
	s.ungroup(t, s.owner, p, m, kept.ID, 409, "WORK_ITEM_ARCHIVED")
	s.ungroup(t, s.owner, p, m, good.ID, 404, "NOT_FOUND")
	for _, ids := range [][]string{{}, slices.Repeat([]string{good.ID}, 101)} {
		_, b := s.group(t, s.owner, p, m, ids, 400, "VALIDATION_FAILED")
		requireField(t, b, "itemIds")
	}
	// The module of another project is not there.
	s.group(t, s.owner, other.project.ID, m, itemIDs(foreign), 404, "NOT_FOUND")
	s.requireGrouped(t, s.owner, good.ID, "")
	s.requireGrouped(t, s.owner, foreign.ID, "")
	s.requireGroup(t, s.owner, p, m)

	s.archive(t, s.owner, s.readProject(t, p), true, 200, "")
	s.group(t, s.owner, p, m, itemIDs(good), 409, "PROJECT_ARCHIVED")
	s.ungroup(t, s.owner, p, m, kept.ID, 409, "PROJECT_ARCHIVED")
}

func testModuleItemAuthority(t *testing.T, a identityAdmin) {
	s, elsewhere := a.newWorkplace(t, "module-choosers", "PICK"), a.newTeam(t, "module-choosers-elsewhere")
	p := s.project.ID
	closed := s.folder(t, s.project, "Closed", "")
	secret := s.newItem(t, s.team.list(t, s.project, "Secret", closed.ID).ID, "Secret", "")
	open, inside := s.newItem(t, s.list.ID, "Open", ""), s.newItem(t, s.list.ID, "Inside", "")
	m := s.newModule(t, p, "Module")
	s.group(t, s.owner, p, m, itemIDs(inside, secret), 200, "")
	seen := a.audited(t)

	// To manage modules or to choose cycles is no right to choose modules.
	reading := all("folder.view", "work_item.view", "work_item.view_field")
	_, manager := s.member(t, "module-manager", s.role(t, "Manager", append(slices.Clone(reading), all("module.manage")...)...))
	_, planner := s.member(t, "module-planner", s.role(t, "Planner", append(slices.Clone(reading), grant("edit_field", "ALL", "cycles"))...))
	// Whoever may not see the modules of a work item would learn them from the answer.
	_, blind := s.member(t, "module-blind", s.role(t, "Blind", append(all("folder.view", "work_item.view"), grant("edit_field", "ALL", "modules"), grant("view_field", "ALL", "cycles"))...))
	for _, token := range []string{manager, planner, blind} {
		s.group(t, token, p, m, itemIDs(open), 403, "AUTH_FORBIDDEN")
		s.ungroup(t, token, p, m, inside.ID, 403, "AUTH_FORBIDDEN")
	}
	s.requireGrouped(t, blind, inside.ID, "absent")
	s.requireGroup(t, blind, p, m)
	s.requireItemHistory(t, blind, inside.ID, `created by module-choosers: title null to "Inside"; status null to `+reference(inside.StatusID, "Pending"))
	for _, outsider := range []struct {
		token  string
		status int
		code   string
	}{{elsewhere.owner, 404, "NOT_FOUND"}, {a.token, 403, "AUTH_FORBIDDEN"}, {"", 401, "AUTH_UNAUTHENTICATED"}} {
		s.group(t, outsider.token, p, m, itemIDs(open), outsider.status, outsider.code)
		s.ungroup(t, outsider.token, p, m, inside.ID, outsider.status, outsider.code)
	}

	chooserID, chooser := s.member(t, "module-chooser", s.role(t, "Chooser", append(slices.Clone(reading), grant("edit_field", "ALL", "modules"))...))
	s.assign(t, closed.ID, chooserID, s.role(t, "Nothing", all("module.manage")...))
	if got := s.readItem(t, chooser, open.ID).EditableFields; !slices.Equal(got, []string{"modules"}) {
		t.Errorf("the chooser can edit %q, want the modules", got)
	}
	// One that they may not view is like one that does not exist.
	_, b := s.group(t, chooser, p, m, itemIDs(open, secret), 400, "VALIDATION_FAILED")
	requireField(t, b, "itemIds")
	s.ungroup(t, chooser, p, m, secret.ID, 404, "NOT_FOUND")
	s.requireGrouped(t, s.owner, open.ID, "")
	s.group(t, chooser, p, m, itemIDs(open), 200, "")
	s.ungroup(t, chooser, p, m, inside.ID, 204, "")
	s.requireGroup(t, chooser, p, m, "Open")
	s.requireGroup(t, s.owner, p, m, "Open", "Secret")
	// The histories tell the rest.
	choice := "failure AUTH_FORBIDDEN " + s.w.ID + ` {"item_ids": ["` + open.ID + `"], "module_id": "` + m.ID + `", "project_id": "` + p + `"}`
	requireAudit(t, a, seen, "module.add_items", slices.Repeat([]string{choice}, 3)...)
	removal := "failure AUTH_FORBIDDEN " + s.w.ID + ` {"item_id": "` + inside.ID + `", "module_id": "` + m.ID + `", "project_id": "` + p + `"}`
	requireAudit(t, a, seen, "module.remove_item", slices.Repeat([]string{removal}, 3)...)
}

func testModulesOfAGuest(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "module-guests", "PART")
	p := s.project.ID
	mobile, backend := s.folder(t, s.project, "Mobile", ""), s.folder(t, s.project, "Backend", "")
	screens, api := s.team.list(t, s.project, "Screens", mobile.ID), s.team.list(t, s.project, "API", backend.ID)
	screen, button, endpoint := s.newItem(t, screens.ID, "Screen", ""), s.newItem(t, screens.ID, "Button", ""), s.newItem(t, api.ID, "Endpoint", "")
	ada, broad := s.member(t, "module-guest-ada", s.roles(t)["Member"])
	m, _ := s.module(t, s.owner, p, "Payments", `"description":"Confidential","memberIds":["`+ada+`"],"links":[{"title":"Contract","url":"https://example.test/contract"}],"dueDate":"2027-01-31"`, 201, "")
	theirs, old := s.newModule(t, p, "Infrastructure"), s.newModule(t, p, "Old")
	s.group(t, s.owner, p, m, itemIDs(screen, endpoint), 200, "")
	s.group(t, s.owner, p, theirs, itemIDs(endpoint), 200, "")
	s.group(t, s.owner, p, old, itemIDs(screen), 200, "")
	s.shelveModule(t, s.owner, p, old, true, 200, "")

	guestID, guest := s.member(t, "module-guest")
	s.assign(t, mobile.ID, guestID, s.roles(t)["Guest"])
	s.requireModules(t, guest, p, "", "Payments BACKLOG limited")
	s.requireModules(t, broad, p, "", "Infrastructure BACKLOG", "Payments BACKLOG")
	s.requireModules(t, guest, p, "?archived=true", "Old BACKLOG archived limited")
	b, _ := apiHTTP(t, a.base, "GET", s.modulePath(p, "/"+m.ID), "", guest, 200, "")
	if got := decoded[module](t, b); got.Description != nil || got.Members != nil || got.Links != nil || got.DueDate != "2027-01-31" || got.Lead == nil ||
		!sameJSON(t, got.Progress, `{"total":1,"notStarted":1,"inProgress":0,"completed":0,"cancelled":0}`) {
		t.Errorf("the guest reads %s, want one work item and no description, members or links", b)
	}
	if got := s.readModule(t, broad, p, m.ID, 200, ""); got.IsLimited || *got.Description != "Confidential" || len(got.Members) != 1 || len(got.Links) != 1 ||
		!sameJSON(t, got.Progress, `{"total":2,"notStarted":2,"inProgress":0,"completed":0,"cancelled":0}`) {
		t.Errorf("the member reads %+v, want everything", got)
	}
	s.requireGroup(t, guest, p, m, "Screen")
	s.requireGroup(t, broad, p, m, "Endpoint", "Screen")
	s.readModule(t, guest, p, theirs.ID, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", s.modulePath(p, "/"+theirs.ID+"/items"), "", guest, 404, "NOT_FOUND")
	s.group(t, guest, p, m, itemIDs(button), 403, "AUTH_FORBIDDEN")
	s.group(t, guest, p, theirs, itemIDs(button), 404, "NOT_FOUND")

	// The rights in the folder are enough for what is there.
	helperID, helper := s.member(t, "module-helper")
	s.assign(t, mobile.ID, helperID, s.roles(t)["Member"])
	if got, _ := s.group(t, helper, p, m, itemIDs(button), 200, ""); got.Description != nil || got.Members != nil || got.Links != nil || !got.IsLimited {
		t.Errorf("the choice answers %+v, want the limited module", got)
	}
	s.ungroup(t, helper, p, m, screen.ID, 204, "")
	s.ungroup(t, helper, p, m, endpoint.ID, 404, "NOT_FOUND")
	s.requireGroup(t, guest, p, m, "Button")
	s.ungroup(t, helper, p, m, button.ID, 204, "")
	s.requireModules(t, guest, p, "")
}

func testMovedModuleItems(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "module-moves", "FROM")
	p := s.project.ID
	to := s.itemsIn(t, "TO", s.flow)
	m, old := s.newModule(t, p, "Module"), s.newModule(t, p, "Old")
	moving, plain, staying := s.newItem(t, s.list.ID, "Moving", ""), s.newItem(t, s.list.ID, "Plain", ""), s.newItem(t, s.list.ID, "Staying", "")
	s.group(t, s.owner, p, m, itemIDs(moving, plain, staying), 200, "")
	s.group(t, s.owner, p, old, itemIDs(moving), 200, "")
	archived := s.shelveModule(t, s.owner, p, old, true, 200, "")
	moving, plain = s.readItem(t, s.owner, moving.ID), s.readItem(t, s.owner, plain.ID)
	// A restored module would lack the work item, so the loss of an archived one counts too.
	if impact, b := s.foreseeMove(t, s.owner, to.list.ID, 200, "", moving, plain); impact.String() != "lost modules Module 2; lost modules Old 1; hidden 0" {
		t.Errorf("the impact is %s, want the lost modules", b)
	}
	requireFields(t, s.refuseMapping(t, s.owner, to.list.ID, "", 409, "MOVE_MAPPING_REQUIRED", moving), "acceptDiscarded")
	s.requireGroup(t, s.owner, p, m, "Staying", "Plain", "Moving")
	readerID, reader := s.member(t, "module-moves-reader", s.role(t, "Mover", append(all("folder.view", "work_item.view", "work_item.create"),
		grant("view_field", "ASSIGNED_TO_ME", "modules"), grant("edit_field", "ALL", "list"))...))
	if impact, b := s.foreseeMove(t, reader, to.list.ID, 200, "", moving); impact.String() != "hidden 1" {
		t.Errorf("the impact for %s is %s, want one hidden loss", readerID, b)
	}
	s.relocate(t, s.owner, to.list.ID, acceptingLoss, 200, "", moving, plain)
	gone := s.requireGrouped(t, s.owner, moving.ID, "")
	s.requireGroup(t, s.owner, p, m, "Staying")
	entries, _ := s.history(t, s.owner, moving.ID, "limit=1")
	if got := entries[0].describe(); !strings.HasSuffix(got, "; modules ["+reference(m.ID, "Module")+","+reference(old.ID, "Old")+"] to null") {
		t.Errorf("the entry is %s, want the lost modules", got)
	}
	s.shelveModule(t, s.owner, p, archived, false, 200, "")
	s.requireGroup(t, s.owner, p, old)
	// Its new project can group it at once, and it does not come back into the former module.
	there := s.newModule(t, to.project.ID, "There")
	s.group(t, s.owner, to.project.ID, there, itemIDs(moving), 200, "")
	s.relocate(t, s.owner, s.list.ID, acceptingLoss, 200, "", s.requireGrouped(t, s.owner, gone.ID, "There"))
	s.requireGrouped(t, s.owner, moving.ID, "")
}

func testTrashedModuleItems(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "module-trash", "BIN")
	p := s.project.ID
	m := s.newModule(t, p, "Module")
	item, other := s.newItem(t, s.list.ID, "Item", ""), s.newItem(t, s.list.ID, "Other", "")
	s.group(t, s.owner, p, m, itemIDs(item, other), 200, "")
	deletion := s.discard(t, s.owner, "work_item", item.ID)
	s.requireGroup(t, s.owner, p, m, "Other")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireGroup(t, s.owner, p, m, "Other", "Item")
	s.requireGrouped(t, s.owner, item.ID, "Module")
	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", item.ID), 204, "")
	s.requireGroup(t, s.owner, p, m, "Other")
	s.purge(t, s.owner, s.discard(t, s.owner, "project", p), 204, "")
	apiHTTP(t, a.base, "GET", s.modulePath(p, ""), "", s.owner, 404, "NOT_FOUND")
}
