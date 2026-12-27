package migration_test

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// requirement is what a work item needs before a transition, as its reader sees it.
type requirement struct {
	ID, Kind, Key, Name string
	IsHidden            bool
}

// testTransitionRequirements sets what transitions require, and checks proposed ones,
// on a server of its own.
func testTransitionRequirements(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("editing", func(t *testing.T) { testRequirementEdits(t, a) })
	t.Run("refused requirements", func(t *testing.T) { testRefusedRequirements(t, a) })
	t.Run("the fields that teams define", func(t *testing.T) { testRequiredCustomFields(t, a) })
	t.Run("the policy", func(t *testing.T) { testChildrenPolicy(t, a) })
	t.Run("hidden fields in a workflow", func(t *testing.T) { testHiddenRequirements(t, a) })
	t.Run("missing values", func(t *testing.T) { testMissingValues(t, a) })
	t.Run("review links", func(t *testing.T) { testReviewLinks(t, a) })
	t.Run("unfinished children", func(t *testing.T) { testUnfinishedChildren(t, a) })
	t.Run("the grant", func(t *testing.T) { testCheckedGrants(t, a) })
	t.Run("a check at a list", func(t *testing.T) { testCheckAtList(t, a) })
	t.Run("hidden fields in a check", func(t *testing.T) { testHiddenChecks(t, a) })
	t.Run("refused checks", func(t *testing.T) { testRefusedChecks(t, a) })
}

// Requirements as a request names them.
const (
	needsQA       = `{"kind":"custom_field","key":"qa_engineer","name":"QA engineer"}`
	needsCriteria = `{"kind":"custom_field","key":"acceptance_criteria","name":"Acceptance criteria"}`
	needsPriority = `{"kind":"field","key":"priority"}`
	needsBlocking = `{"kind":"relationship","key":"blocks"}`
	needsReview   = `{"kind":"review_link"}`
	needsChildren = `{"kind":"children_finished"}`
)

// requirable adds the custom fields that needsQA and needsCriteria name.
func (s team) requirable(t *testing.T) {
	t.Helper()
	s.field(t, "qa_engineer", "QA engineer", "user", "")
	s.field(t, "acceptance_criteria", "Acceptance criteria", "long_text", "")
}

// demand asks for requirements as the only ones of the edge, as the owner of token.
func (s team) demand(t *testing.T, token string, w workflow, edge transition, requirements []string, status int, code string) (workflow, []byte) {
	t.Helper()
	return s.alter(t, token, "PUT", "/transitions/"+edge.ID+"/requirements", w, `"requirements":[`+strings.Join(requirements, ",")+`]`, status, code)
}

// require sets the requirements of the edge as the owner.
func (s team) require(t *testing.T, w workflow, edge transition, requirements ...string) workflow {
	t.Helper()
	changed, _ := s.demand(t, s.owner, w, edge, requirements, 200, "")
	return changed
}

// withoutIDs returns requirements without their IDs, which have to be there.
func withoutIDs(t *testing.T, requirements []requirement) []requirement {
	t.Helper()
	bare, seen := []requirement{}, map[string]bool{"": true}
	for _, r := range requirements {
		if seen[r.ID] {
			t.Errorf("the ID %q of %+v is empty or that of another requirement", r.ID, r)
		}
		seen[r.ID], r.ID = true, ""
		bare = append(bare, r)
	}
	return bare
}

func testRequirementEdits(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "requirement-editing")
	s.requirable(t)
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w, other := s.draw(t, w, "Ready to Test", "Done")
	p, _ := s.project(t, s.owner, "REQUIRE", selects(w.ID), 201, "")
	list, seen := s.list(t, p, "List", ""), a.audited(t)
	shouted := edge
	shouted.ID = strings.ToUpper(edge.ID)
	changed := s.require(t, w, shouted, needsQA, needsPriority, needsBlocking, needsReview, needsChildren)
	want := []requirement{{Kind: "custom_field", Key: "qa_engineer", Name: "QA engineer"}, {Kind: "field", Key: "priority"},
		{Kind: "relationship", Key: "blocks"}, {Kind: "review_link"}, {Kind: "children_finished"}}
	if got := withoutIDs(t, changed.Transitions[0].Requirements); !reflect.DeepEqual(got, want) {
		t.Errorf("the edge requires %+v, want %+v", got, want)
	}
	if !changed.UpdatedAt.After(w.UpdatedAt) || !reflect.DeepEqual(changed.Transitions[1], other) {
		t.Errorf("the workflow is %+v, want a later update than %s and the other edge as before", changed, w.UpdatedAt)
	}
	s.requireWorkflow(t, changed)
	s.requireEffective(t, s.owner, list, "project", &changed)

	// Another change leaves them alone.
	renamed, _ := s.alter(t, s.owner, "PATCH", "/statuses/"+edge.ToStatusID, changed, `"name":"Verifying"`, 200, "")
	if !reflect.DeepEqual(renamed.Transitions, changed.Transitions) {
		t.Errorf("the edges are %+v, want %+v", renamed.Transitions, changed.Transitions)
	}
	s.demand(t, s.owner, changed, edge, []string{needsReview}, 409, "WORKFLOW_CHANGED")
	s.requireWorkflow(t, renamed)
	replaced := s.require(t, renamed, edge, needsReview)
	if got := withoutIDs(t, replaced.Transitions[0].Requirements); !reflect.DeepEqual(got, []requirement{{Kind: "review_link"}}) {
		t.Errorf("the edge requires %+v, want a review link alone", got)
	}
	s.requireWorkflow(t, s.require(t, replaced, edge))
	if left := s.reread(t, w).Transitions[0].Requirements; left == nil || len(left) != 0 {
		t.Errorf("the edge requires %+v, want an empty list", left)
	}
	ids := `"workflow_id": "` + w.ID + `", "requirements": `
	last := `, "transition_id": "` + edge.ID + `"}`
	requireAudit(t, a, seen, "workflow_transition.requirements_update",
		"success "+s.w.ID+` {`+ids+`["custom_field qa_engineer", "field priority", "relationship blocks", "review_link", "children_finished"]`+last,
		"failure WORKFLOW_CHANGED "+s.w.ID+` {`+ids+`["review_link"]`+last,
		"success "+s.w.ID+` {`+ids+`["review_link"]`+last,
		"success "+s.w.ID+` {`+ids+`[]`+last)
}

func testRefusedRequirements(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "requirement-refusing"), a.newTeam(t, "requirement-refusing-elsewhere")
	s.requirable(t)
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	_, neighboring := s.draw(t, s.delivery(t, "Neighbor"), "Pending", "Done")
	w = s.require(t, w, edge, needsReview)
	many := make([]string, 51)
	for i := range many {
		key := "field_" + strconv.Itoa(i)
		many[i] = `{"kind":"custom_field","key":"` + key + `"}`
		if i < 50 {
			s.field(t, key, "Field", "text", "")
		}
	}
	for _, c := range []struct {
		name, requirement, field string
	}{
		{"an unknown kind", `{"kind":"approval"}`, "requirements"},
		{"an unknown field", `{"kind":"field","key":"estimate"}`, "requirements.1.key"},
		{"no field", `{"kind":"field"}`, "requirements.1.key"},
		{"a name for a standard field", `{"kind":"field","key":"type","name":"Type"}`, "requirements.1.name"},
		{"no key", `{"kind":"custom_field","name":"QA engineer"}`, "requirements.1.key"},
		{"a key with a space", `{"kind":"custom_field","key":"qa engineer","name":"QA engineer"}`, "requirements.1.key"},
		{"a long name", `{"kind":"custom_field","key":"qa_engineer","name":"` + strings.Repeat("ä", 101) + `"}`, "requirements.1.name"},
		{"an unknown relationship", `{"kind":"relationship","key":"likes"}`, "requirements.1.key"},
		{"a key for the children", `{"kind":"children_finished","key":"all"}`, "requirements.1.key"},
		{"one twice", needsPriority, "requirements"},
		{"an unknown member", `{"kind":"review_link","url":"https://example.test"}`, "requirements.1.url"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, b := s.demand(t, s.owner, w, edge, []string{needsPriority, c.requirement}, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.field)
		})
	}
	_, b := s.demand(t, s.owner, w, edge, many, 400, "VALIDATION_FAILED")
	requireFields(t, b, "requirements")
	// What is too long for a requirement does not reach the audit trail either.
	seen := a.audited(t)
	_, b = s.demand(t, s.owner, w, edge, []string{`{"kind":"custom_field","key":"` + strings.Repeat("k", 65) + `","name":"` + strings.Repeat("n", 101) + `"}`}, 400, "VALIDATION_FAILED")
	requireFields(t, b, "requirements.0.key", "requirements.0.name")
	requireAudit(t, a, seen, "workflow_transition.requirements_update")
	// Leaving them out must not remove those that are there.
	_, b = s.alter(t, s.owner, "PUT", "/transitions/"+edge.ID+"/requirements", w, "", 400, "VALIDATION_FAILED")
	requireFields(t, b, "requirements")

	_, designer := s.member(t, "requirement-refusing-designer", s.role(t, "Designer", all("workflow.manage")...))
	_, manager := s.member(t, "requirement-refusing-manager", s.role(t, "Manager", all("workspace.manage_roles", "project.create")...))
	s.demand(t, s.owner, w, neighboring, nil, 404, "NOT_FOUND")
	s.demand(t, s.owner, w, transition{ID: "edge"}, nil, 400, "BAD_REQUEST")
	s.demand(t, manager, w, edge, nil, 403, "AUTH_FORBIDDEN")
	s.demand(t, other.owner, w, edge, nil, 404, "NOT_FOUND")
	s.demand(t, "", w, edge, nil, 401, "AUTH_UNAUTHENTICATED")
	s.requireWorkflow(t, w)
	s.demand(t, designer, w, edge, many[:50], 200, "")
}

// testRequiredCustomFields requires fields of the workspace, which it then needs.
func testRequiredCustomFields(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "requirement-defining"), a.newTeam(t, "requirement-defining-elsewhere")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	field := s.field(t, "environment", "Environment", "text", "")
	other.field(t, "foreign", "Foreign", "text", "")
	for _, key := range []string{"foreign", "invented"} {
		_, b := s.demand(t, s.owner, w, edge, []string{needsReview, `{"kind":"custom_field","key":"` + key + `","name":"Invented"}`}, 400, "VALIDATION_FAILED")
		requireFields(t, b, "requirements.1.key")
	}
	s.requireWorkflow(t, w)
	requireNames := func(want ...requirement) {
		t.Helper()
		if got := withoutIDs(t, s.reread(t, w).Transitions[0].Requirements); !reflect.DeepEqual(got, want) {
			t.Errorf("the edge requires %+v, want %+v", got, want)
		}
	}
	// The name is that of the field, whatever the request calls it.
	for _, name := range []string{"", `,"name":"Somewhere"`} {
		w = s.require(t, w, edge, `{"kind":"custom_field","key":"environment"`+name+`}`)
		requireNames(requirement{Kind: "custom_field", Key: "environment", Name: "Environment"})
	}
	s.undefine(t, s.owner, field.ID, 409, "CUSTOM_FIELD_IN_USE")
	s.requireCustomFields(t, field)
	w = s.require(t, w, edge)
	s.undefine(t, s.owner, field.ID, 204, "")

	// What was stored before a requirement had to name a field stays, but gets no
	// company of its kind.
	s.state.RequireField(t, edge.ID, "qa-engineer", "QA engineer")
	legacy := requirement{Kind: "custom_field", Key: "qa-engineer", Name: "QA engineer"}
	requireNames(legacy)
	w = s.require(t, w, edge, needsReview, `{"kind":"custom_field","key":"qa-engineer","name":"Somebody"}`)
	requireNames(requirement{Kind: "review_link"}, legacy)
	_, b := s.demand(t, s.owner, w, edge, []string{`{"kind":"custom_field","key":"qa_engineer","name":"QA engineer"}`}, 400, "VALIDATION_FAILED")
	requireFields(t, b, "requirements.0.key")
	w = s.require(t, w, edge)
	_, b = s.demand(t, s.owner, w, edge, []string{`{"kind":"custom_field","key":"qa-engineer","name":"QA engineer"}`}, 400, "VALIDATION_FAILED")
	requireFields(t, b, "requirements.0.key")
}

func testChildrenPolicy(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "policy-editing")
	w, seen := s.delivery(t, "Delivery"), a.audited(t)
	if w.ChildrenPolicy != "warn" {
		t.Errorf("created with the policy %q, want warn", w.ChildrenPolicy)
	}
	for _, policy := range []string{"block", "allow", "warn"} {
		w, _ = s.alter(t, s.owner, "PATCH", "", w, `"childrenPolicy":"`+policy+`"`, 200, "")
		if w.ChildrenPolicy != policy {
			t.Errorf("changed to the policy %q, want %s", w.ChildrenPolicy, policy)
		}
		s.requireWorkflow(t, w)
	}
	w, _ = s.alter(t, s.owner, "PATCH", "", w, `"childrenPolicy":"block"`, 200, "")
	w, _ = s.alter(t, s.owner, "PATCH", "", w, `"description":"Ours"`, 200, "")
	if w.ChildrenPolicy != "block" {
		t.Errorf("after another change the policy is %q, want block", w.ChildrenPolicy)
	}
	_, b := s.alter(t, s.owner, "PATCH", "", w, `"childrenPolicy":"ignore"`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "childrenPolicy")
	s.requireWorkflow(t, w)
	success := func(rest string) string {
		return "success " + s.w.ID + ` {"workflow_id": "` + w.ID + `", ` + rest + `}`
	}
	requireAudit(t, a, seen, "workflow.update", success(`"children_policy": "block"`), success(`"children_policy": "allow"`),
		success(`"children_policy": "warn"`), success(`"children_policy": "block"`), success(`"description_changed": true`))
}

// storeGrants gives a role grants that no operation gives before the product has
// work items.
func (s team) storeGrants(t *testing.T, r workspaceRole, grants ...roleGrant) {
	t.Helper()
	for _, g := range grants {
		s.state.AddGrant(t, r.ID, g.Permission, g.Condition, g.Target)
	}
}

// testHiddenRequirements lets members read a workflow who may not view all of the
// fields that it requires.
func testHiddenRequirements(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "requirement-hiding")
	s.requirable(t)
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w = s.require(t, w, edge, needsQA, needsPriority, needsReview, needsBlocking, needsChildren)
	p, _ := s.project(t, s.owner, "HIDING", selects(w.ID), 201, "")
	list := s.list(t, p, "List", "")
	reader := s.role(t, "Reader", all("folder.view", "project.create")...)
	s.storeGrants(t, reader, grant("view_field", "ALL", "priority"), grant("view_field", "CREATED_BY_ME", "qa_engineer"))
	id, token := s.member(t, "requirement-hiding-reader", reader)
	designer := s.role(t, "Designer", all("folder.view", "workflow.manage")...)
	_, designing := s.member(t, "requirement-hiding-designer", designer)
	hidden := requirement{Kind: "field", IsHidden: true}
	partly := []requirement{hidden, {Kind: "field", Key: "priority"}, hidden, {Kind: "relationship", Key: "blocks"}, {Kind: "children_finished"}}
	entirely := []requirement{hidden, hidden, hidden, {Kind: "relationship", Key: "blocks"}, {Kind: "children_finished"}}
	fully := []requirement{{Kind: "custom_field", Key: "qa_engineer", Name: "QA engineer"}, {Kind: "field", Key: "priority"},
		{Kind: "review_link"}, {Kind: "relationship", Key: "blocks"}, {Kind: "children_finished"}}
	read := func(token, path string, want []requirement) {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", s.path(path), "", token, 200, "")
		var got workflow
		switch {
		case strings.HasPrefix(path, "lists/"):
			got = *decoded[listWorkflow](t, b).Workflow
		case path == "workflows":
			got = decoded[pageOf[workflow]](t, b).Items[0]
		default:
			got = decoded[workflow](t, b)
		}
		if shown := withoutIDs(t, got.Transitions[0].Requirements); !reflect.DeepEqual(shown, want) {
			t.Errorf("%s shows %+v, want %+v", path, shown, want)
		}
		if want[0].IsHidden && (strings.Contains(string(b), "qa_engineer") || strings.Contains(string(b), "QA engineer") || strings.Contains(string(b), "review_link")) {
			t.Errorf("%s discloses a hidden field: %s", path, b)
		}
	}
	for _, path := range []string{"workflows", "workflows/" + w.ID, "lists/" + list.ID + "/workflow"} {
		read(token, path, partly)
		// Whoever sets the requirements sees them, whatever else they may view.
		read(designing, path, fully)
		read(s.owner, path, fully)
	}
	// At a list the nearest assignment decides.
	s.assign(t, p.ID, id, s.role(t, "Visitor", all("folder.view")...))
	read(token, "lists/"+list.ID+"/workflow", entirely)
	read(token, "workflows/"+w.ID, partly)
}
