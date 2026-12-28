package migration_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// testSubmissions moves stored work items by transitions on a server of its own.
func testSubmissions(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("the assigned Developer", func(t *testing.T) { testAssignedDeveloper(t, a) })
	t.Run("lost authority", func(t *testing.T) { testLostAuthority(t, a) })
	t.Run("with other values", func(t *testing.T) { testSubmittedValues(t, a) })
	t.Run("conflicts", func(t *testing.T) { testSubmissionConflicts(t, a) })
	t.Run("who may move what", func(t *testing.T) { testSubmittedTransitions(t, a) })
	t.Run("a drawn transition", func(t *testing.T) { testDrawnTransition(t, a) })
	t.Run("after a retirement", func(t *testing.T) { testSubmissionAfterRetirement(t, a) })
	t.Run("unmet requirements", func(t *testing.T) { testUnmetRequirements(t, a) })
	t.Run("races", func(t *testing.T) { testSubmissionRaces(t, a) })
}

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

// placed stores a work item in the status of w with that name. members are JSON members of
// its creation.
func (l stockedList) placed(t *testing.T, w workflow, status, members string) workItem {
	t.Helper()
	i := l.newItem(t, l.list.ID, "Untouched", members)
	l.state.PlaceWorkItem(t, i.ID, l.list.ID, w.status(t, status))
	return l.readItem(t, l.owner, i.ID)
}

// moving writes the request for a transition as JSON members.
func moving(e transition) string {
	return `"expectedStatusId":"` + e.FromStatusID + `","statusId":"` + e.ToStatusID + `"`
}

// submit asks for the transition of a work item as the owner of token last saw it. members
// are further ones of the request.
func (s team) submit(t *testing.T, token string, i workItem, e transition, members string, status int, code string) (workItem, []byte) {
	t.Helper()
	return s.editItem(t, token, i, strings.TrimSuffix(moving(e)+","+members, ","), status, code)
}

// itemState is everything that a refusal has to leave alone.
func (s team) itemState(t *testing.T, itemID string) string {
	t.Helper()
	item, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+itemID), "", s.owner, 200, "")
	history, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+itemID+"/activities?limit=100"), "", s.owner, 200, "")
	return string(item) + jsonOf(decoded[any](t, history))
}

// refuseSubmission requires that a submission fails and changes nothing: neither the status
// nor a value, the history or the pending events.
func (s team) refuseSubmission(t *testing.T, token string, i workItem, e transition, members string, status int, code string) []byte {
	t.Helper()
	before, events := s.itemState(t, i.ID), s.state.CountEvents(t, "work_item.changed")
	_, b := s.submit(t, token, i, e, members, status, code)
	if after := s.itemState(t, i.ID); after != before {
		t.Errorf("after the refusal the work item is\n%s\nwant\n%s", after, before)
	}
	if n := s.state.CountEvents(t, "work_item.changed"); n != events {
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

// handoff is a workflow from Pending to Ready to Test and back, where the way there needs a
// QA engineer, acceptance criteria and a review link.
type handoff struct {
	stockedList
	w                workflow
	forward, reverse transition
}

func (s team) newHandoff(t *testing.T, identifier string) handoff {
	t.Helper()
	s.requirable(t)
	w, forward := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w, reverse := s.draw(t, w, "Ready to Test", "Pending")
	w = s.require(t, w, forward, needsQA, needsCriteria, needsReview)
	l := s.itemsIn(t, identifier, w)
	s.enableEvery(t, "projects/"+l.project.ID)
	return handoff{l, w, forward, reverse}
}

// enableEvery enables every custom field at the place, without requiring any.
func (s team) enableEvery(t *testing.T, place string) {
	t.Helper()
	entries := []string{}
	for _, f := range s.customFields(t, s.owner) {
		entries = append(entries, activation(f, true, false, ""))
	}
	s.enable(t, place, entries...)
}

// complete are the values that the way to Ready to Test needs, as JSON members.
func (h handoff) complete() string {
	return `"reviewLink":"https://example.test/pull/1","customFields":{"qa_engineer":"` + h.team.w.OwnerID + `","acceptance_criteria":"It works"}`
}

// developer adds a member who views everything and moves only what is assigned to them from
// Pending to Ready to Test. grants are further ones.
func (h handoff) developer(t *testing.T, name string, grants ...roleGrant) (id, token string, r workspaceRole) {
	t.Helper()
	r = h.role(t, name, append(append(all("folder.view"), grant("view", "ALL", ""), grant("view_field", "ALL", "")), grants...)...)
	h.permit(t, h.owner, h.w, []matrixChange{{r.ID, h.forward.ID, []string{"ASSIGNED_TO_ME"}, []string{}}}, 200, "")
	id, token = h.member(t, name, r)
	return id, token, r
}

// transitionsOf returns the statuses to which the owner of token may move a work item, each
// with the ID of its transition.
func (s team) transitionsOf(t *testing.T, token, path string) map[string]string {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path(path), "", token, 200, "")
	type offered struct {
		Transitions []struct{ ID, ToStatusID string }
	}
	i := decoded[offered](t, b)
	if i.Transitions == nil {
		i = decoded[pageOf[offered]](t, b).Items[0]
	}
	found := map[string]string{}
	for _, e := range i.Transitions {
		found[e.ToStatusID] = e.ID
	}
	return found
}

func testAssignedDeveloper(t *testing.T, a identityAdmin) {
	h := a.newTeam(t, "assigned-handoff").newHandoff(t, "HAND")
	id, token, _ := h.developer(t, "assigned-developer")
	mine := h.newItem(t, h.list.ID, "Mine", `"assignees":["`+id+`"],`+h.complete())
	other := h.newItem(t, h.list.ID, "Other", h.complete())
	// The offer follows the grant, alone and in a list.
	want := map[string]string{h.forward.ToStatusID: h.forward.ID}
	if got := h.transitionsOf(t, token, "work-items/"+mine.ID); !reflect.DeepEqual(got, want) {
		t.Errorf("offers %v, want %v", got, want)
	}
	if got := h.transitionsOf(t, token, "work-items?query=mine"); !reflect.DeepEqual(got, want) {
		t.Errorf("the list offers %v, want %v", got, want)
	}
	if got := h.transitionsOf(t, token, "work-items/"+other.ID); len(got) != 0 {
		t.Errorf("offers %v for an unassigned work item, want nothing", got)
	}
	seen := a.audited(t)
	h.refuseSubmission(t, token, other, h.forward, "", 403, "AUTH_FORBIDDEN")
	h.refuseSubmission(t, token, mine, h.forward, `"title":"Changed"`, 403, "AUTH_FORBIDDEN")
	h.refuseSubmission(t, token, mine, transition{FromStatusID: h.forward.FromStatusID, ToStatusID: h.w.status(t, "Done")}, "", 403, "AUTH_FORBIDDEN")
	refusal := func(i workItem, fields, to string) string {
		return "failure AUTH_FORBIDDEN " + h.team.w.ID + ` {"fields": [` + fields + `], "item_id": "` + i.ID + `", "to_status_id": "` + to + `", "from_status_id": "` + h.forward.FromStatusID + `"}`
	}
	requireAudit(t, a, seen, "work_item.update", refusal(other, "", h.forward.ToStatusID), refusal(mine, `"title"`, h.forward.ToStatusID), refusal(mine, "", h.w.status(t, "Done")))

	events := a.state.CountEvents(t, "work_item.changed")
	moved, _ := h.submit(t, token, mine, h.forward, "", 200, "")
	if moved.Status.Name != "Ready to Test" || moved.StatusID != h.forward.ToStatusID || moved.Title != "Mine" || !moved.UpdatedAt.After(mine.UpdatedAt) {
		t.Errorf("moved to %+v, want Mine in Ready to Test", moved)
	}
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+1 {
		t.Errorf("the change left %d events, want one", n-events)
	}
	entries, _ := h.history(t, token, mine.ID, "limit=1")
	if got := entries[0].describe(); got != "transitioned by assigned-developer: status "+reference(h.forward.FromStatusID, "Pending")+" to "+reference(h.forward.ToStatusID, "Ready to Test") {
		t.Errorf("the history says %s, want the transition", got)
	}
	h.refuseSubmission(t, token, moved, h.reverse, "", 403, "AUTH_FORBIDDEN")
	if got := h.transitionsOf(t, token, "work-items/"+mine.ID); len(got) != 0 {
		t.Errorf("offers %v in Ready to Test, want nothing", got)
	}

	// What is missing has its name.
	needs := h.w.Transitions[0].Requirements
	if h.w.Transitions[0].ID != h.forward.ID {
		needs = h.w.Transitions[1].Requirements
	}
	empty := h.newItem(t, h.list.ID, "Empty", `"assignees":["`+id+`"]`)
	missing := []unmetDetail{{"statusId", []string{"Fill in QA engineer"}, needs[0]}, {"statusId", []string{"Fill in Acceptance criteria"}, needs[1]}, {"statusId", []string{"Add a link to the review"}, needs[2]}}
	requireUnmet(t, h.refuseSubmission(t, token, empty, h.forward, "", 409, "TRANSITION_REQUIREMENTS_UNMET"), missing...)
	empty, _ = h.editItem(t, h.owner, empty, setting("acceptance_criteria", `"It works"`), 200, "")
	requireUnmet(t, h.refuseSubmission(t, token, empty, h.forward, "", 409, "TRANSITION_REQUIREMENTS_UNMET"), missing[0], missing[2])
}

// testLostAuthority takes away what allowed a submission after the look at the work item.
func testLostAuthority(t *testing.T, a identityAdmin) {
	h := a.newTeam(t, "losing").newHandoff(t, "LOST")
	id, token, r := h.developer(t, "losing-developer")
	item := h.newItem(t, h.list.ID, "Contested", `"assignees":["`+id+`"],`+h.complete())
	offered := h.transitionsOf(t, token, "work-items/"+item.ID)
	if len(offered) != 1 {
		t.Fatalf("offers %v, want one transition", offered)
	}
	// The refusal comes before the conflict.
	free, _ := h.editItem(t, h.owner, item, `"assignees":[]`, 200, "")
	h.refuseSubmission(t, token, item, h.forward, "", 403, "AUTH_FORBIDDEN")
	item, _ = h.editItem(t, h.owner, free, `"assignees":["`+id+`"]`, 200, "")
	h.permit(t, h.owner, h.w, []matrixChange{{r.ID, h.forward.ID, []string{}, []string{"ASSIGNED_TO_ME"}}}, 200, "")
	h.refuseSubmission(t, token, item, h.forward, "", 403, "AUTH_FORBIDDEN")
	h.permit(t, h.owner, h.w, []matrixChange{{r.ID, h.forward.ID, []string{"ASSIGNED_TO_ME"}, []string{}}}, 200, "")
	h.replace(t, h.owner, h.team.w.ID, id, nil, []workspaceRole{r}, 200, "")
	h.refuseSubmission(t, token, item, h.forward, "", 404, "NOT_FOUND")
	h.replace(t, h.owner, h.team.w.ID, id, []workspaceRole{r}, nil, 200, "")
	// A requirement that somebody adds meanwhile counts, and so does the end of the edge.
	h.w = h.require(t, h.w, h.forward, needsQA, needsCriteria, needsReview, needsBlocking)
	h.refuseSubmission(t, token, item, h.forward, "", 409, "TRANSITION_REQUIREMENTS_UNMET")
	h.w = h.require(t, h.w, h.forward)
	h.erase(t, h.owner, h.w, h.forward.ID, 204, "")
	h.refuseSubmission(t, token, item, h.forward, "", 403, "AUTH_FORBIDDEN")
}

// testSubmittedValues fills in what a transition needs in the same request.
func testSubmittedValues(t *testing.T, a identityAdmin) {
	h := a.newTeam(t, "filling").newHandoff(t, "FILL")
	id, token, _ := h.developer(t, "filling-developer", grant("edit_field", "ASSIGNED_TO_ME", "review_link"), grant("edit_field", "ASSIGNED_TO_ME", "acceptance_criteria"))
	item := h.newItem(t, h.list.ID, "Handed over", `"assignees":["`+id+`"],"reviewLink":"https://example.test/old","customFields":{"qa_engineer":"`+h.team.w.OwnerID+`","acceptance_criteria":"Old"}`)
	// The values after the change count, so emptying one is no way around.
	h.refuseSubmission(t, token, item, h.forward, `"reviewLink":""`, 409, "TRANSITION_REQUIREMENTS_UNMET")
	h.refuseSubmission(t, token, item, h.forward, setting("acceptance_criteria", "null"), 409, "TRANSITION_REQUIREMENTS_UNMET")
	h.refuseSubmission(t, token, item, h.forward, setting("qa_engineer", "null"), 403, "AUTH_FORBIDDEN")
	// What is wrong with a value comes before what is missing.
	b := h.refuseSubmission(t, token, item, h.forward, `"reviewLink":"nowhere",`+setting("acceptance_criteria", "null"), 400, "VALIDATION_FAILED")
	requireFields(t, b, "reviewLink")
	item, _ = h.editItem(t, h.owner, item, `"reviewLink":"",`+setting("acceptance_criteria", "null"), 200, "")
	moved, b := h.submit(t, token, item, h.forward, `"reviewLink":"https://example.test/new",`+setting("acceptance_criteria", `"New"`), 200, "")
	if moved.Status.Name != "Ready to Test" || *moved.ReviewLink != "https://example.test/new" || fieldValues(t, b)["acceptance_criteria"] != `"New"` {
		t.Errorf("moved to %s, want Ready to Test with both values", b)
	}
	// One change is one entry.
	entries, _ := h.history(t, token, item.ID, "limit=2")
	if got := entries[0].describe(); got != "transitioned by filling-developer: status "+reference(h.forward.FromStatusID, "Pending")+" to "+reference(h.forward.ToStatusID, "Ready to Test")+
		`; review_link null to "https://example.test/new"; acceptance_criteria null to "New"` || entries[1].Kind != "updated" {
		t.Errorf("the history says %s, want one entry about everything", got)
	}
}

func testSubmissionConflicts(t *testing.T, a identityAdmin) {
	h := a.newTeam(t, "conflicting").newHandoff(t, "CONF")
	id, token, r := h.developer(t, "conflicting-developer")
	h.permit(t, h.owner, h.w, []matrixChange{allow(r, h.reverse)}, 200, "")
	item := h.newItem(t, h.list.ID, "Contested", `"assignees":["`+id+`"],`+h.complete())
	renamed, _ := h.editItem(t, h.owner, item, `"title":"Renamed"`, 200, "")
	h.refuseSubmission(t, token, item, h.forward, "", 409, "WORK_ITEM_CHANGED")
	moved, _ := h.submit(t, token, renamed, h.forward, "", 200, "")
	// Another status is told before another change, also to whoever wants the present one.
	h.refuseSubmission(t, token, item, h.forward, "", 409, "STATUS_CHANGED")
	h.refuseSubmission(t, token, moved, h.forward, "", 409, "STATUS_CHANGED")
	h.refuseSubmission(t, token, moved, transition{FromStatusID: h.w.status(t, "Done"), ToStatusID: h.forward.FromStatusID}, "", 409, "STATUS_CHANGED")
	// The present status is no change, and needs no right.
	same, _ := h.submit(t, token, moved, transition{FromStatusID: moved.StatusID, ToStatusID: moved.StatusID}, "", 200, "")
	if !same.UpdatedAt.Equal(moved.UpdatedAt) {
		t.Errorf("the present status changed the work item at %s", same.UpdatedAt)
	}
	_, b := h.editItem(t, token, moved, `"statusId":"`+h.forward.FromStatusID+`"`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "expectedStatusId")
	_, b = h.editItem(t, token, moved, `"statusId":"Pending","expectedStatusId":""`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "expectedStatusId", "statusId")
	// IDs count in either case.
	h.submit(t, token, moved, transition{FromStatusID: strings.ToUpper(h.reverse.FromStatusID), ToStatusID: strings.ToUpper(h.reverse.ToStatusID)}, "", 200, "")
}

func testSubmittedTransitions(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "submitting")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w, back := s.draw(t, w, "Ready to Test", "Pending")
	l := s.itemsIn(t, "SUBMIT", w)
	_, token := s.worker(t, "submitting-developer", w, edge)
	item := l.placed(t, w, "Pending", "")
	// An item that somebody may not see does not exist for them.
	_, stranger := s.member(t, "submitting-stranger", s.role(t, "Stranger", all("folder.view")...))
	s.refuseSubmission(t, stranger, item, edge, "", 404, "NOT_FOUND")
	s.refuseSubmission(t, stranger, item, back, "", 404, "NOT_FOUND")

	// The workflow of the list counts, not one that has the edge.
	foreign, _ := s.change(t, s.owner, s.list(t, l.project, "Foreign", ""), selects(s.delivery(t, "Other").ID), 200, "")
	a.state.PlaceWorkItem(t, item.ID, foreign.ID, edge.FromStatusID)
	s.refuseSubmission(t, token, item, edge, "", 403, "AUTH_FORBIDDEN")
	a.state.PlaceWorkItem(t, item.ID, l.list.ID, edge.FromStatusID)
	archived := s.archive(t, s.owner, l.project, true, 200, "")
	s.refuseSubmission(t, token, item, edge, "", 409, "PROJECT_ARCHIVED")
	s.archive(t, s.owner, archived, false, 200, "")
	s.submit(t, token, item, edge, "", 200, "")
}

// testDrawnTransition moves work items with a grant from the matrix.
func testDrawnTransition(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "transition-using")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	developer, token := s.worker(t, "transition-using-developer", w)
	l := s.itemsIn(t, "DRAWN", w)
	item := l.placed(t, w, "Pending", "")
	s.refuseSubmission(t, token, item, edge, "", 403, "AUTH_FORBIDDEN")
	s.permit(t, s.owner, w, []matrixChange{allow(developer, edge)}, 200, "")
	s.submit(t, token, item, edge, "", 200, "")

	w, _ = s.alter(t, s.owner, "PATCH", "/statuses/"+edge.ToStatusID, w, `"name":"Verifying"`, 200, "")
	item = l.placed(t, w, "Pending", "")
	if moved, _ := s.submit(t, token, item, edge, "", 200, ""); moved.Status.Name != "Verifying" {
		t.Errorf("the item is in %s, want Verifying", moved.Status.Name)
	}
	item = l.placed(t, w, "Pending", "")
	s.erase(t, s.owner, w, edge.ID, 204, "")
	s.refuseSubmission(t, token, item, edge, "", 403, "AUTH_FORBIDDEN")
	// The edge alone gives nothing back.
	s.draw(t, s.reread(t, w), "Pending", "Verifying")
	s.refuseSubmission(t, token, item, edge, "", 403, "AUTH_FORBIDDEN")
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
	moved, other := l.placed(t, w, "Pending", ""), l.placed(t, w, "Done", "")
	seen := s.foresee(t, s.owner, w, "Pending")
	s.retire(t, s.owner, w, seen.ImpactRevision, []string{replacing(start.FromStatusID, start.ToStatusID)}, 200, "")
	// Whoever still sees the former status learns that it changed.
	s.refuseSubmission(t, own, moved, start, "", 409, "STATUS_CHANGED")
	moved = s.readItem(t, s.owner, moved.ID)
	// What the reviewer could do from Pending they cannot do from its replacement, while the
	// grant that was there before still counts.
	s.refuseSubmission(t, own, moved, finish, "", 403, "AUTH_FORBIDDEN")
	s.refuseSubmission(t, own, other, transition{FromStatusID: back.FromStatusID, ToStatusID: start.ToStatusID}, "", 403, "AUTH_FORBIDDEN")
	s.submit(t, token, moved, finish, "", 200, "")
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
	w = s.require(t, w, edge, needsQA, needsCriteria, needsPriority, needsBlocking, needsReview, needsChildren)
	l := s.itemsIn(t, "INCOMPLETE", w)
	s.enableEvery(t, "projects/"+l.project.ID)
	_, token := s.worker(t, "submitting-incomplete-developer", w, edge)
	item := l.placed(t, w, "Pending", `"priorityId":""`)
	needs := w.Transitions[0].Requirements
	missing := []unmetDetail{
		{"statusId", []string{"Fill in QA engineer"}, needs[0]},
		{"statusId", []string{"Fill in Acceptance criteria"}, needs[1]},
		{"statusId", []string{"Fill in the field priority"}, needs[2]},
		{"statusId", []string{"Add a relationship of the kind blocks"}, needs[3]},
		{"statusId", []string{"Add a link to the review"}, needs[4]},
	}
	// Without sub-items all of them are finished.
	requireUnmet(t, s.refuseSubmission(t, token, item, edge, `"confirmed":true`, 409, "TRANSITION_REQUIREMENTS_UNMET"), missing...)
	item, _ = s.editItem(t, s.owner, item, setting("qa_engineer", `"`+s.w.OwnerID+`"`), 200, "")
	requireUnmet(t, s.refuseSubmission(t, token, item, edge, "", 409, "TRANSITION_REQUIREMENTS_UNMET"), missing[1:]...)

	// Whoever may not view a field learns only that one is missing.
	partial := s.role(t, "Partial", append(all("folder.view", "work_item.create"), grant("view", "ALL", ""), grant("view_field", "ALL", "priority"), grant("view_field", "CREATED_BY_ME", ""))...)
	s.permit(t, s.owner, w, []matrixChange{allow(partial, edge)}, 200, "")
	_, limited := s.member(t, "submitting-incomplete-partial", partial)
	hidden := func(i int) unmetDetail {
		return unmetDetail{"statusId", []string{"Fill in a field that you may not view"}, requirement{ID: needs[i].ID, Kind: "field", IsHidden: true}}
	}
	b := s.refuseSubmission(t, limited, item, edge, "", 409, "TRANSITION_REQUIREMENTS_UNMET")
	requireUnmet(t, b, hidden(1), missing[2], missing[3], hidden(4))
	for _, secret := range []string{"acceptance_criteria", "Acceptance criteria", "review"} {
		if strings.Contains(string(b), secret) {
			t.Errorf("the refusal discloses %q: %s", secret, b)
		}
	}
	own, _ := s.addItem(t, limited, l.list.ID, "Own", "", 201, "")
	requireUnmet(t, s.refuseSubmission(t, limited, own, edge, "", 409, "TRANSITION_REQUIREMENTS_UNMET"), missing[0], missing[1], missing[3], missing[4])

	// The stored values count, also those that the user may not view.
	w = s.require(t, w, edge, needsQA, needsCriteria, needsPriority, needsReview, needsChildren)
	urgent := s.choices(t, priorityCatalog)[0].ID
	item, _ = s.editItem(t, s.owner, item, `"priorityId":"`+urgent+`","reviewLink":"https://example.test/pull/1",`+setting("acceptance_criteria", `"It works"`), 200, "")
	s.requireStatus(t, item.ID, w, "Pending")
	s.submit(t, limited, item, edge, "", 200, "")
	s.requireStatus(t, item.ID, w, "Ready to Test")
}

// testSubmissionRaces lets a submission meet the retirement of a status at the locked
// workspace.
func testSubmissionRaces(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "submitting-racing")
	for _, c := range []struct {
		name, retired, replacement string
		first                      bool // whether the retirement comes first
		want                       [2]int
		status                     string
	}{
		{"the former status goes first", "Pending", "Ready to Test", true, [2]int{200, 409}, "Ready to Test"},
		{"the former status goes later", "Pending", "Ready to Test", false, [2]int{200, 409}, "Ready to Test"},
		{"the next status goes first", "Ready to Test", "Pending", true, [2]int{200, 403}, "Pending"},
		{"the next status goes later", "Ready to Test", "Pending", false, [2]int{200, 409}, "Ready to Test"},
	} {
		t.Run(c.name, func(t *testing.T) {
			w, edge := s.draw(t, s.delivery(t, c.name), "Pending", "Ready to Test")
			s.permit(t, s.owner, w, []matrixChange{allow(s.roles(t)["Owner"], edge)}, 200, "")
			w = s.reread(t, w)
			l := s.itemsIn(t, "RACE"+string(rune('A'+len(s.projects(t, s.owner)))), w)
			item := l.placed(t, w, "Pending", "")
			requests := [2]sent{
				{"POST", "workflows/" + w.ID + "/retirement", `{"updatedAt":"` + written(w.UpdatedAt) + `","impactRevision":"` + s.foresee(t, s.owner, w, c.retired).ImpactRevision +
					`","statuses":[` + replacing(w.status(t, c.retired), w.status(t, c.replacement)) + `]}`},
				{"PATCH", "work-items/" + item.ID, `{"updatedAt":"` + written(item.UpdatedAt) + `",` + moving(edge) + `}`},
			}
			if !c.first {
				slices.Reverse(requests[:])
			}
			if got := s.race(t, requests); got != c.want {
				t.Errorf("answers = %v, want %v", got, c.want)
			}
			s.requireStatus(t, item.ID, w, c.status)
			entries, _ := s.history(t, s.owner, item.ID, "")
			if kinds := len(entries); kinds != map[bool]int{true: 1, false: 2}[c.first && c.retired == "Ready to Test"] {
				t.Errorf("the history has %d entries: %+v", kinds, entries)
			}
		})
	}
}
