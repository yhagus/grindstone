package migration_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"grindstone/tests/support"
)

// stockedList is a list with a workflow, for stored work items.
type stockedList struct {
	team
	project project
	list    node
}

// itemsIn creates a project whose list uses w.
func (s team) itemsIn(t *testing.T, identifier string, w workflow) stockedList {
	t.Helper()
	p, _ := s.project(t, s.owner, identifier, selects(w.ID), 201, "")
	return stockedList{s, p, s.list(t, p, "List", "")}
}

// fixture stores a fixture item of the owner in the list, in the status with that name.
func (l stockedList) fixture(t *testing.T, w workflow, status string) string {
	t.Helper()
	id := l.state.InsertFixtureItem(t, l.w.ID, l.project.ID, l.w.OwnerID)
	l.state.PlaceFixtureItem(t, id, l.list.ID, w.status(t, status))
	return id
}

// submit asks for the transition of a stored item. members are further ones of the
// request.
func (s team) submit(t *testing.T, token, item string, e transition, members string, status int, code string) []byte {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.itemPath(item)+"/transitions", strings.TrimSuffix(`{"expectedStatusId":"`+e.FromStatusID+`","statusId":"`+e.ToStatusID+`",`+members, ",")+`}`, token, status, code)
	return b
}

// refuseSubmission requires that a submission fails and changes nothing.
func (s team) refuseSubmission(t *testing.T, token, item string, e transition, members string, status int, code string) []byte {
	t.Helper()
	before, events := s.state.FixtureItem(t, item), s.state.CountEvents(t, "fixture_item_changed")
	b := s.submit(t, token, item, e, members, status, code)
	if after := s.state.FixtureItem(t, item); after != before {
		t.Errorf("after the refusal the item is %q, want %q", after, before)
	}
	if n := s.state.CountEvents(t, "fixture_item_changed"); n != events {
		t.Errorf("the refusal left %d events, want none", n-events)
	}
	return b
}

// worker adds a member who views work items with all fields and holds these edges.
func (s team) worker(t *testing.T, name string, w workflow, edges ...transition) (r workspaceRole, token string) {
	t.Helper()
	r = s.role(t, name, append(all("folder.view"), grant("view", "ALL", ""), grant("view_field", "ALL", ""))...)
	for _, e := range edges {
		s.permit(t, s.owner, w, []matrixChange{allow(r, e)}, 200, "")
	}
	_, token = s.member(t, name, r)
	return r, token
}

func testSubmittedTransitions(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "submitting")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w, back := s.draw(t, w, "Ready to Test", "Pending")
	l := s.itemsIn(t, "SUBMIT", w)
	_, token := s.worker(t, "submitting-developer", w, edge)
	item, events := l.fixture(t, w, "Pending"), a.state.CountEvents(t, "fixture_item_changed")
	// IDs count in either case.
	s.submit(t, token, item, transition{FromStatusID: strings.ToUpper(edge.FromStatusID), ToStatusID: strings.ToUpper(edge.ToStatusID)}, "", 200, "")
	if got := a.state.FixtureItem(t, item); got != "Untouched 1 "+edge.ToStatusID {
		t.Errorf("the item is %q, want it untouched but Ready to Test", got)
	}
	if n := a.state.CountEvents(t, "fixture_item_changed"); n != events+1 {
		t.Errorf("the change left %d events, want one", n-events)
	}
	s.refuseSubmission(t, token, item, back, "", 403, "AUTH_FORBIDDEN")
	other := l.fixture(t, w, "Pending")
	s.refuseSubmission(t, token, other, transition{FromStatusID: edge.FromStatusID, ToStatusID: w.status(t, "Done")}, "", 403, "AUTH_FORBIDDEN")
	s.refuseSubmission(t, token, other, transition{FromStatusID: edge.FromStatusID, ToStatusID: edge.FromStatusID}, "", 403, "AUTH_FORBIDDEN")

	// Conditions hold for the stored item, whoever asks.
	narrow, own := s.worker(t, "submitting-narrow", w)
	s.permit(t, s.owner, w, []matrixChange{{narrow.ID, edge.ID, []string{"ASSIGNED_TO_ME"}, []string{}}}, 200, "")
	s.refuseSubmission(t, own, other, edge, "", 403, "AUTH_FORBIDDEN")
	// An item that somebody may not see does not exist for them.
	_, stranger := s.member(t, "submitting-stranger", s.role(t, "Stranger", all("folder.view")...))
	s.refuseSubmission(t, stranger, other, edge, "", 404, "NOT_FOUND")
	s.refuseSubmission(t, stranger, other, back, "", 404, "NOT_FOUND")

	// The workflow of the list counts, not one that has the edge.
	foreign, _ := s.change(t, s.owner, s.list(t, l.project, "Foreign", ""), selects(s.delivery(t, "Other").ID), 200, "")
	bare, _ := s.project(t, s.owner, "BARE", "", 201, "")
	for _, list := range []node{foreign, s.list(t, bare, "Without a workflow", "")} {
		a.state.PlaceFixtureItem(t, other, list.ID, edge.FromStatusID)
		s.refuseSubmission(t, token, other, edge, "", 403, "AUTH_FORBIDDEN")
	}
	a.state.PlaceFixtureItem(t, other, l.list.ID, edge.FromStatusID)
	apiHTTP(t, a.base, "POST", s.path("projects/"+l.project.ID+"/archive"), `{"updatedAt":"`+written(l.project.UpdatedAt)+`"}`, s.owner, 200, "")
	s.refuseSubmission(t, token, other, edge, "", 409, "PROJECT_ARCHIVED")
}

// testSubmissionAfterRetirement requires that a replacement gives nobody a transition.
func testSubmissionAfterRetirement(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "submitting-retired")
	w, start := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w, finish := s.draw(t, w, "Ready to Test", "Done")
	w, back := s.draw(t, w, "Done", "Pending")
	_, token := s.worker(t, "submitting-retired-developer", w, start, finish)
	_, own := s.worker(t, "submitting-retired-reviewer", w, start, back)
	l := s.itemsIn(t, "RETIRED", w)
	seen := s.foresee(t, s.owner, w, "Pending")
	s.retire(t, s.owner, w, seen.ImpactRevision, []string{replacing(start.FromStatusID, start.ToStatusID)}, 200, "")
	moved, other := l.fixture(t, w, "Ready to Test"), l.fixture(t, w, "Done")
	// What the reviewer could do from Pending they cannot do from its replacement, while the
	// grant that was there before still counts.
	s.refuseSubmission(t, own, moved, finish, "", 403, "AUTH_FORBIDDEN")
	s.refuseSubmission(t, own, other, transition{FromStatusID: back.FromStatusID, ToStatusID: start.ToStatusID}, "", 403, "AUTH_FORBIDDEN")
	s.refuseSubmission(t, own, moved, start, "", 409, "STATUS_CHANGED")
	s.submit(t, token, moved, finish, "", 200, "")
}

// testOutdatedChecks changes what allowed a transition after a check of it.
func testOutdatedChecks(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "submitting-late")
	w, edge := s.draw(t, s.release(t, "Delivery"), "Ready to Test", "Done")
	l := s.itemsIn(t, "LATE", w)
	developer, token := s.worker(t, "submitting-late-developer", w, edge)
	at := `"listId":"` + l.list.ID + `"`
	parent, child := l.fixture(t, w, "Ready to Test"), l.fixture(t, w, "Pending")
	a.state.LinkFixtureItems(t, parent, "sub_item", child)
	const confirmed = `"confirmed":true`
	policy := func(name string) {
		t.Helper()
		w, _ = s.alter(t, s.owner, "PATCH", "", s.reread(t, w), `"childrenPolicy":"`+name+`"`, 200, "")
	}
	// allowed requires that a check allows what is submitted next.
	allowed := func(members, want string) {
		t.Helper()
		if members != "" {
			members = "," + members
		}
		s.requireCheck(t, token, w, "Ready to Test", "Done", at+members, w.with(t, "Pending"), want)
	}

	allowed(confirmed, "allowed; policy warn; unfinished Pending")
	a.state.PlaceFixtureItem(t, parent, l.list.ID, w.status(t, "Pending"))
	s.refuseSubmission(t, token, parent, edge, confirmed, 409, "STATUS_CHANGED")
	a.state.PlaceFixtureItem(t, parent, l.list.ID, w.status(t, "Ready to Test"))

	s.permit(t, s.owner, w, []matrixChange{{developer.ID, edge.ID, []string{}, []string{"ALL"}}}, 200, "")
	s.refuseSubmission(t, token, parent, edge, confirmed, 403, "AUTH_FORBIDDEN")
	s.permit(t, s.owner, w, []matrixChange{allow(developer, edge)}, 200, "")

	allowed(confirmed, "allowed; policy warn; unfinished Pending")
	w = s.require(t, w, edge, needsPriority)
	s.refuseSubmission(t, token, parent, edge, confirmed, 409, "TRANSITION_REQUIREMENTS_UNMET")
	w = s.require(t, w, edge)

	policy("allow")
	allowed("", "allowed; policy allow; unfinished Pending")
	policy("warn")
	s.refuseSubmission(t, token, parent, edge, "", 409, "TRANSITION_CONFIRMATION_REQUIRED")
	allowed(confirmed, "allowed; policy warn; unfinished Pending")
	policy("block")
	b := s.refuseSubmission(t, token, parent, edge, confirmed, 409, "TRANSITION_REQUIREMENTS_UNMET")
	requireUnmet(t, b, unmetDetail{"statusId", []string{"Finish all sub-items"}, requirement{Kind: "children_finished"}})

	// The stored sub-item counts, and a cancelled one is finished.
	a.state.PlaceFixtureItem(t, child, l.list.ID, w.status(t, "Dropped"))
	s.submit(t, token, parent, edge, "", 200, "")

	policy("warn")
	a.state.PlaceFixtureItem(t, parent, l.list.ID, w.status(t, "Ready to Test"))
	a.state.PlaceFixtureItem(t, child, l.list.ID, w.status(t, "Pending"))
	s.submit(t, token, parent, edge, confirmed, 200, "")

	// A requirement of finished sub-items holds against the policy and a confirmation.
	policy("allow")
	w = s.require(t, w, edge, needsChildren)
	a.state.PlaceFixtureItem(t, parent, l.list.ID, w.status(t, "Ready to Test"))
	b = s.refuseSubmission(t, token, parent, edge, confirmed, 409, "TRANSITION_REQUIREMENTS_UNMET")
	requireUnmet(t, b, unmetDetail{"statusId", []string{"Finish all sub-items"}, w.Transitions[0].Requirements[0]})
	policy("block")
	b = s.refuseSubmission(t, token, parent, edge, confirmed, 409, "TRANSITION_REQUIREMENTS_UNMET")
	requireUnmet(t, b, unmetDetail{"statusId", []string{"Finish all sub-items"}, w.Transitions[0].Requirements[0]})

	allowedOnce := s.reread(t, w)
	s.erase(t, s.owner, allowedOnce, edge.ID, 204, "")
	s.refuseSubmission(t, token, parent, edge, confirmed, 403, "AUTH_FORBIDDEN")
}

// unmetDetail is one entry about an unmet requirement.
type unmetDetail struct {
	Field       string
	Errors      []string
	Requirement requirement
}

// requireUnmet requires the details of a refusal, which has to follow the contract.
func requireUnmet(t *testing.T, body []byte, want ...unmetDetail) {
	t.Helper()
	if got := decoded[struct{ Details []unmetDetail }](t, body).Details; !reflect.DeepEqual(got, want) {
		t.Errorf("the refusal names %+v, want %+v", got, want)
	}
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		t.Fatal(err)
	}
	if err := checkValue("body", value, *problem); err != nil {
		t.Error(err)
	}
}

func testUnmetRequirements(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "submitting-incomplete")
	s.requirable(t)
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w = s.require(t, w, edge, needsQA, needsCriteria, needsPriority, needsBlocking, needsReview)
	l := s.itemsIn(t, "INCOMPLETE", w)
	_, token := s.worker(t, "submitting-incomplete-developer", w, edge)
	item := l.fixture(t, w, "Pending")
	needs := w.Transitions[0].Requirements
	missing := []unmetDetail{
		{"statusId", []string{"Fill in QA engineer"}, needs[0]},
		{"statusId", []string{"Fill in Acceptance criteria"}, needs[1]},
		{"statusId", []string{"Fill in the field priority"}, needs[2]},
		{"statusId", []string{"Add a relationship of the kind blocks"}, needs[3]},
		{"statusId", []string{"Add a link to the review"}, needs[4]},
	}
	requireUnmet(t, s.refuseSubmission(t, token, item, edge, `"confirmed":true`, 409, "TRANSITION_REQUIREMENTS_UNMET"), missing...)
	a.state.DescribeFixtureItem(t, item, support.FixtureContent{Fields: `{"priority":" "}`, CustomFields: `{"qa_engineer":"Ada"}`, Relationships: `["blocks"]`, ReviewLink: "example.test"})
	requireUnmet(t, s.refuseSubmission(t, token, item, edge, "", 409, "TRANSITION_REQUIREMENTS_UNMET"), missing[1], missing[2], missing[4])

	// Whoever may not view a field learns only that one is missing.
	partial := s.role(t, "Partial", append(all("folder.view"), grant("view", "ALL", ""), grant("view_field", "ALL", "priority"), grant("view_field", "CREATED_BY_ME", ""))...)
	s.permit(t, s.owner, w, []matrixChange{allow(partial, edge)}, 200, "")
	id, limited := s.member(t, "submitting-incomplete-partial", partial)
	hidden := func(i int) unmetDetail {
		return unmetDetail{"statusId", []string{"Fill in a field that you may not view"}, requirement{ID: needs[i].ID, Kind: "field", IsHidden: true}}
	}
	b := s.refuseSubmission(t, limited, item, edge, "", 409, "TRANSITION_REQUIREMENTS_UNMET")
	requireUnmet(t, b, hidden(1), missing[2], hidden(4))
	for _, secret := range []string{"acceptance_criteria", "Acceptance criteria", "review"} {
		if strings.Contains(string(b), secret) {
			t.Errorf("the refusal discloses %q: %s", secret, b)
		}
	}
	own := a.state.InsertFixtureItem(t, s.w.ID, l.project.ID, id)
	a.state.PlaceFixtureItem(t, own, l.list.ID, edge.FromStatusID)
	requireUnmet(t, s.refuseSubmission(t, limited, own, edge, "", 409, "TRANSITION_REQUIREMENTS_UNMET"), missing...)

	a.state.DescribeFixtureItem(t, item, support.FixtureContent{Fields: `{"priority":"High"}`, CustomFields: `{"qa_engineer":"Ada","acceptance_criteria":"It works"}`, Relationships: `["blocks"]`, ReviewLink: "https://example.test/pull/1"})
	// The stored values count, also those that the user may not view.
	s.submit(t, limited, item, edge, "", 200, "")
	if got := a.state.FixtureItem(t, item); got != "Untouched 1 "+edge.ToStatusID {
		t.Errorf("the item is %q, want it Ready to Test", got)
	}
}
