package migration_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// impact is what a change of a workflow, or of the choice of one, touches.
type impact struct {
	ImpactRevision              string
	Projects, Lists             []struct{ ID, Name string }
	HiddenProjects, HiddenLists int
	Statuses                    []struct {
		StatusID, Name string
		Items          int
		ReplacementIDs []string
	}
	Transitions []struct {
		ID, FromStatusID, ToStatusID string
		Roles                        []string
	}
}

// String describes i in one line, without its revision.
func (i impact) String() string {
	places := func(kind string, found []struct{ ID, Name string }, hidden int) string {
		names := []string{}
		for _, p := range found {
			names = append(names, p.Name)
		}
		return fmt.Sprintf("%s [%s] and %d", kind, strings.Join(names, ", "), hidden)
	}
	parts, names := []string{places("projects", i.Projects, i.HiddenProjects), places("lists", i.Lists, i.HiddenLists)}, map[string]string{}
	for _, s := range i.Statuses {
		names[s.StatusID] = s.Name
		parts = append(parts, fmt.Sprintf("%s %d", s.Name, s.Items))
	}
	for _, e := range i.Transitions {
		end := func(id string) string {
			if names[id] == "" {
				return "another"
			}
			return names[id]
		}
		parts = append(parts, fmt.Sprintf("%s to %s by [%s]", end(e.FromStatusID), end(e.ToStatusID), strings.Join(e.Roles, ", ")))
	}
	return strings.Join(parts, "; ")
}

// foresee asks what retiring the statuses with these names would touch, as the owner of
// token.
func (s team) foresee(t *testing.T, token string, w workflow, names ...string) impact {
	t.Helper()
	ids := make([]string, len(names))
	for i, name := range names {
		ids[i] = w.status(t, name)
	}
	b, _ := apiHTTP(t, s.base, "POST", s.path("workflows/"+w.ID+"/retirement-preview"), `{"statusIds":`+jsonList(ids)+`}`, token, 200, "")
	return s.found(t, b)
}

// found reads an impact, whose lists are never null.
func (s team) found(t *testing.T, b []byte) impact {
	t.Helper()
	i := decoded[impact](t, b)
	if i.ImpactRevision == "" || i.Projects == nil || i.Lists == nil || i.Statuses == nil || i.Transitions == nil {
		t.Errorf("the impact is %s, want a revision and every list", b)
	}
	return i
}

// foreseeChoice asks what choosing a workflow, empty for none, would touch. place is the
// address of a project or list.
func (s team) foreseeChoice(t *testing.T, token, place, workflowID string) impact {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path(place+"/workflow-impact?workflowId="+workflowID), "", token, 200, "")
	return s.found(t, b)
}

// replacing writes a status with its replacement for a request, both by ID. An empty
// replacement is left out.
func replacing(statusID, replacementID string) string {
	if replacementID == "" {
		return `{"statusId":"` + statusID + `"}`
	}
	return `{"statusId":"` + statusID + `","replacementId":"` + replacementID + `"}`
}

// retire asks to retire statuses, written by replacing, as the owner of token.
func (s team) retire(t *testing.T, token string, w workflow, revision string, statuses []string, status int, code string) (workflow, []byte) {
	t.Helper()
	return s.alter(t, token, "POST", "/retirement", w, `"impactRevision":"`+revision+`","statuses":[`+strings.Join(statuses, ",")+`]`, status, code)
}

// everything returns what a refused change has to leave alone: the workflows with their
// edges, the roles with their grants, the projects, the tree, and these items with their
// history.
func (s team) everything(t *testing.T, items ...string) string {
	t.Helper()
	paths := []string{s.path("workflows"), s.path("roles"), s.path("projects"), s.path("tree")}
	for _, item := range items {
		paths = append(paths, s.path("work-items/"+item), s.path("work-items/"+item+"/activities"))
	}
	var all strings.Builder
	for _, path := range paths {
		b, _ := apiHTTP(t, s.base, "GET", path, "", s.owner, 200, "")
		all.WriteString(jsonOf(decoded[any](t, b)) + "\n")
	}
	return all.String()
}

func (s team) requireEverything(t *testing.T, before string, items ...string) {
	t.Helper()
	if after := s.everything(t, items...); after != before {
		t.Errorf("afterwards there is\n%swant\n%s", after, before)
	}
}

// requireStatus requires that the item is in the status of w with that name.
func (s team) requireStatus(t *testing.T, item string, w workflow, name string) {
	t.Helper()
	if got := s.readItem(t, s.owner, item).StatusID; got != w.status(t, name) {
		t.Errorf("the item is in %s, want %s, which is %s", got, name, w.status(t, name))
	}
}

// requireHistory requires these replacements of the status, the oldest first, each as
// "Pending to Done by <user ID>", made since start.
func (s team) requireHistory(t *testing.T, item string, start time.Time, want ...string) {
	t.Helper()
	entries, _ := s.history(t, s.owner, item, "limit=100")
	got := []string{}
	for _, e := range slices.Backward(entries) {
		if e.Kind != "status_replaced" {
			continue
		}
		name := func(value any) string { return decoded[person](t, []byte(jsonOf(value))).Name }
		got = append(got, name(e.Changes[0].Before)+" to "+name(e.Changes[0].After)+" by "+e.Actor.ID)
		if e.Changes[0].Field != "status" || len(e.Changes) != 1 || e.At.Before(start.Add(-time.Minute)) || e.At.After(time.Now().Add(time.Minute)) {
			t.Errorf("the entry is %+v, want the status alone and the present time", e)
		}
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the history is %q, want %q", got, want)
	}
}

// item stores a work item of the owner in the list, in the status of w with that name.
func (l stockedList) item(t *testing.T, w workflow, status string) string {
	t.Helper()
	id := l.newItem(t, l.list.ID, status, "").ID
	l.state.PlaceWorkItem(t, id, l.list.ID, w.status(t, status))
	return id
}

// testUnusedStatuses retires statuses and switches workflows that no work item uses.
func testUnusedStatuses(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "retiring-unused")
	w, start := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w, finish := s.draw(t, w, "Ready to Test", "Done")
	w, skip := s.draw(t, w, "Pending", "Done")
	developer := s.role(t, "Developer", all("folder.view")...)
	s.permit(t, s.owner, w, []matrixChange{allow(developer, start), allow(developer, skip)}, 200, "")
	p, _ := s.project(t, s.owner, "UNUSED", selects(w.ID), 201, "")

	seen := s.foresee(t, s.owner, w, "Ready to Test")
	if got, want := seen.String(), "projects [UNUSED] and 0; lists [General] and 0; Ready to Test 0; another to Ready to Test by [Developer]; Ready to Test to another by []"; got != want {
		t.Errorf("the impact is %q, want %q", got, want)
	}
	audited := a.audited(t)
	retired, _ := s.retire(t, s.owner, w, seen.ImpactRevision, []string{replacing(strings.ToUpper(w.status(t, "Ready to Test")), "")}, 200, "")
	if got := retired.statusNames(); !slices.Equal(got, []string{"Pending", "Done"}) || !reflect.DeepEqual(retired.Transitions, []transition{skip}) || !retired.UpdatedAt.After(w.UpdatedAt) {
		t.Errorf("retired to %+v, want Pending and Done with the edge between them and a later update", retired)
	}
	s.requireWorkflow(t, retired)
	s.requireMatrix(t, w, "Developer: Pending to Done ALL")
	requireAudit(t, a, audited, "workflow_status.retire", "success "+s.w.ID+` {"grants": [{"target": "`+start.target()+`", "role_id": "`+developer.ID+
		`", "condition": "ALL"}], "statuses": [{"name": "Ready to Test", "items": 0, "status_id": "`+finish.FromStatusID+`"}], "workflow_id": "`+w.ID+`"}`)

	// A replacement does not have to have anything to replace.
	seen = s.foresee(t, s.owner, retired, "Pending")
	retired, _ = s.retire(t, s.owner, retired, seen.ImpactRevision, []string{replacing(w.status(t, "Pending"), w.status(t, "Done"))}, 200, "")
	s.requireMatrix(t, w)
	// The last status can go too, although a project uses the workflow.
	seen = s.foresee(t, s.owner, retired, "Done")
	retired, _ = s.retire(t, s.owner, retired, seen.ImpactRevision, []string{replacing(w.status(t, "Done"), "")}, 200, "")
	if retired.Statuses == nil || len(retired.Statuses) != 0 {
		t.Errorf("retired to %+v, want an empty list of statuses", retired)
	}

	// Without work items any other workflow can be chosen.
	next := s.delivery(t, "Next")
	list := s.list(t, p, "List", "")
	place := "projects/" + p.ID
	switching := s.foreseeChoice(t, s.owner, place, next.ID)
	if got, want := switching.String(), "projects [UNUSED] and 0; lists [General, List] and 0"; got != want {
		t.Errorf("the impact is %q, want %q", got, want)
	}
	s.patch(t, s.owner, p, selects(next.ID)+`,"impactRevision":"outdated"`, 409, "IMPACT_CHANGED")
	p, _ = s.patch(t, s.owner, p, selects(next.ID)+`,"impactRevision":"`+switching.ImpactRevision+`"`, 200, "")
	s.requireEffective(t, s.owner, list, "project", &next)
	switching = s.foreseeChoice(t, s.owner, "lists/"+list.ID, w.ID)
	if got, want := switching.String(), "projects [] and 0; lists [List] and 0; Pending 0; Ready to Test 0; Done 0"; got != want {
		t.Errorf("the impact is %q, want %q", got, want)
	}
	list, _ = s.change(t, s.owner, list, selects(w.ID)+`,"impactRevision":"`+switching.ImpactRevision+`"`, 200, "")
	s.requireEffective(t, s.owner, list, "list", &retired)
	// Choosing what is chosen already touches nothing.
	if got := s.foreseeChoice(t, s.owner, place, next.ID).String(); got != "projects [] and 0; lists [] and 0" {
		t.Errorf("the impact is %q, want none", got)
	}

	// An impact can still be looked at in an archived project, but nothing changes there.
	switching = s.foreseeChoice(t, s.owner, place, "")
	p = s.archive(t, s.owner, p, true, 200, "")
	if again := s.foreseeChoice(t, s.owner, place, ""); !reflect.DeepEqual(again, switching) {
		t.Errorf("the impact is %+v, want %+v", again, switching)
	}
	s.patch(t, s.owner, p, selects("")+`,"impactRevision":"`+switching.ImpactRevision+`"`, 409, "PROJECT_ARCHIVED")
	s.change(t, s.owner, list, selects(""), 409, "PROJECT_ARCHIVED")
}

func testRefusedImpacts(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "retiring-refusing"), a.newTeam(t, "retiring-refusing-elsewhere")
	w, neighbor, foreign := s.delivery(t, "Delivery"), s.delivery(t, "Neighbor"), other.delivery(t, "Foreign")
	p, _ := s.project(t, s.owner, "REFUSE", selects(w.ID), 201, "")
	list := s.list(t, p, "List", "")
	pending, ready, done := w.status(t, "Pending"), w.status(t, "Ready to Test"), w.status(t, "Done")
	revision, before := s.foresee(t, s.owner, w, "Pending").ImpactRevision, s.everything(t)
	many := make([]string, 101)
	for i := range many {
		many[i] = fmt.Sprintf("01930000-0000-7000-8000-%012d", i)
	}
	for _, c := range []struct {
		name  string
		ids   []string
		field string
	}{
		{"none", []string{}, "statusIds"},
		{"no ID", []string{"pending"}, "statusIds"},
		{"one twice", []string{pending, strings.ToUpper(pending)}, "statusIds"},
		{"too many", many, "statusIds"},
		{"an unknown one", []string{pending, unknownID}, "statusIds"},
		{"one of another workflow", []string{neighbor.status(t, "Pending")}, "statusIds"},
		{"one of another workspace", []string{foreign.status(t, "Pending")}, "statusIds"},
	} {
		t.Run("a preview of "+c.name, func(t *testing.T) {
			b, _ := apiHTTP(t, a.base, "POST", s.path("workflows/"+w.ID+"/retirement-preview"), `{"statusIds":`+jsonList(c.ids)+`}`, s.owner, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.field)
		})
	}
	for _, c := range []struct {
		name     string
		statuses []string
		field    string
	}{
		{"nothing", nil, "statuses"},
		{"one twice", []string{replacing(pending, ""), replacing(strings.ToUpper(pending), done)}, "statuses"},
		{"no ID", []string{replacing("pending", "")}, "statuses.0.statusId"},
		{"an unknown one", []string{replacing(unknownID, "")}, "statuses"},
		{"one of another workflow", []string{replacing(neighbor.status(t, "Pending"), "")}, "statuses"},
		{"a replacement of another workflow", []string{replacing(pending, neighbor.status(t, "Done"))}, "statuses"},
		{"a replacement of another workspace", []string{replacing(pending, foreign.status(t, "Done"))}, "statuses"},
		{"a replacement that is unknown", []string{replacing(pending, unknownID)}, "statuses"},
		{"a replacement that goes too", []string{replacing(pending, ready), replacing(ready, done)}, "statuses"},
		{"itself as the replacement", []string{replacing(pending, pending)}, "statuses"},
	} {
		t.Run("retiring "+c.name, func(t *testing.T) {
			_, b := s.retire(t, s.owner, w, revision, c.statuses, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.field)
		})
	}
	_, b := s.retire(t, s.owner, w, "", []string{replacing(pending, "")}, 400, "VALIDATION_FAILED")
	requireFields(t, b, "impactRevision")
	s.retire(t, s.owner, w, "outdated", []string{replacing(pending, "")}, 409, "IMPACT_CHANGED")
	stale := w
	stale.UpdatedAt = w.UpdatedAt.Add(-time.Second)
	s.retire(t, s.owner, stale, revision, []string{replacing(pending, "")}, 409, "WORKFLOW_CHANGED")

	for _, place := range []string{"projects/" + p.ID, "lists/" + list.ID} {
		for _, c := range []struct{ query, field string }{{"", "workflowId"}, {"?workflowId=delivery", "workflowId"}, {"?workflowId=" + unknownID, "workflowId"}, {"?workflowId=" + foreign.ID, "workflowId"}} {
			b, _ := apiHTTP(t, a.base, "GET", s.path(place+"/workflow-impact"+c.query), "", s.owner, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.field)
		}
	}
	for _, c := range []struct{ name, members string }{
		{"a status of another workflow", selects(neighbor.ID) + `,"statusReplacements":[` + replacing(neighbor.status(t, "Pending"), neighbor.status(t, "Done")) + `]`},
		{"a replacement of the former workflow", selects(neighbor.ID) + `,"statusReplacements":[` + replacing(pending, done) + `]`},
		{"one status twice", selects(neighbor.ID) + `,"statusReplacements":[` + replacing(pending, neighbor.status(t, "Done")) + `,` + replacing(pending, neighbor.status(t, "Pending")) + `]`},
		{"no replacement", selects(neighbor.ID) + `,"statusReplacements":[` + replacing(pending, "") + `]`},
		// Nothing can move work items around within one workflow.
		{"the same workflow", `"statusReplacements":[` + replacing(pending, done) + `]`},
		{"no workflow", selects("") + `,"statusReplacements":[` + replacing(pending, done) + `]`},
	} {
		t.Run("choosing with "+c.name, func(t *testing.T) {
			_, b := s.patch(t, s.owner, p, c.members, 400, "VALIDATION_FAILED")
			requireFields(t, b, "statusReplacements")
			_, b = s.change(t, s.owner, list, c.members, 400, "VALIDATION_FAILED")
			requireFields(t, b, "statusReplacements")
		})
	}
	s.requireEverything(t, before)

	// Whoever may make the change may look at its impact.
	preview, retire := "workflows/"+w.ID+"/retirement-preview", "workflows/"+w.ID+"/retirement"
	looking := `{"statusIds":["` + pending + `"]}`
	retiring := `{"updatedAt":"` + written(w.UpdatedAt) + `","impactRevision":"` + revision + `","statuses":[` + replacing(pending, "") + `]}`
	ofProject, ofList := "projects/"+p.ID+"/workflow-impact?workflowId=", "lists/"+list.ID+"/workflow-impact?workflowId="
	_, designer := s.member(t, "retiring-designer", s.role(t, "Designer", all("workflow.manage")...))
	_, lead := s.member(t, "retiring-lead", s.role(t, "Lead", all("folder.view", "project.update")...))
	_, keeper := s.member(t, "retiring-keeper", s.role(t, "Keeper", all("folder.view", "list.update")...))
	for _, c := range []struct {
		name, token                   string
		retirement, ofProject, ofList int
	}{
		{"designer", designer, 200, 404, 404}, {"lead", lead, 403, 200, 403}, {"keeper", keeper, 403, 403, 200},
		{"stranger", other.owner, 404, 404, 404}, {"visitor", "", 401, 401, 401}, {"administrator", a.token, 403, 403, 403},
	} {
		code := func(status int) string {
			return map[int]string{401: "AUTH_UNAUTHENTICATED", 403: "AUTH_FORBIDDEN", 404: "NOT_FOUND"}[status]
		}
		t.Run("as a "+c.name, func(t *testing.T) {
			apiHTTP(t, a.base, "POST", s.path(preview), looking, c.token, c.retirement, code(c.retirement))
			if c.retirement != 200 {
				apiHTTP(t, a.base, "POST", s.path(retire), retiring, c.token, c.retirement, code(c.retirement))
			}
			apiHTTP(t, a.base, "GET", s.path(ofProject+neighbor.ID), "", c.token, c.ofProject, code(c.ofProject))
			apiHTTP(t, a.base, "GET", s.path(ofList+neighbor.ID), "", c.token, c.ofList, code(c.ofList))
		})
	}
	s.requireWorkflow(t, w)
}

// testWorkflowImpact retires statuses and switches workflows while work items use them, on
// a server of its own.
func testWorkflowImpact(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("replacements with another effect", func(t *testing.T) { testReplacementEffects(t, a) })
	t.Run("another effect in the Trash", func(t *testing.T) { testTrashedReplacementEffects(t, a) })
	t.Run("refused retirements", func(t *testing.T) { testRefusedRetirements(t, a) })
	t.Run("one status", func(t *testing.T) { testRetiredStatus(t, a) })
	t.Run("several statuses", func(t *testing.T) { testRetiredStatuses(t, a) })
	t.Run("earlier history", func(t *testing.T) { testLastingHistory(t, a) })
	t.Run("the preview", func(t *testing.T) { testImpactPreview(t, a) })
	t.Run("a change after the preview", func(t *testing.T) { testOutdatedImpact(t, a) })
	t.Run("another default", func(t *testing.T) { testSwitchedDefault(t, a) })
	t.Run("another override", func(t *testing.T) { testSwitchedOverride(t, a) })
	t.Run("lists in the Trash", func(t *testing.T) { testTrashedLists(t, a) })
	t.Run("races", func(t *testing.T) { testRetirementRaces(t, a) })
	t.Run("failures midway", func(t *testing.T) { testFailedRetirements(t, a) })
}

func testRefusedRetirements(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "retire-refusing")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	neighbor := s.delivery(t, "Neighbor")
	s.worker(t, "retire-refusing-developer", w, edge)
	l := s.itemsIn(t, "REFUSED", w)
	item := l.item(t, w, "Pending")
	pending, ready, done := edge.FromStatusID, edge.ToStatusID, w.status(t, "Done")
	before := s.everything(t, item)
	one, two := s.foresee(t, s.owner, w, "Pending"), s.foresee(t, s.owner, w, "Pending", "Ready to Test")
	s.requireEverything(t, before, item)

	seen := a.audited(t)
	s.retire(t, s.owner, w, one.ImpactRevision, []string{replacing(pending, "")}, 409, "STATUS_REPLACEMENT_REQUIRED")
	// One status with a replacement does not carry another without.
	s.retire(t, s.owner, w, two.ImpactRevision, []string{replacing(pending, ""), replacing(ready, done)}, 409, "STATUS_REPLACEMENT_REQUIRED")
	_, b := s.retire(t, s.owner, w, one.ImpactRevision, []string{replacing(pending, neighbor.status(t, "Done"))}, 400, "VALIDATION_FAILED")
	requireFields(t, b, "statuses")
	_, b = s.retire(t, s.owner, w, two.ImpactRevision, []string{replacing(pending, ready), replacing(ready, "")}, 400, "VALIDATION_FAILED")
	requireFields(t, b, "statuses")
	s.requireEverything(t, before, item)
	requireAudit(t, a, seen, "workflow_status.retire",
		"failure STATUS_REPLACEMENT_REQUIRED "+s.w.ID+` {"statuses": [{"name": "Pending", "items": 1, "status_id": "`+pending+`"}], "workflow_id": "`+w.ID+`"}`,
		"failure STATUS_REPLACEMENT_REQUIRED "+s.w.ID+` {"statuses": [{"name": "Pending", "items": 1, "status_id": "`+pending+`"}, {"name": "Ready to Test", "items": 0, "status_id": "`+ready+
			`", "replacement_id": "`+done+`", "replacement_name": "Done"}], "workflow_id": "`+w.ID+`"}`,
		"failure INVALID_RETIREMENT "+s.w.ID+` {"statuses": [{"status_id": "`+pending+`", "replacement_id": "`+neighbor.status(t, "Done")+`"}], "workflow_id": "`+w.ID+`"}`,
		"failure INVALID_RETIREMENT "+s.w.ID+` {"statuses": [{"status_id": "`+pending+`", "replacement_id": "`+ready+`"}, {"status_id": "`+ready+`"}], "workflow_id": "`+w.ID+`"}`)
}

func testRetiredStatus(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "retire-single")
	w, start := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w, finish := s.draw(t, w, "Ready to Test", "Done")
	w, back := s.draw(t, w, "Done", "Pending")
	developer, _ := s.worker(t, "retire-single-developer", w, start, finish)
	reviewer, _ := s.worker(t, "retire-single-reviewer", w, start, back)
	l := s.itemsIn(t, "SINGLE", w)
	moved, other, begun := l.item(t, w, "Pending"), l.item(t, w, "Done"), time.Now()

	audited := a.audited(t)
	seen := s.foresee(t, s.owner, w, "Pending")
	retired, _ := s.retire(t, s.owner, w, seen.ImpactRevision, []string{replacing(start.FromStatusID, start.ToStatusID)}, 200, "")
	if got := retired.statusNames(); !slices.Equal(got, []string{"Ready to Test", "Done"}) || !reflect.DeepEqual(retired.Transitions, []transition{finish}) {
		t.Errorf("retired to %+v, want two statuses and the edge between them", retired)
	}
	s.requireStatus(t, moved, w, "Ready to Test")
	s.requireStatus(t, other, w, "Done")
	s.requireHistory(t, moved, begun, "Pending to Ready to Test by "+s.w.OwnerID)
	s.requireHistory(t, other, begun)
	taken := func(r workspaceRole, e transition) string {
		return `{"target": "` + e.target() + `", "role_id": "` + r.ID + `", "condition": "ALL"}`
	}
	// The grants come by role, then by target.
	ofReviewer := []string{taken(reviewer, start), taken(reviewer, back)}
	if back.target() < start.target() {
		slices.Reverse(ofReviewer)
	}
	requireAudit(t, a, audited, "workflow_status.retire", "success "+s.w.ID+` {"grants": [`+taken(developer, start)+`, `+strings.Join(ofReviewer, ", ")+
		`], "statuses": [{"name": "Pending", "items": 1, "status_id": "`+start.FromStatusID+`", "replacement_id": "`+start.ToStatusID+`", "replacement_name": "Ready to Test"}], "workflow_id": "`+w.ID+`"}`)

	// No role has anything new. testSubmissionAfterRetirement uses what is left.
	s.requireMatrix(t, w, "retire-single-developer: Ready to Test to Done ALL")
	requireGrants(t, s.roles(t)[reviewer.Name], append(all("folder.view"), grant("view", "ALL", ""), grant("view_field", "ALL", "")))
}

func testRetiredStatuses(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "retire-several")
	w := s.release(t, "Delivery")
	w, in := s.draw(t, w, "Dropped", "Pending")
	w, out := s.draw(t, w, "Ready to Test", "Dropped")
	w, kept := s.draw(t, w, "Done", "Released")
	s.worker(t, "retire-several-developer", w, in, out, kept)
	special := s.delivery(t, "Special")
	l, elsewhere := s.itemsIn(t, "SEVERAL", w), s.itemsIn(t, "OTHERS", special)
	pending, second, ready, done := l.item(t, w, "Pending"), l.item(t, w, "Pending"), l.item(t, w, "Ready to Test"), l.item(t, w, "Done")
	// A list with an override counts as well, and one with another workflow does not.
	overriding, _ := s.change(t, s.owner, s.list(t, elsewhere.project, "Overriding", ""), selects(w.ID), 200, "")
	away, untouched := elsewhere.item(t, special, "Pending"), elsewhere.item(t, special, "Pending")
	a.state.PlaceWorkItem(t, away, overriding.ID, w.status(t, "Pending"))
	begun := time.Now()

	seen := s.foresee(t, s.owner, w, "Ready to Test", "Pending")
	if got, want := seen.String(), "projects [SEVERAL] and 0; lists [General, List, Overriding] and 0; Pending 3; Ready to Test 1; "+
		"another to Pending by [retire-several-developer]; Ready to Test to another by [retire-several-developer]"; got != want {
		t.Errorf("the impact is %q, want %q", got, want)
	}
	retired, _ := s.retire(t, s.owner, w, seen.ImpactRevision, []string{
		replacing(w.status(t, "Pending"), strings.ToUpper(w.status(t, "Dropped"))), replacing(w.status(t, "Ready to Test"), w.status(t, "Dropped"))}, 200, "")
	if got := retired.statusNames(); !slices.Equal(got, []string{"Done", "Released", "Dropped"}) || !reflect.DeepEqual(retired.Transitions, []transition{kept}) {
		t.Errorf("retired to %+v, want three statuses and the edge that touches none of the others", retired)
	}
	for _, item := range []string{pending, second, away} {
		s.requireStatus(t, item, w, "Dropped")
		s.requireHistory(t, item, begun, "Pending to Dropped by "+s.w.OwnerID)
	}
	s.requireStatus(t, ready, w, "Dropped")
	s.requireHistory(t, ready, begun, "Ready to Test to Dropped by "+s.w.OwnerID)
	s.requireStatus(t, done, w, "Done")
	s.requireStatus(t, untouched, special, "Pending")
	s.requireHistory(t, untouched, begun)
	s.requireMatrix(t, w, "retire-several-developer: Done to Released ALL")
}

// testLastingHistory requires that history keeps the names of its time, whatever happens to
// the statuses later.
func testLastingHistory(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "retire-history")
	w := s.delivery(t, "Delivery")
	l := s.itemsIn(t, "HISTORY", w)
	item, ready, begun := l.item(t, w, "Pending"), w.status(t, "Ready to Test"), time.Now()
	w, _ = s.retire(t, s.owner, w, s.foresee(t, s.owner, w, "Pending").ImpactRevision, []string{replacing(w.status(t, "Pending"), ready)}, 200, "")
	first := "Pending to Ready to Test by " + s.w.OwnerID
	s.requireHistory(t, item, begun, first)

	w, _ = s.alter(t, s.owner, "PATCH", "/statuses/"+ready, w, `"name":"Verifying"`, 200, "")
	s.requireHistory(t, item, begun, first)
	w, _ = s.alter(t, s.owner, "PATCH", "/statuses/"+ready, w, `"categoryId":"`+s.categories(t)[4].ID+`"`, 200, "")
	s.recategorize(t, s.owner, s.categories(t)[4], `"name":"Abandoned"`, 200, "")
	s.requireHistory(t, item, begun, first)

	mapped := "Verifying to Done by " + s.w.OwnerID
	w, _ = s.retire(t, s.owner, w, s.foresee(t, s.owner, w, "Verifying").ImpactRevision, []string{replacing(ready, w.status(t, "Done"))}, 200, "")
	s.requireHistory(t, item, begun, first, mapped)
	s.alter(t, s.owner, "PATCH", "/statuses/"+w.status(t, "Done"), w, `"name":"Finished"`, 200, "")
	s.requireHistory(t, item, begun, first, mapped)
}

// idOf returns the ID of the user that team.member added with that name.
func (s team) idOf(t *testing.T, name string) string {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", "auth/me", "", s.signIn(t, name).AccessToken, 200, "")
	return decoded[account](t, b).ID
}

func testImpactPreview(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "impact-reading")
	w, start := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w, finish := s.draw(t, w, "Ready to Test", "Done")
	next := s.delivery(t, "Next")
	s.worker(t, "impact-reading-developer", w, start, finish)
	s.worker(t, "impact-reading-analyst", w, start)
	l, private, gone := s.itemsIn(t, "OPEN", w), s.itemsIn(t, "PRIVATE", w), s.itemsIn(t, "GONE", w)
	shelved := s.list(t, l.project, "Shelved", "")
	items := []string{l.item(t, w, "Pending"), private.item(t, w, "Pending"), gone.item(t, w, "Pending"), l.item(t, w, "Pending"), l.item(t, w, "Done")}
	a.state.PlaceWorkItem(t, items[3], shelved.ID, w.status(t, "Pending"))
	s.patch(t, s.owner, private.project, `"visibility":"private"`, 200, "")
	s.discard(t, s.owner, "project", gone.project.ID)
	s.discard(t, s.owner, "list", shelved.ID)
	_, designer := s.member(t, "impact-reading-designer", s.role(t, "Designer", all("workflow.manage", "folder.view")...))
	_, lead := s.member(t, "impact-reading-lead", s.role(t, "Lead", all("project.update", "folder.view")...))
	before := s.everything(t, items[0], items[1], items[4])

	// The Trash is counted, also for the owner.
	require := func(got impact, want string) {
		t.Helper()
		if got.String() != want {
			t.Errorf("the impact is %q, want %q", got, want)
		}
	}
	const roles = "; Pending to another by [impact-reading-analyst, impact-reading-developer]"
	require(s.foresee(t, s.owner, w, "Pending"), "projects [OPEN, PRIVATE] and 1; lists [General, General, List, List] and 3; Pending 4"+roles)
	seen := s.foresee(t, designer, w, "Pending")
	require(seen, "projects [OPEN] and 2; lists [General, List] and 5; Pending 4"+roles)
	if seen.Projects[0].ID != l.project.ID || seen.Lists[1].ID != l.list.ID || seen.Transitions[0].ID != start.ID {
		t.Errorf("the impact is %+v, want the IDs of OPEN, its List and the edge", seen)
	}
	if again := s.foresee(t, designer, w, "Pending"); !reflect.DeepEqual(again, seen) {
		t.Errorf("the impact is %+v, want %+v as before", again, seen)
	}

	// A project lead learns no role.
	require(s.foreseeChoice(t, lead, "projects/"+l.project.ID, next.ID),
		"projects [OPEN] and 0; lists [General, List] and 1; Pending 2; Ready to Test 0; Done 1; Pending to Ready to Test by []; Ready to Test to Done by []")
	require(s.foreseeChoice(t, s.owner, "lists/"+l.list.ID, next.ID),
		"projects [] and 0; lists [List] and 0; Pending 1; Ready to Test 0; Done 1; Pending to Ready to Test by [impact-reading-analyst, impact-reading-developer]; Ready to Test to Done by [impact-reading-developer]")
	s.requireEverything(t, before, items[0], items[1], items[4])

	// The revision also tells the lead about a grant that they may not see.
	revision := s.foreseeChoice(t, lead, "projects/"+l.project.ID, "").ImpactRevision
	s.permit(t, s.owner, w, []matrixChange{allow(s.role(t, "Late"), finish)}, 200, "")
	s.patch(t, lead, l.project, selects("")+`,"impactRevision":"`+revision+`"`, 409, "IMPACT_CHANGED")
}

// testOutdatedImpact lets something change between a preview and the change that it was
// for. Nothing is stored then, and a new preview shows it.
func testOutdatedImpact(t *testing.T, a identityAdmin) {
	for _, c := range []struct {
		name string
		// change makes the difference for the lists with w, where item is Pending.
		change func(t *testing.T, l stockedList, w workflow, edge transition, item string)
	}{
		{"another list", func(t *testing.T, l stockedList, w workflow, _ transition, _ string) {
			p, _ := l.team.project(t, l.owner, "ANOTHER", "", 201, "")
			l.change(t, l.owner, l.team.list(t, p, "Choosing", ""), selects(w.ID), 200, "")
		}},
		{"another project", func(t *testing.T, l stockedList, w workflow, _ transition, _ string) {
			l.team.project(t, l.owner, "ANOTHER", selects(w.ID), 201, "")
		}},
		{"a list in the Trash", func(t *testing.T, l stockedList, _ workflow, _ transition, _ string) {
			l.discard(t, l.owner, "list", l.list.ID)
		}},
		{"an item that left", func(t *testing.T, l stockedList, w workflow, _ transition, item string) {
			l.state.PlaceWorkItem(t, item, l.list.ID, w.status(t, "Done"))
		}},
		{"a new item", func(t *testing.T, l stockedList, w workflow, _ transition, _ string) { l.item(t, w, "Pending") }},
		{"a grant", func(t *testing.T, l stockedList, w workflow, edge transition, _ string) {
			l.permit(t, l.owner, w, []matrixChange{allow(l.role(t, "Late"), edge)}, 200, "")
		}},
		{"an edge", func(t *testing.T, l stockedList, w workflow, _ transition, _ string) {
			l.draw(t, w, "Done", "Pending")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := a.newTeam(t, "impact-outdated-"+strings.ToLower(strings.ReplaceAll(c.name, " ", "-")))
			w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
			next := s.delivery(t, "Next")
			l := s.itemsIn(t, "OUTDATED", w)
			item := l.item(t, w, "Pending")
			seen, chosen := s.foresee(t, s.owner, w, "Pending"), s.foreseeChoice(t, s.owner, "projects/"+l.project.ID, next.ID)
			c.change(t, l, w, edge, item)
			now := s.reread(t, w)
			before := s.everything(t)
			retiring := []string{replacing(edge.FromStatusID, edge.ToStatusID)}
			s.retire(t, s.owner, now, seen.ImpactRevision, retiring, 409, "IMPACT_CHANGED")
			switching := func(revision string) string {
				return selects(next.ID) + `,"impactRevision":"` + revision + `","statusReplacements":[` + replacing(edge.FromStatusID, next.status(t, "Pending")) + `,` +
					replacing(w.status(t, "Done"), next.status(t, "Done")) + `]`
			}
			// Another project or list is no matter for the default of this one.
			if !strings.HasPrefix(c.name, "another") {
				s.patch(t, s.owner, l.project, switching(chosen.ImpactRevision), 409, "IMPACT_CHANGED")
			}
			s.requireEverything(t, before)
			s.retire(t, s.owner, now, s.foresee(t, s.owner, now, "Pending").ImpactRevision, retiring, 200, "")
		})
	}
}

func testSwitchedDefault(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "switch-default")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	next, own := s.delivery(t, "Next"), s.delivery(t, "Own")
	l, neighbor := s.itemsIn(t, "SWITCH", w), s.itemsIn(t, "NEIGHBOR", w)
	moved, finished, elsewhere := l.item(t, w, "Pending"), l.item(t, w, "Done"), neighbor.item(t, w, "Pending")
	overriding, _ := s.change(t, s.owner, s.list(t, l.project, "Overriding", ""), selects(own.ID), 200, "")
	same, _ := s.change(t, s.owner, s.list(t, l.project, "Same", ""), selects(w.ID), 200, "")
	kept, following := l.item(t, w, "Pending"), l.item(t, w, "Pending")
	a.state.PlaceWorkItem(t, kept, overriding.ID, own.status(t, "Pending"))
	a.state.PlaceWorkItem(t, following, same.ID, w.status(t, "Pending"))
	items, begun := []string{moved, finished, elsewhere, kept, following}, time.Now()
	before := s.everything(t, items...)

	s.patch(t, s.owner, l.project, selects(next.ID), 409, "STATUS_REPLACEMENT_REQUIRED")
	// A status without a replacement stops the others.
	partly := selects(next.ID) + `,"statusReplacements":[` + replacing(edge.FromStatusID, next.status(t, "Ready to Test")) + `]`
	seen := a.audited(t)
	s.patch(t, s.owner, l.project, partly, 409, "STATUS_REPLACEMENT_REQUIRED")
	s.patch(t, s.owner, l.project, selects(""), 409, "STATUS_REPLACEMENT_REQUIRED")
	s.requireEverything(t, before, items...)

	both := selects(next.ID) + `,"statusReplacements":[` + replacing(edge.FromStatusID, next.status(t, "Ready to Test")) + `,` + replacing(w.status(t, "Done"), next.status(t, "Done")) + `]`
	revision := s.foreseeChoice(t, s.owner, "projects/"+l.project.ID, next.ID).ImpactRevision
	p, _ := s.patch(t, s.owner, l.project, both+`,"impactRevision":"`+revision+`"`, 200, "")
	replacement := func(status, name string, items int, to string) string {
		return fmt.Sprintf(`{"name": %q, "items": %d, "status_id": %q, "replacement_id": %q, "replacement_name": %q}`, name, items, status, next.status(t, to), to)
	}
	requireAudit(t, a, seen, "project.update",
		"failure STATUS_REPLACEMENT_REQUIRED "+s.w.ID+` {"project_id": "`+p.ID+`", "workflow_id": "`+next.ID+`", "status_replacements": [`+replacement(edge.FromStatusID, "Pending", 1, "Ready to Test")+`]}`,
		"failure STATUS_REPLACEMENT_REQUIRED "+s.w.ID+` {"project_id": "`+p.ID+`", "workflow_id": ""}`,
		"success "+s.w.ID+` {"project_id": "`+p.ID+`", "workflow_id": "`+next.ID+`", "status_replacements": [`+replacement(edge.FromStatusID, "Pending", 1, "Ready to Test")+`, `+
			replacement(w.status(t, "Done"), "Done", 1, "Done")+`]}`)
	s.requireStatus(t, moved, next, "Ready to Test")
	s.requireHistory(t, moved, begun, "Pending to Ready to Test by "+s.w.OwnerID)
	s.requireStatus(t, finished, next, "Done")
	s.requireHistory(t, finished, begun, "Done to Done by "+s.w.OwnerID)
	s.requireStatus(t, elsewhere, w, "Pending")
	s.requireStatus(t, kept, own, "Pending")
	s.requireStatus(t, following, w, "Pending")
	for _, item := range []string{elsewhere, kept, following} {
		s.requireHistory(t, item, begun)
	}
	s.requireWorkflow(t, w)

	// Another change of the project needs no replacement.
	p, _ = s.patch(t, s.owner, p, `"name":"Switched"`, 200, "")
	p = s.archive(t, s.owner, p, true, 200, "")
	back := selects(w.ID) + `,"statusReplacements":[` + replacing(next.status(t, "Ready to Test"), edge.FromStatusID) + `,` + replacing(next.status(t, "Done"), w.status(t, "Done")) + `]`
	s.patch(t, s.owner, p, back, 409, "PROJECT_ARCHIVED")
	s.requireStatus(t, moved, next, "Ready to Test")
	s.archive(t, s.owner, p, false, 200, "")
}

func testSwitchedOverride(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "switch-override")
	w, special := s.delivery(t, "Delivery"), s.delivery(t, "Special")
	l := s.itemsIn(t, "OVERRIDE", w)
	other := s.list(t, l.project, "Other", "")
	item, staying, begun := l.item(t, w, "Pending"), l.item(t, w, "Pending"), time.Now()
	a.state.PlaceWorkItem(t, staying, other.ID, w.status(t, "Pending"))
	s.change(t, s.owner, l.list, selects(special.ID), 409, "STATUS_REPLACEMENT_REQUIRED")
	seen := s.foreseeChoice(t, s.owner, "lists/"+l.list.ID, special.ID)
	into := selects(special.ID) + `,"impactRevision":"` + seen.ImpactRevision + `","statusReplacements":[` + replacing(w.status(t, "Pending"), special.status(t, "Done")) + `]`
	list, _ := s.change(t, s.owner, l.list, into, 200, "")
	s.requireStatus(t, item, special, "Done")
	s.requireStatus(t, staying, w, "Pending")

	// Without the override the items have to fit the default again.
	s.change(t, s.owner, list, selects(""), 409, "STATUS_REPLACEMENT_REQUIRED")
	s.requireStatus(t, item, special, "Done")
	audited := a.audited(t)
	list, _ = s.change(t, s.owner, list, selects("")+`,"statusReplacements":[`+replacing(special.status(t, "Done"), w.status(t, "Ready to Test"))+`]`, 200, "")
	requireAudit(t, a, audited, "list.update", "success "+s.w.ID+` {"list_id": "`+list.ID+`", "project_id": "`+l.project.ID+`", "workflow_id": "", "status_replacements": [{"name": "Done", "items": 1, "status_id": "`+
		special.status(t, "Done")+`", "replacement_id": "`+w.status(t, "Ready to Test")+`", "replacement_name": "Ready to Test"}]}`)
	s.requireStatus(t, item, w, "Ready to Test")
	s.requireHistory(t, item, begun, "Pending to Done by "+s.w.OwnerID, "Done to Ready to Test by "+s.w.OwnerID)
	// Naming the default as the override, and moving the list, leaves the items alone.
	list, _ = s.change(t, s.owner, list, selects(w.ID), 200, "")
	list, _ = s.change(t, s.owner, list, selects(""), 200, "")
	s.move(t, s.owner, list, s.folder(t, l.project, "Folder", "").ID, "", 200, "")
	s.requireStatus(t, item, w, "Ready to Test")
	s.requireEffective(t, s.owner, list, "project", &w)
	s.requireHistory(t, item, begun, "Pending to Done by "+s.w.OwnerID, "Done to Ready to Test by "+s.w.OwnerID)
}

func testTrashedLists(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "retire-trash")
	w, next := s.delivery(t, "Delivery"), s.delivery(t, "Next")
	l, whole := s.itemsIn(t, "TRASH", w), s.itemsIn(t, "WHOLE", w)
	inList, inProject := l.item(t, w, "Pending"), whole.item(t, w, "Pending")
	listDeletion, projectDeletion := s.discard(t, s.owner, "list", l.list.ID), s.discard(t, s.owner, "project", whole.project.ID)
	pending := w.status(t, "Pending")

	seen := s.foresee(t, s.owner, w, "Pending")
	s.retire(t, s.owner, w, seen.ImpactRevision, []string{replacing(pending, "")}, 409, "STATUS_REPLACEMENT_REQUIRED")
	w, _ = s.retire(t, s.owner, w, seen.ImpactRevision, []string{replacing(pending, w.status(t, "Ready to Test"))}, 200, "")
	// The default changes while the list is away.
	s.patch(t, s.owner, l.project, selects(next.ID), 409, "STATUS_REPLACEMENT_REQUIRED")
	s.patch(t, s.owner, l.project, selects(next.ID)+`,"statusReplacements":[`+replacing(w.status(t, "Ready to Test"), next.status(t, "Pending"))+`]`, 200, "")

	s.restore(t, s.owner, listDeletion, "", 204, "")
	s.restore(t, s.owner, projectDeletion, "", 204, "")
	s.requireEffective(t, s.owner, l.list, "project", &next)
	s.requireStatus(t, inList, next, "Pending")
	s.requireEffective(t, s.owner, whole.list, "project", &w)
	s.requireStatus(t, inProject, w, "Ready to Test")
	// Another place in the same project after a restore changes nothing either.
	again := s.discard(t, s.owner, "list", l.list.ID)
	s.restore(t, s.owner, again, below(s.folder(t, l.project, "Folder", "").ID), 204, "")
	s.requireStatus(t, inList, next, "Pending")
}

func testRetirementRaces(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "retire-racing")
	retiring := func(w workflow, name, replacement string) sent {
		return sent{"POST", "workflows/" + w.ID + "/retirement", `{"updatedAt":"` + written(w.UpdatedAt) + `","impactRevision":"` + s.foresee(t, s.owner, w, name).ImpactRevision +
			`","statuses":[` + replacing(w.status(t, name), w.status(t, replacement)) + `]}`}
	}
	t.Run("two retirements", func(t *testing.T) {
		w := s.delivery(t, "Contested")
		l := s.itemsIn(t, "CONTESTED", w)
		item := l.item(t, w, "Pending")
		// Each would move the item to what the other retires.
		if got := s.race(t, [2]sent{retiring(w, "Pending", "Ready to Test"), retiring(w, "Ready to Test", "Pending")}); got != [2]int{200, 409} {
			t.Errorf("answers = %v, want 200 and 409", got)
		}
		if got := s.reread(t, w).statusNames(); !slices.Equal(got, []string{"Ready to Test", "Done"}) {
			t.Errorf("the statuses are %v, want Pending gone", got)
		}
		s.requireStatus(t, item, w, "Ready to Test")
	})
	// A creation in the status that goes counts, or comes too late.
	for _, c := range []struct {
		name  string
		first bool // whether the retirement comes first
		want  [2]int
	}{{"the retirement first", true, [2]int{200, 400}}, {"the creation first", false, [2]int{201, 409}}} {
		t.Run("a creation, "+c.name, func(t *testing.T) {
			w := s.delivery(t, "Created, "+c.name)
			l := s.itemsIn(t, map[bool]string{true: "FIRST", false: "SECOND"}[c.first], w)
			requests := [2]sent{retiring(w, "Pending", "Done"), {"POST", "work-items", `{"listId":"` + l.list.ID + `","title":"Late","statusId":"` + w.status(t, "Pending") + `"}`}}
			if !c.first {
				slices.Reverse(requests[:])
			}
			if got := s.race(t, requests); got != c.want {
				t.Errorf("answers = %v, want %v", got, c.want)
			}
			if items := s.foundItems(t, s.owner, "listId="+l.list.ID); !c.first && (len(items) != 1 || items[0].Status.Name != "Pending") {
				t.Errorf("the list holds %+v, want one item in Pending", items)
			}
		})
	}
}

// testFailedRetirements lets the database fail a retirement after the items moved.
func testFailedRetirements(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "retire-failing")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	s.worker(t, "retire-failing-developer", w, edge)
	item := s.itemsIn(t, "FAILING", w).item(t, w, "Pending")
	revision, before := s.foresee(t, s.owner, w, "Pending").ImpactRevision, s.everything(t, item)
	events := a.state.CountEvents(t, "work_item.changed")
	for operation, table := range map[string]string{"DELETE": "workflow_statuses", "INSERT": "outbox_events"} {
		repair := a.state.FailRows(t, operation, table)
		s.retire(t, s.owner, w, revision, []string{replacing(edge.FromStatusID, edge.ToStatusID)}, 500, "INTERNAL_ERROR")
		repair()
	}
	s.requireEverything(t, before, item)
	if n := a.state.CountEvents(t, "work_item.changed"); n != events {
		t.Errorf("the failures left %d events", n-events)
	}
}

// staged creates a workflow with Pending, Developing, Reviewing and Done, of which the two
// in the middle count as in progress.
func (s team) staged(t *testing.T, name string) workflow {
	t.Helper()
	categories, statuses := s.categories(t), []string{}
	for _, status := range []struct {
		name     string
		category int
	}{{"Pending", 1}, {"Developing", 2}, {"Reviewing", 2}, {"Done", 3}} {
		statuses = append(statuses, newStatus(status.name, "#8b8d98", categories[status.category].ID))
	}
	w, _ := s.design(t, s.owner, `{"name":"`+name+`","statuses":[`+strings.Join(statuses, ",")+`]}`, 201, "")
	return w
}

// offers returns the names of the statuses of w to which i lets each status move, such as
// "Pending: Pending; Done: ".
func (i impact) offers(w workflow) string {
	lines := []string{}
	for _, s := range i.Statuses {
		names := []string{}
		for _, to := range w.Statuses {
			if slices.Contains(s.ReplacementIDs, to.ID) {
				names = append(names, to.Name)
			}
		}
		if len(names) != len(s.ReplacementIDs) {
			names = append(names, "another")
		}
		lines = append(lines, s.Name+": "+strings.Join(names, ", "))
	}
	return strings.Join(lines, "; ")
}

// mapping writes replacements for the choice of a workflow, from the names of former to
// those of next.
func mapping(t *testing.T, former, next workflow, names ...[2]string) string {
	t.Helper()
	replacements := make([]string, len(names))
	for i, n := range names {
		replacements[i] = replacing(former.status(t, n[0]), next.status(t, n[1]))
	}
	return selects(next.ID) + `,"statusReplacements":[` + strings.Join(replacements, ",") + `]`
}

// testReplacementEffects keeps somebody who holds project.update and list.update from
// completing work through a mapping.
func testReplacementEffects(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "effect-mapping")
	former, next := s.staged(t, "Former"), s.staged(t, "Next")
	_, lead := s.member(t, "effect-mapping-lead", s.roles(t)["Member"], s.role(t, "Lead", all("project.update")...))
	leadID := s.idOf(t, "effect-mapping-lead")
	l, own := s.itemsIn(t, "EFFECT", former), s.itemsIn(t, "OWNER", former)
	pending, developing, begun := l.item(t, former, "Pending"), l.item(t, former, "Developing"), time.Now()
	const same = "Pending: Pending; Developing: Developing, Reviewing; Reviewing: Developing, Reviewing; Done: Done"
	seen, events := a.audited(t), a.state.CountEvents(t, "work_item.changed")
	before := s.everything(t, pending, developing)
	for _, place := range []string{"lists/" + l.list.ID, "projects/" + l.project.ID} {
		impact := s.foreseeChoice(t, lead, place, next.ID)
		if got := impact.offers(next); got != same {
			t.Errorf("%s offers the lead %q, want %q", place, got, same)
		}
		if got := s.foreseeChoice(t, s.owner, place, next.ID).offers(next); got != strings.Join([]string{"Pending: Pending, Developing, Reviewing, Done", "Developing: Pending, Developing, Reviewing, Done",
			"Reviewing: Pending, Developing, Reviewing, Done", "Done: Pending, Developing, Reviewing, Done"}, "; ") {
			t.Errorf("%s offers the owner %q, want every status", place, got)
		}
		for _, revision := range []string{"", `,"impactRevision":"` + impact.ImpactRevision + `"`} {
			for _, to := range []string{"Done", "Developing"} {
				change := mapping(t, former, next, [2]string{"Pending", to}, [2]string{"Developing", "Reviewing"}) + revision
				if strings.HasPrefix(place, "lists/") {
					s.change(t, lead, l.list, change, 409, "STATUS_EFFECT_MISMATCH")
				} else {
					s.patch(t, lead, l.project, change, 409, "STATUS_EFFECT_MISMATCH")
				}
			}
		}
	}
	s.requireEverything(t, before, pending, developing)
	if n := a.state.CountEvents(t, "work_item.changed"); n != events {
		t.Errorf("the refusals left %d events", n-events)
	}
	if refused := a.state.AuditEvents(t, time.Time{})[seen:]; len(refused) != 8 || refused[0].Reason != "STATUS_EFFECT_MISMATCH" {
		t.Errorf("audited %+v, want the eight refusals", refused)
	}

	// The same effect is enough, and a status without work items is no matter.
	allowed := mapping(t, former, next, [2]string{"Pending", "Pending"}, [2]string{"Developing", "Reviewing"}, [2]string{"Done", "Pending"})
	s.change(t, lead, l.list, allowed, 200, "")
	s.requireStatus(t, pending, next, "Pending")
	s.requireStatus(t, developing, next, "Reviewing")
	s.requireHistory(t, developing, begun, "Developing to Reviewing by "+leadID)
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+2 {
		t.Errorf("the change of two items left %d events", n-events)
	}
	// Whoever manages the workflows of the workspace decides otherwise.
	done := own.item(t, former, "Pending")
	s.patch(t, s.owner, own.project, mapping(t, former, next, [2]string{"Pending", "Done"}), 200, "")
	s.requireStatus(t, done, next, "Done")
	s.requireHistory(t, done, begun, "Pending to Done by "+s.w.OwnerID)
	// That right counts in the whole workspace alone.
	manager, token := s.member(t, "effect-mapping-manager", s.roles(t)["Member"])
	s.assign(t, own.project.ID, manager, s.role(t, "Local", all("folder.view", "project.update", "workflow.manage")...))
	own.item(t, next, "Pending")
	p := s.refreshed(t, own.project)
	s.patch(t, token, p, mapping(t, next, former, [2]string{"Pending", "Done"}, [2]string{"Done", "Done"}), 409, "STATUS_EFFECT_MISMATCH")
}

// refreshed returns the project as it is now.
func (s team) refreshed(t *testing.T, p project) project {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("projects/"+p.ID), "", s.owner, 200, "")
	return decoded[project](t, b)
}

// testTrashedReplacementEffects counts the work items of a list in the Trash too.
func testTrashedReplacementEffects(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "effect-trash")
	former, next := s.staged(t, "Former"), s.staged(t, "Next")
	_, lead := s.member(t, "effect-trash-lead", s.roles(t)["Member"], s.role(t, "Lead", all("project.update")...))
	l := s.itemsIn(t, "EFFECT", former)
	item := l.item(t, former, "Pending")
	deletion := s.discard(t, s.owner, "list", l.list.ID)
	impact := s.foreseeChoice(t, lead, "projects/"+l.project.ID, next.ID)
	if impact.Statuses[0].Items != 1 || impact.HiddenLists != 1 {
		t.Errorf("the impact is %s, want the item in the Trash", impact)
	}
	s.patch(t, lead, l.project, mapping(t, former, next, [2]string{"Pending", "Done"}), 409, "STATUS_EFFECT_MISMATCH")
	s.patch(t, lead, l.project, mapping(t, former, next, [2]string{"Pending", "Pending"}), 200, "")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireStatus(t, item, next, "Pending")
}
