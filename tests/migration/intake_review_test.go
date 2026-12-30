package migration_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"grindstone/tests/support"
)

// testIntakeReview decides about requests on a server of its own.
func testIntakeReview(t *testing.T) {
	startStorage(t)
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("statuses", func(t *testing.T) { testTriage(t, a) })
	t.Run("clarification", func(t *testing.T) { testClarification(t, a) })
	t.Run("who may decide", func(t *testing.T) { testTriageAuthority(t, a) })
	t.Run("duplicates", func(t *testing.T) { testIntakeDuplicates(t, a) })
	t.Run("snoozes", func(t *testing.T) { testIntakeSnoozes(t, a) })
	t.Run("acceptance", func(t *testing.T) { testIntakeAcceptance(t, a) })
	t.Run("corrected acceptances", func(t *testing.T) { testCorrectedAcceptance(t, a) })
	t.Run("refused acceptances", func(t *testing.T) { testRefusedAcceptance(t, a) })
	t.Run("rights on the fields of answers", func(t *testing.T) { testAnsweredFieldRights(t, a) })
	t.Run("a revoked destination", func(t *testing.T) { testRevokedDestination(t, a) })
	t.Run("competing acceptances", func(t *testing.T) { testCompetingAcceptances(t, a) })
	t.Run("a broken acceptance", func(t *testing.T) { testBrokenAcceptance(t, a) })
	t.Run("the end of what a request names", func(t *testing.T) { testEndOfAcceptedItem(t, a) })
	t.Run("notifications", func(t *testing.T) { testIntakeNotifications(t, a) })
	t.Run("open views", func(t *testing.T) { testReviewInOpenViews(t, a) })
	t.Run("unsubmitted requests", func(t *testing.T) { testUnsubmittedRequests(t, a) })
	t.Run("the way to the intake", func(t *testing.T) { testWayToIntake(t, a) })
	t.Run("a long history", func(t *testing.T) { testLongIntakeHistory(t, a) })
	t.Run("interrupted ends of snoozes", func(t *testing.T) { testSnoozeRestart(t, a) })
}

// triage asks for another status of the request as the owner of token last saw it. members are further JSON
// members.
func (s team) triage(t *testing.T, token string, from intakeRequest, kind, members string, status int, code string) (intakeRequest, []byte) {
	t.Helper()
	body := strings.TrimSuffix(`{"updatedAt":"`+written(from.UpdatedAt)+`","status":"`+kind+`",`+members, ",") + "}"
	b, _ := apiHTTP(t, s.base, "POST", s.requestPath(from.ID, "/triage"), body, token, status, code)
	return decoded[intakeRequest](t, b), b
}

// accept asks for the work item of the request as the owner of token last saw it.
func (s team) accept(t *testing.T, token string, from intakeRequest, members string, status int, code string) (accepted intakeRequest, isCreated bool, b []byte) {
	t.Helper()
	body := strings.TrimSuffix(`{"updatedAt":"`+written(from.UpdatedAt)+`",`+members, ",") + "}"
	b, _ = apiHTTP(t, s.base, "POST", s.requestPath(from.ID, "/accept"), body, token, status, code)
	reply := decoded[struct {
		Request   intakeRequest
		IsCreated bool
	}](t, b)
	return reply.Request, reply.IsCreated, b
}

// reply writes in the discussion of the request.
func (s team) reply(t *testing.T, token, id, body string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "POST", s.requestPath(id, "/messages"), `{"body":"`+body+`"}`, token, status, code)
}

// requireDiscussion requires the messages, the oldest first, as "Author: body" with a mark for a question.
func (s team) requireDiscussion(t *testing.T, token, id string, want ...string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.requestPath(id, "/messages?limit=100"), "", token, 200, "")
	page := decoded[struct {
		Items []struct {
			Author     *person
			Body       string
			IsQuestion bool
		}
		Total int
	}](t, b)
	got := []string{}
	for _, m := range page.Items {
		line := m.Body
		if m.Author != nil {
			line = m.Author.Name + ": " + line
		}
		if m.IsQuestion {
			line += " (question)"
		}
		got = append(got, line)
	}
	if !slices.Equal(got, append([]string{}, want...)) || page.Total != len(want) {
		t.Errorf("the discussion has %d messages %q, want %q", page.Total, got, want)
	}
}

// requireReviewed requires the history of the request, the newest first, as "kind from to by Actor: message".
func (s team) requireReviewed(t *testing.T, token, id string, want ...string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.requestPath(id, "/history"), "", token, 200, "")
	got := []string{}
	for _, e := range decoded[[]struct {
		Kind, StatusBefore, StatusAfter, Message string
		Actor                                    *person
		SnoozedUntil                             *time.Time
	}](t, b) {
		line := e.Kind + " " + e.StatusBefore + " " + e.StatusAfter
		if e.Actor != nil {
			line += " by " + e.Actor.Name
		}
		if e.SnoozedUntil != nil {
			line += " until " + written(*e.SnoozedUntil)
		}
		if e.Message != "" {
			line += ": " + e.Message
		}
		got = append(got, line)
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the history is\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func requireNextStatuses(t *testing.T, q intakeRequest, want ...string) {
	t.Helper()
	if !slices.Equal(q.NextStatuses, append([]string{}, want...)) {
		t.Errorf("%s leads to %q, want %q", q.Status.Kind, q.NextStatuses, want)
	}
}

// intakeTeam is a workplace with a form without questions and somebody who asks through it.
type intakeTeam struct {
	workplace
	form           intakeForm
	askerID, asker string
}

func (a identityAdmin) newIntakeTeam(t *testing.T, slug, identifier string) intakeTeam {
	t.Helper()
	s := a.newWorkplace(t, slug, identifier)
	id, token := s.member(t, slug+"-asker", s.roles(t)["Member"])
	return intakeTeam{s, s.newForm(t, "Report", "none"), id, token}
}

// asked has the asker submit a request.
func (s intakeTeam) asked(t *testing.T, title string) intakeRequest {
	t.Helper()
	q, _ := s.sendRequest(t, s.asker, s.form, title, "", 201, "")
	return s.readRequest(t, s.owner, q.ID, 200, "")
}

// testTriage takes a request through every kind of status, and tries what is not possible.
func testTriage(t *testing.T, a identityAdmin) {
	s := a.newIntakeTeam(t, "triage", "TRIAGE")
	q := s.asked(t, "Slow page")
	seen := a.audited(t)
	if q.Status.Kind != "submitted" || q.Status.Name != "Submitted" || q.Status.Color != "#0091ff" || !q.CanReply {
		t.Errorf("a new request is %+v, want it Submitted", q)
	}
	requireNextStatuses(t, q, "under_review", "needs_information", "snoozed", "duplicate", "rejected", "accepted")
	first := q
	q, _ = s.triage(t, s.owner, q, "under_review", "", 200, "")
	if !q.UpdatedAt.After(first.UpdatedAt) {
		t.Errorf("the change leaves updatedAt at %s", q.UpdatedAt)
	}
	requireNextStatuses(t, q, "submitted", "needs_information", "snoozed", "duplicate", "rejected", "accepted")
	// Somebody who still sees the former status does not decide by accident.
	s.triage(t, s.owner, first, "rejected", `"message":"No"`, 409, "INTAKE_REQUEST_CHANGED")
	s.accept(t, s.owner, first, "", 409, "INTAKE_REQUEST_CHANGED")
	s.triage(t, s.owner, q, "under_review", "", 409, "INTAKE_TRANSITION_NOT_ALLOWED")
	q, _ = s.triage(t, s.owner, q, "submitted", `"message":"Wrong one"`, 200, "")
	for _, c := range []struct {
		kind, members string
		fields        []string
	}{
		{"accepted", "", []string{"status"}},
		{"needs_information", "", []string{"message"}},
		{"needs_information", `"message":"  "`, []string{"message"}},
		{"rejected", "", []string{"message"}},
		{"snoozed", "", []string{"snoozedUntil"}},
		{"snoozed", `"snoozedUntil":"2020-01-01T00:00:00Z"`, []string{"snoozedUntil"}},
		{"under_review", `"snoozedUntil":"2040-01-01T00:00:00Z"`, []string{"snoozedUntil"}},
		{"duplicate", "", []string{"duplicateItemId", "duplicateRequestId"}},
		{"duplicate", `"duplicateItemId":"` + unknownID + `","duplicateRequestId":"` + unknownID + `"`, []string{"duplicateItemId", "duplicateRequestId"}},
		{"under_review", `"duplicateItemId":"` + unknownID + `"`, []string{"duplicateItemId", "duplicateRequestId"}},
	} {
		_, b := s.triage(t, s.owner, q, c.kind, c.members, 400, "VALIDATION_FAILED")
		requireFields(t, b, c.fields...)
	}
	q, _ = s.triage(t, s.owner, q, "rejected", `"message":"Out of scope"`, 200, "")
	requireNextStatuses(t, q, "under_review")
	for _, kind := range []string{"submitted", "rejected"} {
		s.triage(t, s.owner, q, kind, `"message":"No"`, 409, "INTAKE_TRANSITION_NOT_ALLOWED")
	}
	s.accept(t, s.owner, q, "", 409, "INTAKE_TRANSITION_NOT_ALLOWED")
	if items := s.foundItems(t, s.owner, ""); len(items) != 0 {
		t.Errorf("a rejected request made %+v, want no work item", items)
	}
	q, _ = s.triage(t, s.owner, q, "under_review", `"message":"New facts"`, 200, "")
	// Names count at once, and the history keeps the kinds.
	s.restyle(t, s.owner, s.triageStatuses(t, s.owner)[1], `"name":"Being read"`, 200, "")
	if got := s.readRequest(t, s.asker, q.ID, 200, ""); got.Status.Kind != "under_review" || got.Status.Name != "Being read" {
		t.Errorf("the author reads the status %+v, want the new name", got.Status)
	}
	s.requireReviewed(t, s.asker, q.ID, "reopened rejected under_review by triage: New facts", "rejected submitted rejected by triage: Out of scope",
		"moved under_review submitted by triage: Wrong one", "moved submitted under_review by triage")
	requireAudit(t, a, seen, "intake_request.accept",
		"failure INTAKE_REQUEST_CHANGED "+s.w.ID+` {"request_id": "`+q.ID+`"}`, "failure INTAKE_TRANSITION_NOT_ALLOWED "+s.w.ID+` {"request_id": "`+q.ID+`"}`)

	// The queue can show only some statuses.
	s.asked(t, "Another")
	s.requireQueue(t, s.owner, "?statuses=under_review", 1, "Slow page through Report to List by triage-asker")
	s.requireQueue(t, s.owner, "?statuses=submitted&statuses=under_review", 2, "Another through Report to List by triage-asker", "Slow page through Report to List by triage-asker")
	s.requireQueue(t, s.asker, "?mine=true&statuses=rejected", 0)

	s.archive(t, s.owner, s.readProject(t, s.project.ID), true, 200, "")
	if got := s.readRequest(t, s.owner, q.ID, 200, ""); len(got.NextStatuses) != 0 || got.CanReply {
		t.Errorf("in an archived project the request is %+v, want nothing to do", got)
	}
	s.triage(t, s.owner, q, "rejected", `"message":"No"`, 409, "PROJECT_ARCHIVED")
	s.accept(t, s.owner, q, "", 409, "PROJECT_ARCHIVED")
	s.reply(t, s.asker, q.ID, "Hello", 409, "PROJECT_ARCHIVED")
}

// testClarification asks the author of a request for details.
func testClarification(t *testing.T, a identityAdmin) {
	s := a.newIntakeTeam(t, "clarify", "ASK")
	q := s.asked(t, "Broken")
	q, _ = s.triage(t, s.owner, q, "needs_information", `"message":" Which browser? "`, 200, "")
	if q.Status.Name != "Needs Information" {
		t.Errorf("the status is %+v, want Needs Information", q.Status)
	}
	// A reviewer can add to the question without an answer to it.
	s.reply(t, s.owner, q.ID, "And which version?", 201, "")
	mine := s.readRequest(t, s.asker, q.ID, 200, "")
	if mine.Status.Kind != "needs_information" || !mine.CanReply || len(mine.NextStatuses) != 0 {
		t.Errorf("the author reads %+v, want a request that waits for them alone to write", mine)
	}
	s.triage(t, s.asker, mine, "under_review", "", 403, "AUTH_FORBIDDEN")
	s.accept(t, s.asker, mine, "", 403, "AUTH_FORBIDDEN")
	s.reply(t, s.asker, q.ID, "Firefox", 201, "")
	// The answer is news to whoever still sees the question.
	s.triage(t, s.owner, q, "rejected", `"message":"No answer"`, 409, "INTAKE_REQUEST_CHANGED")
	q = s.readRequest(t, s.owner, q.ID, 200, "")
	if q.Status.Kind != "under_review" {
		t.Errorf("the answer leaves the status %s, want under_review", q.Status.Kind)
	}
	s.reply(t, s.asker, q.ID, "Version 140", 201, "")
	if got := s.readRequest(t, s.owner, q.ID, 200, ""); !got.UpdatedAt.Equal(q.UpdatedAt) {
		t.Errorf("a remark moves updatedAt from %s to %s", q.UpdatedAt, got.UpdatedAt)
	}
	b, _ := apiHTTP(t, a.base, "POST", s.requestPath(q.ID, "/messages"), `{"body":" "}`, s.asker, 400, "VALIDATION_FAILED")
	requireFields(t, b, "body")
	s.requireDiscussion(t, s.asker, q.ID, "clarify: Which browser? (question)", "clarify: And which version?", "clarify-asker: Firefox", "clarify-asker: Version 140")
	b, _ = apiHTTP(t, a.base, "GET", s.requestPath(q.ID, "/messages?page=2&limit=3"), "", s.owner, 200, "")
	if page := decoded[struct {
		Items []struct{ Body string }
		Total int
	}](t, b); page.Total != 4 || len(page.Items) != 1 || page.Items[0].Body != "Version 140" {
		t.Errorf("the second page is %s, want the last message", b)
	}
	s.requireReviewed(t, s.asker, q.ID, "answered needs_information under_review by clarify-asker", "asked submitted needs_information by clarify: Which browser?")

	// What was written outlives its author.
	apiHTTP(t, a.base, "DELETE", "users/"+s.askerID, "", a.token, 204, "")
	s.requireDiscussion(t, s.owner, q.ID, "clarify: Which browser? (question)", "clarify: And which version?", "Firefox", "Version 140")
	s.requireReviewed(t, s.owner, q.ID, "answered needs_information under_review", "asked submitted needs_information by clarify: Which browser?")
	q, _ = s.triage(t, s.owner, s.readRequest(t, s.owner, q.ID, 200, ""), "needs_information", `"message":"Anybody?"`, 200, "")
	s.triage(t, s.owner, q, "under_review", "", 200, "")
}

func testTriageAuthority(t *testing.T, a identityAdmin) {
	s := a.newIntakeTeam(t, "deciding", "RIGHT")
	q := s.asked(t, "Private")
	viewerID, viewer := s.member(t, "deciding-viewer")
	s.assign(t, s.project.ID, viewerID, s.role(t, "Viewer", all("folder.view", "intake.view")...))
	deciderID, decider := s.member(t, "deciding-decider")
	s.assign(t, s.project.ID, deciderID, s.role(t, "Decider", all("intake.view", "intake.triage")...))
	_, other := s.member(t, "deciding-other", s.roles(t)["Member"])
	elsewhere := a.newTeam(t, "deciding-elsewhere")
	for _, c := range []struct {
		name, token, code string
		status, read      int
	}{{"a reader", viewer, "AUTH_FORBIDDEN", 403, 200}, {"another submitter", other, "NOT_FOUND", 404, 404}, {"another workspace", elsewhere.owner, "NOT_FOUND", 404, 404},
		{"an administrator", a.token, "AUTH_FORBIDDEN", 403, 403}, {"nobody", "", "", 401, 401}} {
		t.Run(c.name, func(t *testing.T) {
			s.triage(t, c.token, q, "under_review", "", c.status, c.code)
			s.accept(t, c.token, q, "", c.status, c.code)
			s.reply(t, c.token, q.ID, "Hello", c.status, c.code)
			for _, rest := range []string{"/messages", "/history"} {
				apiHTTP(t, a.base, "GET", s.requestPath(q.ID, rest), "", c.token, c.read, "")
			}
		})
	}
	if got := s.readRequest(t, viewer, q.ID, 200, ""); len(got.NextStatuses) != 0 || got.CanReply {
		t.Errorf("a reader finds %+v, want nothing to do", got)
	}
	q, _ = s.triage(t, decider, q, "under_review", "", 200, "")
	s.reply(t, decider, q.ID, "Hello", 201, "")
	// Somebody who decides about requests creates no work items by that alone.
	s.accept(t, decider, q, "", 409, "INTAKE_DESTINATION_UNAVAILABLE")

	// Before the submission there is nothing to review, for the author neither.
	f := s.newForm(t, "Files", "optional")
	waiting, _ := s.sendRequest(t, s.owner, f, "Waiting", `"withAttachments":true`, 201, "")
	if waiting.Status.Kind != "submitted" || len(waiting.NextStatuses) != 0 || waiting.CanReply {
		t.Errorf("the request that waits is %+v, want nothing to review", waiting)
	}
	s.triage(t, s.owner, waiting, "under_review", "", 404, "NOT_FOUND")
	s.accept(t, s.owner, waiting, "", 404, "NOT_FOUND")
	s.reply(t, s.owner, waiting.ID, "Hello", 404, "NOT_FOUND")
}

// testIntakeDuplicates links requests to what they repeat, which not every reader may see.
func testIntakeDuplicates(t *testing.T, a identityAdmin) {
	s := a.newIntakeTeam(t, "repeating", "DUP")
	first, second, third := s.asked(t, "First"), s.asked(t, "Second"), s.asked(t, "Third")
	own, _ := s.sendRequest(t, s.owner, s.form, "Of the owner", "", 201, "")
	secret := s.folder(t, s.project, "Secret", "")
	hidden := s.newItem(t, s.team.list(t, s.project, "Hidden", secret.ID).ID, "Hidden work", "")
	s.restrict(t, s.owner, secret, true, 200, "")
	of := func(id string) string { return `"duplicateRequestId":"` + id + `"` }

	_, b := s.triage(t, s.owner, first, "duplicate", of(unknownID), 400, "VALIDATION_FAILED")
	requireFields(t, b, "duplicateRequestId")
	_, b = s.triage(t, s.owner, first, "duplicate", `"duplicateItemId":"`+unknownID+`"`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "duplicateItemId")
	s.triage(t, s.owner, first, "duplicate", of(first.ID), 409, "INTAKE_DUPLICATE_CYCLE")
	second, _ = s.triage(t, s.owner, second, "duplicate", of(strings.ToUpper(first.ID))+`,"message":"Same page"`, 200, "")
	if got := second.DuplicateOf; second.Status.Kind != "duplicate" || got == nil || got.Item != nil || got.Request.ID != first.ID || got.Request.Title != "First" || got.Request.ProjectID != s.project.ID {
		t.Errorf("the duplicate names %+v, want the first request", got)
	}
	third, _ = s.triage(t, s.owner, third, "duplicate", of(second.ID), 200, "")
	s.triage(t, s.owner, first, "duplicate", of(third.ID), 409, "INTAKE_DUPLICATE_CYCLE")
	s.accept(t, s.owner, third, "", 409, "INTAKE_TRANSITION_NOT_ALLOWED")
	if items := s.foundItems(t, s.owner, "listId="+s.list.ID); len(items) != 0 {
		t.Errorf("a duplicate made %+v, want no work item", items)
	}

	// The author learns that it is a duplicate, and of what only when they may see that.
	third, _ = s.triage(t, s.owner, third, "under_review", "", 200, "")
	if third.DuplicateOf != nil {
		t.Errorf("the reopened request names %+v, want nothing", third.DuplicateOf)
	}
	third, _ = s.triage(t, s.owner, third, "duplicate", of(own.ID), 200, "")
	first, _ = s.triage(t, s.owner, first, "duplicate", `"duplicateItemId":"`+hidden.ID+`"`, 200, "")
	if got := first.DuplicateOf; got == nil || got.Request != nil || got.Item.ID != hidden.ID || got.Item.Key != "DUP-1" || got.Item.Title != "Hidden work" {
		t.Errorf("the duplicate names %+v, want the hidden work item", got)
	}
	for _, q := range []intakeRequest{first, third} {
		b, _ := apiHTTP(t, a.base, "GET", s.requestPath(q.ID, ""), "", s.asker, 200, "")
		history, _ := apiHTTP(t, a.base, "GET", s.requestPath(q.ID, "/history"), "", s.asker, 200, "")
		if got := decoded[intakeRequest](t, b); got.Status.Kind != "duplicate" || got.DuplicateOf != nil {
			t.Errorf("the author reads %s, want a duplicate of nothing that shows", b)
		}
		for _, secret := range []string{hidden.ID, own.ID, "Hidden work", "Of the owner"} {
			if strings.Contains(string(b)+string(history), secret) {
				t.Errorf("the author learns %s from %s %s", secret, b, history)
			}
		}
	}
	if got := s.readRequest(t, s.asker, second.ID, 200, ""); got.DuplicateOf == nil || got.DuplicateOf.Request.Title != "First" {
		t.Errorf("the author reads %+v, want their other request", got.DuplicateOf)
	}
	s.requireReviewed(t, s.asker, second.ID, "marked_duplicate submitted duplicate by repeating: Same page")

	// It stays a duplicate when what it repeats is gone.
	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", hidden.ID), 204, "")
	if got := s.readRequest(t, s.owner, first.ID, 200, ""); got.Status.Kind != "duplicate" || got.DuplicateOf != nil || !got.UpdatedAt.Equal(first.UpdatedAt) {
		t.Errorf("after the purge the request is %+v, want a duplicate of nothing", got)
	}
	other := a.newIntakeTeam(t, "repeating-elsewhere", "ELSE")
	foreign := other.asked(t, "Foreign")
	third, _ = s.triage(t, s.owner, third, "under_review", "", 200, "")
	_, b = s.triage(t, s.owner, third, "duplicate", of(foreign.ID), 400, "VALIDATION_FAILED")
	requireFields(t, b, "duplicateRequestId")
}

// testIntakeSnoozes ends a snooze by hand and by the time.
func testIntakeSnoozes(t *testing.T, a identityAdmin) {
	s := a.newIntakeTeam(t, "snoozing", "NAP")
	q := s.asked(t, "Later")
	q, _ = s.triage(t, s.owner, q, "snoozed", `"snoozedUntil":"2040-01-01T09:00:00+07:00","message":"After the release"`, 200, "")
	if q.SnoozedUntil == nil || written(*q.SnoozedUntil) != "2040-01-01T02:00:00Z" {
		t.Errorf("the request is snoozed until %v, want 2040-01-01T02:00:00Z", q.SnoozedUntil)
	}
	requireNextStatuses(t, q, "under_review")
	s.accept(t, s.owner, q, "", 409, "INTAKE_TRANSITION_NOT_ALLOWED")
	q, _ = s.triage(t, s.owner, q, "under_review", "", 200, "")
	if q.SnoozedUntil != nil {
		t.Errorf("the resumed request is snoozed until %s", q.SnoozedUntil)
	}
	q, _ = s.triage(t, s.owner, q, "snoozed", `"snoozedUntil":"2040-02-01T00:00:00Z"`, 200, "")
	// Nothing happens in a project that is set aside, and the snooze ends when it returns.
	p := s.archive(t, s.owner, s.readProject(t, s.project.ID), true, 200, "")
	a.state.EndIntakeSnoozeAt(t, q.ID, "2026-01-01T00:00:00Z")
	other := a.newIntakeTeam(t, "snoozing-elsewhere", "OTHER")
	awake := other.asked(t, "Mark")
	awake, _ = other.triage(t, other.owner, awake, "snoozed", `"snoozedUntil":"2040-02-01T00:00:00Z"`, 200, "")
	a.state.EndIntakeSnoozeAt(t, awake.ID, "2026-01-01T00:00:00Z")
	other.awaitAwake(t, awake.ID)
	if got := s.readRequest(t, s.owner, q.ID, 200, ""); got.Status.Kind != "snoozed" {
		t.Errorf("in the archived project the request is %s, want it to sleep on", got.Status.Kind)
	}
	s.archive(t, s.owner, p, false, 200, "")
	s.awaitAwake(t, q.ID)
	s.requireAuditedWaking(t, awake.ID)
	s.requireAuditedWaking(t, q.ID)
	s.requireReviewed(t, s.asker, q.ID, "expired snoozed under_review", "snoozed under_review snoozed by snoozing until 2040-02-01T00:00:00Z",
		"resumed snoozed under_review by snoozing", "snoozed submitted snoozed by snoozing until 2040-01-01T02:00:00Z: After the release")
	accepted, created, _ := s.accept(t, s.owner, s.readRequest(t, s.owner, q.ID, 200, ""), "", 200, "")
	if !created || accepted.Status.Kind != "accepted" || accepted.WorkItem.Key != "NAP-1" {
		t.Errorf("accepted as %+v, want NAP-1", accepted)
	}
}

// awaitAwake waits until a worker ends the snooze of the request.
func (s team) awaitAwake(t *testing.T, id string) {
	t.Helper()
	support.Poll(t, 30*time.Second, "the end of the snooze", func() bool { return s.readRequest(t, s.owner, id, 200, "").Status.Kind == "under_review" })
}

// requireAuditedWaking requires one entry in the audit trail about the end of the snooze of the request, in nobody's name.
func (s team) requireAuditedWaking(t *testing.T, id string) {
	t.Helper()
	recorded := func() []string {
		var found []string
		for _, e := range s.state.AuditEvents(t, time.Time{}) {
			if e.Action == "intake_request.wake" && strings.Contains(e.Details, id) {
				found = append(found, e.Outcome+" "+e.Actor+e.Session+" "+e.Details)
			}
		}
		return found
	}
	// The entry follows the change.
	support.Poll(t, 10*time.Second, "the audit of the end of the snooze", func() bool { return len(recorded()) > 0 })
	if got, want := recorded(), []string{`success  {"request_id": "` + id + `"}`}; !slices.Equal(got, want) {
		t.Errorf("audited %q, want %q", got, want)
	}
}

// testSnoozeRestart ends a server while it ends a snooze, and lets two others take over.
func testSnoozeRestart(t *testing.T, a identityAdmin) {
	s := a.newIntakeTeam(t, "waking", "WAKE")
	q := s.asked(t, "Later")
	q, _ = s.triage(t, s.owner, q, "snoozed", `"snoozedUntil":"2040-01-01T00:00:00Z"`, 200, "")
	release := s.state.HoldRow(t, "workspaces", s.w.ID)
	s.state.EndIntakeSnoozeAt(t, q.ID, "2026-01-01T00:00:00Z")
	_, _, process, stop := startProcess(t, "", generousLimits...)
	s.state.AwaitBlocked(t, 2) // The server of this test looks for snoozes as well.
	if err := process.Kill(); err != nil {
		t.Fatal(err)
	}
	stop()
	_, _, stopOther := startServer(t, generousLimits...)
	s.state.AwaitBlocked(t, 3) // PostgreSQL does not notice the end of the first one before the lock is free.
	release()
	s.awaitAwake(t, q.ID)
	s.requireAuditedWaking(t, q.ID)
	stopOther()
	s.requireReviewed(t, s.owner, q.ID, "expired snoozed under_review", "snoozed submitted snoozed by waking until 2040-01-01T00:00:00Z")
}

// testIntakeAcceptance takes a request with answers and a file through questions and a snooze to a work item, and
// that through its workflow.
func testIntakeAcceptance(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "accepting", "ACC")
	severity := s.field(t, "severity", "Severity", "select", `{"options":[{"name":"High","color":"#ff0000"},{"name":"Low","color":"#00ff00"}]}`)
	s.enable(t, "lists/"+s.list.ID, activation(severity, true, true, ""))
	high := severity.Config.Options[0].ID
	f := s.newForm(t, "Bug report", "required", `{"fieldId":"`+severity.ID+`","label":"How bad","isRequired":true}`, `{"type":"long_text","label":"Steps"}`)
	_, asker := s.member(t, "accepting-asker", s.role(t, "Asker", all("intake.submit")...))
	workerID, worker := s.member(t, "accepting-worker", s.roles(t)["Member"])
	q, _ := s.sendRequest(t, asker, f, "Sign-in fails", `"withAttachments":true,`+answering(t, f, "How bad", `"`+high+`"`, "Steps", `"Open the page"`), 201, "")
	file := s.sendIntakeFile(t, asker, q.ID, "crash.log", "trace")
	s.handOver(t, asker, q.ID, 200, "")
	q = s.readRequest(t, s.owner, q.ID, 200, "")
	q, _ = s.triage(t, s.owner, q, "needs_information", `"message":"Since when?"`, 200, "")
	s.reply(t, asker, q.ID, "Monday", 201, "")
	q = s.readRequest(t, s.owner, q.ID, 200, "")
	q, _ = s.triage(t, s.owner, q, "snoozed", `"snoozedUntil":"2040-01-01T00:00:00Z"`, 200, "")
	q, _ = s.triage(t, s.owner, q, "under_review", "", 200, "")
	seen := a.audited(t)

	accepted, created, b := s.accept(t, s.owner, q, "", 200, "")
	if !created || accepted.Status.Kind != "accepted" || accepted.WorkItem == nil || accepted.WorkItem.Key != "ACC-1" || accepted.WorkItem.Title != "Sign-in fails" {
		t.Fatalf("accepted as %s, want the work item ACC-1", b)
	}
	requireNextStatuses(t, accepted)
	item := s.readItem(t, s.owner, accepted.WorkItem.ID)
	if item.ListID != s.list.ID || item.Status.Name != "Pending" || item.CreatedBy == nil || item.CreatedBy.Name != "accepting" || item.Description == nil || *item.Description != "" {
		t.Errorf("the work item is %+v, want one of the reviewer in the first status", item)
	}
	if got := s.sourceRequest(t, s.owner, item.ID); got.values["severity"] != high || got.SourceRequest == nil || got.SourceRequest.ID != q.ID || got.SourceRequest.Title != "Sign-in fails" || got.SourceRequest.ProjectID != s.project.ID {
		t.Errorf("the work item has %+v, want the answer and the request", got)
	}
	requireAudit(t, a, seen, "intake_request.accept", "success "+s.w.ID+` {"item_id": "`+item.ID+`", "request_id": "`+q.ID+`"}`)

	// The original stays, whatever happens to the work item.
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	s.permit(t, s.owner, s.flow, []matrixChange{allow(s.roles(t)["Owner"], edge)}, 200, "")
	if done, _ := s.submit(t, s.owner, item, edge, `"title":"Repaired"`, 200, ""); done.Status.Name != "Done" {
		t.Errorf("the work item is %+v, want it Done", done)
	}
	got := s.readRequest(t, s.owner, q.ID, 200, "")
	if got.Status.Kind != "accepted" || !got.UpdatedAt.Equal(accepted.UpdatedAt) || got.String() != "Sign-in fails through Bug report to List by accepting-asker" ||
		!slices.Equal(got.answered(), []string{`How bad "` + high + `"`, `Steps "Open the page"`}) || got.WorkItem.Title != "Repaired" {
		t.Errorf("the request is %+v, want the original, accepted", got)
	}
	s.requireDiscussion(t, asker, q.ID, "accepting: Since when? (question)", "accepting-asker: Monday")
	s.requireReviewed(t, asker, q.ID, "accepted under_review accepted by accepting", "resumed snoozed under_review by accepting",
		"snoozed under_review snoozed by accepting until 2040-01-01T00:00:00Z", "answered needs_information under_review by accepting-asker", "asked submitted needs_information by accepting: Since when?")
	s.reply(t, asker, q.ID, "Thanks", 201, "")
	s.triage(t, s.owner, got, "under_review", "", 409, "INTAKE_TRANSITION_NOT_ALLOWED")

	// Each of the two is only for those who may see it. The files stay with the request.
	mine := s.readRequest(t, asker, q.ID, 200, "")
	if mine.Status.Kind != "accepted" || mine.WorkItem != nil {
		t.Errorf("the author reads %+v, want it accepted without a word about the work item", mine)
	}
	apiHTTP(t, a.base, "GET", s.path("work-items/"+item.ID), "", asker, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "POST", s.requestPath(q.ID, "/attachments/"+file.ID+"/download-link"), "", asker, 200, "")
	if got := s.sourceRequest(t, worker, item.ID); got.SourceRequest != nil {
		t.Errorf("a member without a view of the intake learns of the request %+v", got.SourceRequest)
	}
	s.readRequest(t, worker, q.ID, 404, "NOT_FOUND")
	b, _ = apiHTTP(t, a.base, "GET", s.path("work-items/"+item.ID+"/attachments"), "", worker, 200, "")
	if files := decoded[attachments](t, b); len(files.Items) != 0 {
		t.Errorf("the work item has the files %+v, want none", files.Items)
	}
	s.assign(t, s.project.ID, workerID, s.role(t, "Reader", all("work_item.view", "intake.view")...))
	if got := s.sourceRequest(t, worker, item.ID); got.SourceRequest == nil || got.SourceRequest.ID != q.ID {
		t.Errorf("a reader of both learns of %+v, want the request", got.SourceRequest)
	}
}

// acceptedItem is what a work item says about the request that it was.
type acceptedItem struct {
	SourceRequest *struct{ ID, ProjectID, Title string }
	CustomFields  map[string]any
	values        map[string]string
}

func (s team) sourceRequest(t *testing.T, token, itemID string) acceptedItem {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+itemID), "", token, 200, "")
	i := decoded[acceptedItem](t, b)
	i.values = map[string]string{}
	for key, value := range i.CustomFields {
		if value != nil {
			i.values[key] = fmt.Sprint(value)
		}
	}
	return i
}

// testCorrectedAcceptance has the reviewer change what the work item gets.
func testCorrectedAcceptance(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "correcting", "COR")
	severity, effort, note := s.field(t, "severity", "Severity", "text", ""), s.field(t, "effort", "Effort", "number", ""), s.field(t, "note", "Note", "text", "")
	s.enable(t, "lists/"+s.list.ID, activation(severity, true, false, ""), activation(effort, true, false, ""), activation(note, true, false, `"Read me"`))
	bugs := s.team.list(t, s.project, "Bugs", "")
	s.enable(t, "lists/"+bugs.ID, activation(severity, true, false, ""), activation(effort, true, true, ""))
	f := s.newForm(t, "Report", "none", `{"fieldId":"`+severity.ID+`","label":"How bad"}`, `{"fieldId":"`+note.ID+`","label":"Remark"}`)
	q, _ := s.sendRequest(t, s.owner, f, "It is broken", answering(t, f, "How bad", `"Terrible"`, "Remark", `"Soon"`), 201, "")
	q = s.readRequest(t, s.owner, q.ID, 200, "")

	// The other list lacks one of the fields and requires another one.
	other := `"title":" Sign-in fails ","listId":"` + strings.ToUpper(bugs.ID) + `","description":"See the request"`
	_, _, b := s.accept(t, s.owner, q, other, 400, "VALIDATION_FAILED")
	requireFields(t, b, "customFields.effort", "customFields.note")
	accepted, _, _ := s.accept(t, s.owner, q, other+`,"statusId":"`+s.flow.status(t, "Pending")+`","customFields":{"note":null,"effort":"3","severity":"Minor"}`, 200, "")
	item := s.readItem(t, s.owner, accepted.WorkItem.ID)
	if item.Title != "Sign-in fails" || item.ListID != bugs.ID || *item.Description != "See the request" {
		t.Errorf("the work item is %+v, want what the reviewer said", item)
	}
	if got := s.sourceRequest(t, s.owner, item.ID).values; len(got) != 2 || got["effort"] != "3" || got["severity"] != "Minor" {
		t.Errorf("the custom fields are %v, want those of the reviewer", got)
	}
	if got := s.readRequest(t, s.owner, q.ID, 200, ""); got.String() != "It is broken through Report to List by correcting" || !slices.Equal(got.answered(), []string{`How bad "Terrible"`, `Remark "Soon"`}) {
		t.Errorf("the request is %+v, want the original", got)
	}
}

// testRefusedAcceptance requires that each failure names its reason and leaves the request as it was.
func testRefusedAcceptance(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "refusing", "REF")
	severity := s.field(t, "severity", "Severity", "select", `{"options":[{"name":"High","color":"#ff0000"},{"name":"Low","color":"#00ff00"}]}`)
	needed := s.field(t, "needed", "Needed", "text", "")
	s.enable(t, "lists/"+s.list.ID, activation(severity, true, false, ""))
	f := s.newForm(t, "Report", "none", `{"fieldId":"`+severity.ID+`","label":"How bad"}`)
	q, _ := s.sendRequest(t, s.owner, f, "Broken", answering(t, f, "How bad", `"`+severity.Config.Options[0].ID+`"`), 201, "")
	q = s.readRequest(t, s.owner, q.ID, 200, "")
	foreign, _ := s.team.project(t, s.owner, "FOR", selects(s.flow.ID), 201, "")
	inForeign := s.team.list(t, foreign, "Foreign", "")
	limitedID, limited := s.member(t, "refusing-limited")
	s.assign(t, s.project.ID, limitedID, s.role(t, "Limited", all("intake.view", "intake.triage", "folder.view", "work_item.view", "work_item.create")...))
	noFlow, _ := s.team.project(t, s.owner, "BARE", "", 201, "")
	bareForm, _ := s.addForm(t, s.owner, noFlow.ID, "Bare", s.team.list(t, noFlow, "Bare", "").ID, "", 201, "")
	b, _ := apiHTTP(t, a.base, "POST", s.formPath(noFlow.ID, "/"+bareForm.ID+"/requests"), `{"requestKey":"`+unknownID+`","title":"Bare"}`, s.owner, 201, "")
	bare := decoded[intakeRequest](t, b)
	// The list learns to require a field after the request, and the field loses the option of the answer.
	s.enable(t, "lists/"+s.list.ID, activation(severity, true, false, ""), activation(needed, true, true, ""))

	for _, c := range []struct {
		name, token, members string
		fields               []string
	}{
		{"a missing value", s.owner, "", []string{"customFields.needed"}},
		{"a value of the wrong type", s.owner, `"customFields":{"needed":"Yes","severity":"High"}`, []string{"customFields.severity"}},
		{"an unknown field", s.owner, `"customFields":{"needed":"Yes","unknown":"Yes"}`, []string{"customFields.unknown"}},
		{"a status in which no work starts", s.owner, `"customFields":{"needed":"Yes"},"statusId":"` + s.flow.status(t, "Done") + `"`, []string{"statusId"}},
		{"a list of another project", s.owner, `"customFields":{"needed":"Yes"},"listId":"` + inForeign.ID + `"`, []string{"listId"}},
		{"no list", s.owner, `"listId":"` + unknownID + `"`, []string{"listId"}},
		{"an empty title", s.owner, `"title":" "`, []string{"title"}},
		{"values that the reviewer may not set", limited, `"customFields":{"needed":"Yes"}`, []string{"customFields.needed", "customFields.severity"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, _, b := s.accept(t, c.token, q, c.members, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.fields...)
		})
	}
	s.accept(t, s.owner, bare, "", 409, "LIST_WITHOUT_WORKFLOW")
	s.redefine(t, s.owner, severity, `"config":{"options":[{"id":"`+severity.Config.Options[1].ID+`","name":"Low","color":"#00ff00"}]}`, 200, "")
	_, _, b = s.accept(t, s.owner, q, `"customFields":{"needed":"Yes"}`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "customFields.severity")
	if items := s.foundItems(t, s.owner, ""); len(items) != 0 {
		t.Errorf("the refusals made %+v, want no work item", items)
	}
	if got := s.readRequest(t, s.owner, q.ID, 200, ""); got.Status.Kind != "submitted" || !got.UpdatedAt.Equal(q.UpdatedAt) || got.WorkItem != nil {
		t.Errorf("the refusals leave %+v, want the request as it was", got)
	}
	s.requireReviewed(t, s.owner, q.ID)
	// The same request goes through once the reviewer fixes what was named.
	if accepted, created, _ := s.accept(t, s.owner, q, `"customFields":{"needed":"Yes","severity":null}`, 200, ""); !created || accepted.WorkItem.Key != "REF-1" {
		t.Errorf("accepted as %+v, want REF-1", accepted.WorkItem)
	}
}

// testAnsweredFieldRights has reviewers with different rights on the custom fields of the answers read and accept a request.
func testAnsweredFieldRights(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "answer-rights", "ANS")
	severity, note := s.field(t, "severity", "Severity", "text", ""), s.field(t, "note", "Note", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(severity, true, false, ""), activation(note, true, false, ""))
	secret := s.folder(t, s.project, "Secret", "")
	inSecret := s.team.list(t, s.project, "Hidden", secret.ID)
	f, _ := s.addForm(t, s.owner, s.project.ID, "Report", inSecret.ID, asking(`{"fieldId":"`+severity.ID+`","label":"How bad"}`, `{"fieldId":"`+note.ID+`","label":"Remark"}`, `{"type":"text","label":"Else"}`), 201, "")
	asked := answering(t, f, "How bad", `"Terrible"`, "Remark", `"Soon"`, "Else", `"No"`)
	_, asker := s.member(t, "answer-rights-asker", s.role(t, "Asker", all("intake.submit")...))
	q, _ := s.sendRequest(t, asker, f, "Broken", asked, 201, "")
	reviewing := all("intake.view", "intake.triage", "folder.view", "work_item.view", "work_item.create")
	editorOfNote := append(slices.Clone(reviewing), grant("view_field", "ALL", "severity"), grant("view_field", "ALL", "note"), grant("edit_field", "ALL", "note"))
	partlyID, partly := s.member(t, "answer-rights-partly", s.role(t, "Partly", editorOfNote...))
	_, hardly := s.member(t, "answer-rights-hardly", s.role(t, "Hardly", append(slices.Clone(reviewing), grant("view_field", "ALL", "title"))...))
	_, onlooker := s.member(t, "answer-rights-onlooker", s.role(t, "Onlooker", append(all("intake.view"), grant("view_field", "ALL", ""))...))
	requireRights := func(token, id string, want ...string) {
		t.Helper()
		got := []string{}
		for _, answer := range s.readRequest(t, token, id, 200, "").Answers {
			line := answer.Label
			if answer.CanViewField != nil {
				line += fmt.Sprintf(" view=%t", *answer.CanViewField)
			}
			if answer.CanEditField != nil {
				line += fmt.Sprintf(" edit=%t", *answer.CanEditField)
			}
			got = append(got, line)
		}
		if !slices.Equal(got, want) {
			t.Errorf("the rights on the fields are %q, want %q", got, want)
		}
	}
	requireRights(s.owner, q.ID, "How bad view=true edit=true", "Remark view=true edit=true", "Else")
	requireRights(partly, q.ID, "How bad view=true edit=false", "Remark view=true edit=true", "Else")
	requireRights(hardly, q.ID, "How bad view=false edit=false", "Remark view=false edit=false", "Else")
	// Whoever does not decide learns nothing.
	requireRights(onlooker, q.ID, "How bad", "Remark", "Else")
	requireRights(asker, q.ID, "How bad", "Remark", "Else")

	// The rights in the destination count, and those in the project for whoever does not reach it.
	secret, _ = s.restrict(t, s.owner, secret, true, 200, "")
	requireRights(partly, q.ID, "How bad view=true edit=false", "Remark view=true edit=true", "Else")
	s.assign(t, secret.ID, partlyID, s.role(t, "Inside", reviewing...))
	requireRights(partly, q.ID, "How bad view=false edit=false", "Remark view=false edit=false", "Else")
	s.restrict(t, s.owner, secret, false, 200, "")
	s.replace(t, s.owner, secret.ID, partlyID, nil, []workspaceRole{s.roles(t)["Inside"]}, 200, "")

	// Nobody loses an answer without a decision, and the trail names it.
	q = s.readRequest(t, partly, q.ID, 200, "")
	_, _, b := s.accept(t, partly, q, "", 400, "VALIDATION_FAILED")
	requireFields(t, b, "customFields.severity")
	seen := a.audited(t)
	accepted, _, _ := s.accept(t, partly, q, `"customFields":{"severity":null}`, 200, "")
	if got := s.sourceRequest(t, s.owner, accepted.WorkItem.ID).values; len(got) != 1 || got["note"] != "Soon" {
		t.Errorf("the custom fields are %v, want the note alone", got)
	}
	requireAudit(t, a, seen, "intake_request.accept", "success "+s.w.ID+` {"item_id": "`+accepted.WorkItem.ID+`", "request_id": "`+q.ID+`", "left_out_fields": ["severity"]}`)
}

// testRevokedDestination takes the destination away from a reviewer, by a role and by the Trash.
func testRevokedDestination(t *testing.T, a identityAdmin) {
	s := a.newIntakeTeam(t, "accept-revoking", "REV")
	secret := s.folder(t, s.project, "Secret", "")
	inSecret := s.team.list(t, s.project, "Hidden", secret.ID)
	f, _ := s.addForm(t, s.owner, s.project.ID, "Quiet", inSecret.ID, "", 201, "")
	q, _ := s.sendRequest(t, s.asker, f, "Quiet request", "", 201, "")
	reviewerID, reviewer := s.member(t, "accept-revoking-reviewer", s.roles(t)["Admin"])
	q = s.readRequest(t, reviewer, q.ID, 200, "")
	if q.Destination == nil {
		t.Fatal("the reviewer does not know the destination")
	}
	s.restrict(t, s.owner, secret, true, 200, "")
	_, _, b := s.accept(t, reviewer, q, "", 409, "INTAKE_DESTINATION_UNAVAILABLE")
	if strings.Contains(string(b), "Hidden") || strings.Contains(string(b), inSecret.ID) {
		t.Errorf("the refusal tells %s", b)
	}
	_, _, b = s.accept(t, reviewer, q, `"listId":"`+inSecret.ID+`"`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "listId")
	s.assign(t, secret.ID, reviewerID, s.role(t, "Onlooker", all("folder.view", "work_item.view")...))
	s.accept(t, reviewer, q, "", 409, "INTAKE_DESTINATION_UNAVAILABLE")

	deletion := s.discard(t, s.owner, "list", inSecret.ID)
	s.accept(t, s.owner, q, "", 409, "INTAKE_DESTINATION_UNAVAILABLE")
	s.restore(t, s.owner, deletion, "", 204, "")
	if got := s.readRequest(t, reviewer, q.ID, 200, ""); got.Status.Kind != "submitted" || !got.UpdatedAt.Equal(q.UpdatedAt) {
		t.Errorf("the refusals leave %+v, want the request as it was", got)
	}
	// Another list is a way out, and so is somebody who holds the right.
	accepted, _, _ := s.accept(t, reviewer, q, `"listId":"`+s.list.ID+`"`, 200, "")
	if item := s.readItem(t, reviewer, accepted.WorkItem.ID); item.ListID != s.list.ID {
		t.Errorf("the work item is in %s, want the list that the reviewer chose", item.ListID)
	}
	second, _ := s.sendRequest(t, s.asker, f, "Second", "", 201, "")
	accepted, _, _ = s.accept(t, s.owner, s.readRequest(t, s.owner, second.ID, 200, ""), "", 200, "")
	// The reviewer learns that it was accepted, and not into what.
	repeated, created, b := s.accept(t, reviewer, second, "", 200, "")
	if created || repeated.Status.Kind != "accepted" {
		t.Errorf("the late acceptance answers %s, want the former one", b)
	}
	if repeated.WorkItem == nil || repeated.WorkItem.ID != accepted.WorkItem.ID {
		t.Errorf("the onlooker finds %+v, want the work item that they may view", repeated.WorkItem)
	}
}

// testCompetingAcceptances lets two reviewers accept one request at the same moment.
func testCompetingAcceptances(t *testing.T, a identityAdmin) {
	s := a.newIntakeTeam(t, "accept-racing", "WIN")
	_, second := s.member(t, "accept-racing-second", s.roles(t)["Admin"])
	q := s.asked(t, "Once")
	release := s.state.HoldRow(t, "workspaces", s.w.ID)
	type result struct {
		Request   intakeRequest
		IsCreated bool
	}
	results := make([]result, 2)
	var sending sync.WaitGroup
	for i, token := range []string{s.owner, second} {
		sending.Go(func() {
			status, b, err := sendHTTP(t.Context(), a.base, "POST", s.requestPath(q.ID, "/accept"), fmt.Sprintf(`{"updatedAt":%q,"title":"Reviewer %d"}`, written(q.UpdatedAt), i), token)
			if err != nil || status != 200 || json.Unmarshal(b, &results[i]) != nil {
				t.Errorf("reviewer %d gets %d %s %v, want 200", i, status, b, err)
			}
		})
	}
	s.state.AwaitBlocked(t, 2)
	release()
	sending.Wait()
	if results[0].IsCreated == results[1].IsCreated {
		t.Errorf("the reviewers created %t and %t, want one of them", results[0].IsCreated, results[1].IsCreated)
	}
	items := s.foundItems(t, s.owner, "")
	if len(items) != 1 || items[0].Key != "WIN-1" {
		t.Fatalf("there are the work items %+v, want WIN-1 alone", items)
	}
	for i, r := range results {
		if r.Request.Status.Kind != "accepted" || r.Request.WorkItem == nil || r.Request.WorkItem.ID != items[0].ID {
			t.Errorf("reviewer %d learns of %+v, want the one work item", i, r.Request.WorkItem)
		}
	}
	// A retry finds the same, also with other wishes and an old view of the request.
	again, created, _ := s.accept(t, s.owner, q, `"title":"Again","listId":"`+unknownID+`"`, 200, "")
	if created || again.WorkItem.ID != items[0].ID || again.WorkItem.Title != items[0].Title {
		t.Errorf("the retry answers %+v, want the first work item", again.WorkItem)
	}
	b, _ := apiHTTP(t, a.base, "GET", s.requestPath(q.ID, "/history"), "", s.owner, 200, "")
	if entries := decoded[[]struct{ Kind string }](t, b); len(entries) != 1 || entries[0].Kind != "accepted" {
		t.Errorf("the history is %s, want one acceptance", b)
	}
	if next := s.newItem(t, s.list.ID, "Next", ""); next.Key != "WIN-2" {
		t.Errorf("the next key is %s, want WIN-2", next.Key)
	}
}

// testBrokenAcceptance has the database refuse the last record, after the work item is stored.
func testBrokenAcceptance(t *testing.T, a identityAdmin) {
	s := a.newIntakeTeam(t, "breaking", "BRK")
	q := s.asked(t, "Whole or not")
	repair := s.state.FailRows(t, "INSERT", "intake_request_events")
	s.accept(t, s.owner, q, "", 500, "INTERNAL_ERROR")
	repair()
	if items := s.foundItems(t, s.owner, ""); len(items) != 0 {
		t.Errorf("the broken acceptance left %+v, want nothing", items)
	}
	if got := s.readRequest(t, s.owner, q.ID, 200, ""); got.Status.Kind != "submitted" || !got.UpdatedAt.Equal(q.UpdatedAt) {
		t.Errorf("the broken acceptance left the request %+v", got)
	}
	if accepted, created, _ := s.accept(t, s.owner, q, "", 200, ""); !created || accepted.WorkItem.Key != "BRK-1" {
		t.Errorf("accepted as %+v, want BRK-1", accepted.WorkItem)
	}
}

// testEndOfAcceptedItem deletes the work item, the project and the list behind a request.
func testEndOfAcceptedItem(t *testing.T, a identityAdmin) {
	s := a.newIntakeTeam(t, "accept-ending", "END")
	q := s.asked(t, "Short-lived")
	accepted, _, _ := s.accept(t, s.owner, q, "", 200, "")
	require := func(when string, linked bool) {
		t.Helper()
		got := s.readRequest(t, s.owner, q.ID, 200, "")
		if got.Status.Kind != "accepted" || (got.WorkItem != nil) != linked || !got.UpdatedAt.Equal(accepted.UpdatedAt) {
			t.Errorf("%s the request is %s with %+v, want it accepted, with its work item = %t", when, got.Status.Kind, got.WorkItem, linked)
		}
	}
	deletion := s.discard(t, s.owner, "work_item", accepted.WorkItem.ID)
	require("after the deletion", false)
	s.restore(t, s.owner, deletion, "", 204, "")
	require("after the restoration", true)
	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", accepted.WorkItem.ID), 204, "")
	require("after the purge", false)
	if _, created, _ := s.accept(t, s.owner, accepted, "", 200, ""); created || len(s.foundItems(t, s.owner, "")) != 0 {
		t.Error("the request became another work item after the purge")
	}

	// The work item outlives the project of its request elsewhere, and a purge takes the whole review along.
	moved := s.asked(t, "Moved")
	accepted, _, _ = s.accept(t, s.owner, moved, "", 200, "")
	gone := s.discard(t, s.owner, "project", s.project.ID)
	s.readRequest(t, s.owner, moved.ID, 404, "NOT_FOUND")
	s.triage(t, s.owner, moved, "under_review", "", 404, "NOT_FOUND")
	s.accept(t, s.owner, moved, "", 404, "NOT_FOUND")
	s.reply(t, s.asker, moved.ID, "Hello", 404, "NOT_FOUND")
	s.restore(t, s.owner, gone, "", 204, "")
	if got := s.readRequest(t, s.owner, moved.ID, 200, ""); got.WorkItem == nil || got.WorkItem.ID != accepted.WorkItem.ID {
		t.Errorf("after the return the request names %+v, want its work item", got.WorkItem)
	}
	s.purge(t, s.owner, s.discard(t, s.owner, "project", s.project.ID), 204, "")
	s.readRequest(t, s.owner, moved.ID, 404, "NOT_FOUND")
}

// testIntakeNotifications tells each side of a request what the other one did.
func testIntakeNotifications(t *testing.T, a identityAdmin) {
	s := a.newIntakeTeam(t, "telling", "TELL")
	_, idle := s.member(t, "telling-idle", s.roles(t)["Admin"])
	adaID, ada := s.member(t, "telling-ada", s.roles(t)["Admin"])
	q := s.asked(t, "Slow page")
	s.settle(t)
	s.requireInbox(t, s.owner, "all")
	q, _ = s.triage(t, s.owner, q, "under_review", "", 200, "")
	q, _ = s.triage(t, ada, q, "needs_information", `"message":"Which page?"`, 200, "")
	s.settle(t)
	s.requireInbox(t, s.asker, "all", "intake_message by telling-ada on the request Slow page: needs_information Needs Information")
	s.reply(t, s.asker, q.ID, "All of them", 201, "")
	s.settle(t)
	// Those who took part hear of the answer.
	const answered = "intake_message by telling-asker on the request Slow page: under_review Under Review"
	s.requireInbox(t, s.owner, "all", answered)
	s.requireInbox(t, ada, "all", answered)
	s.requireInbox(t, idle, "all")
	q = s.readRequest(t, s.owner, q.ID, 200, "")
	s.accept(t, s.owner, q, "", 200, "")
	s.settle(t)
	s.requireInbox(t, s.asker, "all", "intake_decided by telling on the request Slow page: accepted Accepted | intake_message by telling-ada on the request Slow page: accepted Accepted")
	s.requireCounts(t, s.asker, inboxCounts{All: 2, Unread: 2})
	entry := s.inbox(t, s.asker, "").Items[0]
	if n := entry.Notifications[0]; entry.GroupKey != "request:"+q.ID || n.IntakeRequest.ID != q.ID || n.IntakeRequest.ProjectID != s.project.ID || n.Item != nil || n.Page != nil {
		t.Errorf("the entry is %+v, want one about the request alone", entry)
	}
	s.sort(t, s.asker, `{"groupKeys":["`+entry.GroupKey+`"],"isRead":true}`, inboxCounts{})

	// Without a view of the request a notification is gone, and it returns with that.
	s.replace(t, s.owner, s.w.ID, adaID, []workspaceRole{s.roles(t)["Member"]}, []workspaceRole{s.roles(t)["Admin"]}, 200, "")
	s.requireInbox(t, ada, "all")
	s.requireCounts(t, ada, inboxCounts{})
	s.replace(t, s.owner, s.w.ID, adaID, []workspaceRole{s.roles(t)["Admin"]}, []workspaceRole{s.roles(t)["Member"]}, 200, "")
	s.requireCounts(t, ada, inboxCounts{All: 1, Unread: 1})
	gone := s.discard(t, s.owner, "project", s.project.ID)
	s.requireInbox(t, ada, "all")
	s.requireInbox(t, s.asker, "all")
	s.restore(t, s.owner, gone, "", 204, "")
	if got := s.inbox(t, s.asker, "").Items; len(got) != 1 || got[0].Count != 2 {
		t.Errorf("after the return the inbox has %+v, want the entry with both", got)
	}
}

func testReviewInOpenViews(t *testing.T, a identityAdmin) {
	s := a.newIntakeTeam(t, "review-watching", "SEE")
	q := s.asked(t, "Watched")
	w := watch(t, a.base, s.owner, s.w.ID)
	q, _ = s.triage(t, s.owner, q, "needs_information", `"message":"Which?"`, 200, "")
	w.expectRefresh(t, s.team)
	s.reply(t, s.owner, q.ID, "This one?", 201, "")
	w.expectRefresh(t, s.team)
}

// testUnsubmittedRequests lists what somebody began and did not hand over.
func testUnsubmittedRequests(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "beginning", "BEGIN")
	f := s.newForm(t, "Report", "optional")
	_, ada := s.member(t, "beginning-ada", s.roles(t)["Member"])
	s.sendRequest(t, ada, f, "Older", `"withAttachments":true`, 201, "")
	s.sendRequest(t, ada, f, "Newer", `"withAttachments":true`, 201, "")
	s.sendRequest(t, ada, f, "Sent", "", 201, "")
	s.requireQueue(t, ada, "?unsubmitted=true", 2, "Newer through Report to List by beginning-ada unsubmitted", "Older through Report to List by beginning-ada unsubmitted")
	s.requireQueue(t, ada, "?mine=true", 1, "Sent through Report to List by beginning-ada")
	// It is nobody else's business.
	s.requireQueue(t, s.owner, "?unsubmitted=true", 0)
}

// testWayToIntake has somebody who holds nothing in a project but its intake find it.
func testWayToIntake(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "leading", "WAY")
	private, _ := s.team.project(t, s.owner, "QUIET", "", 201, "")
	id, token := s.member(t, "leading-asker")
	s.assign(t, s.project.ID, id, s.role(t, "Asker", all("intake.submit")...))
	b, _ := apiHTTP(t, a.base, "GET", s.path("tree"), "", token, 200, "")
	tree := decoded[struct {
		Projects []struct {
			ID, Name, Identifier string
			PathOnly             bool
			Permissions          []string
			ListCount            *int
			Features             []struct{ Key string }
		}
		Nodes, Pages []json.RawMessage
	}](t, b)
	if len(tree.Projects) != 1 || len(tree.Nodes) != 0 || len(tree.Pages) != 0 {
		t.Fatalf("the tree is %s, want the one project without anything in it", b)
	}
	if p := tree.Projects[0]; p.ID != s.project.ID || !p.PathOnly || p.Identifier != "WAY" || p.Name != s.project.Name || !slices.Equal(p.Permissions, []string{"intake.submit"}) || p.ListCount != nil || len(p.Features) != 1 || p.Features[0].Key != "intake" {
		t.Errorf("the project is %s, want its name and its intake", b)
	}
	b, _ = apiHTTP(t, a.base, "GET", s.path("project-addresses/way"), "", token, 200, "")
	found := decoded[struct {
		ID, Identifier, LeadID, WorkflowID, TimeZone string
		IsLimited                                    bool
		WorkItemCount                                *int
		Permissions                                  []string
		Features                                     []struct{ Key string }
	}](t, b)
	if found.ID != s.project.ID || found.Identifier != "WAY" || !found.IsLimited || found.LeadID != "" || found.WorkflowID != "" || found.WorkItemCount != nil || !slices.Equal(found.Permissions, []string{"intake.submit"}) || len(found.Features) != 1 {
		t.Errorf("the address leads to %s, want the limited project", b)
	}
	apiHTTP(t, a.base, "GET", s.path("projects/"+s.project.ID), "", token, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", s.path("project-addresses/quiet"), "", token, 404, "NOT_FOUND")
	b, _ = apiHTTP(t, a.base, "GET", s.path("project-addresses/quiet"), "", s.owner, 200, "")
	if got := decoded[struct {
		ID        string
		IsLimited bool
	}](t, b); got.ID != private.ID || got.IsLimited {
		t.Errorf("the owner finds %s, want the whole project", b)
	}
}

// testLongIntakeHistory reads a history that is longer than one reply.
func testLongIntakeHistory(t *testing.T, a identityAdmin) {
	s := a.newIntakeTeam(t, "long-history", "LONG")
	q := s.asked(t, "Moved")
	q, _ = s.triage(t, s.owner, q, "under_review", "", 200, "")
	s.triage(t, s.owner, q, "rejected", `"message":"No"`, 200, "")
	a.state.RepeatIntakeEvents(t, q.ID, 200)
	want := append([]string{"rejected under_review rejected by long-history: No", "moved submitted under_review by long-history"}, slices.Repeat([]string{"moved submitted under_review: Older"}, 198)...)
	s.requireReviewed(t, s.owner, q.ID, want...)
}
