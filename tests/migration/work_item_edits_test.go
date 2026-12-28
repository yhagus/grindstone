package migration_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"grindstone/tests/support"
)

// testWorkItemBulkEdits changes several work items at once on a server of its own.
func testWorkItemBulkEdits(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("two projects", func(t *testing.T) { testEditsOfTwoProjects(t, a) })
	t.Run("labels and people", func(t *testing.T) { testAddedReferences(t, a) })
	t.Run("estimates", func(t *testing.T) { testEstimatedTogether(t, a) })
	t.Run("people without a view of the present ones", func(t *testing.T) { testBlindlyAddedPeople(t, a) })
	t.Run("one work item stops all", func(t *testing.T) { testStoppedEdits(t, a) })
	t.Run("every reason at its position", func(t *testing.T) { testRefusedPositions(t, a) })
	t.Run("transitions", func(t *testing.T) { testSeveralTransitions(t, a) })
	t.Run("sub-items that finish too", func(t *testing.T) { testFinishedTogether(t, a) })
	t.Run("sub-items that do not count", func(t *testing.T) { testUncountedSubItems(t, a) })
	t.Run("sub-items of sub-items", func(t *testing.T) { testFinishedLineage(t, a) })
	t.Run("malformed requests", func(t *testing.T) { testMalformedEdits(t, a) })
	t.Run("races", func(t *testing.T) { testEditsRace(t, a) })
	t.Run("a failure midway", func(t *testing.T) { testFailedEdits(t, a) })
	t.Run("a hundred at once", func(t *testing.T) { testLargeEdit(t, a) })
}

// edited is the answer to a change of several work items.
type edited struct {
	Items        []workItem
	ChangedCount int
}

// editsBody writes the same changes, given as JSON members, of work items as they were last
// seen.
func editsBody(changes string, items ...workItem) string {
	named := make([]string, len(items))
	for n, i := range items {
		named[n] = `{"id":"` + i.ID + `","updatedAt":"` + written(i.UpdatedAt) + `","expectedStatusId":"` + i.StatusID + `"}`
	}
	return `{"items":[` + strings.Join(named, ",") + `],"changes":{` + changes + `}}`
}

func (s team) editItems(t *testing.T, token, changes string, items ...workItem) edited {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-item-edits"), editsBody(changes, items...), token, 200, "")
	done := decoded[edited](t, b)
	if len(done.Items) != len(items) {
		t.Fatalf("the reply is %s, want %d work items", b, len(items))
	}
	for n, i := range items {
		if done.Items[n].ID != i.ID {
			t.Errorf("place %d of the reply has %s, want %s", n, done.Items[n].ID, i.ID)
		}
	}
	return done
}

// testEstimatedTogether gives one estimate to work of several projects, which has to be in the scale of each.
func testEstimatedTogether(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "edits-estimates")
	w := s.delivery(t, "Delivery")
	points, sizes := s.scales(t)[0], s.scales(t)[2]
	one, two, sized, silent := s.itemsIn(t, "ONE", w), s.itemsIn(t, "TWO", w), s.itemsIn(t, "SIZED", w), s.itemsIn(t, "NONE", w)
	s.chooseScale(t, one.project.ID, points.ID)
	s.chooseScale(t, two.project.ID, points.ID)
	s.chooseScale(t, sized.project.ID, sizes.ID)
	first, second := s.newItem(t, one.list.ID, "First", ""), s.newItem(t, two.list.ID, "Second", estimate(points.value(t, "3")))
	large, plain := s.newItem(t, sized.list.ID, "Large", estimate(sizes.value(t, "L"))), s.newItem(t, silent.list.ID, "Plain", "")

	done := s.editItems(t, s.owner, estimate(strings.ToUpper(points.value(t, "5"))), first, second)
	if done.ChangedCount != 2 || done.Items[0].estimated() != "5" || done.Items[1].estimated() != "5" {
		t.Errorf("changed %d to %+v, want both to 5", done.ChangedCount, done.Items)
	}
	first, second = done.Items[0], done.Items[1]
	const unknown = "VALIDATION_FAILED: Name a value of the scale with which the project estimates, or nothing for none"
	s.refuseItems(t, s.owner, estimate(points.value(t, "8")), []workItem{first, large, plain}, "items.1.estimateId "+unknown, "items.2.estimateId "+unknown)
	done = s.editItems(t, s.owner, estimate(""), first, large, plain, second)
	if done.ChangedCount != 3 {
		t.Errorf("changed %d, want the 3 with an estimate", done.ChangedCount)
	}
	for _, i := range []workItem{first, second, large} {
		s.requireEstimate(t, s.owner, i.ID, "none")
	}
}

// refusedDetail is a reason why a work item stops a change of several.
type refusedDetail struct {
	Field, ErrorCode string
	Errors           []string
}

// refuseItems requires that the change fails for these reasons, each written as its position,
// its code and what it says, and that it leaves every work item with its history alone.
func (s team) refuseItems(t *testing.T, token, changes string, items []workItem, want ...string) []byte {
	t.Helper()
	before := s.movedState(t, items...)
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-item-edits"), editsBody(changes, items...), token, 409, "WORK_ITEM_EDITS_REFUSED")
	got := []string{}
	for _, d := range decoded[struct{ Details []refusedDetail }](t, b).Details {
		got = append(got, d.Field+" "+d.ErrorCode+": "+strings.Join(d.Errors, "; "))
	}
	if !slices.Equal(got, want) {
		t.Errorf("the refusal names\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if err := checkValue("body", decoded[any](t, b), *problem); err != nil {
		t.Error(err)
	}
	if after := s.movedState(t, items...); after != before {
		t.Errorf("after the refusal the work items are\n%s\nwant\n%s", after, before)
	}
	return b
}

const (
	unseenItem    = " NOT_FOUND: Name a work item that you can see"
	forbiddenItem = " AUTH_FORBIDDEN: You may not make this change here"
	staleItem     = " WORK_ITEM_CHANGED: The work item changed after you saw it"
)

func testEditsOfTwoProjects(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "edits-two", "ONE")
	two, _ := s.team.project(t, s.owner, "TWO", selects(s.flow.ID), 201, "")
	other, away := s.team.list(t, s.project, "Other", ""), s.team.list(t, two, "Away", "")
	note, crew := s.field(t, "note", "Note", "text", ""), s.field(t, "crew", "Crew", "users", "")
	for _, p := range []project{s.project, two} {
		s.enable(t, "projects/"+p.ID, activation(note, true, false, ""), activation(crew, true, false, ""))
	}
	urgent := s.choices(t, priorityCatalog)[0].ID
	first, second := s.newItem(t, s.list.ID, "First", setting("note", `"Old"`)), s.newItem(t, other.ID, "Second", "")
	third := s.newItem(t, away.ID, "Third", `"priorityId":"`+urgent+`","dueDate":"2026-03-04",`+setting("note", `"New"`))
	bystander := s.newItem(t, s.list.ID, "Bystander", "")
	created := map[string]string{}
	for _, i := range []workItem{first, second, third} {
		created[i.ID] = s.creation(t, i)
	}
	events := a.state.CountEvents(t, "work_item.changed")

	// The third one has the values already.
	changes := `"priorityId":"` + strings.ToUpper(urgent) + `","dueDate":"2026-03-04",` + setting("note", `"New"`)
	done := s.editItems(t, s.owner, changes, third, first, second)
	if done.ChangedCount != 2 || !reflect.DeepEqual(done.Items[0], third) {
		t.Errorf("changed %d with the third as %+v, want 2 and the third as it was", done.ChangedCount, done.Items[0])
	}
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+2 {
		t.Errorf("the change left %d events, want one for each changed work item", n-events)
	}
	for n, was := range []workItem{third, first, second} {
		got := s.readItem(t, s.owner, was.ID)
		if !reflect.DeepEqual(got, done.Items[n]) || *got.PriorityID != urgent || *got.DueDate != "2026-03-04" || got.Title != was.Title || got.ListID != was.ListID {
			t.Errorf("reads %+v, want Urgent until 2026-03-04 as in the reply %+v", got, done.Items[n])
		}
		s.requireValues(t, s.owner, was.ID, map[string]string{"note": `"New"`, "crew": "null"})
	}
	if !done.Items[1].UpdatedAt.After(first.UpdatedAt) {
		t.Errorf("the first was updated at %s, want later than %s", done.Items[1].UpdatedAt, first.UpdatedAt)
	}
	none := s.choices(t, priorityCatalog)[4]
	const by = "updated by edits-two: "
	entry := func(note string) string {
		return by + "priority " + reference(none.ID, "None") + " to " + reference(urgent, "Urgent") + `; due_date null to "2026-03-04"; note ` + note + ` to "New"`
	}
	s.requireItemHistory(t, s.owner, first.ID, entry(`"Old"`), created[first.ID])
	s.requireItemHistory(t, s.owner, second.ID, entry("null"), created[second.ID])
	s.requireItemHistory(t, s.owner, third.ID, created[third.ID])
	if got := s.readItem(t, s.owner, bystander.ID); !reflect.DeepEqual(got, bystander) {
		t.Errorf("another work item is %+v, want %+v", got, bystander)
	}
	// People in a custom field, and an empty value.
	done = s.editItems(t, s.owner, `"customFields":{"crew":["`+s.w.OwnerID+`"],"note":null}`, done.Items...)
	if done.ChangedCount != 3 {
		t.Errorf("changed %d, want 3", done.ChangedCount)
	}
	for _, i := range done.Items {
		s.requireValues(t, s.owner, i.ID, map[string]string{"crew": `["` + s.w.OwnerID + `"]`, "note": "null"})
	}
}

func testAddedReferences(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "edits-adding", "ADD")
	ada, _ := s.member(t, "adding-ada", s.roles(t)["Member"])
	bob, _ := s.member(t, "adding-bob", s.roles(t)["Member"])
	eve, _ := s.member(t, "adding-eve", s.roles(t)["Member"])
	labels := map[string]string{}
	for _, name := range []string{"API", "Backend", "Web"} {
		l, _ := s.label(t, s.owner, s.project.ID, `{"name":"`+name+`","color":"#0091ff"}`, 201, "")
		labels[name] = l.ID
	}
	first := s.newItem(t, s.list.ID, "First", `"labelIds":["`+labels["API"]+`"],`+assignment(ada, ada, bob))
	second := s.newItem(t, s.list.ID, "Second", `"labelIds":["`+labels["Backend"]+`","`+labels["Web"]+`"],`+assignment("", eve))
	third := s.newItem(t, s.list.ID, "Third", `"assignees":[]`)
	require := func(got edited, want ...string) {
		t.Helper()
		described := []string{}
		for _, i := range got.Items {
			names := []string{}
			for _, name := range []string{"API", "Backend", "Web"} {
				if slices.Contains(i.LabelIDs, labels[name]) {
					names = append(names, name)
				}
			}
			described = append(described, strings.Join(names, " ")+": "+i.people())
		}
		if !slices.Equal(described, want) {
			t.Errorf("the work items have %q, want %q", described, want)
		}
	}
	done := s.editItems(t, s.owner, `"addLabelIds":["`+strings.ToUpper(labels["API"])+`"],"removeLabelIds":["`+labels["Web"]+`"],"addAssigneeIds":["`+strings.ToUpper(eve)+`"],"removeAssigneeIds":["`+bob+`"]`, first, second, third)
	require(done, "API: adding-ada* adding-eve", "API Backend: adding-eve", "API: adding-eve")
	// The primary one goes only when somebody decides who follows.
	s.refuseItems(t, s.owner, `"removeAssigneeIds":["`+ada+`"]`, []workItem{done.Items[1], done.Items[0]}, "items.1.assignees VALIDATION_FAILED: The primary assignee has to be one of them")
	done = s.editItems(t, s.owner, `"removeAssigneeIds":["`+ada+`"],"primaryAssigneeId":"`+eve+`"`, done.Items...)
	require(done, "API: adding-eve*", "API Backend: adding-eve*", "API: adding-eve*")
	done = s.editItems(t, s.owner, `"labelIds":["`+labels["Web"]+`"],"assignees":["`+bob+`","`+eve+`"]`, done.Items...)
	require(done, "Web: adding-bob adding-eve*", "Web: adding-bob adding-eve*", "Web: adding-bob adding-eve*")

	// Nobody new comes in beyond the limit of a work item.
	ids := []string{}
	for n := range 50 {
		l, _ := s.label(t, s.owner, s.project.ID, fmt.Sprintf(`{"name":"Many %d","color":"#0091ff"}`, n), 201, "")
		ids = append(ids, l.ID)
	}
	s.refuseItems(t, s.owner, `"addLabelIds":`+jsonList(ids), done.Items[:1], "items.0.labelIds VALIDATION_FAILED: A work item has up to 50 labels")
	full := s.editItems(t, s.owner, `"labelIds":`+jsonList(ids), done.Items[:1]...)
	s.editItems(t, s.owner, `"addLabelIds":["`+labels["Web"]+`"],"removeLabelIds":["`+ids[0]+`"]`, full.Items...)
	crowd := make([]string, 49)
	for n := range crowd {
		id, err := uuid.NewV7()
		if err != nil {
			t.Fatal(err)
		}
		crowd[n] = id.String()
		a.state.InsertUser(t, support.User{ID: crowd[n], Email: fmt.Sprintf("adding-crowd-%d@example.com", n), Name: fmt.Sprintf("Crowd %d", n)})
		a.state.AddMember(t, s.w.ID, crowd[n])
		a.state.AssignRole(t, s.w.ID, s.w.ID, crowd[n], s.roles(t)["Member"].ID)
	}
	s.refuseItems(t, s.owner, `"addAssigneeIds":`+jsonList(crowd), done.Items[2:], "items.0.assignees VALIDATION_FAILED: A work item has up to 50 assignees")
	crowded := s.editItems(t, s.owner, `"addAssigneeIds":`+jsonList(crowd)+`,"removeAssigneeIds":["`+bob+`"]`, done.Items[2:]...)
	if n := len(crowded.Items[0].Assignees); n != 50 {
		t.Errorf("%d people are assigned, want 50", n)
	}
	// A label of one project does not fit another one.
	next, _ := s.team.project(t, s.owner, "NEXT", selects(s.flow.ID), 201, "")
	foreign := s.newItem(t, s.team.list(t, next, "List", "").ID, "Foreign", "")
	s.refuseItems(t, s.owner, `"addLabelIds":["`+labels["API"]+`"]`, []workItem{done.Items[1], foreign}, "items.1.labelIds VALIDATION_FAILED: Name labels of the project")
}

// testBlindlyAddedPeople adds somebody beside an assignee who could not be chosen any more and
// whom the editor may not view.
func testBlindlyAddedPeople(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "edits-blind", "DARK")
	ada, _ := s.member(t, "blind-ada", s.roles(t)["Member"])
	gone, _ := s.member(t, "blind-gone", s.roles(t)["Member"])
	_, token := s.member(t, "blind-editor", s.role(t, "Editor", append(all("folder.view", "work_item.view"), grant("view_field", "ALL", "primary_assignee"), grant("edit_field", "ALL", "assignees"))...))
	item := s.newItem(t, s.list.ID, "Item", assignment("", gone))
	s.replace(t, s.owner, s.w.ID, gone, nil, []workspaceRole{s.roles(t)["Member"]}, 200, "")
	item = s.readItem(t, s.owner, item.ID)
	s.refuseItems(t, token, `"addAssigneeIds":["`+gone+`"]`, []workItem{item}, "items.0.assignees VALIDATION_FAILED: Name members who can see the work item")
	done := s.editItems(t, token, `"addAssigneeIds":["`+ada+`"]`, item)
	if done.Items[0].Assignees != nil {
		t.Errorf("the reply shows %+v, want no assignees", done.Items[0].Assignees)
	}
	if got := s.readItem(t, s.owner, item.ID).people(); got != "blind-ada blind-gone" {
		t.Errorf("assigned are %q, want both", got)
	}
}

// testStoppedEdits has one work item of three stop the change of all.
func testStoppedEdits(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "edits-stopping", "STOP")
	secret := s.folder(t, s.project, "Secret", "")
	inside := s.team.list(t, s.project, "Inside", secret.ID)
	id, token := s.member(t, "stopping-editor", s.role(t, "Editor", append(all("folder.view", "work_item.view", "work_item.view_field"), grant("edit_field", "ASSIGNED_TO_ME", ""))...))
	s.restrict(t, s.owner, secret, true, 200, "")
	mine := `"assignees":["` + id + `"]`
	first, last := s.newItem(t, s.list.ID, "First", mine), s.newItem(t, s.list.ID, "Last", mine)
	other, hidden := s.newItem(t, s.list.ID, "Other", ""), s.newItem(t, inside.ID, "Hidden", "")
	const changes = `"title":"Changed","dueDate":"2026-01-02"`
	seen := a.audited(t)
	s.refuseItems(t, token, changes, []workItem{first, other, last}, "items.1"+forbiddenItem)
	requireAudit(t, a, seen, "work_item.update", "failure AUTH_FORBIDDEN "+s.w.ID+` {"fields": ["due_date", "title"], "item_ids": ["`+other.ID+`"]}`)
	stale := last
	stale.UpdatedAt = last.UpdatedAt.Add(-time.Second)
	s.refuseItems(t, token, changes, []workItem{first, stale}, "items.1"+staleItem)
	unknown := hidden
	unknown.ID = unknownID
	b := s.refuseItems(t, token, changes, []workItem{hidden, first, last}, "items.0"+unseenItem)
	if absent := s.refuseItems(t, token, changes, []workItem{unknown, first, last}, "items.0"+unseenItem); string(b) != string(absent) {
		t.Errorf("a hidden work item answers %s, want %s", b, absent)
	}
	if got := s.readItem(t, s.owner, hidden.ID); !reflect.DeepEqual(got, hidden) {
		t.Errorf("the hidden work item is %+v, want %+v", got, hidden)
	}
	// Nobody outside learns more, and without the obstacles the same change succeeds.
	apiHTTP(t, a.base, "POST", s.path("work-item-edits"), editsBody(changes, first), a.newTeam(t, "edits-stranger").owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "POST", s.path("work-item-edits"), editsBody(changes, first), a.token, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "POST", s.path("work-item-edits"), editsBody(changes, first), "", 401, "AUTH_UNAUTHENTICATED")
	if done := s.editItems(t, token, changes, last, first); done.ChangedCount != 2 || done.Items[0].Title != "Changed" || done.Items[1].Title != "Changed" {
		t.Errorf("changed to %+v, want both", done)
	}
}

func testRefusedPositions(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "edits-refusing", "WHY")
	shelf, _ := s.team.project(t, s.owner, "SHELF", selects(s.flow.ID), 201, "")
	narrow, _ := s.team.project(t, s.owner, "SLIM", selects(s.flow.ID), 201, "")
	types := s.choices(t, typeCatalog)
	note := s.field(t, "note", "Note", "text", "")
	s.enable(t, "lists/"+s.list.ID, activation(note, true, true, `"Default"`))
	ready := s.newItem(t, s.list.ID, "Ready", "")
	set := s.newItem(t, s.list.ID, "Set aside", "")
	set, _ = s.shelve(t, s.owner, set, true, 200, "")
	kept := s.newItem(t, s.team.list(t, shelf, "Shelf", "").ID, "Kept", "")
	s.archive(t, s.owner, shelf, true, 200, "")
	early := s.newItem(t, s.team.list(t, narrow, "Slim", "").ID, "Starts late", `"startDate":"2026-05-05"`)
	apiHTTP(t, a.base, "PUT", s.path("projects/"+narrow.ID+"/work-item-types"), `{"updatedAt":"`+written(s.refreshed(t, narrow).UpdatedAt)+`","restricted":true,"typeIds":["`+types[0].ID+`"]}`, s.owner, 200, "")
	stale := s.newItem(t, s.list.ID, "Stale", "")
	stale.UpdatedAt = stale.UpdatedAt.Add(-time.Second)
	unknown := ready
	unknown.ID = unknownID
	s.refuseItems(t, s.owner, `"typeId":"`+types[1].ID+`","dueDate":"2026-05-01",`+setting("note", "null"), []workItem{unknown, set, kept, early, stale, ready},
		"items.0"+unseenItem,
		"items.1 WORK_ITEM_ARCHIVED: The work item is archived",
		"items.2 PROJECT_ARCHIVED: The project is archived",
		"items.3.dueDate VALIDATION_FAILED: Write a date as YYYY-MM-DD, not before the start",
		"items.3.typeId VALIDATION_FAILED: Name a type that the project offers",
		"items.4"+staleItem,
		"items.5.customFields.note VALIDATION_FAILED: Fill in this field")
	// The other project does not enable the field.
	s.refuseItems(t, s.owner, setting("note", `"Text"`), []workItem{ready, early}, "items.1.customFields.note VALIDATION_FAILED: Name a value that the field can hold here")
}

func testSeveralTransitions(t *testing.T, a identityAdmin) {
	h := a.newTeam(t, "edits-moving").newHandoff(t, "HAND")
	id, token, _ := h.developer(t, "edits-developer", grant("edit_field", "ASSIGNED_TO_ME", "review_link"))
	mine := `"assignees":["` + id + `"],`
	first, second := h.newItem(t, h.list.ID, "First", mine+h.complete()), h.newItem(t, h.list.ID, "Second", mine+h.complete())
	other, empty := h.newItem(t, h.list.ID, "Other", h.complete()), h.newItem(t, h.list.ID, "Empty", mine+`"description":""`)
	next := `"statusId":"` + h.forward.ToStatusID + `"`
	seen := a.audited(t)
	b := h.refuseItems(t, token, next, []workItem{first, other, empty},
		"items.1"+forbiddenItem,
		"items.2.statusId TRANSITION_REQUIREMENTS_UNMET: Fill in QA engineer",
		"items.2.statusId TRANSITION_REQUIREMENTS_UNMET: Fill in Acceptance criteria",
		"items.2.statusId TRANSITION_REQUIREMENTS_UNMET: Add a link to the review")
	details := decoded[struct{ Details []unmetDetail }](t, b).Details
	if len(details) != 4 || details[1].Requirement.Kind != "custom_field" || details[1].Requirement.Key != "qa_engineer" || details[3].Requirement.Kind != "review_link" {
		t.Errorf("the refusal is %s, want the requirements", b)
	}
	requireAudit(t, a, seen, "work_item.update", "failure AUTH_FORBIDDEN "+h.team.w.ID+` {"fields": [], "item_ids": ["`+other.ID+`"], "to_status_id": "`+h.forward.ToStatusID+`"}`)
	// Each names the status that the caller saw.
	left := second
	left.StatusID = h.w.status(t, "Done")
	h.refuseItems(t, h.owner, next, []workItem{first, left}, "items.0"+forbiddenItem, "items.1 STATUS_CHANGED: The status changed after you saw it")
	done := h.editItems(t, token, next+`,"reviewLink":"https://example.test/both"`, first, second)
	for _, i := range done.Items {
		if i.Status.Name != "Ready to Test" || *i.ReviewLink != "https://example.test/both" {
			t.Errorf("moved to %+v, want Ready to Test with the link", i)
		}
		entries, _ := h.history(t, token, i.ID, "limit=1")
		if got := entries[0].describe(); got != "transitioned by edits-developer: status "+reference(h.forward.FromStatusID, "Pending")+" to "+reference(h.forward.ToStatusID, "Ready to Test")+
			`; review_link "https://example.test/pull/1" to "https://example.test/both"` {
			t.Errorf("the history says %s, want the transition", got)
		}
	}
}

// testFinishedTogether completes parents alone and with their sub-items, in either order.
func testFinishedTogether(t *testing.T, a identityAdmin) {
	h := a.newHousehold(t, "edits-household", "HOME")
	finish := `"statusId":"` + h.edge.ToStatusID + `"`
	h.put(t, h.visible, "Ready to Test")
	state := func() (parent, visible, hidden workItem) {
		return h.readItem(t, h.owner, h.parent.ID), h.readItem(t, h.owner, h.visible.ID), h.readItem(t, h.owner, h.hidden.ID)
	}
	parent, visible, _ := state()
	alone := h.placed(t, h.w, "Ready to Test", "")
	b := h.refuseItems(t, h.worker, finish, []workItem{alone, parent}, "items.1.confirmed TRANSITION_CONFIRMATION_REQUIRED: Accept the unfinished sub-items")
	unfinished := decoded[struct{ Details []unfinishedDetail }](t, b).Details[0].UnfinishedSubItems
	if unfinished.Total != 1 || unfinished.HiddenCount != 1 || unfinished.Items[0].Title != "Visible" {
		t.Errorf("the refusal is %s, want one visible and one hidden sub-item", b)
	}
	h.policy(t, "block")
	h.refuseItems(t, h.worker, finish+","+accepting, []workItem{parent, alone}, "items.0.statusId TRANSITION_REQUIREMENTS_UNMET: Finish all sub-items")
	// One that finishes in the same change does not stop its parent. The hidden one still does.
	h.refuseItems(t, h.worker, finish, []workItem{parent, visible}, "items.0.statusId TRANSITION_REQUIREMENTS_UNMET: Finish all sub-items")
	h.put(t, h.hidden, "Done")
	for _, parentFirst := range []bool{true, false} {
		h.put(t, h.parent, "Ready to Test")
		h.put(t, h.visible, "Ready to Test")
		parent, visible, _ = state()
		items := []workItem{parent, visible}
		if !parentFirst {
			slices.Reverse(items)
		}
		if done := h.editItems(t, h.worker, finish, items...); done.Items[0].Status.Name != "Done" || done.Items[1].Status.Name != "Done" {
			t.Errorf("moved to %+v, want both in Done", done.Items)
		}
	}
}

const unacceptedSubItems = ".confirmed TRANSITION_CONFIRMATION_REQUIRED: Accept the unfinished sub-items"

// requireOpen requires that the refusal of the work item at a position counts these unfinished
// sub-items.
func requireOpen(t *testing.T, body []byte, position, total, hidden int) {
	t.Helper()
	for _, d := range decoded[struct{ Details []unfinishedDetail }](t, body).Details {
		if d.Field == fmt.Sprintf("items.%d.confirmed", position) {
			if got := d.UnfinishedSubItems; got.Total != total || got.HiddenCount != hidden {
				t.Errorf("place %d has %d visible and %d hidden unfinished sub-items, want %d and %d", position, got.Total, got.HiddenCount, total, hidden)
			}
			return
		}
	}
	t.Errorf("the refusal is %s, want unfinished sub-items at place %d", body, position)
}

// testUncountedSubItems names sub-items beside their parent that the caller may not view or not
// change. The answer about the parent is the one that it has without them.
func testUncountedSubItems(t *testing.T, a identityAdmin) {
	h := a.newHousehold(t, "edits-uncounted", "LEAK")
	finish := `"statusId":"` + h.edge.ToStatusID + `"`
	stranger := h.newItem(t, h.inside.ID, "Stranger", "")
	for _, i := range []workItem{h.visible, h.hidden, stranger} {
		h.put(t, i, "Ready to Test")
	}
	parent, visible := h.readItem(t, h.owner, h.parent.ID), h.readItem(t, h.owner, h.visible.ID)
	hidden, stranger := h.readItem(t, h.owner, h.hidden.ID), h.readItem(t, h.owner, stranger.ID)
	b := h.refuseItems(t, h.worker, finish, []workItem{parent, hidden, visible}, "items.0"+unacceptedSubItems, "items.1"+unseenItem)
	requireOpen(t, b, 0, 0, 1)
	if other := h.refuseItems(t, h.worker, finish, []workItem{parent, stranger, visible}, "items.0"+unacceptedSubItems, "items.1"+unseenItem); string(b) != string(other) {
		t.Errorf("a hidden sub-item answers %s, want %s as for any hidden work item", b, other)
	}
	stale := visible
	stale.UpdatedAt = visible.UpdatedAt.Add(-time.Second)
	b = h.refuseItems(t, h.worker, finish, []workItem{stale, parent}, "items.0"+staleItem, "items.1"+unacceptedSubItems)
	requireOpen(t, b, 1, 1, 1)

	// These may move all of them, but view none, only the sub-item, or only the parent.
	h.put(t, h.hidden, "Done")
	mover, helper := h.role(t, "Mover", all("folder.view")...), h.role(t, "Helper", append(all("folder.view"), grant("view", "ASSIGNED_TO_ME", ""))...)
	h.permit(t, h.owner, h.w, []matrixChange{allow(mover, h.edge), allow(helper, h.edge)}, 200, "")
	_, blind := h.member(t, "uncounted-mover", mover)
	helperID, helping := h.member(t, "uncounted-helper", helper)
	minderID, minding := h.member(t, "uncounted-minder", helper)
	visible, _ = h.editItem(t, h.owner, visible, `"assignees":["`+helperID+`"]`, 200, "")
	parent, _ = h.editItem(t, h.owner, parent, `"assignees":["`+minderID+`"]`, 200, "")
	for _, token := range []string{blind, helping, minding} {
		b = h.refuseItems(t, token, finish, []workItem{visible, parent}, "items.1"+unacceptedSubItems)
		requireOpen(t, b, 1, 0, 1)
	}
}

// testFinishedLineage changes three generations, in which each parent needs the one below.
func testFinishedLineage(t *testing.T, a identityAdmin) {
	h := a.newHousehold(t, "edits-lineage", "LINE")
	finish := `"statusId":"` + h.edge.ToStatusID + `"`
	below := h.newItem(t, h.list.ID, "Below", childOf(h.visible.ID))
	h.put(t, h.hidden, "Done")
	for _, order := range [][]int{{0, 1, 2}, {2, 1, 0}, {1, 2, 0}, {2, 0, 1}} {
		// The parent, its sub-item and the one below that.
		family := make([]workItem, 3)
		for n, i := range []workItem{h.parent, h.visible, below} {
			h.put(t, i, "Ready to Test")
			family[n] = h.readItem(t, h.owner, i.ID)
		}
		stale := family[2]
		stale.UpdatedAt = stale.UpdatedAt.Add(-time.Second)
		refused, sent, want := []workItem{family[0], family[1], stale}, make([]workItem, 3), make([]string, 3)
		reasons := []string{unacceptedSubItems, unacceptedSubItems, staleItem}
		for place, n := range order {
			sent[place], want[place] = refused[n], fmt.Sprintf("items.%d%s", place, reasons[n])
		}
		h.refuseItems(t, h.worker, finish, sent, want...)
		for place, n := range order {
			sent[place] = family[n]
		}
		for _, i := range h.editItems(t, h.worker, finish, sent...).Items {
			if i.Status.Name != "Done" {
				t.Errorf("in the order %v %s is in %s, want Done", order, i.Title, i.Status.Name)
			}
		}
	}
}

func testMalformedEdits(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "edits-malformed", "BAD")
	first, second := s.newItem(t, s.list.ID, "First", ""), s.newItem(t, s.list.ID, "Second", "")
	before := s.movedState(t, first, second)
	many := make([]workItem, 101)
	for n := range many {
		many[n] = first
		many[n].ID = fmt.Sprintf("00000000-0000-7000-8000-%012d", n)
	}
	seen := `{"id":"` + second.ID + `","updatedAt":"` + written(second.UpdatedAt) + `"}`
	member := `["` + s.w.OwnerID + `"]`
	for _, c := range []struct {
		body   string
		fields []string
	}{
		{`{}`, []string{"changes", "items"}},
		{editsBody(`"title":"Changed"`), []string{"items"}},
		{editsBody(`"title":"Changed"`, many...), []string{"items"}},
		{editsBody(`"title":"Changed"`, first, second, first), []string{"items"}},
		{`{"items":[{"id":"mine"}],"changes":{"title":" "}}`, []string{"changes.title", "items.0.id", "items.0.updatedAt"}},
		{`{"items":[` + seen + `],"changes":{"statusId":"` + second.StatusID + `"}}`, []string{"items.0.expectedStatusId"}},
		{editsBody(`"labelIds":[],"addLabelIds":[]`, first), []string{"changes"}},
		{editsBody(`"assignees":[],"removeAssigneeIds":`+member, first), []string{"changes"}},
		{editsBody(`"addAssigneeIds":`+member+`,"removeAssigneeIds":`+strings.ToUpper(member), first), []string{"changes"}},
		{editsBody(setting("note", jsonList(slices.Repeat([]string{unknownID}, 51))), first), []string{"changes.customFields.note"}},
	} {
		b, _ := apiHTTP(t, a.base, "POST", s.path("work-item-edits"), c.body, s.owner, 400, "VALIDATION_FAILED")
		requireFields(t, b, c.fields...)
	}
	if after := s.movedState(t, first, second); after != before {
		t.Errorf("after the refusals the work items are\n%s\nwant\n%s", after, before)
	}
}

// testEditsRace has two changes meet whose work items overlap.
func testEditsRace(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "edits-racing", "RACE")
	next, _ := s.team.project(t, s.owner, "NEXT", selects(s.flow.ID), 201, "")
	first, shared := s.newItem(t, s.list.ID, "First", ""), s.newItem(t, s.team.list(t, next, "List", "").ID, "Shared", "")
	last := s.newItem(t, s.list.ID, "Last", "")
	requests := [2]sent{
		{"POST", "work-item-edits", editsBody(`"description":"Winner"`, first, shared)},
		{"POST", "work-item-edits", editsBody(`"description":"Loser"`, last, shared)},
	}
	if got := s.race(t, requests); got != [2]int{200, 409} {
		t.Errorf("two changes from one revision = %v, want 200 and 409", got)
	}
	for id, want := range map[string]string{first.ID: "Winner", shared.ID: "Winner", last.ID: ""} {
		if got := s.readItem(t, s.owner, id); *got.Description != want {
			t.Errorf("%s has the description %q, want %q", got.Title, *got.Description, want)
		}
	}
}

func testFailedEdits(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "edits-failing", "FAIL")
	first, second := s.newItem(t, s.list.ID, "First", ""), s.newItem(t, s.list.ID, "Second", "")
	before := s.movedState(t, first, second)
	for _, table := range []string{"work_item_activities", "outbox_events"} {
		repair := a.state.FailRows(t, "INSERT", table)
		apiHTTP(t, a.base, "POST", s.path("work-item-edits"), editsBody(`"title":"Lost"`, first, second), s.owner, 500, "INTERNAL_ERROR")
		repair()
	}
	if after := s.movedState(t, first, second); after != before {
		t.Errorf("after the failures the work items are\n%s\nwant\n%s", after, before)
	}
}

// testLargeEdit has as many work items as one request can name take a transition, which needs
// the two custom fields that they get with it.
func testLargeEdit(t *testing.T, a identityAdmin) {
	h := a.newTeam(t, "edits-many").newHandoff(t, "MANY")
	h.permit(t, h.owner, h.w, []matrixChange{allow(h.roles(t)["Owner"], h.forward)}, 200, "")
	items := make([]workItem, 100)
	for n := range items {
		members := ""
		if n > 0 {
			members = childOf(items[0].ID)
		}
		items[n] = h.newItem(t, h.list.ID, fmt.Sprintf("Item %d", n+1), members)
	}
	items[0] = h.readItem(t, h.owner, items[0].ID)
	values := map[string]string{"qa_engineer": `"` + h.team.w.OwnerID + `"`, "acceptance_criteria": `"It works"`}
	changes := `"statusId":"` + h.forward.ToStatusID + `","reviewLink":"https://example.test/many","customFields":{"qa_engineer":` + values["qa_engineer"] + `,"acceptance_criteria":` + values["acceptance_criteria"] + `}`
	started := time.Now()
	done := h.editItems(t, h.owner, changes, items...)
	t.Logf("changed 100 work items in %s", time.Since(started))
	if done.ChangedCount != 100 {
		t.Errorf("changed %d, want 100", done.ChangedCount)
	}
	for n, i := range done.Items {
		if i.Status.Name != "Ready to Test" || *i.ReviewLink != "https://example.test/many" || i.Title != fmt.Sprintf("Item %d", n+1) {
			t.Errorf("place %d has %+v, want it in Ready to Test with the link", n, i)
		}
	}
	for _, i := range []workItem{items[0], items[99]} {
		h.requireValues(t, h.owner, i.ID, values)
		if entries, _ := h.history(t, h.owner, i.ID, "limit=1"); !strings.HasPrefix(entries[0].describe(), "transitioned by edits-many: ") {
			t.Errorf("the history says %s, want the transition", entries[0].describe())
		}
	}
}
