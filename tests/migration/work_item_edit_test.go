package migration_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// activityEntry is an entry in the history of a work item.
type activityEntry struct {
	ID, Kind string
	Actor    struct{ Kind, ID, Name string }
	// Automation is nil for what somebody did themselves.
	Automation *automationSource
	At         time.Time
	Changes    []struct {
		Field         string
		Before, After any
	}
}

// testWorkItemEdits changes work items and reads their history on a server of its own.
func testWorkItemEdits(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("every field", func(t *testing.T) { testItemEdit(t, a) })
	t.Run("refused edits", func(t *testing.T) { testRefusedItemEdits(t, a) })
	t.Run("who may edit", func(t *testing.T) { testItemEditors(t, a) })
	t.Run("changes without a view", func(t *testing.T) { testBlindItemEdits(t, a) })
	t.Run("hidden fields", func(t *testing.T) { testHiddenItemFields(t, a) })
	t.Run("fields that are judged together", func(t *testing.T) { testHiddenCounterparts(t, a) })
	t.Run("values that nobody could choose", func(t *testing.T) { testHiddenOutdatedValues(t, a) })
	t.Run("assignees who leave", func(t *testing.T) { testLeavingAssignees(t, a) })
	t.Run("lasting names", func(t *testing.T) { testLastingItemHistory(t, a) })
	t.Run("pages of the history", func(t *testing.T) { testActivityPages(t, a) })
	t.Run("races", func(t *testing.T) { testItemRaces(t, a) })
	t.Run("failures midway", func(t *testing.T) { testFailedItemChanges(t, a) })
}

// editItem asks for changes, written as JSON members, of the work item that the owner of
// token last saw in from.
func (s team) editItem(t *testing.T, token string, from workItem, changes string, status int, code string) (workItem, []byte) {
	t.Helper()
	body := `{"updatedAt":"` + written(from.UpdatedAt) + `",` + changes + `}`
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("work-items/"+from.ID), body, token, status, code)
	return decoded[workItem](t, b), b
}

// history returns a page of the history that the owner of token sees, and the cursor of
// the next one. query holds parameters, such as "limit=2".
func (s team) history(t *testing.T, token, itemID, query string) ([]activityEntry, string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+itemID+"/activities?"+query), "", token, 200, "")
	page := decoded[struct {
		Items      []activityEntry
		NextCursor string
	}](t, b)
	return page.Items, page.NextCursor
}

// describe writes the entry as its kind, its actor and each change, such as
// `updated by ada: title "A" to "B"`.
func (e activityEntry) describe() string {
	changes := []string{}
	for _, c := range e.Changes {
		changes = append(changes, fmt.Sprintf("%s %s to %s", c.Field, jsonOf(c.Before), jsonOf(c.After)))
	}
	return strings.TrimSuffix(e.Kind+" by "+e.Actor.Name+e.Automation.initiated()+": "+strings.Join(changes, "; "), ": ")
}

// requireItemHistory requires these entries, the newest first, as describe writes them,
// all from the last minute.
func (s team) requireItemHistory(t *testing.T, token, itemID string, want ...string) {
	t.Helper()
	entries, _ := s.history(t, token, itemID, "limit=100")
	got := []string{}
	for _, e := range entries {
		got = append(got, e.describe())
		if time.Since(e.At).Abs() > time.Minute || e.Actor.Kind != "user" || e.ID == "" {
			t.Errorf("the entry is %+v, want an ID, a user and the present time", e)
		}
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the history is\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// reference writes the ID and the name of something as the history shows it.
func reference(id, name string) string { return `{"id":"` + id + `","name":"` + name + `"}` }

func testItemEdit(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-editing", "EDIT")
	ada, _ := s.member(t, "editing-ada", s.roles(t)["Member"])
	bob, _ := s.member(t, "editing-bob", s.roles(t)["Member"])
	api, _ := s.label(t, s.owner, s.project.ID, `{"name":"API","color":"#0091ff"}`, 201, "")
	types, priorities := s.choices(t, typeCatalog), s.choices(t, priorityCatalog)
	first, events := s.newItem(t, s.list.ID, "First", ""), a.state.CountEvents(t, "work_item.changed")
	const by = "updated by item-editing: "
	want := []string{`created by item-editing: title null to "First"; status null to ` + reference(first.StatusID, "Pending") +
		"; type null to " + reference(types[0].ID, "Task") + "; priority null to " + reference(priorities[4].ID, "None")}
	s.requireItemHistory(t, s.owner, first.ID, want...)
	now := first
	for _, c := range []struct {
		changes, entry string
		apply          func(*workItem)
	}{
		{`"title":" Second "`, `title "First" to "Second"`, func(i *workItem) { i.Title = "Second" }},
		{`"description":"Longer"`, `description null to "Longer"`, func(i *workItem) { i.Description = new("Longer") }},
		{`"typeId":"` + types[1].ID + `"`, "type " + reference(types[0].ID, "Task") + " to " + reference(types[1].ID, "Bug"), func(i *workItem) { i.TypeID = &types[1].ID }},
		{`"priorityId":""`, "priority " + reference(priorities[4].ID, "None") + " to null", func(i *workItem) { i.PriorityID = new("") }},
		{`"priorityId":"` + strings.ToUpper(priorities[0].ID) + `"`, "priority null to " + reference(priorities[0].ID, "Urgent"), func(i *workItem) { i.PriorityID = &priorities[0].ID }},
		{`"labelIds":["` + api.ID + `"]`, "labels null to [" + reference(api.ID, "API") + "]", func(i *workItem) { i.LabelIDs = []string{api.ID} }},
		{assignment(ada, ada, bob), "assignees null to [" + reference(ada, "editing-ada") + "," + reference(bob, "editing-bob") + "]; primary_assignee null to " + reference(ada, "editing-ada"),
			func(i *workItem) {
				i.Assignees = []assignee{{person{ada, "editing-ada"}, new(true)}, {person{bob, "editing-bob"}, new(false)}}
			}},
		{`"primaryAssigneeId":"` + bob + `"`, "primary_assignee " + reference(ada, "editing-ada") + " to " + reference(bob, "editing-bob"),
			func(i *workItem) {
				i.Assignees = []assignee{{person{ada, "editing-ada"}, new(false)}, {person{bob, "editing-bob"}, new(true)}}
			}},
		{`"assignees":["` + bob + `"]`, "assignees [" + reference(ada, "editing-ada") + "," + reference(bob, "editing-bob") + "] to [" + reference(bob, "editing-bob") + "]",
			func(i *workItem) { i.Assignees = []assignee{{person{bob, "editing-bob"}, new(true)}} }},
		{`"startDate":"2026-01-02","dueDate":"2026-01-03"`, `start_date null to "2026-01-02"; due_date null to "2026-01-03"`,
			func(i *workItem) { i.StartDate, i.DueDate = new("2026-01-02"), new("2026-01-03") }},
		{`"startDate":""`, `start_date "2026-01-02" to null`, func(i *workItem) { i.StartDate = new("") }},
		{`"reviewLink":"https://example.test/1"`, `review_link null to "https://example.test/1"`, func(i *workItem) { i.ReviewLink = new("https://example.test/1") }},
		{assignment(""), "assignees [" + reference(bob, "editing-bob") + "] to null; primary_assignee " + reference(bob, "editing-bob") + " to null", func(i *workItem) { i.Assignees = []assignee{} }},
		{`"labelIds":[]`, "labels [" + reference(api.ID, "API") + "] to null", func(i *workItem) { i.LabelIDs = []string{} }},
	} {
		before := now
		saved, b := s.editItem(t, s.owner, before, c.changes, 200, "")
		c.apply(&now)
		now.UpdatedAt = saved.UpdatedAt
		if !reflect.DeepEqual(saved, now) || !saved.UpdatedAt.After(before.UpdatedAt) {
			t.Fatalf("%s led to %s, want %+v and a later update", c.changes, b, now)
		}
		want = slices.Insert(want, 0, by+c.entry)
	}
	if got := s.readItem(t, s.owner, first.ID); !reflect.DeepEqual(got, now) {
		t.Errorf("reads %+v, want %+v", got, now)
	}
	// What has the value already is no change.
	same, _ := s.editItem(t, s.owner, now, `"title":"Second","typeId":"`+strings.ToUpper(types[1].ID)+`","labelIds":[]`, 200, "")
	if !reflect.DeepEqual(same, now) {
		t.Errorf("an edit without a change led to %+v, want %+v", same, now)
	}
	s.requireItemHistory(t, s.owner, first.ID, want...)
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+14 {
		t.Errorf("14 changes left %d events", n-events)
	}
}

func testRefusedItemEdits(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "edit-refusing", "NOPE")
	ada, _ := s.member(t, "edit-refusing-ada", s.roles(t)["Member"])
	blank, _ := s.member(t, "edit-refusing-blank")
	kept := s.newItem(t, s.list.ID, "Kept", `"startDate":"2026-02-02",`+assignment(ada, ada))
	events := a.state.CountEvents(t, "work_item.changed")
	history, _ := s.history(t, s.owner, kept.ID, "")
	for _, c := range []struct{ changes, field string }{
		{`"title":" "`, "title"}, {`"typeId":""`, "typeId"}, {`"typeId":"` + unknownID + `"`, "typeId"}, {`"priorityId":"` + unknownID + `"`, "priorityId"},
		{`"labelIds":["` + unknownID + `"]`, "labelIds"}, {`"assignees":["` + blank + `"],"primaryAssigneeId":""`, "assignees"},
		// The primary one has to stay among them, or to be named again.
		{`"assignees":[]`, "assignees"}, {`"primaryAssigneeId":"` + s.w.OwnerID + `"`, "assignees"},
		{`"dueDate":"2026-02-01"`, "dueDate"}, {`"startDate":"soon"`, "startDate"}, {`"reviewLink":"ftp://example.test"`, "reviewLink"},
		// A valid part does not carry an invalid one.
		{`"title":"Changed","dueDate":"2026-02-01"`, "dueDate"},
		// Moving is another operation.
		{`"listId":"` + s.list.ID + `"`, "listId"},
	} {
		_, b := s.editItem(t, s.owner, kept, c.changes, 400, "VALIDATION_FAILED")
		requireFieldOrItem(t, b, c.field)
	}
	b, _ := apiHTTP(t, a.base, "PATCH", s.path("work-items/"+kept.ID), `{"title":"Changed"}`, s.owner, 400, "VALIDATION_FAILED")
	requireField(t, b, "updatedAt")
	stale := kept
	stale.UpdatedAt = kept.UpdatedAt.Add(-time.Second)
	s.editItem(t, s.owner, stale, `"title":"Changed"`, 409, "WORK_ITEM_CHANGED")
	// The conflict comes before what is wrong with the values.
	s.editItem(t, s.owner, stale, `"dueDate":"2026-02-01"`, 409, "WORK_ITEM_CHANGED")
	archived := s.archive(t, s.owner, s.project, true, 200, "")
	s.editItem(t, s.owner, kept, `"title":"Changed"`, 409, "PROJECT_ARCHIVED")
	s.archive(t, s.owner, archived, false, 200, "")
	if got := s.readItem(t, s.owner, kept.ID); !reflect.DeepEqual(got, kept) {
		t.Errorf("after the refusals it is %+v, want %+v", got, kept)
	}
	if after, _ := s.history(t, s.owner, kept.ID, ""); !reflect.DeepEqual(after, history) {
		t.Errorf("the refusals left the history %+v, want %+v", after, history)
	}
	if n := a.state.CountEvents(t, "work_item.changed"); n != events {
		t.Errorf("the refusals left %d events", n-events)
	}
}

func testItemEditors(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "edit-permitting", "MAY")
	id, narrow := s.member(t, "edit-narrow", s.role(t, "Narrow", append(all("folder.view", "work_item.view", "work_item.view_field"),
		grant("edit_field", "ASSIGNED_TO_ME", "priority"), grant("edit_field", "ASSIGNED_TO_ME", "assignees"), grant("edit_field", "ALL", "due_date"))...))
	_, blank := s.member(t, "edit-blank")
	urgent := s.choices(t, priorityCatalog)[0].ID
	mine, other := s.newItem(t, s.list.ID, "Mine", `"assignees":["`+id+`"]`), s.newItem(t, s.list.ID, "Other", "")
	if got := s.readItem(t, narrow, mine.ID).EditableFields; !slices.Equal(got, []string{"priority", "assignees", "due_date"}) {
		t.Errorf("may edit %v, want the priority, the assignees and the due date", got)
	}
	seen, events := a.audited(t), a.state.CountEvents(t, "work_item.changed")
	s.editItem(t, narrow, other, `"priorityId":"`+urgent+`"`, 403, "AUTH_FORBIDDEN")
	// One part that is allowed does not carry another, and no field can change on the way.
	s.editItem(t, narrow, mine, `"priorityId":"`+urgent+`","title":"Changed"`, 403, "AUTH_FORBIDDEN")
	// An edit cannot allow itself.
	s.editItem(t, narrow, other, `"assignees":["`+id+`"],"priorityId":"`+urgent+`"`, 403, "AUTH_FORBIDDEN")
	// The rights come before a conflict.
	stale := mine
	stale.UpdatedAt = mine.UpdatedAt.Add(-time.Second)
	s.editItem(t, narrow, stale, `"title":"Changed"`, 403, "AUTH_FORBIDDEN")
	details := func(i workItem, fields string) string {
		return "failure AUTH_FORBIDDEN " + s.w.ID + ` {"fields": [` + fields + `], "item_id": "` + i.ID + `"}`
	}
	requireAudit(t, a, seen, "work_item.update", details(other, `"priority"`), details(mine, `"title", "priority"`), details(other, `"priority", "assignees"`), details(mine, `"title"`))
	for _, token := range []string{blank, a.newTeam(t, "edit-stranger").owner} {
		s.editItem(t, token, mine, `"title":"Changed"`, 404, "NOT_FOUND")
		for _, path := range []string{"work-items/" + mine.ID, "work-items/" + mine.ID + "/activities", "work-item-addresses/" + mine.Key} {
			apiHTTP(t, a.base, "GET", s.path(path), "", token, 404, "NOT_FOUND")
		}
	}
	s.editItem(t, a.token, mine, `"title":"Changed"`, 403, "AUTH_FORBIDDEN")
	s.editItem(t, "", mine, `"title":"Changed"`, 401, "AUTH_UNAUTHENTICATED")
	unknown := mine
	unknown.ID = unknownID
	s.editItem(t, s.owner, unknown, `"title":"Changed"`, 404, "NOT_FOUND")
	unknown.ID = "mine"
	s.editItem(t, s.owner, unknown, `"title":"Changed"`, 400, "BAD_REQUEST")
	if got := []workItem{s.readItem(t, s.owner, mine.ID), s.readItem(t, s.owner, other.ID)}; !reflect.DeepEqual(got, []workItem{mine, other}) || a.state.CountEvents(t, "work_item.changed") != events {
		t.Errorf("the refusals led to %+v, want %+v", got, []workItem{mine, other})
	}
	// A title with its present value needs no right.
	changed, _ := s.editItem(t, narrow, mine, `"priorityId":"`+urgent+`","title":"Mine"`, 200, "")
	if *changed.PriorityID != urgent {
		t.Errorf("the priority is %q, want Urgent", *changed.PriorityID)
	}
	// Whoever unassigns themselves loses what the assignment allowed.
	left, _ := s.editItem(t, narrow, changed, `"assignees":[]`, 200, "")
	if !slices.Equal(left.EditableFields, []string{"due_date"}) {
		t.Errorf("may still edit %v, want the due date alone", left.EditableFields)
	}
}

// testBlindItemEdits changes work items that the editor may not view, as far as they hold
// rights for the change.
func testBlindItemEdits(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "edit-blind", "DARK")
	w, edge := s.draw(t, s.flow, "Pending", "Ready to Test")
	note := s.field(t, "note", "Note", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(note, true, false, ""))
	blind := s.role(t, "Blind", append(all("folder.view", "work_item.create"), grant("edit_field", "ALL", "description"), grant("edit_field", "ALL", "note"), grant("edit_field", "CREATED_BY_ME", "due_date"))...)
	s.permit(t, s.owner, w, []matrixChange{allow(blind, edge)}, 200, "")
	_, token := s.member(t, "edit-blind-member", blind)
	item := s.newItem(t, s.list.ID, "Unseen", setting("note", `"Old"`))
	events := a.state.CountEvents(t, "work_item.changed")
	// Nothing tells that a work item exists, except to whoever holds a right for a part.
	for changes, status := range map[string]int{`"title":"Changed"`: 404, `"title":"Unseen"`: 404, `"dueDate":"2026-01-01"`: 404, `"title":"Changed","dueDate":"2026-01-01"`: 404,
		`"description":"Seen","title":"Unseen"`: 403, `"title":"Changed",` + moving(edge): 403, moving(transition{FromStatusID: edge.FromStatusID, ToStatusID: w.status(t, "Done")}): 404,
		`"description":"Seen",` + moving(transition{FromStatusID: edge.FromStatusID, ToStatusID: w.status(t, "Done")}): 403} {
		s.editItem(t, token, item, changes, status, map[int]string{403: "AUTH_FORBIDDEN", 404: "NOT_FOUND"}[status])
	}
	// The right for a field is no way to find out the status.
	for _, status := range []string{"Pending", "Done"} {
		same := w.status(t, status)
		s.editItem(t, token, item, `"description":"Seen",`+moving(transition{FromStatusID: same, ToStatusID: same}), 403, "AUTH_FORBIDDEN")
		s.editItem(t, token, item, `"description":"Seen",`+moving(transition{FromStatusID: same, ToStatusID: edge.FromStatusID}), 403, "AUTH_FORBIDDEN")
	}
	apiHTTP(t, a.base, "GET", s.path("work-items/"+item.ID), "", token, 404, "NOT_FOUND")
	if got := s.readItem(t, s.owner, item.ID); !reflect.DeepEqual(got, item) || a.state.CountEvents(t, "work_item.changed") != events {
		t.Errorf("after the refusals it is %+v, want %+v", got, item)
	}
	// With every right the change succeeds and the answer tells nothing else.
	changed, b := s.editItem(t, token, item, `"description":"Written blindly",`+setting("note", `"New"`)+","+moving(edge), 200, "")
	requireBareItem(t, b, item.ID)
	got := s.readItem(t, s.owner, item.ID)
	if *got.Description != "Written blindly" || got.StatusID != edge.ToStatusID || !got.UpdatedAt.Equal(changed.UpdatedAt) {
		t.Errorf("reads %+v, want the changes at %s", got, changed.UpdatedAt)
	}
	s.requireValues(t, s.owner, item.ID, map[string]string{"note": `"New"`})
	made, b := s.addItem(t, token, s.list.ID, "Created blindly", "", 201, "")
	requireBareItem(t, b, made.ID)
	// The answer to another due date would tell the start date.
	s.editItem(t, token, made, `"dueDate":"2026-01-01"`, 403, "AUTH_FORBIDDEN")
	// Somebody can give away their view with the change that they make.
	id, helper := s.member(t, "edit-blind-helper", s.role(t, "Helper", append(all("folder.view"), grant("view", "ASSIGNED_TO_ME", ""), grant("view_field", "ASSIGNED_TO_ME", "primary_assignee"), grant("edit_field", "ASSIGNED_TO_ME", "assignees"))...))
	mine := s.newItem(t, s.list.ID, "Mine", `"assignees":["`+id+`"]`)
	_, b = s.editItem(t, helper, mine, `"assignees":[]`, 200, "")
	requireBareItem(t, b, mine.ID)
}

// requireBareItem requires a reply with the ID and the time of the update alone.
func requireBareItem(t *testing.T, reply []byte, id string) {
	t.Helper()
	members := decoded[map[string]any](t, reply)
	if len(members) != 2 || members["id"] != id || members["updatedAt"] == nil {
		t.Errorf("the reply is %s, want only the ID and updatedAt", reply)
	}
}

// testHiddenItemFields keeps fields from a reader, also in the history.
func testHiddenItemFields(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-hiding", "HIDE")
	id, partial := s.member(t, "item-hiding-partial", s.role(t, "Partial", append(all("folder.view", "work_item.view", "work_item.edit_field"),
		grant("view_field", "ALL", "assignees"), grant("view_field", "ASSIGNED_TO_ME", "due_date"))...))
	priorities := s.choices(t, priorityCatalog)
	first := s.newItem(t, s.list.ID, "First", `"description":"Secret text","dueDate":"2026-05-05",`+assignment(id, id))
	other := s.newItem(t, s.list.ID, "Other", `"dueDate":"2026-05-05"`)
	first, _ = s.editItem(t, s.owner, first, `"priorityId":"`+priorities[0].ID+`"`, 200, "")
	first, _ = s.editItem(t, s.owner, first, `"title":"Renamed","description":"More secrets"`, 200, "")
	first, _ = s.editItem(t, s.owner, first, `"dueDate":"2026-05-06"`, 200, "")

	want := workItem{ID: first.ID, Key: "HIDE-1", Title: "Renamed", ListID: first.ListID, ProjectID: first.ProjectID, StatusID: first.StatusID, Status: first.Status,
		Assignees: []assignee{{person{id, "item-hiding-partial"}, nil}}, DueDate: new("2026-05-06"),
		CreatedBy: first.CreatedBy, CreatedAt: first.CreatedAt, UpdatedAt: first.UpdatedAt,
		// Neither the assignees nor the due date without a view of what they are judged with.
		EditableFields: []string{"title", "description", "type", "priority", "labels", "primary_assignee", "start_date", "review_link", "list"}}
	if got := s.readItem(t, partial, first.ID); !reflect.DeepEqual(got, want) {
		t.Errorf("reads %+v, want %+v", got, want)
	}
	if got := s.readItem(t, partial, other.ID); got.DueDate != nil {
		t.Errorf("reads the due date %q of an item of somebody else", *got.DueDate)
	}
	pending, people := reference(first.StatusID, "Pending"), "["+reference(id, "item-hiding-partial")+"]"
	s.requireItemHistory(t, partial, first.ID,
		`updated by item-hiding: due_date "2026-05-05" to "2026-05-06"`,
		`updated by item-hiding: title "First" to "Renamed"`,
		`created by item-hiding: title null to "First"; status null to `+pending+`; assignees null to `+people+`; due_date null to "2026-05-05"`)
	// An entry without anything to show does not leave a gap in a page.
	page, cursor := s.history(t, partial, first.ID, "limit=2")
	if len(page) != 2 || page[1].describe() != `updated by item-hiding: title "First" to "Renamed"` || cursor == "" {
		t.Errorf("the page is %+v, want two entries and a next page", page)
	}
	if rest, end := s.history(t, partial, first.ID, "limit=2&cursor="+cursor); len(rest) != 1 || rest[0].Kind != "created" || end != "" {
		t.Errorf("the last page is %+v with the cursor %q, want the creation alone", rest, end)
	}
	// The other one does not disclose its due date either.
	s.requireItemHistory(t, partial, other.ID, `created by item-hiding: title null to "Other"; status null to `+pending)

	// Whoever may not view a field cannot find out its value by naming it.
	_, titled := s.member(t, "item-hiding-titled", s.role(t, "Titled", append(all("folder.view", "work_item.view"), grant("edit_field", "ALL", "title"))...))
	for _, p := range priorities {
		s.editItem(t, titled, first, `"title":"Guessed","priorityId":"`+p.ID+`"`, 403, "AUTH_FORBIDDEN")
	}
	list, _ := apiHTTP(t, a.base, "GET", s.path("work-items"), "", partial, 200, "")
	for _, secret := range []string{"ecret", `"description":`, "priorityId", "typeId", "isPrimary"} {
		if strings.Contains(string(list), secret) {
			t.Errorf("the list discloses %s: %s", secret, list)
		}
	}
}

// testLeavingAssignees ends assignments with the membership, but not with the access.
func testLeavingAssignees(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-leaving", "LEFT")
	member := s.roles(t)["Member"]
	ada, _ := s.member(t, "leaving-ada", member)
	bob, _ := s.member(t, "leaving-bob", member)
	cal, _ := s.member(t, "leaving-cal", member)
	item := s.newItem(t, s.list.ID, "Shared", assignment(bob, ada, bob, cal))
	s.replace(t, s.owner, s.w.ID, ada, nil, []workspaceRole{member}, 200, "")
	if got := s.readItem(t, s.owner, item.ID).people(); got != "leaving-ada leaving-bob* leaving-cal" {
		t.Errorf("assigned are %s, want Ada too", got)
	}
	// An assignment that is there already is not judged again.
	item, _ = s.editItem(t, s.owner, item, `"assignees":["`+ada+`","`+bob+`"]`, 200, "")
	apiHTTP(t, a.base, "DELETE", s.path("members/"+bob), "", s.owner, 204, "")
	if got := s.readItem(t, s.owner, item.ID); got.people() != "leaving-ada" {
		t.Errorf("assigned are %s, want Ada without a primary one", got.people())
	}
	// The account of an author can go, and the work stays.
	_, author := s.member(t, "leaving-author", member)
	made, _ := s.addItem(t, author, s.list.ID, "Orphan", "", 201, "")
	apiHTTP(t, a.base, "DELETE", "users/"+made.CreatedBy.ID, "", a.token, 204, "")
	if got := s.readItem(t, s.owner, made.ID); got.CreatedBy != nil || got.Title != "Orphan" {
		t.Errorf("reads %+v, want the item without a creator", got)
	}
	entries, _ := s.history(t, s.owner, made.ID, "")
	if len(entries) != 1 || entries[0].Actor.ID != "" || entries[0].Actor.Name != "" {
		t.Errorf("the history is %+v, want the creation by nobody known", entries)
	}
}

// testLastingItemHistory requires that history keeps the names of its time.
func testLastingItemHistory(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-lasting", "LAST")
	kind, _ := s.choice(t, typeCatalog, s.owner, `{"name":"Incident","color":"#0091ff"}`, 201, "")
	label, _ := s.label(t, s.owner, s.project.ID, `{"name":"Backend","color":"#0091ff"}`, 201, "")
	task := s.choices(t, typeCatalog)[0]
	item := s.newItem(t, s.list.ID, "Kept", "")
	item, _ = s.editItem(t, s.owner, item, `"typeId":"`+kind.ID+`","labelIds":["`+label.ID+`"]`, 200, "")
	entry := "updated by item-lasting: type " + reference(task.ID, "Task") + " to " + reference(kind.ID, "Incident") + "; labels null to [" + reference(label.ID, "Backend") + "]"
	s.rechoose(t, typeCatalog, s.owner, kind, `"name":"Outage"`, 200, "")
	s.unlabel(t, s.owner, s.project.ID, label.ID, 204, "")
	entries, _ := s.history(t, s.owner, item.ID, "limit=1")
	if got := entries[0].describe(); got != entry {
		t.Errorf("the entry is %s, want %s", got, entry)
	}
	if got := s.readItem(t, s.owner, item.ID); len(got.LabelIDs) != 0 || !got.UpdatedAt.Equal(item.UpdatedAt) {
		t.Errorf("reads %+v, want it without the deleted label", got)
	}
}

func testActivityPages(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-paging", "PAGE")
	item, other := s.newItem(t, s.list.ID, "Title 0", ""), s.newItem(t, s.list.ID, "Other", "")
	for i := range 4 {
		item, _ = s.editItem(t, s.owner, item, fmt.Sprintf(`"title":"Title %d"`, i+1), 200, "")
	}
	got, cursor := []string{}, ""
	for pages := 1; ; pages++ {
		query := "limit=2"
		if cursor != "" {
			query += "&cursor=" + cursor
		}
		var page []activityEntry
		page, cursor = s.history(t, s.owner, item.ID, query)
		for _, e := range page {
			got = append(got, jsonOf(e.Changes[0].After))
		}
		if pages == 1 {
			// What happens meanwhile does not move the next page.
			item, _ = s.editItem(t, s.owner, item, `"title":"Late"`, 200, "")
		}
		if cursor == "" || pages > 3 {
			break
		}
	}
	if want := []string{`"Title 4"`, `"Title 3"`, `"Title 2"`, `"Title 1"`, `"Title 0"`}; !slices.Equal(got, want) {
		t.Errorf("the pages hold %v, want %v", got, want)
	}
	foreign, _ := s.history(t, s.owner, other.ID, "")
	for query, field := range map[string]string{"cursor=late": "cursor", "cursor=" + unknownID: "cursor", "cursor=" + foreign[0].ID: "cursor", "limit=0": "limit", "limit=101": "limit"} {
		b, _ := apiHTTP(t, a.base, "GET", s.path("work-items/"+item.ID+"/activities?"+query), "", s.owner, 400, "VALIDATION_FAILED")
		requireField(t, b, field)
	}
}

func testItemRaces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-racing", "RACE")
	priorities, item := s.choices(t, priorityCatalog), s.newItem(t, s.list.ID, "Contested", "")
	raising := func(p workItemChoice) sent {
		return sent{"PATCH", "work-items/" + item.ID, `{"updatedAt":"` + written(item.UpdatedAt) + `","priorityId":"` + p.ID + `"}`}
	}
	if got := s.race(t, [2]sent{raising(priorities[0]), raising(priorities[1])}); got != [2]int{200, 409} {
		t.Errorf("two priorities from one revision = %v, want 200 and 409", got)
	}
	if got := s.readItem(t, s.owner, item.ID); *got.PriorityID != priorities[0].ID {
		t.Errorf("the priority is %q, want Urgent, which came first", *got.PriorityID)
	}
	entries, _ := s.history(t, s.owner, item.ID, "")
	if len(entries) != 2 {
		t.Errorf("the history has %d entries, want the creation and one change", len(entries))
	}
	// A creation finds the workflow gone or keeps it there.
	list, _ := s.change(t, s.owner, s.team.list(t, s.project, "Own", ""), selects(s.delivery(t, "Own").ID), 200, "")
	s.patch(t, s.owner, s.refreshed(t, s.project), selects(""), 409, "STATUS_REPLACEMENT_REQUIRED")
	bare, _ := s.team.project(t, s.owner, "BARE", "", 201, "")
	own, _ := s.change(t, s.owner, s.team.list(t, bare, "Bare", ""), selects(*list.WorkflowID), 200, "")
	creating := sent{"POST", "work-items", `{"listId":"` + own.ID + `","title":"Late"}`}
	leaving := sent{"PATCH", "lists/" + own.ID, `{"updatedAt":"` + written(own.UpdatedAt) + `",` + selects("") + `}`}
	if got := s.race(t, [2]sent{creating, leaving}); got != [2]int{201, 409} {
		t.Errorf("a creation and the end of the workflow = %v, want 201 and 409", got)
	}
}

// testFailedItemChanges lets the database fail a change after its first statements.
func testFailedItemChanges(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-failing", "FAIL")
	item := s.newItem(t, s.list.ID, "Kept", "")
	events := a.state.CountEvents(t, "work_item.changed")
	for _, table := range []string{"work_item_activities", "outbox_events"} {
		repair := a.state.FailRows(t, "INSERT", table)
		s.editItem(t, s.owner, item, `"title":"Lost","assignees":["`+s.w.OwnerID+`"]`, 500, "INTERNAL_ERROR")
		s.addItem(t, s.owner, s.list.ID, "Lost", "", 500, "INTERNAL_ERROR")
		repair()
	}
	if got := s.readItem(t, s.owner, item.ID); !reflect.DeepEqual(got, item) {
		t.Errorf("after the failures it is %+v, want %+v", got, item)
	}
	if entries, _ := s.history(t, s.owner, item.ID, ""); len(entries) != 1 || a.state.CountEvents(t, "work_item.changed") != events {
		t.Errorf("the failures left %d entries, want the creation alone and no event", len(entries))
	}
	// A creation that failed takes no number.
	if next := s.newItem(t, s.list.ID, "Next", ""); next.Key != "FAIL-2" || len(s.foundItems(t, s.owner, "")) != 2 {
		t.Errorf("the key is %s, want FAIL-2 of two items", next.Key)
	}
}

// testHiddenCounterparts has people edit a field that is judged together with one that they
// may not view. Whatever they send, the answer is the same.
func testHiddenCounterparts(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "edit-pairs", "PAIR")
	member := s.roles(t)["Member"]
	ada, _ := s.member(t, "edit-pairs-ada", member)
	bob, _ := s.member(t, "edit-pairs-bob", member)
	pair := func(name string, viewed ...string) string {
		grants := all("folder.view", "work_item.view")
		for _, key := range viewed {
			grants = append(grants, grant("view_field", "ALL", key))
		}
		for _, key := range []string{"start_date", "due_date", "assignees", "primary_assignee"} {
			grants = append(grants, grant("edit_field", "ALL", key))
		}
		_, token := s.member(t, "edit-pairs-"+strings.ToLower(name), s.role(t, name, grants...))
		return token
	}
	early, late := pair("Early", "start_date", "assignees"), pair("Late", "due_date", "primary_assignee")
	item := s.newItem(t, s.list.ID, "Paired", `"startDate":"2026-03-05","dueDate":"2026-03-10",`+assignment(ada, ada))
	for _, c := range []struct {
		token    string
		editable []string
		refused  []string
	}{
		{early, []string{"primary_assignee", "due_date"}, []string{`"startDate":"2026-03-10"`, `"startDate":"2026-03-11"`, `"startDate":""`, `"startDate":"2026-03-10","dueDate":"2026-03-11"`,
			`"assignees":[]`, `"assignees":["` + bob + `"]`, `"assignees":["` + ada + `","` + bob + `"]`}},
		{late, []string{"assignees", "start_date"}, []string{`"dueDate":"2026-03-05"`, `"dueDate":"2026-03-04"`, `"dueDate":""`,
			`"primaryAssigneeId":"` + bob + `"`, `"primaryAssigneeId":"` + s.w.OwnerID + `"`, `"primaryAssigneeId":""`}},
	} {
		if got := s.readItem(t, c.token, item.ID).EditableFields; !slices.Equal(got, c.editable) {
			t.Errorf("may edit %v, want %v", got, c.editable)
		}
		if got := s.foundItems(t, c.token, "")[0].EditableFields; !slices.Equal(got, c.editable) {
			t.Errorf("in a list they may edit %v, want %v", got, c.editable)
		}
		for _, changes := range c.refused {
			s.editItem(t, c.token, item, changes, 403, "AUTH_FORBIDDEN")
		}
	}
	// The present value is still no change, and the other field of the pair is theirs.
	same, _ := s.editItem(t, early, item, `"startDate":"2026-03-05","assignees":["`+ada+`"]`, 200, "")
	if !same.UpdatedAt.Equal(item.UpdatedAt) {
		t.Error("the present values changed the work item")
	}
	_, b := s.editItem(t, early, item, `"dueDate":"2026-03-04"`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "dueDate")
	item, _ = s.editItem(t, early, item, `"dueDate":"2026-03-06","primaryAssigneeId":""`, 200, "")
	item, _ = s.editItem(t, late, item, `"startDate":"2026-03-06","assignees":["`+bob+`"]`, 200, "")
	if got := s.readItem(t, s.owner, item.ID); *got.StartDate != "2026-03-06" || *got.DueDate != "2026-03-06" || got.people() != "edit-pairs-bob" {
		t.Errorf("reads %+v, want the changes of both", got)
	}
	// A creation has no stored values to tell.
	_, author := s.member(t, "edit-pairs-author", s.role(t, "Author", append(all("folder.view", "work_item.view", "work_item.create"), grant("edit_field", "ALL", "start_date"), grant("edit_field", "ALL", "due_date"))...))
	s.addItem(t, author, s.list.ID, "New", `"startDate":"2026-03-05","dueDate":"2026-03-10"`, 201, "")
}

// testHiddenOutdatedValues names values that a work item can only keep. Whoever may edit but
// not view the field gets the same answer for one that is there and one that is not.
func testHiddenOutdatedValues(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "edit-outdated", "PAST")
	reviewer, former := s.field(t, "reviewer", "Reviewer", "user", ""), s.field(t, "former", "Former", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(reviewer, true, false, ""), activation(former, true, false, ""))
	member, types := s.roles(t)["Member"], s.choices(t, typeCatalog)
	ada, _ := s.member(t, "edit-outdated-ada", member)
	bob, _ := s.member(t, "edit-outdated-bob", member)
	item := s.newItem(t, s.list.ID, "Old", `"typeId":"`+types[1].ID+`","assignees":["`+ada+`"],"customFields":{"reviewer":"`+ada+`","former":"Kept"}`)
	bare := s.newItem(t, s.list.ID, "Bare", "")
	for _, id := range []string{ada, bob} {
		s.replace(t, s.owner, s.w.ID, id, nil, []workspaceRole{member}, 200, "")
	}
	s.restrictTypes(t, s.owner, s.project.ID, s.refreshed(t, s.project).UpdatedAt, []string{types[0].ID}, 200, "")
	s.enable(t, "projects/"+s.project.ID, activation(reviewer, true, false, ""))
	_, blind := s.member(t, "edit-outdated-blind", s.role(t, "Blind", append(all("folder.view", "work_item.view", "work_item.edit_field"), grant("view_field", "ALL", "primary_assignee"))...))
	for _, c := range []struct {
		field   string
		changes []string
	}{
		{"typeId", []string{`"typeId":"` + types[1].ID + `"`, `"typeId":"` + types[2].ID + `"`}},
		{"assignees", []string{`"assignees":["` + ada + `"]`, `"assignees":["` + bob + `"]`}},
		{"customFields.reviewer", []string{setting("reviewer", `"`+ada+`"`), setting("reviewer", `"`+bob+`"`)}},
	} {
		for _, changes := range c.changes {
			_, b := s.editItem(t, blind, item, changes, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.field)
		}
	}
	// Nor does a field that the list gave up say whether it still has a value.
	for _, i := range []workItem{item, bare} {
		_, b := s.editItem(t, blind, i, setting("former", "null"), 400, "VALIDATION_FAILED")
		requireFields(t, b, "customFields.former")
	}
	// Who sees them can send them back with another change.
	item, _ = s.editItem(t, s.owner, item, `"title":"Renamed","typeId":"`+types[1].ID+`","assignees":["`+ada+`","`+s.w.OwnerID+`"],"customFields":{"reviewer":"`+ada+`"}`, 200, "")
	if item.Title != "Renamed" || *item.TypeID != types[1].ID || item.people() != "edit-outdated edit-outdated-ada" {
		t.Errorf("changed to %+v, want another title and one more assignee", item)
	}
}
