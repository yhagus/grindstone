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

// workItem is a work item as one reader sees it. What they may not view is nil.
type workItem struct {
	ID, Key, Title, ListID, ProjectID, StatusID string
	Status                                      struct{ Name, Color, Effect string }
	TypeID, PriorityID                          *string
	EstimateID, EstimateLabel                   *string
	Cycles                                      []itemCycle
	Modules                                     []itemModule
	LabelIDs                                    []string
	Assignees                                   []assignee
	Description, StartDate, DueDate, ReviewLink *string
	CreatedBy                                   *person
	CreatedAt, UpdatedAt                        time.Time
	ArchivedAt                                  *time.Time
	EditableFields                              []string
	Parent                                      *parentItem
}

type person struct{ ID, Name string }

type assignee struct {
	person
	IsPrimary *bool
}

// people describes the assignees by name, the primary one with a star.
func (i workItem) people() string {
	names := []string{}
	for _, a := range i.Assignees {
		if a.IsPrimary != nil && *a.IsPrimary {
			a.Name += "*"
		}
		names = append(names, a.Name)
	}
	return strings.Join(names, " ")
}

// everyItemField are the keys of what somebody can edit in a work item, in order.
var everyItemField = []string{"title", "description", "type", "priority", "labels", "cycles", "modules", "assignees", "primary_assignee", "start_date", "due_date", "review_link", "list"}

// everyFormField leaves out the list, which a form is about already.
var everyFormField = []string{"title", "description", "type", "priority", "labels", "assignees", "primary_assignee", "start_date", "due_date", "review_link"}

// testWorkItems creates, finds and edits work items on a server of its own.
func testWorkItems(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("creation", func(t *testing.T) { testItemCreation(t, a) })
	t.Run("defaults", func(t *testing.T) { testItemDefaults(t, a) })
	t.Run("the default assignee", func(t *testing.T) { testDefaultAssignee(t, a) })
	t.Run("refused creations", func(t *testing.T) { testRefusedItems(t, a) })
	t.Run("required custom fields", func(t *testing.T) { testRequiredItemFields(t, a) })
	t.Run("who may create", func(t *testing.T) { testItemCreators(t, a) })
	t.Run("numbers", func(t *testing.T) { testItemNumbers(t, a) })
}

// addItem asks for a work item as the owner of token. members are JSON members besides
// the title.
func (s team) addItem(t *testing.T, token, listID, title, members string, status int, code string) (workItem, []byte) {
	t.Helper()
	body := strings.TrimSuffix(`{"listId":"`+listID+`","title":"`+title+`",`+members, ",") + "}"
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-items"), body, token, status, code)
	return decoded[workItem](t, b), b
}

// newItem has the owner create a work item.
func (s team) newItem(t *testing.T, listID, title, members string) workItem {
	t.Helper()
	i, _ := s.addItem(t, s.owner, listID, title, members, 201, "")
	return i
}

func (s team) readItem(t *testing.T, token, id string) workItem {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+id), "", token, 200, "")
	return decoded[workItem](t, b)
}

// workplace is a project whose lists use the workflow Delivery.
type workplace struct {
	team
	flow    workflow
	project project
	list    node
}

func (a identityAdmin) newWorkplace(t *testing.T, slug, identifier string) workplace {
	t.Helper()
	s := a.newTeam(t, slug)
	w := s.delivery(t, "Delivery")
	p, _ := s.project(t, s.owner, identifier, selects(w.ID), 201, "")
	return workplace{s, w, p, s.list(t, p, "List", "")}
}

// assignment writes who is assigned as JSON members.
func assignment(primary string, ids ...string) string {
	return `"assignees":` + jsonList(ids) + `,"primaryAssigneeId":"` + primary + `"`
}

func testItemCreation(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-creating", "ATL")
	ada, _ := s.member(t, "item-ada", s.roles(t)["Member"])
	bob, _ := s.member(t, "item-bob", s.roles(t)["Member"])
	backend, _ := s.label(t, s.owner, s.project.ID, `{"name":"Backend","color":"#0091ff"}`, 201, "")
	api, _ := s.label(t, s.owner, s.project.ID, `{"name":"API","color":"#0091ff"}`, 201, "")
	bug, high := s.choices(t, typeCatalog)[1], s.choices(t, priorityCatalog)[1]
	changes, seen := a.state.CountEvents(t, "work_item.changed"), a.audited(t)

	created, b := s.addItem(t, s.owner, s.list.ID, " Sign in fails ", `"typeId":"`+strings.ToUpper(bug.ID)+`","priorityId":"`+high.ID+`","description":"Since Monday",
		"labelIds":["`+backend.ID+`","`+strings.ToUpper(api.ID)+`"],`+assignment(strings.ToUpper(bob), ada, bob)+`,"startDate":"2026-03-01","dueDate":"2026-03-01","reviewLink":"https://example.test/pull/1"`, 201, "")
	want := workItem{ID: created.ID, Key: "ATL-1", Title: "Sign in fails", ListID: s.list.ID, ProjectID: s.project.ID, StatusID: s.flow.status(t, "Pending"),
		Status: created.Status, TypeID: &bug.ID, PriorityID: &high.ID, LabelIDs: []string{api.ID, backend.ID},
		Assignees:   []assignee{{person{ada, "item-ada"}, new(false)}, {person{bob, "item-bob"}, new(true)}},
		Cycles:      []itemCycle{},
		Modules:     []itemModule{},
		Description: new("Since Monday"), StartDate: new("2026-03-01"), DueDate: new("2026-03-01"), ReviewLink: new("https://example.test/pull/1"),
		CreatedBy: &person{s.w.OwnerID, "item-creating"}, CreatedAt: created.CreatedAt, UpdatedAt: created.UpdatedAt, EditableFields: everyItemField}
	if !reflect.DeepEqual(created, want) {
		t.Errorf("created %s, want %+v", b, want)
	}
	if created.Status.Name != "Pending" || created.Status.Color != "#8b8d98" || created.Status.Effect != "not_started" {
		t.Errorf("the status is %+v, want Pending, which is not started", created.Status)
	}
	if parsed, err := uuid.Parse(created.ID); err != nil || parsed.Version() != 7 || created.CreatedAt.IsZero() {
		t.Errorf("created %s, want a UUIDv7 and a date", b)
	}
	if got := s.readItem(t, s.owner, created.ID); !reflect.DeepEqual(got, want) {
		t.Errorf("reads %+v, want %+v", got, want)
	}
	if n := a.state.CountEvents(t, "work_item.changed"); n != changes+1 {
		t.Errorf("the creation left %d events, want one", n-changes)
	}
	event := a.state.LatestOutboxEvent(t)
	support.Poll(t, 30*time.Second, "the delivery of the event", func() bool {
		e, _ := a.state.OutboxEvent(t, event)
		return e.State == "delivered"
	})
	// The history shows an ordinary change, not the audit trail.
	requireAudit(t, a, seen, "work_item.create")
}

func testItemDefaults(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-defaults", "DEF")
	types, priorities := s.choices(t, typeCatalog), s.choices(t, priorityCatalog)
	plain, b := s.addItem(t, s.owner, s.list.ID, "Plain", "", 201, "")
	want := workItem{ID: plain.ID, Key: "DEF-1", Title: "Plain", ListID: s.list.ID, ProjectID: s.project.ID, StatusID: s.flow.status(t, "Pending"), Status: plain.Status,
		TypeID: &types[0].ID, PriorityID: &priorities[4].ID, LabelIDs: []string{}, Cycles: []itemCycle{}, Modules: []itemModule{}, Assignees: []assignee{}, Description: new(""), StartDate: new(""), DueDate: new(""), ReviewLink: new(""),
		CreatedBy: plain.CreatedBy, CreatedAt: plain.CreatedAt, UpdatedAt: plain.UpdatedAt, EditableFields: everyItemField}
	if !reflect.DeepEqual(plain, want) || strings.Contains(string(b), "archivedAt") {
		t.Errorf("created %s, want a Task with the priority None and nothing else", b)
	}
	if none := s.newItem(t, s.list.ID, "Without a priority", `"priorityId":""`); *none.PriorityID != "" {
		t.Errorf("the priority is %q, want none", *none.PriorityID)
	}
	// The first type that the project offers counts.
	s.restrictTypes(t, s.owner, s.project.ID, s.project.UpdatedAt, []string{types[3].ID, types[2].ID}, 200, "")
	if offered := s.newItem(t, s.list.ID, "Offered", ""); *offered.TypeID != types[2].ID {
		t.Errorf("the type is %q, want Feature, the first of the two", *offered.TypeID)
	}
	// Only a workflow without a status to start in lets work begin at another one.
	categories := s.categories(t)
	started, _ := s.design(t, s.owner, `{"name":"Started","statuses":[`+newStatus("Developing", "#8b8d98", categories[2].ID)+","+newStatus("Done", "#8b8d98", categories[3].ID)+`]}`, 201, "")
	list, _ := s.change(t, s.owner, s.team.list(t, s.project, "Started", ""), selects(started.ID), 200, "")
	if begun := s.newItem(t, list.ID, "Begun", ""); begun.StatusID != started.Statuses[0].ID || begun.Status.Effect != "in_progress" {
		t.Errorf("the status is %+v, want Developing", begun.Status)
	}
	_, b = s.addItem(t, s.owner, list.ID, "Finished", `"statusId":"`+started.Statuses[1].ID+`"`, 400, "VALIDATION_FAILED")
	requireField(t, b, "statusId")
}

// testDefaultAssignee assigns new work items to whom the project names.
func testDefaultAssignee(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-assigning", "AUTO")
	member := s.roles(t)["Member"]
	ada, _ := s.member(t, "assigning-ada", member)
	bob, _ := s.member(t, "assigning-bob", member)
	_, narrow := s.member(t, "assigning-narrow", s.role(t, "Narrow", all("folder.view", "work_item.view", "work_item.create")...))
	formed := func(token string) string {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", s.path("lists/"+s.list.ID+"/work-item-form"), "", token, 200, "")
		return jsonOf(decoded[map[string]any](t, b)["defaultAssignee"])
	}
	s.patch(t, s.owner, s.project, `"defaultAssigneeId":"`+ada+`"`, 200, "")
	if got := formed(s.owner); got != reference(ada, "assigning-ada") {
		t.Errorf("the form names %s, want Ada", got)
	}
	if got := formed(narrow); got != "null" {
		t.Errorf("the form tells %s to somebody who may not view assignees", got)
	}
	item := s.newItem(t, s.list.ID, "Assigned", "")
	if got := item.people(); got != "assigning-ada" {
		t.Errorf("assigned are %q, want Ada, who is not the primary one", got)
	}
	entries, _ := s.history(t, s.owner, item.ID, "")
	if got := entries[0].describe(); !strings.Contains(got, "assignees null to ["+reference(ada, "assigning-ada")+"]") {
		t.Errorf("the history says %s, want the assignment", got)
	}
	for members, want := range map[string]string{`"assignees":[]`: "", assignment(bob, bob): "assigning-bob*", `"primaryAssigneeId":"` + ada + `"`: "assigning-ada*"} {
		if got := s.newItem(t, s.list.ID, "Chosen", members).people(); got != want {
			t.Errorf("%s assigned %q, want %q", members, got, want)
		}
	}
	// The default needs no right, but doing without it does.
	made, _ := s.addItem(t, narrow, s.list.ID, "Without rights", "", 201, "")
	if got := s.readItem(t, s.owner, made.ID).people(); got != "assigning-ada" {
		t.Errorf("assigned are %q, want Ada", got)
	}
	s.addItem(t, narrow, s.list.ID, "Refused", `"assignees":[]`, 403, "AUTH_FORBIDDEN")
	// Somebody who could not view the work item is not assigned.
	s.replace(t, s.owner, s.w.ID, ada, nil, []workspaceRole{member}, 200, "")
	if got := s.newItem(t, s.list.ID, "Unassigned", "").people(); got != "" || formed(s.owner) != "null" {
		t.Errorf("assigned are %q, want nobody", got)
	}
	s.addItem(t, narrow, s.list.ID, "Unassigned", `"assignees":[]`, 201, "")
}

func testRefusedItems(t *testing.T, a identityAdmin) {
	s, other := a.newWorkplace(t, "item-refusing", "REF"), a.newWorkplace(t, "item-refusing-elsewhere", "ELSE")
	types := s.choices(t, typeCatalog)
	s.restrictTypes(t, s.owner, s.project.ID, s.project.UpdatedAt, []string{types[0].ID}, 200, "")
	neighbor, _ := s.team.project(t, s.owner, "NEAR", "", 201, "")
	foreign, _ := s.label(t, s.owner, neighbor.ID, `{"name":"Foreign","color":"#0091ff"}`, 201, "")
	ada, _ := s.member(t, "item-refusing-ada", s.roles(t)["Member"])
	blank, _ := s.member(t, "item-refusing-blank")
	disabled, _ := s.member(t, "item-refusing-disabled", s.roles(t)["Member"])
	a.state.SetIdentityEnabled(t, disabled, "staff", false)
	many := make([]string, 51)
	for i := range many {
		many[i] = fmt.Sprintf("01930000-0000-7000-8000-%012d", i)
	}
	for _, c := range []struct{ name, members, field string }{
		{"a disabled type", `"typeId":"` + types[1].ID + `"`, "typeId"},
		{"an unknown type", `"typeId":"` + unknownID + `"`, "typeId"},
		{"a type of another workspace", `"typeId":"` + other.choices(t, typeCatalog)[0].ID + `"`, "typeId"},
		{"no type", `"typeId":""`, "typeId"},
		{"an unknown priority", `"priorityId":"` + unknownID + `"`, "priorityId"},
		{"a priority of another workspace", `"priorityId":"` + other.choices(t, priorityCatalog)[0].ID + `"`, "priorityId"},
		{"a started status", `"statusId":"` + s.flow.status(t, "Ready to Test") + `"`, "statusId"},
		{"a completed status", `"statusId":"` + s.flow.status(t, "Done") + `"`, "statusId"},
		{"a status of another workflow", `"statusId":"` + other.flow.status(t, "Pending") + `"`, "statusId"},
		{"a label of another project", `"labelIds":["` + foreign.ID + `"]`, "labelIds"},
		{"a label twice", `"labelIds":["` + foreign.ID + `","` + strings.ToUpper(foreign.ID) + `"]`, "labelIds"},
		{"too many labels", `"labelIds":` + jsonList(many), "labelIds"},
		{"too many assignees", `"assignees":` + jsonList(many), "assignees"},
		{"an unknown assignee", `"assignees":["` + unknownID + `"]`, "assignees"},
		{"an assignee of another workspace", `"assignees":["` + other.w.OwnerID + `"]`, "assignees"},
		{"an assignee who could not view it", `"assignees":["` + ada + `","` + blank + `"]`, "assignees"},
		{"an assignee without the Staff identity", `"assignees":["` + disabled + `"]`, "assignees"},
		{"a primary assignee outside the assignees", assignment(s.w.OwnerID, ada), "assignees"},
		{"a primary assignee alone", `"primaryAssigneeId":"` + ada + `"`, "assignees"},
		{"no date", `"startDate":"2026-02-30"`, "startDate"},
		{"a moment", `"dueDate":"2026-02-03T10:00:00Z"`, "dueDate"},
		{"a due date before the start", `"startDate":"2026-03-02","dueDate":"2026-03-01"`, "dueDate"},
		{"a review link without a host", `"reviewLink":"example.test"`, "reviewLink"},
		{"a script as the review link", `"reviewLink":"javascript:alert(1)"`, "reviewLink"},
		{"a long description", `"description":"` + strings.Repeat("d", 50001) + `"`, "description"},
		{"a key", `"key":"REF-9"`, "key"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, b := s.addItem(t, s.owner, s.list.ID, "Refused", c.members, 400, "VALIDATION_FAILED")
			requireFieldOrItem(t, b, c.field)
		})
	}
	for _, title := range []string{"", "  ", strings.Repeat("t", 501)} {
		_, b := s.addItem(t, s.owner, s.list.ID, title, "", 400, "VALIDATION_FAILED")
		requireField(t, b, "title")
	}
	_, b := s.addItem(t, s.owner, "list", "Refused", "", 400, "VALIDATION_FAILED")
	requireField(t, b, "listId")

	bare := s.team.list(t, neighbor, "Bare", "")
	s.addItem(t, s.owner, bare.ID, "Refused", "", 409, "LIST_WITHOUT_WORKFLOW")
	for _, id := range []string{unknownID, other.list.ID, s.project.ID} {
		s.addItem(t, s.owner, id, "Refused", "", 404, "NOT_FOUND")
	}
	discarded := s.team.list(t, s.project, "Discarded", "")
	s.discard(t, s.owner, "list", discarded.ID)
	s.addItem(t, s.owner, discarded.ID, "Refused", "", 404, "NOT_FOUND")
	// Nothing took a number, and a list without a workflow can still get its first one.
	if kept := s.newItem(t, s.list.ID, "Kept", ""); kept.Key != "REF-1" {
		t.Errorf("the key is %s, want REF-1", kept.Key)
	}
	s.change(t, s.owner, bare, selects(s.flow.ID), 200, "")
	s.archive(t, s.owner, s.refreshed(t, s.project), true, 200, "")
	s.addItem(t, s.owner, s.list.ID, "Refused", "", 409, "PROJECT_ARCHIVED")
}

// testRequiredItemFields refuses a work item that would lack a required custom field.
func testRequiredItemFields(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-requiring", "REQ")
	environment, team := s.field(t, "environment", "Environment", "text", ""), s.field(t, "squad", "Squad", "text", "")
	_, partial := s.member(t, "item-requiring-partial", s.role(t, "Partial", append(all("folder.view", "work_item.view", "work_item.create"), grant("view_field", "ALL", "squad"))...))
	s.enable(t, "projects/"+s.project.ID, activation(environment, true, true, ""), activation(team, true, true, ""))
	_, b := s.addItem(t, s.owner, s.list.ID, "Incomplete", "", 400, "VALIDATION_FAILED")
	requireFields(t, b, "customFields.environment", "customFields.squad")
	// Whoever may not view a field learns only that one is missing.
	_, b = s.addItem(t, partial, s.list.ID, "Incomplete", "", 400, "VALIDATION_FAILED")
	requireFields(t, b, "customFields", "customFields.squad")
	if strings.Contains(string(b), "nvironment") {
		t.Errorf("the refusal discloses the field: %s", b)
	}
	// The list can go without a field, and a default is a value.
	s.enable(t, "lists/"+s.list.ID, activation(environment, false, true, ""), activation(team, true, true, `"Core"`))
	s.newItem(t, s.list.ID, "Complete", "")
}

func testItemCreators(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-creators", "WHO")
	folder := s.folder(t, s.project, "Folder", "")
	inside := s.team.list(t, s.project, "Inside", folder.ID)
	urgent, bug := s.choices(t, priorityCatalog)[0], s.choices(t, typeCatalog)[1]
	label, _ := s.label(t, s.owner, s.project.ID, `{"name":"Label","color":"#0091ff"}`, 201, "")

	_, viewer := s.member(t, "item-viewer", s.role(t, "Viewer", all("folder.view", "work_item.view", "work_item.edit_field")...))
	_, blank := s.member(t, "item-blank", s.role(t, "Blank", all("work_item.create")...))
	insider, insiderToken := s.member(t, "item-insider")
	s.assign(t, folder.ID, insider, s.roles(t)["Member"])
	seen := a.audited(t)
	s.addItem(t, viewer, s.list.ID, "Refused", "", 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "work_item.create", "failure AUTH_FORBIDDEN "+s.w.ID+` {"list_id": "`+s.list.ID+`"}`)
	s.addItem(t, blank, s.list.ID, "Refused", "", 404, "NOT_FOUND")
	s.addItem(t, insiderToken, s.list.ID, "Refused", "", 404, "NOT_FOUND")
	s.addItem(t, insiderToken, inside.ID, "Inside", "", 201, "")
	s.addItem(t, a.token, s.list.ID, "Refused", "", 403, "AUTH_FORBIDDEN")
	s.addItem(t, "", s.list.ID, "Refused", "", 401, "AUTH_UNAUTHENTICATED")
	stranger := a.newTeam(t, "item-stranger")
	s.addItem(t, stranger.owner, s.list.ID, "Refused", "", 404, "NOT_FOUND")

	// The creation covers the title, the type and the status. Any other value needs its field.
	id, narrow := s.member(t, "item-narrow", s.role(t, "Narrow", append(all("folder.view", "work_item.create", "work_item.view"),
		grant("edit_field", "CREATED_BY_ME", "description"), grant("edit_field", "ASSIGNED_TO_ME", "priority"), grant("view_field", "ALL", "description"))...))
	made, b := s.addItem(t, narrow, s.list.ID, "Narrow", `"typeId":"`+bug.ID+`","statusId":"`+s.flow.status(t, "Pending")+`","description":"Mine"`, 201, "")
	if *made.Description != "Mine" || !slices.Equal(made.EditableFields, []string{"description"}) {
		t.Errorf("created %s, want its description, which alone can change", b)
	}
	for _, hidden := range []string{"typeId", "priorityId", "labelIds", "assignees", "startDate", "dueDate", "reviewLink"} {
		if strings.Contains(string(b), hidden) {
			t.Errorf("the reply holds %s, which the creator may not view: %s", hidden, b)
		}
	}
	for _, members := range []string{`"priorityId":"` + urgent.ID + `"`, `"priorityId":""`, `"labelIds":["` + label.ID + `"]`, `"startDate":"2026-01-01"`, `"dueDate":"2026-01-01"`,
		`"reviewLink":"https://example.test"`, `"assignees":["` + id + `"],"priorityId":"` + urgent.ID + `"`, `"description":"Mine","startDate":"2026-01-01"`} {
		s.addItem(t, narrow, s.list.ID, "Refused", members, 403, "AUTH_FORBIDDEN")
	}
}

// testItemNumbers creates in two lists at once.
func testItemNumbers(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-numbers", "NUM")
	other := s.team.list(t, s.project, "Other", "")
	keys := map[string]bool{}
	for range 3 {
		requests := [2]sent{}
		for i, list := range []string{s.list.ID, other.ID} {
			requests[i] = sent{"POST", "work-items", `{"listId":"` + list + `","title":"Together"}`}
		}
		if got := s.race(t, requests); got != [2]int{201, 201} {
			t.Fatalf("creations = %v, want both", got)
		}
	}
	for _, i := range s.foundItems(t, s.owner, "") {
		keys[i.Key] = true
	}
	for _, want := range []string{"NUM-1", "NUM-2", "NUM-3", "NUM-4", "NUM-5", "NUM-6"} {
		if !keys[want] || len(keys) != 6 {
			t.Errorf("the keys are %v, want NUM-1 to NUM-6", keys)
		}
	}
	// Each project counts on its own.
	neighbor, _ := s.team.project(t, s.owner, "NEXT", selects(s.flow.ID), 201, "")
	if first := s.newItem(t, s.team.list(t, neighbor, "List", "").ID, "First", ""); first.Key != "NEXT-1" {
		t.Errorf("the key is %s, want NEXT-1", first.Key)
	}
}

// foundItems returns the work items that the owner of token sees, whose number has to be the
// total. query holds parameters, such as "projectId=…".
func (s team) foundItems(t *testing.T, token, query string) []workItem {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-items?limit=100&"+query), "", token, 200, "")
	page := decoded[pageOf[workItem]](t, b)
	if page.Total != len(page.Items) {
		t.Errorf("the list counts %d items, want its %d", page.Total, len(page.Items))
	}
	return page.Items
}

// titles returns the titles of items in their order.
func titles(items []workItem) []string {
	found := []string{}
	for _, i := range items {
		found = append(found, i.Title)
	}
	return found
}
