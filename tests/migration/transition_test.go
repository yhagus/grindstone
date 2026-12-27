package migration_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// transition is an edge between two statuses, in one direction.
type transition struct {
	ID, FromStatusID, ToStatusID string
	Requirements                 []requirement
}

// target names the transition in a grant.
func (e transition) target() string { return e.FromStatusID + ":" + e.ToStatusID }

// testTransitions draws edges and grants them on a server of its own.
func testTransitions(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("drawing", func(t *testing.T) { testTransitionDrawing(t, a) })
	t.Run("refused edges", func(t *testing.T) { testRefusedTransitions(t, a) })
	t.Run("the most edges", func(t *testing.T) { testTransitionLimit(t, a) })
	t.Run("grants of a Developer", func(t *testing.T) { testDeveloperGrants(t, a) })
	t.Run("conditions", func(t *testing.T) { testGrantConditions(t, a) })
	t.Run("many roles and edges", func(t *testing.T) { testManyGrants(t, a) })
	t.Run("untouched grants", func(t *testing.T) { testUntouchedGrants(t, a) })
	t.Run("refused grants", func(t *testing.T) { testRefusedGrantChanges(t, a) })
	t.Run("a deleted edge", func(t *testing.T) { testErasedGrants(t, a) })
	t.Run("delegation", func(t *testing.T) { testGrantDelegation(t, a) })
	t.Run("who may see and change", func(t *testing.T) { testGrantAuthority(t, a) })
	t.Run("grants at a list", func(t *testing.T) { testGrantsAtList(t, a) })
	t.Run("races", func(t *testing.T) { testGrantRaces(t, a) })
	t.Run("failures midway", func(t *testing.T) { testFailedGrantChanges(t, a) })
}

// delivery creates a workflow with the statuses Pending, Ready to Test and Done, and
// without edges.
func (s team) delivery(t *testing.T, name string) workflow {
	t.Helper()
	categories := s.categories(t)
	w, _ := s.design(t, s.owner, `{"name":"`+name+`","statuses":[`+newStatus("Pending", "#8b8d98", categories[1].ID)+","+
		newStatus("Ready to Test", "#0091ff", categories[2].ID)+","+newStatus("Done", "#30a46c", categories[3].ID)+`]}`, 201, "")
	return w
}

// status returns the ID of the status called name.
func (w workflow) status(t *testing.T, name string) string {
	t.Helper()
	i := slices.IndexFunc(w.Statuses, func(s workflowStatus) bool { return s.Name == name })
	if i < 0 {
		t.Fatalf("the workflow has the statuses %v, want one called %s", w.statusNames(), name)
	}
	return w.Statuses[i].ID
}

// connect asks for an edge between two statuses, named by their IDs, as the owner of
// token.
func (s team) connect(t *testing.T, token string, w workflow, fromID, toID string, status int, code string) (workflow, []byte) {
	t.Helper()
	return s.alter(t, token, "POST", "/transitions", w, `"fromStatusId":"`+fromID+`","toStatusId":"`+toID+`"`, status, code)
}

// draw adds an edge between the statuses with these names, as the owner, and returns
// it with the changed workflow.
func (s team) draw(t *testing.T, w workflow, from, to string) (workflow, transition) {
	t.Helper()
	changed, b := s.connect(t, s.owner, w, w.status(t, from), w.status(t, to), 200, "")
	if len(changed.Transitions) != len(w.Transitions)+1 {
		t.Fatalf("drawn as %s, want one more edge", b)
	}
	return changed, changed.Transitions[len(w.Transitions)]
}

// erase deletes an edge as the owner of token.
func (s team) erase(t *testing.T, token string, w workflow, transitionID string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.path("workflows/"+w.ID+"/transitions/"+transitionID), "", token, status, code)
}

// reread returns the workflow as it is now.
func (s team) reread(t *testing.T, w workflow) workflow {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("workflows/"+w.ID), "", s.owner, 200, "")
	return decoded[workflow](t, b)
}

func testTransitionDrawing(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "transition-drawing")
	created := s.delivery(t, "Delivery")
	if created.Transitions == nil || len(created.Transitions) != 0 {
		t.Errorf("created with the edges %v, want an empty list", created.Transitions)
	}
	pending, ready, seen := created.status(t, "Pending"), created.status(t, "Ready to Test"), a.audited(t)
	drawn, b := s.connect(t, s.owner, created, strings.ToUpper(pending), strings.ToUpper(ready), 200, "")
	if len(drawn.Transitions) != 1 || drawn.Transitions[0].FromStatusID != pending || drawn.Transitions[0].ToStatusID != ready || !drawn.UpdatedAt.After(created.UpdatedAt) {
		t.Fatalf("drawn as %s, want only the edge from Pending to Ready to Test and a later update", b)
	}
	s.requireWorkflow(t, drawn)
	forward := drawn.Transitions[0]
	// The other direction is an edge of its own.
	both, back := s.draw(t, drawn, "Ready to Test", "Pending")
	if !reflect.DeepEqual(both.Transitions, []transition{forward, {back.ID, ready, pending, []requirement{}}}) {
		t.Errorf("edges = %v, want both directions", both.Transitions)
	}

	// An edge refers to its statuses, not to their names or places.
	renamed, _ := s.alter(t, s.owner, "PATCH", "/statuses/"+ready, both, `"name":"Verifying"`, 200, "")
	turned, _ := s.alter(t, s.owner, "PUT", "/status-order", renamed, `"ids":`+jsonList([]string{created.status(t, "Done"), ready, pending}), 200, "")
	if !reflect.DeepEqual(turned.Transitions, both.Transitions) {
		t.Errorf("edges = %v, want %v as before the change of the statuses", turned.Transitions, both.Transitions)
	}

	s.erase(t, s.owner, turned, strings.ToUpper(back.ID), 204, "")
	erased := s.reread(t, turned)
	if !reflect.DeepEqual(erased.Transitions, []transition{forward}) || !erased.UpdatedAt.After(turned.UpdatedAt) {
		t.Errorf("the workflow is %+v, want the first edge alone and a later update", erased)
	}
	if !reflect.DeepEqual(erased.Statuses, turned.Statuses) {
		t.Errorf("statuses = %+v, want %+v", erased.Statuses, turned.Statuses)
	}
	s.erase(t, s.owner, turned, back.ID, 404, "NOT_FOUND")
	ids := func(e transition) string {
		return `"workflow_id": "` + created.ID + `", "to_status_id": "` + e.ToStatusID + `", "transition_id": "` + e.ID + `", "from_status_id": "` + e.FromStatusID + `"`
	}
	requireAudit(t, a, seen, "workflow_transition.create",
		"success "+s.w.ID+` {`+ids(forward)+`}`,
		"success "+s.w.ID+` {`+ids(back)+`}`)
	requireAudit(t, a, seen, "workflow_transition.delete",
		"success "+s.w.ID+` {"grants": [], `+ids(back)+`}`,
		"failure NOT_FOUND "+s.w.ID+` {"workflow_id": "`+created.ID+`", "transition_id": "`+back.ID+`"}`)
}

func testRefusedTransitions(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "transition-refusing"), a.newTeam(t, "transition-refusing-elsewhere")
	w, edge := s.draw(t, s.delivery(t, "Kept"), "Pending", "Ready to Test")
	neighbor, neighboring := s.draw(t, s.delivery(t, "Neighbor"), "Pending", "Done")
	foreign := other.delivery(t, "Foreign")
	pending, ready := edge.FromStatusID, edge.ToStatusID
	for _, c := range []struct {
		name, from, to string
		fields         []string
	}{
		{"from another workflow", neighbor.status(t, "Pending"), ready, []string{"fromStatusId"}},
		{"to another workflow", pending, neighbor.status(t, "Done"), []string{"toStatusId"}},
		{"to another workspace", pending, foreign.status(t, "Done"), []string{"toStatusId"}},
		{"between unknown statuses", unknownID, foreign.status(t, "Done"), []string{"fromStatusId", "toStatusId"}},
		{"to itself", pending, strings.ToUpper(pending), []string{"toStatusId"}},
		{"from no ID", "pending", ready, []string{"fromStatusId"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, b := s.connect(t, s.owner, w, c.from, c.to, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.fields...)
		})
	}
	b, _ := apiHTTP(t, a.base, "POST", s.path("workflows/"+w.ID+"/transitions"), `{}`, s.owner, 400, "VALIDATION_FAILED")
	requireFields(t, b, "fromStatusId", "toStatusId", "updatedAt")
	s.connect(t, s.owner, w, pending, ready, 409, "TRANSITION_EXISTS")
	stale := w
	w, _ = s.alter(t, s.owner, "PATCH", "", w, `"description":"Changed"`, 200, "")
	s.connect(t, s.owner, stale, ready, pending, 409, "WORKFLOW_CHANGED")

	s.erase(t, s.owner, w, neighboring.ID, 404, "NOT_FOUND")
	s.erase(t, s.owner, w, "pending", 400, "BAD_REQUEST")
	s.erase(t, other.owner, w, edge.ID, 404, "NOT_FOUND")
	s.requireWorkflow(t, w)
	s.requireWorkflow(t, neighbor)
}

// testTransitionLimit fills a workflow with all the edges that it can have.
func testTransitionLimit(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "transition-limiting")
	category, statuses := s.categories(t)[0].ID, make([]string, 100)
	for i := range statuses {
		statuses[i] = newStatus(fmt.Sprintf("Status %d", i), "#0091ff", category)
	}
	w, _ := s.design(t, s.owner, `{"name":"Full","statuses":[`+strings.Join(statuses, ",")+`]}`, 201, "")
	// They lead from the first eleven statuses.
	a.state.DrawTransitions(t, w.ID, 999)
	full, last := s.draw(t, s.reread(t, w), "Status 99", "Status 0")
	if len(full.Transitions) != 1000 {
		t.Fatalf("the workflow has %d edges, want 1000", len(full.Transitions))
	}
	_, b := s.connect(t, s.owner, full, w.status(t, "Status 99"), w.status(t, "Status 1"), 400, "VALIDATION_FAILED")
	requireFields(t, b, "toStatusId")
	s.requireWorkflow(t, full)
	s.erase(t, s.owner, full, last.ID, 204, "")
	s.draw(t, s.reread(t, w), "Status 99", "Status 1")
}

// matrix is who may take which transitions of a workflow.
type matrix struct {
	Roles  []struct{ ID, Name, Preset string }
	Grants []matrixGrant
}

type matrixGrant struct {
	RoleID, TransitionID string
	Conditions           []string
}

// matrixChange asks for conditions as the only ones of a role for a transition.
type matrixChange struct {
	RoleID       string   `json:"roleId"`
	TransitionID string   `json:"transitionId"`
	Conditions   []string `json:"conditions"`
	Expected     []string `json:"expectedConditions"`
}

// allow asks for an unconditional grant that the role does not have yet.
func allow(r workspaceRole, e transition) matrixChange {
	return matrixChange{r.ID, e.ID, []string{"ALL"}, []string{}}
}

// permit sends changes of the matrix as the owner of token.
func (s team) permit(t *testing.T, token string, w workflow, changes []matrixChange, status int, code string) (matrix, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PUT", s.path("workflows/"+w.ID+"/grants"), `{"changes":`+jsonOf(changes)+`}`, token, status, code)
	return decoded[matrix](t, b), b
}

// requireMatrix requires exactly these grants in the matrix, each as the name of the
// role, the names of the statuses and the conditions.
func (s team) requireMatrix(t *testing.T, w workflow, want ...string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("workflows/"+w.ID+"/grants"), "", s.owner, 200, "")
	s.requireGranted(t, s.reread(t, w), decoded[matrix](t, b), want...)
}

func (s team) requireGranted(t *testing.T, w workflow, m matrix, want ...string) {
	t.Helper()
	names := map[string]string{}
	for _, r := range m.Roles {
		names[r.ID] = r.Name
	}
	for _, status := range w.Statuses {
		names[status.ID] = status.Name
	}
	for _, e := range w.Transitions {
		names[e.ID] = names[e.FromStatusID] + " to " + names[e.ToStatusID]
	}
	got := []string{}
	for _, g := range m.Grants {
		got = append(got, names[g.RoleID]+": "+names[g.TransitionID]+" "+strings.Join(g.Conditions, "+"))
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the matrix is %q, want %q", got, want)
	}
}

func testDeveloperGrants(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "transition-granting")
	developer, before := s.role(t, "Developer", all("folder.view")...), s.roles(t)
	w, forward := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")

	// Drawing grants nothing, to no preset either.
	if after := s.roles(t); !reflect.DeepEqual(after, before) {
		t.Errorf("after the drawing the roles are %+v, want %+v", after, before)
	}
	b, _ := apiHTTP(t, a.base, "GET", s.path("workflows/"+w.ID+"/grants"), "", s.owner, 200, "")
	empty := decoded[matrix](t, b)
	var listed []string
	for _, r := range empty.Roles {
		listed = append(listed, r.Name+"="+r.Preset)
	}
	if !slices.Equal(listed, []string{"Admin=admin", "Developer=", "Guest=guest", "Member=member", "Owner=owner"}) || empty.Grants == nil || len(empty.Grants) != 0 {
		t.Errorf("the matrix is %s, want the five roles by name and an empty list of grants", b)
	}

	// The role shows what the matrix grants.
	seen := a.audited(t)
	changed, _ := s.permit(t, s.owner, w, []matrixChange{{strings.ToUpper(developer.ID), strings.ToUpper(forward.ID), []string{"ALL"}, []string{}}}, 200, "")
	s.requireGranted(t, w, changed, "Developer: Pending to Ready to Test ALL")
	s.requireMatrix(t, w, "Developer: Pending to Ready to Test ALL")
	granted := s.roles(t)["Developer"]
	forwardGrant := grant("transition", "ALL", forward.target())
	requireGrants(t, granted, append(all("folder.view"), forwardGrant))
	if !granted.UpdatedAt.After(developer.UpdatedAt) {
		t.Errorf("the role was updated at %s, want later than %s", granted.UpdatedAt, developer.UpdatedAt)
	}
	s.requireWorkflow(t, w)
	requireAudit(t, a, seen, "workflow_transition.grants_update",
		"success "+s.w.ID+` {"changes": [{"after": ["ALL"], "before": [], "role_id": "`+developer.ID+`", "transition_id": "`+forward.ID+`"}], "workflow_id": "`+w.ID+`"}`)
	s.edit(t, s.owner, developer, `"grants":[]`, 409, "ROLE_CHANGED")

	// The way back has no edge yet, and then no grant.
	back := grant("transition", "ALL", forward.ToStatusID+":"+forward.FromStatusID)
	for _, grants := range [][]roleGrant{{back}, {forwardGrant, back}} {
		b, _ := apiHTTP(t, a.base, "PATCH", s.path("roles/"+developer.ID), editBody(granted, `"grants":`+jsonOf(grants)), s.owner, 400, "VALIDATION_FAILED")
		requireFields(t, b, "grants")
		b, _ = apiHTTP(t, a.base, "POST", s.path("roles"), roleBody("Reverse", grants), s.owner, 400, "VALIDATION_FAILED")
		requireFields(t, b, "grants")
	}
	w, _ = s.draw(t, w, "Ready to Test", "Pending")
	s.requireMatrix(t, w, "Developer: Pending to Ready to Test ALL")
	s.requireRole(t, granted)

	// The matrix shows what the role grants.
	s.edit(t, s.owner, granted, `"grants":`+jsonOf([]roleGrant{forwardGrant, back}), 200, "")
	s.role(t, "Tester", grant("transition", "ASSIGNED_TO_ME", back.Target))
	want := []string{"Developer: Pending to Ready to Test ALL", "Developer: Ready to Test to Pending ALL", "Tester: Ready to Test to Pending ASSIGNED_TO_ME"}
	s.requireMatrix(t, w, want...)

	// Names are no part of a grant.
	held := s.roles(t)
	w, _ = s.alter(t, s.owner, "PATCH", "/statuses/"+forward.ToStatusID, w, `"name":"Verifying"`, 200, "")
	w, _ = s.alter(t, s.owner, "PATCH", "/statuses/"+forward.FromStatusID, w, `"name":"Waiting"`, 200, "")
	s.requireMatrix(t, w, "Developer: Waiting to Verifying ALL", "Developer: Verifying to Waiting ALL", "Tester: Verifying to Waiting ASSIGNED_TO_ME")
	if got := s.roles(t); !reflect.DeepEqual(got, held) {
		t.Errorf("after the new names the roles are %+v, want %+v", got, held)
	}

	apiHTTP(t, a.base, "POST", s.path("roles/"+developer.ID+"/duplicate"), `{"name":"Copy"}`, s.owner, 201, "")
	s.requireMatrix(t, w, "Copy: Waiting to Verifying ALL", "Copy: Verifying to Waiting ALL",
		"Developer: Waiting to Verifying ALL", "Developer: Verifying to Waiting ALL", "Tester: Verifying to Waiting ASSIGNED_TO_ME")
}

func testGrantConditions(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "transition-conditions")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	developer := s.role(t, "Developer", all("folder.view")...)
	change := func(conditions, expected []string, status int, code string) {
		t.Helper()
		s.permit(t, s.owner, w, []matrixChange{{developer.ID, edge.ID, conditions, expected}}, status, code)
	}
	created, assigned, always := "CREATED_BY_ME", "ASSIGNED_TO_ME", "ALL"
	change([]string{assigned, created}, []string{}, 200, "")
	s.requireMatrix(t, w, "Developer: Pending to Ready to Test CREATED_BY_ME+ASSIGNED_TO_ME")
	requireGrants(t, s.roles(t)["Developer"], append(all("folder.view"),
		grant("transition", assigned, edge.target()), grant("transition", created, edge.target())))

	seen := a.audited(t)
	for _, outdated := range [][]string{{}, {assigned}, {always}, {always, assigned, created}} {
		change([]string{always}, outdated, 409, "ROLE_CHANGED")
	}
	// The trail says what the role had, not what the client believed.
	refusal := "failure ROLE_CHANGED " + s.w.ID + ` {"changes": [{"after": ["ALL"], "before": ["CREATED_BY_ME", "ASSIGNED_TO_ME"], "role_id": "` +
		developer.ID + `", "transition_id": "` + edge.ID + `"}], "workflow_id": "` + w.ID + `"}`
	requireAudit(t, a, seen, "workflow_transition.grants_update", refusal, refusal, refusal, refusal)
	s.requireMatrix(t, w, "Developer: Pending to Ready to Test CREATED_BY_ME+ASSIGNED_TO_ME")
	// The order of the conditions says nothing.
	change([]string{always, created, assigned}, []string{assigned, created}, 200, "")
	s.requireMatrix(t, w, "Developer: Pending to Ready to Test ALL+CREATED_BY_ME+ASSIGNED_TO_ME")
	unchanged := s.roles(t)["Developer"]
	change([]string{always, assigned, created}, []string{always, created, assigned}, 200, "")
	s.requireRole(t, unchanged)
	change([]string{}, []string{always, created, assigned}, 200, "")
	s.requireMatrix(t, w)
	requireGrants(t, s.roles(t)["Developer"], all("folder.view"))
}

func testManyGrants(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "transition-bulk")
	w, start := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w, finish := s.draw(t, w, "Ready to Test", "Done")
	other, elsewhere := s.draw(t, s.delivery(t, "Other"), "Pending", "Done")
	developer, qa, idle := s.role(t, "Developer"), s.role(t, "QA"), s.role(t, "Idle")
	s.permit(t, s.owner, other, []matrixChange{allow(qa, elsewhere)}, 200, "")
	s.permit(t, s.owner, w, []matrixChange{allow(developer, start), allow(qa, finish), {qa.ID, start.ID, []string{"ASSIGNED_TO_ME"}, []string{}}, {idle.ID, start.ID, []string{}, []string{}}}, 200, "")
	want := []string{"Developer: Pending to Ready to Test ALL", "QA: Pending to Ready to Test ASSIGNED_TO_ME", "QA: Ready to Test to Done ALL"}
	s.requireMatrix(t, w, want...)
	s.requireMatrix(t, other, "QA: Pending to Done ALL")
	s.requireRole(t, idle)

	// One outdated expectation refuses the others with it.
	before := s.roles(t)
	s.permit(t, s.owner, w, []matrixChange{allow(developer, finish), {qa.ID, start.ID, []string{}, []string{"ALL"}}}, 409, "ROLE_CHANGED")
	if after := s.roles(t); !reflect.DeepEqual(after, before) {
		t.Errorf("after the refusal the roles are %+v, want %+v", after, before)
	}
	s.permit(t, s.owner, w, []matrixChange{allow(developer, finish), {developer.ID, start.ID, []string{}, []string{"ALL"}}, {qa.ID, start.ID, []string{}, []string{"ASSIGNED_TO_ME"}}}, 200, "")
	s.requireMatrix(t, w, "Developer: Ready to Test to Done ALL", "QA: Ready to Test to Done ALL")
	s.requireMatrix(t, other, "QA: Pending to Done ALL")
}

// testUntouchedGrants changes a few grants of roles that have others. Only the changed
// ones may be written, because a role can have a thousand and the workspace is locked.
func testUntouchedGrants(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "transition-untouched")
	w, start := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w, finish := s.draw(t, w, "Ready to Test", "Done")
	developer, qa := s.role(t, "Developer", all("folder.view")...), s.role(t, "QA", all("folder.create")...)
	s.role(t, "Idle", all("folder.view")...)
	s.permit(t, s.owner, w, []matrixChange{allow(developer, finish)}, 200, "")
	before := s.roles(t)
	repair := a.state.FailRows(t, "DELETE", "role_permissions")
	s.permit(t, s.owner, w, []matrixChange{allow(developer, start), allow(qa, start), allow(qa, finish)}, 200, "")
	repair()
	after := s.roles(t)
	requireGrants(t, after["Developer"], append(all("folder.view"), grant("transition", "ALL", start.target()), grant("transition", "ALL", finish.target())))
	requireGrants(t, after["QA"], append(all("folder.create"), grant("transition", "ALL", start.target()), grant("transition", "ALL", finish.target())))
	for name, role := range after {
		if changed := name == "Developer" || name == "QA"; role.UpdatedAt.After(before[name].UpdatedAt) != changed {
			t.Errorf("%s was updated at %s and before at %s, want a later update only for Developer and QA", name, role.UpdatedAt, before[name].UpdatedAt)
		}
	}

	repair = a.state.FailRows(t, "INSERT", "role_permissions")
	s.permit(t, s.owner, w, []matrixChange{{developer.ID, start.ID, []string{}, []string{"ALL"}}}, 200, "")
	repair()
	requireGrants(t, s.roles(t)["Developer"], append(all("folder.view"), grant("transition", "ALL", finish.target())))
	s.requireMatrix(t, w, "Developer: Ready to Test to Done ALL", "QA: Pending to Ready to Test ALL", "QA: Ready to Test to Done ALL")
}

func testRefusedGrantChanges(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "transition-refusing-grants"), a.newTeam(t, "transition-refusing-grants-elsewhere")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	_, neighboring := s.draw(t, s.delivery(t, "Neighbor"), "Pending", "Done")
	developer, foreign := s.role(t, "Developer"), other.role(t, "Developer")
	before, fine := s.roles(t), allow(developer, edge)
	for _, c := range []struct {
		name    string
		changes []matrixChange
		field   string
	}{
		{"nothing", []matrixChange{}, "changes"},
		{"too much", slices.Repeat([]matrixChange{fine}, 501), "changes"},
		{"one place twice", []matrixChange{fine, {strings.ToUpper(developer.ID), edge.ID, []string{}, []string{}}}, "changes"},
		{"an unknown role", []matrixChange{fine, {unknownID, edge.ID, []string{"ALL"}, []string{}}}, "changes.1.roleId"},
		{"a role of another workspace", []matrixChange{fine, allow(foreign, edge)}, "changes.1.roleId"},
		{"an edge of another workflow", []matrixChange{fine, allow(developer, neighboring)}, "changes.1.transitionId"},
		{"no ID of a role", []matrixChange{fine, {"developer", edge.ID, []string{"ALL"}, []string{}}}, "changes.1.roleId"},
		{"an unknown condition", []matrixChange{{developer.ID, edge.ID, []string{"SOMETIMES"}, []string{}}}, "changes.0.conditions"},
		{"a condition twice", []matrixChange{{developer.ID, edge.ID, []string{"ALL", "ALL"}, []string{}}}, "changes.0.conditions"},
		{"no expectation", []matrixChange{{developer.ID, edge.ID, []string{"ALL"}, nil}}, "changes.0.expectedConditions"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, b := s.permit(t, s.owner, w, c.changes, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.field)
		})
	}
	if after := s.roles(t); !reflect.DeepEqual(after, before) {
		t.Errorf("after the refusals the roles are %+v, want %+v", after, before)
	}
	t.Run("more grants than a role can have", func(t *testing.T) {
		for i := range 999 {
			a.state.AddGrant(t, developer.ID, "work_item.edit_field", "ALL", fmt.Sprintf("field-%d", i))
		}
		_, b := s.permit(t, s.owner, w, []matrixChange{{developer.ID, edge.ID, []string{"CREATED_BY_ME", "ASSIGNED_TO_ME"}, []string{}}}, 400, "VALIDATION_FAILED")
		requireFields(t, b, "changes.0.conditions")
		s.requireMatrix(t, w)
		s.permit(t, s.owner, w, []matrixChange{fine}, 200, "")
	})
}

func testErasedGrants(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "transition-erasing")
	w, start := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w, finish := s.draw(t, w, "Ready to Test", "Done")
	developer, qa, idle := s.role(t, "Developer", all("folder.view")...), s.role(t, "QA"), s.role(t, "Idle")
	s.permit(t, s.owner, w, []matrixChange{{developer.ID, start.ID, []string{"ALL", "ASSIGNED_TO_ME"}, []string{}}, allow(qa, start), allow(qa, finish)}, 200, "")
	held := s.roles(t)

	// Whoever draws edges may also erase them, without any right over the roles.
	_, designer := s.member(t, "transition-eraser", s.role(t, "Designer", all("workflow.manage")...))
	seen := a.audited(t)
	s.erase(t, designer, w, start.ID, 204, "")
	s.requireMatrix(t, w, "QA: Ready to Test to Done ALL")
	left := s.roles(t)
	requireGrants(t, left["Developer"], all("folder.view"))
	requireGrants(t, left["QA"], []roleGrant{grant("transition", "ALL", finish.target())})
	for _, name := range []string{"Developer", "QA"} {
		if !left[name].UpdatedAt.After(held[name].UpdatedAt) {
			t.Errorf("%s was updated at %s, want later than %s", name, left[name].UpdatedAt, held[name].UpdatedAt)
		}
	}
	s.requireRole(t, idle)
	taken := func(r workspaceRole, condition string, e transition) string {
		return `{"target": "` + e.target() + `", "role_id": "` + r.ID + `", "condition": "` + condition + `"}`
	}
	requireAudit(t, a, seen, "workflow_transition.delete", "success "+s.w.ID+` {"grants": [`+taken(developer, "ALL", start)+`, `+
		taken(developer, "ASSIGNED_TO_ME", start)+`, `+taken(qa, "ALL", start)+`], "workflow_id": "`+w.ID+`", "to_status_id": "`+start.ToStatusID+
		`", "transition_id": "`+start.ID+`", "from_status_id": "`+start.FromStatusID+`"}`)
	// An editor who still sees the grant cannot bring it back.
	s.edit(t, s.owner, held["Developer"], `"grants":`+jsonOf(held["Developer"].Grants), 409, "ROLE_CHANGED")
	_, b := s.permit(t, s.owner, w, []matrixChange{allow(developer, start)}, 400, "VALIDATION_FAILED")
	requireFields(t, b, "changes.0.transitionId")

	again, redrawn := s.draw(t, s.reread(t, w), "Pending", "Ready to Test")
	if redrawn.target() != start.target() || redrawn.ID == start.ID {
		t.Errorf("drawn again as %+v, want another edge between the statuses of %+v", redrawn, start)
	}
	s.requireMatrix(t, again, "QA: Ready to Test to Done ALL")

	// The grants of a workflow go with it.
	seen = a.audited(t)
	apiHTTP(t, a.base, "DELETE", s.path("workflows/"+w.ID), "", designer, 204, "")
	requireGrants(t, s.roles(t)["QA"], nil)
	requireAudit(t, a, seen, "workflow.delete",
		"success "+s.w.ID+` {"name": "Delivery", "grants": [`+taken(qa, "ALL", finish)+`], "workflow_id": "`+w.ID+`"}`)
}

func testGrantDelegation(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "transition-delegating")
	w, start := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w, finish := s.draw(t, w, "Ready to Test", "Done")
	developer, qa := s.role(t, "Developer"), s.role(t, "QA")
	leading := s.role(t, "Leading", all("workspace.manage_roles")...)
	_, lead := s.member(t, "transition-delegating-lead", leading)
	refuse := func(t *testing.T, token string, changes ...matrixChange) {
		t.Helper()
		before := s.roles(t)
		s.permit(t, token, w, changes, 403, "DELEGATION_EXCEEDED")
		if after := s.roles(t); !reflect.DeepEqual(after, before) {
			t.Errorf("after the refusal the roles are %+v, want %+v", after, before)
		}
	}
	t.Run("without the transition", func(t *testing.T) {
		seen := a.audited(t)
		refuse(t, lead, allow(developer, start))
		requireAudit(t, a, seen, "workflow_transition.grants_update",
			"failure DELEGATION_EXCEEDED "+s.w.ID+` {"changes": [{"after": ["ALL"], "before": [], "role_id": "`+developer.ID+`", "transition_id": "`+start.ID+`"}], "workflow_id": "`+w.ID+`"}`)
		refuse(t, lead, allow(leading, start))
		s.edit(t, lead, developer, `"grants":`+jsonOf([]roleGrant{grant("transition", "ALL", start.target())}), 403, "DELEGATION_EXCEEDED")
	})
	t.Run("with one transition", func(t *testing.T) {
		s.permit(t, s.owner, w, []matrixChange{allow(leading, start)}, 200, "")
		refuse(t, lead, allow(developer, start), allow(qa, finish))
		// What the request gives the lead does not count for the rest of it.
		refuse(t, lead, allow(leading, finish), allow(qa, finish))
		s.permit(t, lead, w, []matrixChange{allow(developer, start), {qa.ID, start.ID, []string{"ASSIGNED_TO_ME"}, []string{}}}, 200, "")
		s.requireMatrix(t, w, "Developer: Pending to Ready to Test ALL", "Leading: Pending to Ready to Test ALL", "QA: Pending to Ready to Test ASSIGNED_TO_ME")
	})
	t.Run("under a narrower condition", func(t *testing.T) {
		s.permit(t, s.owner, w, []matrixChange{{leading.ID, finish.ID, []string{"ASSIGNED_TO_ME"}, []string{}}}, 200, "")
		refuse(t, lead, allow(qa, finish))
		refuse(t, lead, matrixChange{qa.ID, finish.ID, []string{"CREATED_BY_ME"}, []string{}})
		s.permit(t, lead, w, []matrixChange{{qa.ID, finish.ID, []string{"ASSIGNED_TO_ME"}, []string{}}}, 200, "")
	})
	t.Run("taking away", func(t *testing.T) {
		s.permit(t, s.owner, w, []matrixChange{allow(developer, finish)}, 200, "")
		s.permit(t, lead, w, []matrixChange{{developer.ID, finish.ID, []string{}, []string{"ALL"}}}, 200, "")
		refuse(t, lead, allow(developer, finish))
	})
	t.Run("a role held in a project", func(t *testing.T) {
		p, _ := s.project(t, s.owner, "HELD", "", 201, "")
		local, open, own := s.role(t, "Local"), s.role(t, "Open"), s.role(t, "Own")
		id, _ := s.member(t, "transition-delegating-local")
		s.assign(t, p.ID, id, local)
		owner := s.roles(t)["Owner"]
		s.replace(t, s.owner, s.w.ID, s.w.OwnerID, []workspaceRole{owner, own}, []workspaceRole{owner}, 200, "")
		// Not even the owner gives there what they do not hold.
		refuse(t, s.owner, allow(local, start))
		refuse(t, s.owner, allow(open, start), allow(local, start))
		refuse(t, s.owner, allow(own, start), allow(local, start))
		local = s.roles(t)["Local"]
		s.edit(t, s.owner, local, `"grants":`+jsonOf([]roleGrant{grant("transition", "ALL", start.target())}), 403, "DELEGATION_EXCEEDED")
		// They can take it for themselves first.
		s.permit(t, s.owner, w, []matrixChange{allow(own, start)}, 200, "")
		s.permit(t, s.owner, w, []matrixChange{allow(local, start)}, 200, "")
		requireGrants(t, s.roles(t)["Local"], []roleGrant{grant("transition", "ALL", start.target())})
	})
}

func testGrantAuthority(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "transition-permitting"), a.newTeam(t, "transition-permitting-elsewhere")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	developer := s.role(t, "Developer")
	read := func(token string, workflowID string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "GET", s.path("workflows/"+workflowID+"/grants"), "", token, status, code)
	}
	nothing := []matrixChange{{developer.ID, edge.ID, []string{}, []string{}}}
	reversed := func(token string, status int, code string) {
		t.Helper()
		s.connect(t, token, w, edge.ToStatusID, edge.FromStatusID, status, code)
	}
	_, manager := s.member(t, "transition-permitting-manager", s.role(t, "Manager", all("workspace.manage_roles")...))
	_, designer := s.member(t, "transition-permitting-designer", s.role(t, "Designer", all("workflow.manage")...))
	// Reading roles and workflows is not enough for the matrix.
	_, reader := s.member(t, "transition-permitting-reader", s.role(t, "Reader", all("membership.invite", "membership.assign_roles", "project.create")...))
	_, guest := s.member(t, "transition-permitting-guest", s.roles(t)["Guest"])
	read(manager, w.ID, 200, "")
	s.permit(t, manager, w, nothing, 200, "")
	reversed(manager, 403, "AUTH_FORBIDDEN")
	s.erase(t, manager, w, edge.ID, 403, "AUTH_FORBIDDEN")
	read(designer, w.ID, 200, "")
	s.permit(t, designer, w, nothing, 403, "AUTH_FORBIDDEN")
	for token, refusal := range map[string]struct {
		status int
		code   string
	}{
		reader: {403, "AUTH_FORBIDDEN"}, guest: {403, "AUTH_FORBIDDEN"}, a.token: {403, "AUTH_FORBIDDEN"},
		other.owner: {404, "NOT_FOUND"}, "": {401, "AUTH_UNAUTHENTICATED"},
	} {
		read(token, w.ID, refusal.status, refusal.code)
		s.permit(t, token, w, nothing, refusal.status, refusal.code)
		reversed(token, refusal.status, refusal.code)
		s.erase(t, token, w, edge.ID, refusal.status, refusal.code)
	}
	foreign := other.delivery(t, "Foreign")
	read(s.owner, foreign.ID, 404, "NOT_FOUND")
	s.permit(t, s.owner, foreign, nothing, 404, "NOT_FOUND")
	s.requireWorkflow(t, w)
	reversed(designer, 200, "")
	s.erase(t, designer, w, edge.ID, 204, "")
}

// testGrantsAtList shows members their own grants for the workflow of a list, from the
// scope that decides there.
func testGrantsAtList(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "transition-listing")
	w, start := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w, _ = s.draw(t, w, "Ready to Test", "Done")
	p, _ := s.project(t, s.owner, "LISTED", selects(w.ID), 201, "")
	folder := s.folder(t, p, "Folder", "")
	outside, inside := s.list(t, p, "Outside", ""), s.list(t, p, "Inside", folder.ID)
	developer, viewer := s.role(t, "Developer", all("folder.view")...), s.role(t, "Viewer", all("folder.view")...)
	id, token := s.member(t, "transition-listing-developer", developer)
	require := func(token string, list node, want ...[]string) {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", s.path("lists/"+list.ID+"/workflow"), "", token, 200, "")
		got := decoded[struct {
			Workflow struct {
				Transitions []struct{ Conditions []string }
			}
		}](t, b).Workflow.Transitions
		for i, conditions := range want {
			if len(got) != len(want) || !reflect.DeepEqual(got[i].Conditions, conditions) {
				t.Fatalf("%s has %s, want the conditions %v", list.Name, b, want)
			}
		}
	}
	require(token, outside, []string{}, []string{})
	s.permit(t, s.owner, w, []matrixChange{{developer.ID, start.ID, []string{"CREATED_BY_ME", "ASSIGNED_TO_ME"}, []string{}}}, 200, "")
	require(token, outside, []string{"CREATED_BY_ME", "ASSIGNED_TO_ME"}, []string{})
	require(token, inside, []string{"CREATED_BY_ME", "ASSIGNED_TO_ME"}, []string{})
	s.requireEffective(t, token, outside, "project", &w)
	// The owner manages every role and holds no transition for that.
	require(s.owner, outside, []string{}, []string{})
	s.assign(t, folder.ID, id, viewer)
	require(token, inside, []string{}, []string{})
	require(token, outside, []string{"CREATED_BY_ME", "ASSIGNED_TO_ME"}, []string{})
}

func testGrantRaces(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "transition-racing")
	for _, c := range []struct {
		name  string
		first bool // whether the change of the matrix comes first
		want  [2]int
	}{{"the matrix first", true, [2]int{200, 409}}, {"the role first", false, [2]int{200, 409}}} {
		t.Run("a role edit, "+c.name, func(t *testing.T) {
			w, edge := s.draw(t, s.delivery(t, "Edited, "+c.name), "Pending", "Ready to Test")
			role := s.role(t, "Edited, "+c.name)
			requests := [2]sent{
				{"PUT", "workflows/" + w.ID + "/grants", `{"changes":` + jsonOf([]matrixChange{{role.ID, edge.ID, []string{"CREATED_BY_ME"}, []string{}}}) + `}`},
				{"PATCH", "roles/" + role.ID, editBody(role, `"grants":`+jsonOf([]roleGrant{grant("transition", "ALL", edge.target())}))},
			}
			condition := "CREATED_BY_ME"
			if !c.first {
				slices.Reverse(requests[:])
				condition = "ALL"
			}
			if got := s.race(t, requests); got != c.want {
				t.Errorf("answers = %v, want %v", got, c.want)
			}
			s.requireMatrix(t, w, role.Name+": Pending to Ready to Test "+condition)
		})
	}
	for _, c := range []struct {
		name  string
		first bool
		want  [2]int
	}{{"the matrix first", true, [2]int{200, 204}}, {"the deletion first", false, [2]int{204, 400}}} {
		t.Run("a deletion, "+c.name, func(t *testing.T) {
			w, edge := s.draw(t, s.delivery(t, "Deleted, "+c.name), "Pending", "Ready to Test")
			role := s.role(t, "Deleted, "+c.name)
			requests := [2]sent{
				{"PUT", "workflows/" + w.ID + "/grants", `{"changes":` + jsonOf([]matrixChange{allow(role, edge)}) + `}`},
				{"DELETE", "workflows/" + w.ID + "/transitions/" + edge.ID, ""},
			}
			if !c.first {
				slices.Reverse(requests[:])
			}
			if got := s.race(t, requests); got != c.want {
				t.Errorf("answers = %v, want %v", got, c.want)
			}
			// Either way nobody keeps a grant for the edge that is gone.
			requireGrants(t, s.roles(t)[role.Name], nil)
		})
	}
}

// testFailedGrantChanges lets the database fail a change after its first statements,
// which must not stay behind.
func testFailedGrantChanges(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "transition-failing")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	developer, qa := s.role(t, "Developer"), s.role(t, "QA")
	s.permit(t, s.owner, w, []matrixChange{allow(developer, edge)}, 200, "")
	before := s.roles(t)
	repair := a.state.FailRows(t, "DELETE", "workflow_transitions")
	s.erase(t, s.owner, w, edge.ID, 500, "INTERNAL_ERROR")
	repair()
	repair = a.state.FailRows(t, "INSERT", "role_permissions")
	s.permit(t, s.owner, w, []matrixChange{{developer.ID, edge.ID, []string{}, []string{"ALL"}}, allow(qa, edge)}, 500, "INTERNAL_ERROR")
	repair()
	if after := s.roles(t); !reflect.DeepEqual(after, before) {
		t.Errorf("after the failures the roles are %+v, want %+v", after, before)
	}
	s.requireWorkflow(t, w)
}

// testDrawnTransition stores an item in a status of a workflow and moves it with a
// grant from the matrix. It needs a server with the operations on fixture items.
func testDrawnTransition(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "transition-using")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w, _ = s.draw(t, w, "Ready to Test", "Pending")
	developer := s.role(t, "Developer", grant("view", "ALL", ""))
	_, token := s.member(t, "transition-using-developer", developer)
	item := a.state.InsertFixtureItem(t, s.w.ID, s.w.ID, s.w.OwnerID)
	pending, ready := edge.FromStatusID, edge.ToStatusID
	try := func(from, body string, status int, want string) {
		t.Helper()
		a.state.ResetFixtureItem(t, item, from)
		code := map[int]string{403: "AUTH_FORBIDDEN"}[status]
		apiHTTP(t, a.base, "PATCH", s.itemPath(item), body, token, status, code)
		if got := a.state.FixtureItem(t, item); got != want {
			t.Errorf("after %s the item is %q, want %q", body, got, want)
		}
	}
	advance := `{"status":"` + ready + `"}`
	try(pending, advance, 403, "Untouched 1 "+pending)
	s.permit(t, s.owner, w, []matrixChange{allow(developer, edge)}, 200, "")
	try(pending, advance, 200, "Untouched 1 "+ready)
	try(ready, `{"status":"`+pending+`"}`, 403, "Untouched 1 "+ready)
	try(pending, `{"status":"`+w.status(t, "Done")+`"}`, 403, "Untouched 1 "+pending)
	try(pending, `{"title":"Changed"}`, 403, "Untouched 1 "+pending)
	try(pending, `{"status":"`+ready+`","title":"Changed"}`, 403, "Untouched 1 "+pending)

	w, _ = s.alter(t, s.owner, "PATCH", "/statuses/"+ready, w, `"name":"Verifying"`, 200, "")
	try(pending, advance, 200, "Untouched 1 "+ready)
	s.erase(t, s.owner, w, edge.ID, 204, "")
	try(pending, advance, 403, "Untouched 1 "+pending)
	// The edge alone gives nothing back.
	s.draw(t, s.reread(t, w), "Pending", "Verifying")
	try(pending, advance, 403, "Untouched 1 "+pending)
}
