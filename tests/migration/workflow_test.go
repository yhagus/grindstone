package migration_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// workflow is a workflow as those who may read it see it.
type workflow struct {
	ID, Name, Description, ChildrenPolicy string
	Statuses                              []workflowStatus
	Transitions                           []transition
	CreatedAt, UpdatedAt                  time.Time
}

type workflowStatus struct{ ID, Name, Color, CategoryID, Effect string }

// listWorkflow is the effective workflow of a list.
type listWorkflow struct {
	Source   string
	Workflow *workflow
}

// testWorkflows creates workflows and selects them for projects and lists on a
// server of its own.
func testWorkflows(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("creation", func(t *testing.T) { testWorkflowCreation(t, a) })
	t.Run("statuses", func(t *testing.T) { testWorkflowStatuses(t, a) })
	t.Run("order", func(t *testing.T) { testStatusOrder(t, a) })
	t.Run("refused requests", func(t *testing.T) { testRefusedWorkflows(t, a) })
	t.Run("the most statuses", func(t *testing.T) { testStatusLimit(t, a) })
	t.Run("reuse", func(t *testing.T) { testWorkflowReuse(t, a) })
	t.Run("refused choices", func(t *testing.T) { testRefusedChoices(t, a) })
	t.Run("deletion", func(t *testing.T) { testWorkflowDeletion(t, a) })
	t.Run("who may read", func(t *testing.T) { testWorkflowReaders(t, a) })
	t.Run("who may change", func(t *testing.T) { testWorkflowAuthority(t, a) })
	t.Run("who may choose", func(t *testing.T) { testWorkflowChoosers(t, a) })
	t.Run("unused statuses", func(t *testing.T) { testUnusedStatuses(t, a) })
	t.Run("refused impacts", func(t *testing.T) { testRefusedImpacts(t, a) })
	t.Run("races", func(t *testing.T) { testWorkflowRaces(t, a) })
}

// newStatus writes a status for a request.
func newStatus(name, color, categoryID string) string {
	return `{"name":"` + name + `","color":"` + color + `","categoryId":"` + categoryID + `"}`
}

// design asks for a new workflow as the owner of token. body is the whole request.
func (s team) design(t *testing.T, token, body string, status int, code string) (workflow, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("workflows"), body, token, status, code)
	return decoded[workflow](t, b), b
}

// workflow creates a workflow with one status called Open.
func (s team) workflow(t *testing.T, name string) workflow {
	t.Helper()
	w, _ := s.design(t, s.owner, `{"name":"`+name+`","statuses":[`+newStatus("Open", "#3e63dd", s.categories(t)[1].ID)+`]}`, 201, "")
	return w
}

// alter sends a change, written as JSON members, below the address of the workflow
// as the owner of token last saw it in from.
func (s team) alter(t *testing.T, token, method, rest string, from workflow, members string, status int, code string) (workflow, []byte) {
	t.Helper()
	body := strings.TrimSuffix(`{"updatedAt":"`+written(from.UpdatedAt)+`",`+members, ",") + "}"
	b, _ := apiHTTP(t, s.base, method, s.path("workflows/"+from.ID+rest), body, token, status, code)
	return decoded[workflow](t, b), b
}

// requireWorkflow requires that the owner reads the workflow as want.
func (s team) requireWorkflow(t *testing.T, want workflow) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("workflows/"+want.ID), "", s.owner, 200, "")
	if got := decoded[workflow](t, b); !reflect.DeepEqual(got, want) {
		t.Errorf("the workflow is %+v, want %+v", got, want)
	}
}

// requireEffective requires where the effective workflow of the list comes from, and
// which one it is. want is nil for none.
func (s team) requireEffective(t *testing.T, token string, list node, source string, want *workflow) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("lists/"+list.ID+"/workflow"), "", token, 200, "")
	if got := decoded[listWorkflow](t, b); got.Source != source || !reflect.DeepEqual(got.Workflow, want) {
		t.Errorf("%s has %s, want %+v from %s", list.Name, b, want, source)
	}
	if want == nil && strings.Contains(string(b), `"workflow"`) {
		t.Errorf("%s has %s, want no workflow", list.Name, b)
	}
}

// selects writes the choice of a workflow, empty for none, as a JSON member.
func selects(id string) string { return `"workflowId":"` + id + `"` }

// statusNames returns the names of the statuses in their order.
func (w workflow) statusNames() []string {
	names := []string{}
	for _, s := range w.Statuses {
		names = append(names, s.Name)
	}
	return names
}

// testWorkflowReuse follows the lists of two projects while their defaults and one
// override change.
func testWorkflowReuse(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "workflow-reusing")
	shared, next, special := s.workflow(t, "Shared"), s.workflow(t, "Next"), s.workflow(t, "Special")
	atlas, _ := s.project(t, s.owner, "ATLAS", selects(shared.ID), 201, "")
	borealis, _ := s.project(t, s.owner, "BOREALIS", "", 201, "")
	following, own, other := s.list(t, atlas, "Following", ""), s.list(t, atlas, "Own", ""), s.list(t, borealis, "Other", "")
	if atlas.WorkflowID != shared.ID || borealis.WorkflowID != "" || following.WorkflowID == nil || *following.WorkflowID != "" {
		t.Errorf("created with %q, %q and %v, want %s, none and none", atlas.WorkflowID, borealis.WorkflowID, following.WorkflowID, shared.ID)
	}
	s.requireEffective(t, s.owner, following, "project", &shared)
	s.requireEffective(t, s.owner, other, "none", nil)

	// Both projects use the same workflow.
	borealis, _ = s.patch(t, s.owner, borealis, selects(strings.ToUpper(shared.ID)), 200, "")
	if borealis.WorkflowID != shared.ID {
		t.Errorf("the project selects %q, want %s", borealis.WorkflowID, shared.ID)
	}
	s.requireProject(t, s.owner, borealis)
	s.requireEffective(t, s.owner, other, "project", &shared)

	own, _ = s.change(t, s.owner, own, selects(special.ID), 200, "")
	if read, _ := s.node(t, s.owner, own, 200, ""); read.WorkflowID == nil || *read.WorkflowID != special.ID {
		t.Errorf("the list selects %v, want %s", read.WorkflowID, special.ID)
	}
	if b, _ := apiHTTP(t, a.base, "GET", s.path("tree"), "", s.owner, 200, ""); strings.Count(string(b), selects(special.ID)) != 1 {
		t.Errorf("the tree is %s, want %s once, at the list that selects it", b, special.ID)
	}
	s.requireEffective(t, s.owner, own, "list", &special)

	// Another default moves the lists without an override, and only those of the project.
	atlas, _ = s.patch(t, s.owner, atlas, selects(next.ID), 200, "")
	s.requireEffective(t, s.owner, following, "project", &next)
	s.requireEffective(t, s.owner, own, "list", &special)
	s.requireEffective(t, s.owner, other, "project", &shared)

	// Another field leaves both choices alone.
	atlas, _ = s.patch(t, s.owner, atlas, `"name":"Atlas"`, 200, "")
	own, _ = s.change(t, s.owner, own, `"name":"Renamed"`, 200, "")
	s.requireEffective(t, s.owner, following, "project", &next)
	s.requireEffective(t, s.owner, own, "list", &special)

	// Without an override the list follows again, also to no workflow at all.
	own, _ = s.change(t, s.owner, own, selects(""), 200, "")
	s.requireEffective(t, s.owner, own, "project", &next)
	s.patch(t, s.owner, atlas, selects(""), 200, "")
	s.requireEffective(t, s.owner, own, "none", nil)
	// An override does not need a default.
	s.change(t, s.owner, own, selects(special.ID), 200, "")
	s.requireEffective(t, s.owner, own, "list", &special)
	if got := special.statusNames(); !slices.Equal(got, []string{"Open"}) {
		t.Errorf("statuses = %v, want Open", got)
	}
}

func testWorkflowCreation(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "workflow-creating")
	categories, seen := s.categories(t), a.audited(t)
	delivery, b := s.design(t, s.owner, `{"name":" Delivery ","description":" How we ship ","statuses":[`+
		newStatus(" Pending ", "#8b8d98", strings.ToUpper(categories[1].ID))+","+newStatus("Developing", "#f5a524", categories[2].ID)+","+
		newStatus("Dropped", "#e5484d", categories[4].ID)+","+newStatus("Released", "#30a46c", categories[3].ID)+`]}`, 201, "")
	if len(delivery.Statuses) != 4 {
		t.Fatalf("created %s, want four statuses", b)
	}
	want := workflow{ID: delivery.ID, Name: "Delivery", Description: "How we ship", ChildrenPolicy: "warn", CreatedAt: delivery.CreatedAt, UpdatedAt: delivery.UpdatedAt,
		Transitions: []transition{},
		Statuses: []workflowStatus{
			{delivery.Statuses[0].ID, "Pending", "#8b8d98", categories[1].ID, "not_started"},
			{delivery.Statuses[1].ID, "Developing", "#f5a524", categories[2].ID, "in_progress"},
			{delivery.Statuses[2].ID, "Dropped", "#e5484d", categories[4].ID, "cancelled"},
			{delivery.Statuses[3].ID, "Released", "#30a46c", categories[3].ID, "completed"},
		}}
	if !reflect.DeepEqual(delivery, want) || delivery.CreatedAt.IsZero() || delivery.UpdatedAt.IsZero() {
		t.Errorf("created %s, want %+v", b, want)
	}
	s.requireWorkflow(t, delivery)

	blank, _ := s.design(t, s.owner, `{"name":"Blank"}`, 201, "")
	if blank.Description != "" || blank.Statuses == nil || len(blank.Statuses) != 0 {
		t.Errorf("created %+v, want no description and an empty list of statuses", blank)
	}
	b, _ = apiHTTP(t, a.base, "GET", s.path("workflows?page=2&limit=1"), "", s.owner, 200, "")
	if page := decoded[pageOf[workflow]](t, b); page.Total != 2 || len(page.Items) != 1 || !reflect.DeepEqual(page.Items[0], delivery) {
		t.Errorf("the second page is %s, want Delivery after Blank, 2 in all", b)
	}

	s.design(t, s.owner, `{"name":"Delivery"}`, 409, "WORKFLOW_NAME_TAKEN")
	s.design(t, s.owner, `{"name":"Twice","statuses":[`+newStatus("Open", "#3e63dd", categories[0].ID)+","+newStatus(" Open", "#000000", categories[1].ID)+`]}`, 409, "STATUS_NAME_TAKEN")
	b, _ = apiHTTP(t, a.base, "GET", s.path("workflows"), "", s.owner, 200, "")
	if page := decoded[pageOf[workflow]](t, b); page.Total != 2 {
		t.Errorf("there are %d workflows, want the refused ones to leave nothing behind", page.Total)
	}
	requireAudit(t, a, seen, "workflow.create",
		"success "+s.w.ID+` {"name": "Delivery", "statuses": 4, "workflow_id": "`+delivery.ID+`"}`,
		"success "+s.w.ID+` {"name": "Blank", "statuses": 0, "workflow_id": "`+blank.ID+`"}`,
		"failure WORKFLOW_NAME_TAKEN "+s.w.ID+` {"name": "Delivery", "statuses": 0}`,
		"failure STATUS_NAME_TAKEN "+s.w.ID+` {"name": "Twice", "statuses": 2}`)
	// Another workspace has names of its own.
	other := a.newTeam(t, "workflow-creating-elsewhere")
	other.design(t, other.owner, `{"name":"Delivery"}`, 201, "")
}

// testWorkflowStatuses changes a workflow in every way and requires that its
// statuses keep their IDs.
func testWorkflowStatuses(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "workflow-editing")
	categories, created := s.categories(t), s.workflow(t, "Delivery")
	seen := a.audited(t)
	open := created.Statuses[0]
	// later requires that got is want with a later date, and that it was stored.
	later := func(got, from workflow, want ...workflowStatus) {
		t.Helper()
		if !slices.Equal(got.Statuses, want) || !got.UpdatedAt.After(from.UpdatedAt) || got.ID != from.ID || !got.CreatedAt.Equal(from.CreatedAt) {
			t.Errorf("changed to %+v, want the statuses %+v and a later update than %s", got, want, from.UpdatedAt)
		}
		s.requireWorkflow(t, got)
	}
	added, _ := s.alter(t, s.owner, "POST", "/statuses", created, `"name":" Testing ","color":"#0091ff","categoryId":"`+categories[2].ID+`"`, 200, "")
	if len(added.Statuses) != 2 {
		t.Fatalf("changed to %+v, want two statuses", added)
	}
	testing := workflowStatus{added.Statuses[1].ID, "Testing", "#0091ff", categories[2].ID, "in_progress"}
	later(added, created, open, testing)

	renamed, _ := s.alter(t, s.owner, "PATCH", "/statuses/"+strings.ToUpper(testing.ID), added, `"name":"Verifying"`, 200, "")
	testing.Name = "Verifying"
	later(renamed, added, open, testing)
	moved, _ := s.alter(t, s.owner, "PATCH", "/statuses/"+testing.ID, renamed, `"color":"#ffffff","categoryId":"`+categories[3].ID+`"`, 200, "")
	testing.Color, testing.CategoryID, testing.Effect = "#ffffff", categories[3].ID, "completed"
	later(moved, renamed, open, testing)

	titled, _ := s.alter(t, s.owner, "PATCH", "", moved, `"name":" Shipping ","description":"Ours"`, 200, "")
	if titled.Name != "Shipping" || titled.Description != "Ours" {
		t.Errorf("changed to %+v, want Shipping with a description", titled)
	}
	later(titled, moved, open, testing)

	// Every change of the workflow counts for the revision, whatever part it touched.
	s.alter(t, s.owner, "PATCH", "", moved, `"name":"Late"`, 409, "WORKFLOW_CHANGED")
	s.alter(t, s.owner, "PATCH", "/statuses/"+open.ID, created, `"name":"Late"`, 409, "WORKFLOW_CHANGED")
	s.alter(t, s.owner, "POST", "/statuses", created, `"name":"Late","color":"#0091ff","categoryId":"`+unknownID+`"`, 409, "WORKFLOW_CHANGED")
	s.alter(t, s.owner, "PUT", "/status-order", added, `"ids":["`+testing.ID+`","`+open.ID+`"]`, 409, "WORKFLOW_CHANGED")
	s.alter(t, s.owner, "PATCH", "/statuses/"+testing.ID, titled, `"name":"Open"`, 409, "STATUS_NAME_TAKEN")
	s.alter(t, s.owner, "POST", "/statuses", titled, `"name":"Open","color":"#0091ff","categoryId":"`+categories[0].ID+`"`, 409, "STATUS_NAME_TAKEN")
	s.workflow(t, "Taken")
	s.alter(t, s.owner, "PATCH", "", titled, `"name":"Taken"`, 409, "WORKFLOW_NAME_TAKEN")
	s.requireWorkflow(t, titled)
	id := `"workflow_id": "` + created.ID + `"`
	requireAudit(t, a, seen, "workflow_status.update",
		"success "+s.w.ID+` {"name": "Verifying", "status_id": "`+testing.ID+`", `+id+`}`,
		"success "+s.w.ID+` {"color": "#ffffff", "status_id": "`+testing.ID+`", "category_id": "`+categories[3].ID+`", `+id+`}`,
		"failure WORKFLOW_CHANGED "+s.w.ID+` {"name": "Late", "status_id": "`+open.ID+`", `+id+`}`,
		"failure STATUS_NAME_TAKEN "+s.w.ID+` {"name": "Open", "status_id": "`+testing.ID+`", `+id+`}`)
	requireAudit(t, a, seen, "workflow.update",
		"success "+s.w.ID+` {"name": "Shipping", `+id+`, "description_changed": true}`,
		"failure WORKFLOW_CHANGED "+s.w.ID+` {"name": "Late", `+id+`}`,
		"failure WORKFLOW_NAME_TAKEN "+s.w.ID+` {"name": "Taken", `+id+`}`)

	// The effect follows the flags of the category without a change of the workflow.
	s.recategorize(t, s.owner, categories[1], `"isCancelled":true`, 200, "")
	titled.Statuses[0].Effect = "cancelled"
	s.requireWorkflow(t, titled)
}

func testStatusOrder(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "workflow-ordering")
	category := s.categories(t)[0].ID
	created, _ := s.design(t, s.owner, `{"name":"Ordered","statuses":[`+newStatus("One", "#111111", category)+","+
		newStatus("Two", "#222222", category)+","+newStatus("Three", "#333333", category)+`]}`, 201, "")
	foreign, seen := s.workflow(t, "Other").Statuses[0].ID, a.audited(t)
	one, two, three := created.Statuses[0], created.Statuses[1], created.Statuses[2]
	turned, _ := s.alter(t, s.owner, "PUT", "/status-order", created, `"ids":`+jsonList([]string{strings.ToUpper(three.ID), one.ID, two.ID}), 200, "")
	if !slices.Equal(turned.Statuses, []workflowStatus{three, one, two}) || !turned.UpdatedAt.After(created.UpdatedAt) {
		t.Errorf("arranged as %+v, want Three, One, Two and a later update", turned)
	}
	s.requireWorkflow(t, turned)
	requireAudit(t, a, seen, "workflow_status.reorder",
		"success "+s.w.ID+` {"status_ids": `+spaced([]string{three.ID, one.ID, two.ID})+`, "workflow_id": "`+created.ID+`"}`)
	for _, ids := range [][]string{{}, {one.ID, two.ID}, {one.ID, two.ID, foreign}, {one.ID, two.ID, three.ID, unknownID},
		{one.ID, two.ID, two.ID}, {one.ID, two.ID, strings.ToUpper(two.ID)}, {one.ID, two.ID, "three"}} {
		_, b := s.alter(t, s.owner, "PUT", "/status-order", turned, `"ids":`+jsonList(ids), 400, "VALIDATION_FAILED")
		requireFieldOrItem(t, b, "ids")
	}
	s.requireWorkflow(t, turned)
	// What is new comes last, wherever the others went.
	added, _ := s.alter(t, s.owner, "POST", "/statuses", turned, `"name":"Four","color":"#444444","categoryId":"`+category+`"`, 200, "")
	if got := added.statusNames(); !slices.Equal(got, []string{"Three", "One", "Two", "Four"}) {
		t.Errorf("statuses = %v, want Four last", got)
	}
}

func testRefusedWorkflows(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "workflow-refusing"), a.newTeam(t, "workflow-refusing-elsewhere")
	w, neighbor := s.workflow(t, "Kept"), s.workflow(t, "Neighbor")
	category, foreign := s.categories(t)[0].ID, other.categories(t)[0].ID
	status := newStatus("Fine", "#0091ff", category)
	for _, c := range []struct{ body, field string }{
		{`{}`, "name"},
		{`{"name":" "}`, "name"},
		{`{"name":"` + strings.Repeat("n", 101) + `"}`, "name"},
		{`{"name":"New","description":"` + strings.Repeat("d", 2001) + `"}`, "description"},
		{`{"name":"New","statuses":[` + status + `,` + newStatus(" ", "#0091ff", category) + `]}`, "statuses.1.name"},
		{`{"name":"New","statuses":[` + status + `,` + newStatus("Blue", "blue", category) + `]}`, "statuses.1.color"},
		{`{"name":"New","statuses":[` + status + `,` + newStatus("Bad", "#0091ff", "backlog") + `]}`, "statuses.1.categoryId"},
		{`{"name":"New","statuses":[` + status + `,` + newStatus("Unknown", "#0091ff", unknownID) + `]}`, "statuses.1.categoryId"},
		{`{"name":"New","statuses":[` + status + `,` + newStatus("Foreign", "#0091ff", foreign) + `]}`, "statuses.1.categoryId"},
	} {
		_, b := s.design(t, s.owner, c.body, 400, "VALIDATION_FAILED")
		requireFields(t, b, c.field)
	}
	own := "/statuses/" + w.Statuses[0].ID
	for _, c := range []struct{ method, path, members, field string }{
		{"PATCH", "", `"name":""`, "name"},
		{"PATCH", "", `"childrenPolicies":"warn"`, "childrenPolicies"},
		{"POST", "/statuses", `"name":"New","color":"#0091FF","categoryId":"` + category + `"`, "color"},
		{"POST", "/statuses", `"name":"New","color":"#0091ff"`, "categoryId"},
		// A malformed ID in the body is a failure of its field, unlike one in the path.
		{"POST", "/statuses", `"name":"New","color":"#0091ff","categoryId":"backlog"`, "categoryId"},
		{"POST", "/statuses", `"name":"New","color":"#0091ff","categoryId":"` + unknownID + `"`, "categoryId"},
		{"POST", "/statuses", `"name":"New","color":"#0091ff","categoryId":"` + foreign + `"`, "categoryId"},
		{"PATCH", own, `"categoryId":""`, "categoryId"},
		{"PATCH", own, `"categoryId":"backlog"`, "categoryId"},
		{"PATCH", own, `"categoryId":"` + foreign + `"`, "categoryId"},
		{"PATCH", own, `"position":1`, "position"},
	} {
		_, b := s.alter(t, s.owner, c.method, c.path, w, c.members, 400, "VALIDATION_FAILED")
		requireFields(t, b, c.field)
	}
	for _, c := range []struct {
		method, path string
		missing      []string
	}{
		{"PATCH", "", []string{"updatedAt"}}, {"PATCH", own, []string{"updatedAt"}}, {"PUT", "/status-order", []string{"ids", "updatedAt"}},
		{"POST", "/statuses", []string{"categoryId", "color", "name", "updatedAt"}},
	} {
		b, _ := apiHTTP(t, a.base, c.method, s.path("workflows/"+w.ID+c.path), `{}`, s.owner, 400, "VALIDATION_FAILED")
		requireFields(t, b, c.missing...)
	}
	for method, path := range map[string]string{"GET": "workflows/delivery", "DELETE": "workflows/delivery", "PATCH": "workflows/" + w.ID + "/statuses/open"} {
		apiHTTP(t, a.base, method, s.path(path), "", s.owner, 400, "BAD_REQUEST")
	}
	// A status belongs to one workflow.
	s.alter(t, s.owner, "PATCH", "/statuses/"+neighbor.Statuses[0].ID, w, `"name":"Moved"`, 404, "NOT_FOUND")
	s.requireWorkflow(t, w)
	s.requireWorkflow(t, neighbor)
}

func testStatusLimit(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "workflow-limiting")
	category := s.categories(t)[0].ID
	statuses := make([]string, 101)
	for i := range statuses {
		statuses[i] = newStatus(fmt.Sprintf("Status %d", i), "#0091ff", category)
	}
	_, b := s.design(t, s.owner, `{"name":"Too many","statuses":[`+strings.Join(statuses, ",")+`]}`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "statuses")
	full, _ := s.design(t, s.owner, `{"name":"Full","statuses":[`+strings.Join(statuses[:100], ",")+`]}`, 201, "")
	if len(full.Statuses) != 100 || full.Statuses[99].Name != "Status 99" {
		t.Errorf("%d statuses, want 100 up to Status 99", len(full.Statuses))
	}
	_, b = s.alter(t, s.owner, "POST", "/statuses", full, `"name":"One more","color":"#0091ff","categoryId":"`+category+`"`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "name")
	s.requireWorkflow(t, full)
}

// testRefusedChoices names workflows that a project or list cannot have.
func testRefusedChoices(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "workflow-choosing"), a.newTeam(t, "workflow-choosing-elsewhere")
	ours, theirs := s.workflow(t, "Ours"), other.workflow(t, "Theirs")
	p, _ := s.project(t, s.owner, "CHOOSE", selects(ours.ID), 201, "")
	list := s.list(t, p, "List", "")
	for _, id := range []string{theirs.ID, unknownID, "ours"} {
		_, b := s.project(t, s.owner, "REFUSED", selects(id), 400, "VALIDATION_FAILED")
		requireFields(t, b, "workflowId")
		_, b = s.patch(t, s.owner, p, `"name":"Refused",`+selects(id), 400, "VALIDATION_FAILED")
		requireFields(t, b, "workflowId")
		_, b = s.change(t, s.owner, list, `"name":"Refused",`+selects(id), 400, "VALIDATION_FAILED")
		requireFields(t, b, "workflowId")
		b, _ = apiHTTP(t, a.base, "POST", s.path("projects/"+p.ID+"/lists"), `{"name":"Refused",`+selects(id)+`}`, s.owner, 400, "VALIDATION_FAILED")
		requireFields(t, b, "workflowId")
	}
	// A folder has no workflow.
	folder := s.folder(t, p, "Folder", "")
	if folder.WorkflowID != nil {
		t.Errorf("the folder has the workflow %q, want no such field", *folder.WorkflowID)
	}
	_, b := s.change(t, s.owner, folder, selects(ours.ID), 400, "VALIDATION_FAILED")
	requireFields(t, b, "workflowId")
	s.requireProject(t, s.owner, p)
	s.requireEffective(t, s.owner, list, "project", &ours)
	if got := s.projects(t, s.owner); !slices.Equal(got, []string{"CHOOSE"}) {
		t.Errorf("projects = %v, want CHOOSE alone", got)
	}

	// The choice is a field like any other for the revision and the archive.
	seen := a.audited(t)
	stale := p
	p, _ = s.patch(t, s.owner, p, selects(""), 200, "")
	s.patch(t, s.owner, stale, selects(unknownID), 409, "PROJECT_CHANGED")
	staleList := list
	list, _ = s.change(t, s.owner, list, selects(ours.ID), 200, "")
	s.change(t, s.owner, staleList, selects(""), 409, "TREE_CHANGED")
	requireAudit(t, a, seen, "project.update",
		"success "+s.w.ID+` {"project_id": "`+p.ID+`", "workflow_id": ""}`,
		"failure PROJECT_CHANGED "+s.w.ID+` {"project_id": "`+p.ID+`", "workflow_id": "`+unknownID+`"}`)
	requireAudit(t, a, seen, "list.update",
		"success "+s.w.ID+` {"list_id": "`+list.ID+`", "project_id": "`+p.ID+`", "workflow_id": "`+ours.ID+`"}`,
		"failure TREE_CHANGED "+s.w.ID+` {"list_id": "`+list.ID+`", "project_id": "`+p.ID+`", "workflow_id": ""}`)
	p = s.archive(t, s.owner, p, true, 200, "")
	s.patch(t, s.owner, p, selects(ours.ID), 409, "PROJECT_ARCHIVED")
	s.change(t, s.owner, list, selects(""), 409, "PROJECT_ARCHIVED")
	s.requireEffective(t, s.owner, list, "list", &ours)
}

func testWorkflowDeletion(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "workflow-deleting")
	remove := func(w workflow, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "DELETE", s.path("workflows/"+w.ID), "", s.owner, status, code)
	}
	ofProject, ofList, unused := s.workflow(t, "Of a project"), s.workflow(t, "Of a list"), s.workflow(t, "Unused")
	p, _ := s.project(t, s.owner, "USING", selects(ofProject.ID), 201, "")
	b, _ := apiHTTP(t, a.base, "POST", s.path("projects/"+p.ID+"/lists"), `{"name":"List",`+selects(ofList.ID)+`}`, s.owner, 201, "")
	list := decoded[node](t, b)
	s.requireEffective(t, s.owner, list, "list", &ofList)
	seen := a.audited(t)
	remove(ofProject, 409, "WORKFLOW_IN_USE")
	remove(ofList, 409, "WORKFLOW_IN_USE")
	remove(unused, 204, "")
	remove(unused, 404, "NOT_FOUND")
	requireAudit(t, a, seen, "workflow.delete",
		"failure WORKFLOW_IN_USE "+s.w.ID+` {"name": "Of a project", "workflow_id": "`+ofProject.ID+`"}`,
		"failure WORKFLOW_IN_USE "+s.w.ID+` {"name": "Of a list", "workflow_id": "`+ofList.ID+`"}`,
		"success "+s.w.ID+` {"name": "Unused", "grants": [], "workflow_id": "`+unused.ID+`"}`,
		"failure NOT_FOUND "+s.w.ID+` {"workflow_id": "`+unused.ID+`"}`)

	// What is in the Trash can return and still needs its workflow.
	listDeletion := s.discard(t, s.owner, "list", list.ID)
	remove(ofList, 409, "WORKFLOW_IN_USE")
	s.restore(t, s.owner, listDeletion, "", 204, "")
	s.requireEffective(t, s.owner, list, "list", &ofList)
	projectDeletion := s.discard(t, s.owner, "project", p.ID)
	remove(ofProject, 409, "WORKFLOW_IN_USE")
	remove(ofList, 409, "WORKFLOW_IN_USE")

	// So does a category, until no status is in it.
	category := s.categories(t)[1]
	seen = a.audited(t)
	apiHTTP(t, a.base, "DELETE", s.path("status-categories/"+category.ID), "", s.owner, 409, "STATUS_CATEGORY_IN_USE")
	requireAudit(t, a, seen, "status_category.delete",
		"failure STATUS_CATEGORY_IN_USE "+s.w.ID+` {"name": "Unstarted", "category_id": "`+category.ID+`"}`)
	s.purge(t, s.owner, projectDeletion, 204, "")
	remove(ofProject, 204, "")
	apiHTTP(t, a.base, "DELETE", s.path("status-categories/"+category.ID), "", s.owner, 409, "STATUS_CATEGORY_IN_USE")
	remove(ofList, 204, "")
	apiHTTP(t, a.base, "DELETE", s.path("status-categories/"+category.ID), "", s.owner, 204, "")
}

// testWorkflowReaders gives each permission that lets somebody read workflows alone,
// in the narrowest scope where it counts.
func testWorkflowReaders(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "workflow-reading"), a.newTeam(t, "workflow-reading-elsewhere")
	w, theirs := s.workflow(t, "Read"), other.workflow(t, "Theirs")
	p, _ := s.project(t, s.owner, "READ", selects(w.ID), 201, "")
	folder := s.folder(t, p, "Folder", "")
	list := s.list(t, p, "List", folder.ID)
	reads := func(t *testing.T, token string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "GET", s.path("workflows"), "", token, status, code)
		apiHTTP(t, a.base, "GET", s.path("workflows/"+w.ID), "", token, status, code)
	}
	pins := pinAll(pin("destination", "workflows"))
	for i, c := range []struct{ permission, scope string }{
		{"workflow.manage", s.w.ID}, {"workspace.manage_roles", s.w.ID}, {"membership.invite", s.w.ID}, {"membership.assign_roles", folder.ID},
		{"project.create", s.w.ID}, {"project.update", p.ID}, {"list.update", folder.ID},
	} {
		t.Run(c.permission, func(t *testing.T) {
			id, token := s.member(t, fmt.Sprintf("workflow-reading-%d", i))
			reads(t, token, 403, "AUTH_FORBIDDEN")
			s.assign(t, c.scope, id, s.role(t, "Only "+c.permission, all(c.permission)...))
			reads(t, token, 200, "")
			apiHTTP(t, a.base, "PATCH", navigationPath(s.w.ID), pins, token, 200, "")
		})
	}
	t.Run("a guest", func(t *testing.T) {
		_, guest := s.member(t, "workflow-reading-guest", s.roles(t)["Guest"])
		reads(t, guest, 403, "AUTH_FORBIDDEN")
		a.refuse(t, guest, s.w.ID, pins)
		// The work in a list depends on its workflow, so whoever sees the list sees that.
		s.requireEffective(t, guest, list, "project", &w)
	})
	t.Run("a list out of reach", func(t *testing.T) {
		_, blind := s.member(t, "workflow-reading-blind")
		for _, token := range []string{blind, other.owner} {
			apiHTTP(t, a.base, "GET", s.path("lists/"+list.ID+"/workflow"), "", token, 404, "NOT_FOUND")
		}
		apiHTTP(t, a.base, "GET", s.path("lists/"+folder.ID+"/workflow"), "", s.owner, 404, "NOT_FOUND")
	})
	t.Run("another workspace", func(t *testing.T) {
		reads(t, other.owner, 404, "NOT_FOUND")
		apiHTTP(t, a.base, "GET", s.path("workflows/"+theirs.ID), "", s.owner, 404, "NOT_FOUND")
	})
	t.Run("not as Staff", func(t *testing.T) {
		reads(t, a.token, 403, "AUTH_FORBIDDEN")
		reads(t, "", 401, "AUTH_UNAUTHENTICATED")
	})
}

func testWorkflowAuthority(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "workflow-permitting"), a.newTeam(t, "workflow-permitting-elsewhere")
	w := s.workflow(t, "Guarded")
	category, status := s.categories(t)[0].ID, w.Statuses[0].ID
	// attempt asks for every change of the workflow.
	attempt := func(t *testing.T, token string, code int, failure string) {
		t.Helper()
		s.design(t, token, `{"name":"Refused"}`, code, failure)
		s.alter(t, token, "PATCH", "", w, `"name":"Refused"`, code, failure)
		s.alter(t, token, "POST", "/statuses", w, `"name":"Refused","color":"#0091ff","categoryId":"`+category+`"`, code, failure)
		s.alter(t, token, "PATCH", "/statuses/"+status, w, `"name":"Refused"`, code, failure)
		s.alter(t, token, "PUT", "/status-order", w, `"ids":["`+status+`"]`, code, failure)
		apiHTTP(t, a.base, "DELETE", s.path("workflows/"+w.ID), "", token, code, failure)
	}
	// Reading and choosing workflows gives no right to change them.
	_, chooser := s.member(t, "workflow-permitting-chooser", s.role(t, "Chooser", all("project.create", "project.update", "list.update", "workspace.manage_roles")...))
	attempt(t, chooser, 403, "AUTH_FORBIDDEN")
	p, _ := s.project(t, s.owner, "ALONE", "", 201, "")
	id, local := s.member(t, "workflow-permitting-project")
	s.assign(t, p.ID, id, s.role(t, "Local designer", all("workflow.manage")...))
	attempt(t, local, 403, "AUTH_FORBIDDEN")
	attempt(t, other.owner, 404, "NOT_FOUND")
	attempt(t, a.token, 403, "AUTH_FORBIDDEN")
	attempt(t, "", 401, "AUTH_UNAUTHENTICATED")
	s.requireWorkflow(t, w)

	_, designer := s.member(t, "workflow-permitting-designer", s.role(t, "Designer", all("workflow.manage")...))
	s.design(t, designer, `{"name":"Permitted"}`, 201, "")
	w, _ = s.alter(t, designer, "PATCH", "", w, `"name":"Changed"`, 200, "")
	w, _ = s.alter(t, designer, "POST", "/statuses", w, `"name":"Added","color":"#0091ff","categoryId":"`+category+`"`, 200, "")
	w, _ = s.alter(t, designer, "PATCH", "/statuses/"+status, w, `"name":"Renamed"`, 200, "")
	w, _ = s.alter(t, designer, "PUT", "/status-order", w, `"ids":["`+w.Statuses[1].ID+`","`+status+`"]`, 200, "")
	if got := w.statusNames(); !slices.Equal(got, []string{"Added", "Renamed"}) {
		t.Errorf("statuses = %v, want Added and Renamed", got)
	}
	// Designing a workflow is no right to use it for a project.
	s.patch(t, designer, p, selects(w.ID), 404, "NOT_FOUND")
	apiHTTP(t, a.base, "DELETE", s.path("workflows/"+w.ID), "", designer, 204, "")
}

func testWorkflowChoosers(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "workflow-selecting")
	w := s.workflow(t, "Chosen")
	p, _ := s.project(t, s.owner, "SELECT", "", 201, "")
	folder := s.folder(t, p, "Folder", "")
	inside, outside := s.list(t, p, "Inside", folder.ID), s.list(t, p, "Outside", "")
	// Each can view everything and update only one kind of thing.
	_, viewer := s.member(t, "workflow-selecting-viewer", s.role(t, "Viewer", all("folder.view", "list.create")...))
	_, lead := s.member(t, "workflow-selecting-lead", s.role(t, "Lead", all("folder.view", "project.update")...))
	id, keeper := s.member(t, "workflow-selecting-keeper", s.role(t, "Reader", all("folder.view")...))
	s.assign(t, folder.ID, id, s.role(t, "Keeper", all("folder.view", "list.create", "list.update")...))
	create := func(token, parentID string, status int, code string) node {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "POST", s.path("projects/"+p.ID+"/lists"), `{"name":"New","parentId":"`+parentID+`",`+selects(w.ID)+`}`, token, status, code)
		return decoded[node](t, b)
	}
	s.patch(t, viewer, p, selects(w.ID), 403, "AUTH_FORBIDDEN")
	s.patch(t, keeper, p, selects(w.ID), 403, "AUTH_FORBIDDEN")
	s.change(t, viewer, inside, selects(w.ID), 403, "AUTH_FORBIDDEN")
	s.change(t, lead, inside, selects(w.ID), 403, "AUTH_FORBIDDEN")
	s.change(t, keeper, outside, selects(w.ID), 403, "AUTH_FORBIDDEN")
	// Somebody who may create lists but not update them cannot override either.
	create(viewer, folder.ID, 403, "AUTH_FORBIDDEN")
	s.add(t, viewer, "list", p.ID, "Plain", "", 201, "")
	s.requireEffective(t, viewer, inside, "none", nil)

	s.change(t, keeper, inside, selects(w.ID), 200, "")
	s.requireEffective(t, keeper, inside, "list", &w)
	s.requireEffective(t, keeper, create(keeper, folder.ID, 201, ""), "list", &w)
	s.patch(t, lead, p, selects(w.ID), 200, "")
	s.requireEffective(t, lead, outside, "project", &w)
	_, starter := s.member(t, "workflow-selecting-starter", s.role(t, "Starter", all("folder.view", "project.create")...))
	if started, _ := s.project(t, starter, "STARTED", selects(w.ID), 201, ""); started.WorkflowID != w.ID {
		t.Errorf("the project selects %q, want %s", started.WorkflowID, w.ID)
	}
}

// sent is a request below the address of a workspace.
type sent struct{ method, path, body string }

// race sends two requests of the owner that meet at the locked workspace, the first
// one in front, and returns their statuses.
func (s team) race(t *testing.T, requests [2]sent) [2]int {
	t.Helper()
	return s.raceAs(t, requests, [2]string{s.owner, s.owner})
}

// raceAs is race with an access token for each request.
func (s team) raceAs(t *testing.T, requests [2]sent, tokens [2]string) [2]int {
	t.Helper()
	release := s.state.HoldRow(t, "workspaces", s.w.ID)
	var statuses [2]int
	var wg sync.WaitGroup
	for i, r := range requests {
		wg.Go(func() {
			var err error
			if statuses[i], _, err = sendHTTP(t.Context(), s.base, r.method, s.path(r.path), r.body, tokens[i]); err != nil {
				t.Error(err)
			}
		})
		s.state.AwaitBlocked(t, i+1)
	}
	release()
	wg.Wait()
	return statuses
}

func testWorkflowRaces(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "workflow-racing")
	w := s.workflow(t, "Contested")
	from := `{"updatedAt":"` + written(w.UpdatedAt) + `",`
	edits := s.race(t, [2]sent{
		{"PATCH", "workflows/" + w.ID, from + `"name":"First"}`},
		{"PATCH", "workflows/" + w.ID + "/statuses/" + w.Statuses[0].ID, from + `"name":"Second"}`},
	})
	if edits != [2]int{200, 409} && edits != [2]int{409, 200} {
		t.Errorf("edits from one state = %v, want one 200 and one 409", edits)
	}
	p, _ := s.project(t, s.owner, "RACE", "", 201, "")
	choice := s.race(t, [2]sent{
		{"DELETE", "workflows/" + w.ID, ""},
		{"PATCH", "projects/" + p.ID, `{"updatedAt":"` + written(p.UpdatedAt) + `",` + selects(w.ID) + `}`},
	})
	// Whichever comes first, no project names a workflow that is gone.
	if choice != [2]int{204, 400} && choice != [2]int{409, 200} {
		t.Errorf("a deletion and a choice = %v, want 204 and 400 or 409 and 200", choice)
	}
}
