package migration_test

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

// transitionCheck is the judgment about a proposed transition.
type transitionCheck struct {
	Outcome                  string
	HasTransition, IsGranted bool
	Requirements             []struct {
		requirement
		IsMet bool
	}
	ChildrenPolicy     string
	UnfinishedChildren []string
}

// String describes c in one line. A requirement starts with + when it is met.
func (c transitionCheck) String() string {
	parts := []string{c.Outcome}
	if !c.HasTransition {
		parts = append(parts, "no edge")
	}
	if !c.IsGranted {
		parts = append(parts, "no grant")
	}
	for _, r := range c.Requirements {
		part := "-"
		if r.IsMet {
			part = "+"
		}
		part += strings.TrimSpace(r.Kind + " " + r.Key + " " + r.Name)
		if r.IsHidden {
			part += " hidden"
		}
		parts = append(parts, part)
	}
	if c.ChildrenPolicy != "" {
		parts = append(parts, "policy "+c.ChildrenPolicy)
	}
	if len(c.UnfinishedChildren) > 0 {
		parts = append(parts, "unfinished "+strings.Join(c.UnfinishedChildren, " and "))
	}
	return strings.Join(parts, "; ")
}

// examine asks for a check between two statuses, named by their IDs, as the owner of
// token. members are further ones of the request, and item is the whole work item.
func (s team) examine(t *testing.T, token string, w workflow, fromID, toID, members, item string, status int, code string) []byte {
	t.Helper()
	body := `{"fromStatusId":"` + fromID + `","toStatusId":"` + toID + `",`
	if members != "" {
		body += members + ","
	}
	b, _ := apiHTTP(t, s.base, "POST", s.path("workflows/"+w.ID+"/transition-checks"), body+`"item":`+item+`}`, token, status, code)
	return b
}

// requireCheck requires what transitionCheck.String writes for the check between the
// statuses with these names.
func (s team) requireCheck(t *testing.T, token string, w workflow, from, to, members, item, want string) []byte {
	t.Helper()
	b := s.examine(t, token, w, w.status(t, from), w.status(t, to), members, item, 200, "")
	c := decoded[transitionCheck](t, b)
	if c.String() != want || c.Requirements == nil || c.UnfinishedChildren == nil {
		t.Errorf("%s to %s with %s %s is %q, want %q: %s", from, to, members, item, c, want, b)
	}
	return b
}

// mover adds a member who reads workflows, views every field and holds these edges
// everywhere.
func (s team) mover(t *testing.T, name string, w workflow, edges ...transition) (r workspaceRole, token string) {
	t.Helper()
	r = s.role(t, name, all("project.create")...)
	s.storeGrants(t, r, grant("view_field", "ALL", ""))
	var changes []matrixChange
	for _, e := range edges {
		changes = append(changes, allow(r, e))
	}
	if len(changes) > 0 {
		s.permit(t, s.owner, w, changes, 200, "")
	}
	_, token = s.member(t, name, r)
	return r, token
}

func testMissingValues(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "check-missing")
	s.requirable(t)
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w = s.require(t, w, edge, needsQA, needsCriteria, `{"kind":"field","key":"description"}`, needsBlocking, needsReview)
	_, token := s.mover(t, "check-missing-developer", w, edge)
	before, seen := s.roles(t), a.audited(t)
	check := func(item, want string) {
		t.Helper()
		s.requireCheck(t, token, w, "Pending", "Ready to Test", "", item, want)
	}
	const nothing = "refused; -custom_field qa_engineer QA engineer; -custom_field acceptance_criteria Acceptance criteria; -field description; -relationship blocks; -review_link"
	check(`{}`, nothing)
	// Neither blanks nor values in another place count.
	check(`{"fields":{"description":" \n\t"},"customFields":{"qa_engineer":"","acceptance_criteria":"  ","description":"Here"},"relationships":["blocked_by"],"reviewLink":""}`, nothing)
	check(`{"customFields":{"qa_engineer":"Ada"},"relationships":["blocks","blocked_by"]}`,
		"refused; +custom_field qa_engineer QA engineer; -custom_field acceptance_criteria Acceptance criteria; -field description; +relationship blocks; -review_link")
	check(`{"fields":{"description":"Why"},"customFields":{"qa_engineer":"Ada","acceptance_criteria":"It works"},"relationships":["blocks"]}`,
		"refused; +custom_field qa_engineer QA engineer; +custom_field acceptance_criteria Acceptance criteria; +field description; +relationship blocks; -review_link")
	check(`{"fields":{"description":"Why"},"customFields":{"qa_engineer":"Ada","acceptance_criteria":"It works"},"relationships":["blocks"],"reviewLink":"https://example.test/pull/1"}`,
		"allowed; +custom_field qa_engineer QA engineer; +custom_field acceptance_criteria Acceptance criteria; +field description; +relationship blocks; +review_link")

	// A check leaves nothing behind.
	s.requireWorkflow(t, w)
	if after := s.roles(t); !reflect.DeepEqual(after, before) {
		t.Errorf("after the checks the roles are %+v, want %+v", after, before)
	}
	if n := a.audited(t); n != seen {
		t.Errorf("the checks left %d audit events, want none", n-seen)
	}
}

func testReviewLinks(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "check-linking")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w = s.require(t, w, edge, needsReview)
	_, token := s.mover(t, "check-linking-developer", w, edge)
	var visits atomic.Int64
	host := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { visits.Add(1) }))
	t.Cleanup(host.Close)
	for _, c := range []struct{ link, want string }{
		{host.URL + "/pull/1", "allowed; +review_link"},
		{"HTTPS://example.test", "allowed; +review_link"},
		{"example.test/pull/1", "refused; -review_link"},
		{"/pull/1", "refused; -review_link"},
		{"//example.test/pull/1", "refused; -review_link"},
		{"https:///pull/1", "refused; -review_link"},
		{"https://:443/pull/1", "refused; -review_link"},
		{"https:example.test", "refused; -review_link"},
		{"ftp://example.test/pull/1", "refused; -review_link"},
		{"javascript:alert(1)", "refused; -review_link"},
		{"see the chat", "refused; -review_link"},
	} {
		s.requireCheck(t, token, w, "Pending", "Ready to Test", "", `{"reviewLink":"`+c.link+`"}`, c.want)
	}
	if n := visits.Load(); n != 0 {
		t.Errorf("the host of the link received %d requests, want none", n)
	}
}

// release creates a workflow with two completed statuses, Done and Released, and the
// cancelled one Dropped.
func (s team) release(t *testing.T, name string) workflow {
	t.Helper()
	w, categories := s.delivery(t, name), s.categories(t)
	for _, status := range []string{newStatus("Released", "#30a46c", categories[3].ID), newStatus("Dropped", "#e5484d", categories[4].ID)} {
		w, _ = s.alter(t, s.owner, "POST", "/statuses", w, strings.Trim(status, "{}"), 200, "")
	}
	return w
}

// with writes a work item that has a sub-item in each of the statuses with these
// names, titled like them.
func (w workflow) with(t *testing.T, statuses ...string) string {
	t.Helper()
	children := make([]string, len(statuses))
	for i, name := range statuses {
		children[i] = `{"title":"` + name + `","statusId":"` + w.status(t, name) + `"}`
	}
	return `{"children":[` + strings.Join(children, ",") + `]}`
}

func testUnfinishedChildren(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "check-parents")
	w, finish := s.draw(t, s.release(t, "Delivery"), "Ready to Test", "Done")
	w, publish := s.draw(t, w, "Done", "Released")
	w, start := s.draw(t, w, "Pending", "Ready to Test")
	w, drop := s.draw(t, w, "Ready to Test", "Dropped")
	_, token := s.mover(t, "check-parents-lead", w, finish, publish, start, drop)
	some, finished := w.with(t, "Pending", "Done", "Ready to Test", "Dropped"), w.with(t, "Done", "Dropped", "Released")
	const confirmed, unconfirmed = `"confirmed":true`, `"confirmed":false`
	check := func(from, to, members, item, want string) {
		t.Helper()
		s.requireCheck(t, token, w, from, to, members, item, want)
	}
	follow := func(policy string) {
		t.Helper()
		w, _ = s.alter(t, s.owner, "PATCH", "", w, `"childrenPolicy":"`+policy+`"`, 200, "")
	}
	const left = "unfinished Pending and Ready to Test"

	// A new workflow warns.
	check("Ready to Test", "Done", "", some, "confirmation_required; policy warn; "+left)
	check("Ready to Test", "Done", unconfirmed, some, "confirmation_required; policy warn; "+left)
	check("Ready to Test", "Done", confirmed, some, "allowed; policy warn; "+left)
	check("Ready to Test", "Done", "", finished, "allowed; policy warn")
	check("Ready to Test", "Done", "", `{}`, "allowed; policy warn")
	follow("allow")
	check("Ready to Test", "Done", "", some, "allowed; policy allow; "+left)
	follow("block")
	check("Ready to Test", "Done", "", some, "refused; policy block; "+left)
	check("Ready to Test", "Done", confirmed, some, "refused; policy block; "+left)
	check("Ready to Test", "Done", "", finished, "allowed; policy block")
	// The policy is only about completing the parent.
	check("Pending", "Ready to Test", "", some, "allowed")
	check("Ready to Test", "Dropped", "", some, "allowed")
	check("Done", "Released", "", some, "allowed")

	// A requirement counts whatever the policy says and whatever was confirmed.
	w = s.require(t, w, finish, needsChildren)
	w = s.require(t, w, publish, needsChildren)
	for _, policy := range []string{"warn", "allow"} {
		follow(policy)
		for _, members := range []string{"", confirmed} {
			check("Ready to Test", "Done", members, some, "refused; -children_finished; policy "+policy+"; "+left)
		}
		check("Ready to Test", "Done", "", finished, "allowed; +children_finished; policy "+policy)
	}
	check("Done", "Released", confirmed, some, "refused; -children_finished; "+left)
	check("Done", "Released", "", finished, "allowed; +children_finished")

	// Something missing is no matter for a confirmation.
	w = s.require(t, w, finish, needsPriority)
	follow("warn")
	check("Ready to Test", "Done", "", some, "refused; -field priority; policy warn; "+left)
}

func testCheckedGrants(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "check-granting")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w, back := s.draw(t, w, "Ready to Test", "Pending")
	w = s.require(t, w, edge, needsPriority)
	w = s.require(t, w, back, needsPriority)
	const complete = `{"fields":{"priority":"High"}}`
	_, token := s.mover(t, "check-granting-developer", w, edge)
	s.requireCheck(t, token, w, "Pending", "Ready to Test", "", complete, "allowed; +field priority")
	s.requireCheck(t, token, w, "Ready to Test", "Pending", "", complete, "refused; no grant; +field priority")
	s.requireCheck(t, token, w, "Pending", "Done", "", complete, "refused; no edge; no grant; policy warn")
	// Managing roles and workflows is no permission to move work.
	s.requireCheck(t, s.owner, w, "Pending", "Ready to Test", "", complete, "refused; no grant; +field priority")

	narrow, own := s.mover(t, "check-granting-narrow", w)
	s.permit(t, s.owner, w, []matrixChange{{narrow.ID, edge.ID, []string{"CREATED_BY_ME"}, []string{}}, {narrow.ID, back.ID, []string{"ASSIGNED_TO_ME"}, []string{}}}, 200, "")
	for _, c := range []struct{ from, to, members, want string }{
		{"Pending", "Ready to Test", ``, "refused; no grant; +field priority"},
		{"Pending", "Ready to Test", `,"isAssignedToMe":true`, "refused; no grant; +field priority"},
		{"Pending", "Ready to Test", `,"isCreatedByMe":true,"isAssignedToMe":false`, "allowed; +field priority"},
		{"Ready to Test", "Pending", `,"isCreatedByMe":true`, "refused; no grant; +field priority"},
		{"Ready to Test", "Pending", `,"isAssignedToMe":true`, "allowed; +field priority"},
	} {
		s.requireCheck(t, own, w, c.from, c.to, "", `{"fields":{"priority":"High"}`+c.members+`}`, c.want)
	}
}

func testCheckAtList(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "check-listing"), a.newTeam(t, "check-listing-elsewhere")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	special := s.delivery(t, "Special")
	p, _ := s.project(t, s.owner, "CHECKED", selects(w.ID), 201, "")
	bare, _ := s.project(t, s.owner, "BARE", "", 201, "")
	folder := s.folder(t, p, "Folder", "")
	outside, inside, none := s.list(t, p, "Outside", ""), s.list(t, p, "Inside", folder.ID), s.list(t, bare, "None", "")
	overriding, _ := s.change(t, s.owner, s.list(t, p, "Overriding", ""), selects(special.ID), 200, "")
	developer, viewer := s.role(t, "Developer", all("folder.view")...), s.role(t, "Viewer", all("folder.view")...)
	s.permit(t, s.owner, w, []matrixChange{allow(developer, edge)}, 200, "")
	id, token := s.member(t, "check-listing-developer", developer)
	s.assign(t, folder.ID, id, viewer)
	at := func(list node) string { return `"listId":"` + list.ID + `"` }
	refuse := func(token string, w workflow, members string, status int, code string) []byte {
		t.Helper()
		return s.examine(t, token, w, w.status(t, "Pending"), w.status(t, "Ready to Test"), members, `{}`, status, code)
	}

	// The nearest assignment decides, and seeing the list is enough to ask.
	s.requireCheck(t, token, w, "Pending", "Ready to Test", at(outside), `{}`, "allowed")
	s.requireCheck(t, token, w, "Pending", "Ready to Test", `"listId":"`+strings.ToUpper(inside.ID)+`"`, `{}`, "refused; no grant")
	refuse(token, w, "", 403, "AUTH_FORBIDDEN")
	// Whoever asks for the whole workspace needs the grant there.
	_, lead := s.member(t, "check-listing-lead", s.role(t, "Lead", all("project.create")...))
	s.requireCheck(t, lead, w, "Pending", "Ready to Test", "", `{}`, "refused; no grant")

	for _, list := range []node{overriding, none} {
		requireFields(t, refuse(token, w, at(list), 400, "VALIDATION_FAILED"), "listId")
	}
	requireFields(t, refuse(token, special, at(outside), 400, "VALIDATION_FAILED"), "listId")
	s.requireCheck(t, s.owner, special, "Pending", "Ready to Test", at(overriding), `{}`, "refused; no edge; no grant")
	// A list that somebody does not see does not exist for them, whatever they may read.
	refuse(lead, w, at(outside), 404, "NOT_FOUND")
	refuse(s.owner, w, `"listId":"`+unknownID+`"`, 404, "NOT_FOUND")
	refuse(other.owner, w, at(outside), 404, "NOT_FOUND")
	refuse(other.owner, w, "", 404, "NOT_FOUND")
	refuse(a.token, w, "", 403, "AUTH_FORBIDDEN")
	refuse("", w, "", 401, "AUTH_UNAUTHENTICATED")
	foreign := other.delivery(t, "Foreign")
	refuse(s.owner, foreign, "", 404, "NOT_FOUND")
}

func testHiddenChecks(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "check-hiding")
	s.requirable(t)
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w = s.require(t, w, edge, needsQA, needsPriority, needsReview, needsBlocking)
	reader := s.role(t, "Reader", all("project.create")...)
	s.storeGrants(t, reader, grant("view_field", "ALL", "priority"), grant("view_field", "CREATED_BY_ME", "qa_engineer"))
	s.permit(t, s.owner, w, []matrixChange{allow(reader, edge)}, 200, "")
	_, token := s.member(t, "check-hiding-reader", reader)
	b := s.requireCheck(t, token, w, "Pending", "Ready to Test", "", `{}`, "refused; -field hidden; -field priority; -field hidden; -relationship blocks")
	for _, secret := range []string{"qa_engineer", "QA engineer", "review_link", "custom_field"} {
		if strings.Contains(string(b), secret) {
			t.Errorf("the check discloses %q: %s", secret, b)
		}
	}
	// On their own item they may view the field.
	s.requireCheck(t, token, w, "Pending", "Ready to Test", "", `{"isCreatedByMe":true}`,
		"refused; -custom_field qa_engineer QA engineer; -field priority; -field hidden; -relationship blocks")
	// A guessed key or a link changes nothing, so the answer does not tell what is required.
	for _, guess := range []string{``, `,"customFields":{"qa_engineer":"Ada"}`, `,"customFields":{"qa_engineer":"Ada"},"reviewLink":"https://example.test"`} {
		s.requireCheck(t, token, w, "Pending", "Ready to Test", "", `{"fields":{"priority":"High"},"relationships":["blocks"]`+guess+`}`,
			"refused; -field hidden; +field priority; -field hidden; +relationship blocks")
	}
	// It counts where they may view the field.
	s.requireCheck(t, token, w, "Pending", "Ready to Test", "", `{"isCreatedByMe":true,"customFields":{"qa_engineer":"Ada"}}`,
		"refused; +custom_field qa_engineer QA engineer; -field priority; -field hidden; -relationship blocks")
	_, designer := s.member(t, "check-hiding-designer", s.role(t, "Designer", all("workflow.manage")...))
	s.requireCheck(t, designer, w, "Pending", "Ready to Test", "", `{}`,
		"refused; no grant; -custom_field qa_engineer QA engineer; -field priority; -review_link; -relationship blocks")
}

func testRefusedChecks(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "check-refusing")
	w, neighbor := s.delivery(t, "Delivery"), s.delivery(t, "Neighbor")
	pending, ready, foreign := w.status(t, "Pending"), w.status(t, "Ready to Test"), neighbor.status(t, "Done")
	child := func(statusID string) string { return `{"title":"Child","statusId":"` + statusID + `"}` }
	for _, c := range []struct {
		name, from, to, members, item string
		fields                        []string
	}{
		{"statuses of another workflow", foreign, unknownID, "", `{}`, []string{"fromStatusId", "toStatusId"}},
		{"one status twice", pending, strings.ToUpper(pending), "", `{}`, []string{"toStatusId"}},
		{"no IDs", "pending", "ready", `"listId":"list"`, `{}`, []string{"fromStatusId", "listId", "toStatusId"}},
		{"a child in another workflow", pending, ready, "", `{"children":[` + child(pending) + `,` + child(foreign) + `]}`, []string{"item.children.1.statusId"}},
		{"a child without a title", pending, ready, "", `{"children":[{"statusId":"` + pending + `"}]}`, []string{"item.children.0.title"}},
		{"too many children", pending, ready, "", `{"children":[` + strings.TrimSuffix(strings.Repeat(child(pending)+",", 501), ",") + `]}`, []string{"item.children"}},
		{"an unknown field", pending, ready, "", `{"fields":{"estimate":"5"}}`, []string{"item.fields"}},
		{"a custom field with a space", pending, ready, "", `{"customFields":{"qa engineer":"Ada"}}`, []string{"item.customFields"}},
		{"an unknown relationship", pending, ready, "", `{"relationships":["likes"]}`, []string{"item.relationships"}},
		{"an unknown member", pending, ready, "", `{"estimate":5}`, []string{"item.estimate"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			requireFields(t, s.examine(t, s.owner, w, c.from, c.to, c.members, c.item, 400, "VALIDATION_FAILED"), c.fields...)
		})
	}
	b, _ := apiHTTP(t, a.base, "POST", s.path("workflows/"+w.ID+"/transition-checks"), `{}`, s.owner, 400, "VALIDATION_FAILED")
	requireFields(t, b, "fromStatusId", "item", "toStatusId")
	s.examine(t, s.owner, w, pending, ready, "", `{"fields":{"priority":5}}`, 400, "BAD_REQUEST")
	s.examine(t, s.owner, workflow{ID: "delivery"}, pending, ready, "", `{}`, 400, "BAD_REQUEST")
	s.examine(t, s.owner, workflow{ID: unknownID}, pending, ready, "", `{}`, 404, "NOT_FOUND")
}
