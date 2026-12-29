package migration_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// automationRun is a run as one reader finds it in a history.
type automationRun struct {
	ID   string
	Rule struct {
		ID, Name            string
		IsHidden, IsDeleted bool
		Place               *rulePlace
		UpdatedAt           *time.Time
	}
	WorkItem               struct{ ID, Key, Title string }
	IdentityID, ActivityID string
	Trigger                json.RawMessage
	HappenedAt             time.Time
	Initiator              *person
	State, Reason          string
	FinishedAt             *time.Time
}

// runDetails is one run in full.
type runDetails struct {
	Run        automationRun
	Definition json.RawMessage
	Withheld   []string
	Chain      []struct {
		RunID, RuleID, RuleName string
		IsHidden                bool
	}
	Actions []struct {
		State, Reason string
		Attempt       int
		FinishedAt    *time.Time
		IsHidden      bool
	}
	Attempts []struct {
		Number          int
		StartedAt       time.Time
		FinishedAt      *time.Time
		Outcome         string
		StoppedAtAction *int
	}
}

// testAutomationHistory reads what became of the runs of rules, on a server of its own.
func testAutomationHistory(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("from a change to its rule", func(t *testing.T) { testTracedRun(t, a) })
	t.Run("every outcome", func(t *testing.T) { testRunOutcomes(t, a) })
	t.Run("what led to a run", func(t *testing.T) { testRunChains(t, a) })
	t.Run("several attempts", func(t *testing.T) { testRunAttempts(t, a) })
	t.Run("the last attempt", func(t *testing.T) { testLostRuns(t, a) })
	t.Run("revoked rights", func(t *testing.T) { testRevokedHistory(t, a) })
	t.Run("the rule of another place", func(t *testing.T) { testHiddenRunRules(t, a) })
	t.Run("the name of a rule elsewhere", func(t *testing.T) { testHiddenRuleNames(t, a) })
	t.Run("a deleted field", func(t *testing.T) { testForgottenFields(t, a) })
	t.Run("a deleted rule", func(t *testing.T) { testOutlivedRules(t, a) })
	t.Run("pages", func(t *testing.T) { testRunPages(t, a) })
	t.Run("open views", func(t *testing.T) { testLiveRuns(t, a) })
}

// runs returns a page of a history, such as "work-items/<ID>", and the cursor of the next one.
func (s team) runs(t *testing.T, token, of, query string, status int, code string) ([]automationRun, string) {
	t.Helper()
	path := "/automation-runs?"
	if strings.HasPrefix(of, "automation-rules/") {
		path = "/runs?"
	}
	b, _ := apiHTTP(t, s.base, "GET", s.path(of+path+query), "", token, status, code)
	page := decoded[struct {
		Items      []automationRun
		NextCursor string
	}](t, b)
	return page.Items, page.NextCursor
}

func (s team) readRun(t *testing.T, token, id string, status int, code string) (runDetails, string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("automation-runs/"+id), "", token, status, code)
	return decoded[runDetails](t, b), string(b)
}

// describe writes the run with its outcome, such as "Handoff on HAND-1: skipped loop".
func (r automationRun) describe() string {
	name := r.Rule.Name
	if r.Rule.IsHidden {
		name = "hidden"
	}
	return strings.TrimSpace(name + " on " + r.WorkItem.Key + ": " + r.State + " " + r.Reason)
}

// results writes what became of each action, such as "1 done, 1 failed INVALID_SCHEDULE, skipped",
// each result with its attempt.
func (d runDetails) results() string {
	var words []string
	for _, a := range d.Actions {
		word := strings.TrimSpace(a.State + " " + a.Reason)
		if a.IsHidden {
			word = "hidden"
		}
		if a.Attempt > 0 {
			word = fmt.Sprint(a.Attempt, " ", word)
		}
		if (a.FinishedAt != nil) != (a.Attempt > 0) {
			word += " at a wrong time"
		}
		words = append(words, word)
	}
	return strings.Join(words, ", ")
}

// tries writes how each attempt ended, such as "error at 1, finished".
func (d runDetails) tries() string {
	var words []string
	for i, a := range d.Attempts {
		word := a.Outcome
		if a.StoppedAtAction != nil {
			word += fmt.Sprint(" at ", *a.StoppedAtAction)
		}
		if a.Number != i+1 || a.StartedAt.IsZero() {
			word += " in disorder"
		}
		words = append(words, word)
	}
	return strings.Join(words, ", ")
}

// chained writes the rules that ran before, the first one first.
func (d runDetails) chained() string {
	var words []string
	for _, c := range d.Chain {
		if c.IsHidden {
			words = append(words, "hidden"+c.RunID+c.RuleID+c.RuleName)
			continue
		}
		words = append(words, c.RuleName)
	}
	return strings.Join(words, ", ")
}

func (s team) requireRuns(t *testing.T, token, of string, want ...string) []automationRun {
	t.Helper()
	found, _ := s.runs(t, token, of, "limit=100", 200, "")
	got := []string{}
	for _, r := range found {
		got = append(got, r.describe())
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Fatalf("the runs of %s are %q, want %q", of, got, want)
	}
	return found
}

// testTracedRun follows what a rule did back to the run, the rule and who began it.
func testTracedRun(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "history-trace", "TRACE")
	rule := h.newHandoffRule(t)
	bug := h.newBug(t, "Crash")
	h.settle(t)
	h.submit(t, h.developer, bug, h.edge, "", 200, "")
	h.settle(t)
	h.requireHandedOff(t, bug, h.transitionDay(t, bug.ID))
	entries, _ := h.history(t, h.owner, bug.ID, "limit=100")
	source, event := entries[0].Automation, entries[3]

	got, _ := h.readRun(t, h.owner, strings.ToUpper(source.RunID), 200, "")
	r := got.Run
	if r.ID != source.RunID || r.describe() != "Handoff on TRACE-1: done" || r.WorkItem.ID != bug.ID || r.WorkItem.Title != "Crash" {
		t.Errorf("the run is %+v, want the finished one about the bug", r)
	}
	if r.Rule.ID != rule.ID || r.Rule.IsDeleted || r.Rule.Place == nil || *r.Rule.Place != (rulePlace{"project", h.project.ID, "TRACE"}) || r.Rule.UpdatedAt == nil || !r.Rule.UpdatedAt.Equal(*rule.UpdatedAt) {
		t.Errorf("the rule is %+v, want that of the project as it was", r.Rule)
	}
	if r.Initiator == nil || r.Initiator.Name != "history-trace-dev" || r.IdentityID != source.IdentityID || r.ActivityID != event.ID || !r.HappenedAt.Equal(event.At) || r.FinishedAt == nil || r.FinishedAt.Before(r.HappenedAt) {
		t.Errorf("the run is %+v, want both actors, the transition and its times", r)
	}
	if !sameJSON(t, r.Trigger, entering(h.edge.ToStatusID)) || !sameJSON(t, got.Definition, string(rule.Definition)) || len(got.Withheld) != 0 {
		t.Errorf("the run was defined by %s without %q, want %s", got.Definition, got.Withheld, rule.Definition)
	}
	if got.results() != "1 done, 1 done, 1 done, 1 done" || got.tries() != "finished" || got.chained() != "" {
		t.Errorf("the run went %q in %q after %q, want four actions in one attempt", got.results(), got.tries(), got.chained())
	}
	h.requireRuns(t, h.owner, "automation-rules/"+r.Rule.ID, "Handoff on TRACE-1: done")
	h.requireRuns(t, h.owner, "work-items/"+bug.ID, "Handoff on TRACE-1: done")
	comment := h.threads(t, h.owner, bug.ID, "").Items[0].Comment
	notified := h.inbox(t, h.lead, "").Items[0].Notifications[0]
	if comment.Automation.RunID != r.ID || notified.Automation.RunID != r.ID {
		t.Errorf("the comment is of %+v and the notification of %+v, want the run %s", comment.Automation, notified.Automation, r.ID)
	}
}

// latestRun returns the newest run about the work item in full, as the owner finds it.
func (s team) latestRun(t *testing.T, itemID string) runDetails {
	t.Helper()
	found, _ := s.runs(t, s.owner, "work-items/"+itemID, "limit=1", 200, "")
	if len(found) != 1 {
		t.Fatal("the work item has no run")
	}
	d, _ := s.readRun(t, s.owner, found[0].ID, 200, "")
	return d
}

func (d runDetails) require(t *testing.T, outcome, results, tries string) {
	t.Helper()
	if got := d.Run.describe(); got != outcome || d.results() != results || d.tries() != tries {
		t.Errorf("the run ended as %q with %q in %q, want %q with %q in %q", got, d.results(), d.tries(), outcome, results, tries)
	}
}

// testRunOutcomes tells apart why a rule did nothing, or not everything.
func testRunOutcomes(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "history-outcomes", "WHY")
	excluded := h.team.list(t, h.project, "Excluded", "")
	definition := acting(entering(h.edge.ToStatusID), condition("priority", "is_any_of", word(h.priority)), remarkingOn("Ready"), dueTomorrow)
	rule := h.newRule(t, "Ready", ofPlace("project", h.project.ID), `"enabled":true`, `"exclusions":[{`+ofPlace("list", excluded.ID)+`}]`, definition, handingOff())
	h.settle(t)
	enter := func(listID, members string) workItem {
		t.Helper()
		item := h.newItem(t, listID, "Item", members)
		h.submit(t, h.owner, item, h.edge, "", 200, "")
		return item
	}
	urgent := `"priorityId":"` + h.priority + `"`

	h.settle(t)
	left := enter(excluded.ID, urgent)
	h.latestRun(t, left.ID).require(t, "Ready on WHY-1: skipped excluded", "skipped, skipped", "")
	h.requireThreads(t, h.owner, left.ID)
	calm := enter(h.list.ID, `"priorityId":""`)
	h.settle(t)
	h.latestRun(t, calm.ID).require(t, "Ready on WHY-2: skipped conditions_not_met", "skipped, skipped", "finished")
	// It starts after the day on which it would be due.
	late := enter(h.list.ID, urgent+`,"startDate":"2041-01-01"`)
	h.settle(t)
	h.latestRun(t, late.ID).require(t, "Ready on WHY-3: failed", "1 done, 1 failed INVALID_DUE_DATE", "finished")

	a.state.DelayEvents(t, "automation.run")
	changed := enter(h.list.ID, urgent)
	h.latestRun(t, changed.ID).require(t, "Ready on WHY-4: pending", "pending, pending", "")
	h.editItem(t, h.owner, h.readItem(t, h.owner, changed.ID), `"priorityId":""`, 200, "")
	a.state.MakeAllDue(t, "automation.run")
	h.settle(t)
	h.latestRun(t, changed.ID).require(t, "Ready on WHY-4: skipped conditions_not_met", "skipped, skipped", "finished")
	stopped := enter(h.list.ID, urgent)
	rule, _ = h.editRule(t, h.owner, rule, `"enabled":false`, 200, "")
	off := enter(h.list.ID, urgent)
	a.state.MakeAllDue(t, "automation.run")
	h.settle(t)
	h.latestRun(t, stopped.ID).require(t, "Ready on WHY-5: skipped rule_disabled", "skipped, skipped", "finished")
	h.latestRun(t, off.ID).require(t, "Ready on WHY-6: skipped rule_disabled", "skipped, skipped", "")
	h.requireThreads(t, h.owner, off.ID)
	h.requireRuns(t, h.owner, "automation-rules/"+rule.ID, "Ready on WHY-6: skipped rule_disabled", "Ready on WHY-5: skipped rule_disabled", "Ready on WHY-4: skipped conditions_not_met",
		"Ready on WHY-3: failed", "Ready on WHY-2: skipped conditions_not_met", "Ready on WHY-1: skipped excluded")
}

// testRunChains follows rules that start each other until the loop check ends that.
func testRunChains(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "history-chains", "CHAIN")
	h.newRule(t, "Staff", `"enabled":true`, acting(onChange("due_date"), "", assigning(h.qaID)), handingOff())
	h.newRule(t, "Plan", ofPlace("project", h.project.ID), `"enabled":true`, acting(onChange("assignees"), "", `{"kind":"set_due_date","days":5}`), handingOff())
	item := h.newItem(t, h.list.ID, "Plan", "")
	h.editItem(t, h.owner, item, `"dueDate":"2031-01-01"`, 200, "")
	h.settle(t)
	found := h.requireRuns(t, h.owner, "work-items/"+item.ID, "Staff on CHAIN-1: skipped loop", "Plan on CHAIN-1: done", "Staff on CHAIN-1: done")
	stopped, _ := h.readRun(t, h.owner, found[0].ID, 200, "")
	if stopped.chained() != "Staff, Plan" || stopped.Chain[0].RunID != found[2].ID || stopped.Chain[1].RunID != found[1].ID || stopped.tries() != "" || stopped.results() != "skipped" {
		t.Errorf("the last run is %+v, want it stopped after the two others", stopped)
	}
	for _, r := range found {
		if r.Initiator == nil || r.Initiator.Name != "history-chains" {
			t.Errorf("the run %s began with %+v, want the person whose change began it all", r.describe(), r.Initiator)
		}
	}

	// Who may see only the rules of the project does not learn which others there are.
	leadID, lead := h.member(t, "history-chains-local")
	h.assign(t, h.project.ID, leadID, h.role(t, "Local", all("folder.view", "work_item.view", "work_item.view_field", "automation.view")...))
	second, body := h.readRun(t, lead, found[1].ID, 200, "")
	if second.chained() != "hidden" || second.Run.describe() != "Plan on CHAIN-1: done" || strings.Contains(body, "Staff") {
		t.Errorf("the lead of the project reads %s, want the rule that began it hidden", body)
	}
}

// testRunAttempts keeps what the earlier attempts of a run did.
func testRunAttempts(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "history-attempts", "TRY")
	h.newRule(t, "Handoff", `"enabled":true`, acting(entering(h.edge.ToStatusID), "", dueTomorrow, remarkingOn("Ready"), assigning(h.qaID), notifying(h.leadID)), handingOff())
	bug := h.newBug(t, "Crash")
	h.settle(t)
	repair := a.state.FailRows(t, "INSERT", "work_item_assignees")
	h.submit(t, h.developer, bug, h.edge, "", 200, "")
	event := a.state.LatestEventOf(t, "automation.run")
	h.awaitRetry(t, event, 1)
	first := h.latestRun(t, bug.ID)
	first.require(t, "Handoff on TRY-1: pending", "1 done, 1 done, pending, pending", "error at 2")
	a.state.MakeOutboxDue(t, event)
	h.awaitRetry(t, event, 2)
	repair()
	a.state.MakeOutboxDue(t, event)
	h.settle(t)
	last := h.latestRun(t, bug.ID)
	last.require(t, "Handoff on TRY-1: done", "1 done, 1 done, 3 done, 3 done", "error at 2, error at 2, finished")
	if !last.Actions[0].FinishedAt.Equal(*first.Actions[0].FinishedAt) || !last.Attempts[0].StartedAt.Equal(first.Attempts[0].StartedAt) || !last.Attempts[0].FinishedAt.Equal(*first.Attempts[0].FinishedAt) {
		t.Errorf("the first attempt is %+v now, want %+v", last, first)
	}
}

// testLostRuns has no attempt finish the run, because of an error or because each worker stops
// without a word.
func testLostRuns(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "history-lost", "LOST")
	h.newRule(t, "Handoff", `"enabled":true`, acting(entering(h.edge.ToStatusID), "", remarkingOn("Ready"), assigning(h.qaID), dueTomorrow), handingOff())
	h.settle(t)
	fail := func(title string) (workItem, string) {
		t.Helper()
		bug := h.newBug(t, title)
		h.submit(t, h.developer, bug, h.edge, "", 200, "")
		event := a.state.LatestEventOf(t, "automation.run")
		h.awaitRetry(t, event, 1)
		return bug, event
	}
	repair := a.state.FailRows(t, "INSERT", "work_item_assignees")
	bug, event := fail("Error")
	for attempt := 2; attempt < 5; attempt++ {
		a.state.MakeOutboxDue(t, event)
		h.awaitRetry(t, event, attempt)
	}
	a.state.MakeOutboxDue(t, event)
	h.settle(t)
	h.latestRun(t, bug.ID).require(t, "Handoff on LOST-1: failed attempts_exhausted", "1 done, failed attempts_exhausted, skipped", "error at 1, error at 1, error at 1, error at 1, error at 1")

	// The worker of the last attempt dies, and at first nobody can store that the run failed.
	bug, event = fail("Killed")
	repair()
	repair = a.state.FailRows(t, "UPDATE", "automation_runs")
	a.state.LoseLastAttempt(t, event, bug.ID)
	h.awaitRetry(t, event, 6)
	h.latestRun(t, bug.ID).require(t, "Handoff on LOST-2: pending", "1 done, pending, pending", "running")
	repair()
	a.state.MakeOutboxDue(t, event)
	h.settle(t)
	h.latestRun(t, bug.ID).require(t, "Handoff on LOST-2: failed attempts_exhausted", "1 done, failed attempts_exhausted, skipped", "lost at 1")
	h.requireThreads(t, h.owner, bug.ID, "Ready")
	if e, _ := a.state.OutboxEvent(t, event); e.State != "failed" || e.LastError != "attempts_exhausted" {
		t.Errorf("the event is %+v, want it given up", e)
	}
}

// testRevokedHistory reopens a history after each loss of a right.
func testRevokedHistory(t *testing.T, a identityAdmin) {
	h, elsewhere := a.newDesk(t, "history-revoked", "GONE"), a.newTeam(t, "history-elsewhere")
	rule := h.newHandoffRule(t)
	h.newRule(t, "Triage", `"enabled":true`, acting(onChange("priority"), "", remarkingOn("Triaged")), handingOff())
	bug := h.newItem(t, h.list.ID, "Crash", `"startDate":"2041-01-01","typeId":"`+h.bugType+`","priorityId":"`+h.priority+`"`)
	calm := h.newItem(t, h.list.ID, "Wish", `"typeId":"`+h.bugType+`","priorityId":""`)
	h.settle(t)
	h.submit(t, h.developer, bug, h.edge, "", 200, "")
	h.submit(t, h.developer, calm, h.edge, "", 200, "")
	h.settle(t)
	h.editItem(t, h.owner, h.readItem(t, h.owner, calm.ID), `"priorityId":"`+h.priority+`"`, 200, "")
	h.settle(t)
	basics := all("folder.view", "work_item.view", "automation.view")
	views := func(keys ...string) []roleGrant {
		grants := slices.Clone(basics)
		for _, key := range keys {
			grants = append(grants, grant("view_field", "ALL", key))
		}
		return grants
	}
	role := h.role(t, "Reader", views("")...)
	_, reader := h.member(t, "history-revoked-reader", role)
	hold := func(grants []roleGrant) {
		t.Helper()
		role = h.edit(t, h.owner, role, granting(grants...), 200, "")
	}
	ofRule, ofBug, ofCalm := "automation-rules/"+rule.ID, "work-items/"+bug.ID, "work-items/"+calm.ID
	h.requireRuns(t, reader, ofRule, "Handoff on GONE-2: skipped conditions_not_met", "Handoff on GONE-1: failed")
	triaged := h.requireRuns(t, reader, ofCalm, "Triage on GONE-2: done", "Handoff on GONE-2: skipped conditions_not_met")[0]
	failed := h.requireRuns(t, reader, ofBug, "Handoff on GONE-1: failed")[0]
	whole, _ := h.readRun(t, reader, failed.ID, 200, "")
	whole.require(t, "Handoff on GONE-1: failed", "1 done, 1 done, 1 done, 1 failed INVALID_DUE_DATE", "finished")

	// Without the start date nobody may learn that it refused the due date.
	hold(views("type", "priority", "assignees", "primary_assignee", "due_date"))
	partly, body := h.readRun(t, reader, failed.ID, 200, "")
	partly.require(t, "Handoff on GONE-1: withheld", "1 done, 1 done, 1 done, hidden", "")
	if strings.Contains(body, "INVALID_DUE_DATE") || strings.Contains(body, `"failed"`) || partly.Run.FinishedAt != nil {
		t.Errorf("the reader without start dates reads %s, want no failure", body)
	}

	// Without the priority nobody may learn what the filter found, nor that the priority changed.
	hold(views("type", "assignees", "primary_assignee", "due_date", "start_date"))
	h.requireRuns(t, reader, ofRule, "Handoff on GONE-2: withheld", "Handoff on GONE-1: withheld")
	h.requireRuns(t, reader, ofCalm, "Handoff on GONE-2: withheld")
	h.readRun(t, reader, triaged.ID, 404, "NOT_FOUND")
	blind, body := h.readRun(t, reader, failed.ID, 200, "")
	blind.require(t, "Handoff on GONE-1: withheld", "hidden, hidden, hidden, hidden", "")
	if !slices.Equal(blind.Withheld, []string{"definition.filter"}) || strings.Contains(body, h.priority) || !strings.Contains(body, "Ready for QA") {
		t.Errorf("the reader without priorities reads %s, want the rule without its filter", body)
	}
	found, _ := apiHTTP(t, h.base, "GET", h.path(ofRule), "", reader, 200, "")
	matches := h.matchesOf(t, reader, rule.ID)
	if strings.Contains(string(found), h.priority) || matches.Total != 0 || !slices.Equal(matches.Withheld, []string{"definition.filter"}) {
		t.Errorf("the rule is %s with %+v, want nothing about priorities", found, matches)
	}

	// Without the work item there is nothing.
	hold(all("folder.view", "automation.view"))
	h.requireRuns(t, reader, ofRule)
	h.runs(t, reader, ofBug, "", 404, "NOT_FOUND")
	h.readRun(t, reader, failed.ID, 404, "NOT_FOUND")

	// Without the automation there is what the entry says, for who began it as well.
	hold(all("folder.view", "work_item.view", "work_item.view_field"))
	for _, token := range []string{reader, h.developer} {
		h.runs(t, token, ofRule, "", 403, "AUTH_FORBIDDEN")
		h.runs(t, token, ofBug, "", 403, "AUTH_FORBIDDEN")
		h.readRun(t, token, failed.ID, 403, "AUTH_FORBIDDEN")
		entries, _ := h.history(t, token, bug.ID, "limit=1")
		if got := entries[0].Automation; got == nil || got.RunID != failed.ID || got.RuleName != "Handoff" {
			t.Errorf("the entry is of %+v, want the name of the rule and its run", got)
		}
	}
	hold(views(""))
	h.requireRuns(t, reader, ofRule, "Handoff on GONE-2: skipped conditions_not_met", "Handoff on GONE-1: failed")

	// Another workspace has none of them.
	h.runs(t, elsewhere.owner, ofRule, "", 404, "NOT_FOUND")
	h.runs(t, elsewhere.owner, ofBug, "", 404, "NOT_FOUND")
	h.readRun(t, elsewhere.owner, failed.ID, 404, "NOT_FOUND")
	elsewhere.runs(t, elsewhere.owner, ofRule, "", 404, "NOT_FOUND")
	elsewhere.runs(t, elsewhere.owner, ofBug, "", 404, "NOT_FOUND")
	elsewhere.readRun(t, elsewhere.owner, failed.ID, 404, "NOT_FOUND")
}

// testHiddenRunRules has a reader lose the place of the rule and keep that of the work item.
func testHiddenRunRules(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "history-places", "PLACE")
	rule := h.newRule(t, "Policy", `"enabled":true`, acting(onCreation, "", remarkingOn("Welcome")), handingOff())
	item := h.newItem(t, h.list.ID, "Item", "")
	h.settle(t)
	viewer := h.role(t, "Viewer", all("folder.view", "work_item.view", "work_item.view_field", "automation.view")...)
	readerID, reader := h.member(t, "history-places-reader", viewer)
	h.assign(t, h.project.ID, readerID, viewer)
	run := h.requireRuns(t, reader, "work-items/"+item.ID, "Policy on PLACE-1: done")[0]
	h.replace(t, h.owner, h.w.ID, readerID, []workspaceRole{}, []workspaceRole{viewer}, 200, "")

	h.requireRuns(t, reader, "work-items/"+item.ID, "hidden on PLACE-1: withheld")
	h.runs(t, reader, "automation-rules/"+rule.ID, "", 403, "AUTH_FORBIDDEN")
	got, body := h.readRun(t, reader, run.ID, 200, "")
	if !got.Run.Rule.IsHidden || got.Run.Rule.ID != rule.ID || got.Definition != nil || len(got.Actions)+len(got.Attempts)+len(got.Chain) != 0 || strings.Contains(body, "Policy") || strings.Contains(body, "Welcome") || strings.Contains(body, "done") {
		t.Errorf("the reader finds %s, want only that a rule ran", body)
	}
}

// testHiddenRuleNames moves what a rule did out of the project of the rule. Who cannot open that learns
// that some automation did it, and for whom.
func testHiddenRuleNames(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "history-names", "NAMES")
	open := h.itemsIn(t, "OPEN", h.flow)
	member := h.roles(t)["Member"]
	readerID, reader := h.member(t, "history-names-reader")
	h.assign(t, h.project.ID, readerID, member)
	h.assign(t, open.project.ID, readerID, member)
	rule := h.newRule(t, "Layoffs", ofPlace("project", h.project.ID), `"enabled":true`, acting(onCreation, "", remarkingOn("Welcome"), notifying(readerID)), handingOff())
	item := h.newItem(t, h.list.ID, "Item", "")
	h.settle(t)
	item = h.moveOne(t, open.list.ID, item)

	// told requires what the history, the discussion and the inbox say about the rule.
	told := func(when, token string, want automationSource) {
		t.Helper()
		history, _ := apiHTTP(t, h.base, "GET", h.path("work-items/"+item.ID+"/activities"), "", token, 200, "")
		discussion, _ := apiHTTP(t, h.base, "GET", h.commentPath(item.ID, "/comment-threads"), "", token, 200, "")
		news, _ := apiHTTP(t, h.base, "GET", h.path("inbox"), "", reader, 200, "")
		entries, _ := h.history(t, token, item.ID, "limit=100")
		commented := entries[slices.IndexFunc(entries, func(e activityEntry) bool { return e.Kind == "commented" })]
		found := map[string]*automationSource{"history": commented.Automation, "discussion": decoded[commentThreads](t, discussion).Items[0].Comment.Automation}
		if token == reader {
			found["inbox"] = decoded[inboxPage](t, news).Items[0].Notifications[0].Automation
		}
		for where, got := range found {
			if got == nil || got.RunID == "" || got.initiated() != " for history-names" {
				t.Fatalf("%s the %s says %+v, want the run and who began it", when, where, got)
			}
			if got.RuleID != want.RuleID || got.RuleName != want.RuleName || got.IdentityID != want.IdentityID || got.IsHidden != want.IsHidden {
				t.Errorf("%s the %s says %+v, want %+v", when, where, got, want)
			}
		}
		if commented.Actor.Kind != "automation" || commented.Actor.ID != want.IdentityID || commented.Actor.Name != want.RuleName {
			t.Errorf("%s the actor is %+v, want %+v", when, commented.Actor, want)
		}
		if all := string(history) + string(discussion) + string(news); want.IsHidden && token == reader && (strings.Contains(all, "Layoffs") || strings.Contains(all, rule.ID)) {
			t.Errorf("%s the reader learns of the rule: %s", when, all)
		}
	}
	named := automationSource{RuleID: rule.ID, RuleName: "Layoffs", IdentityID: h.requireRuns(t, h.owner, "work-items/"+item.ID, "Layoffs on OPEN-1: done")[0].IdentityID}
	told("with the project", reader, named)
	h.replace(t, h.owner, h.project.ID, readerID, nil, []workspaceRole{member}, 200, "")
	told("without the project", reader, automationSource{IsHidden: true})
	told("without the project of the reader", h.owner, named)
	h.discard(t, h.owner, "project", h.project.ID)
	told("with the project in the Trash", h.owner, automationSource{IsHidden: true})
}

// testForgottenFields deletes a field that only some could view.
func testForgottenFields(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "history-fields", "FIELD")
	salary := h.field(t, "salary", "Salary", "text", "")
	h.enable(t, "projects/"+h.project.ID, activation(salary, true, false, ""))
	rule := h.newRule(t, "Pay", `"enabled":true`, acting(onCreation, condition("salary", "equals", word("ninety")), remarkingOn("Paid")), handingOff())
	ada := h.newItem(t, h.list.ID, "Ada", `"customFields":{"salary":"ninety"}`)
	h.settle(t)
	run := h.requireRuns(t, h.owner, "automation-rules/"+rule.ID, "Pay on FIELD-1: done")[0]
	_, reader := h.member(t, "history-fields-reader", h.role(t, "Reader", all("folder.view", "work_item.view", "automation.view")...))
	hidden := func(when string) {
		t.Helper()
		got, body := h.readRun(t, reader, run.ID, 200, "")
		read, _ := apiHTTP(t, h.base, "GET", h.path("automation-rules/"+rule.ID), "", reader, 200, "")
		if body += string(read); strings.Contains(body, "ninety") || strings.Contains(body, "salary") || got.Run.State != "withheld" {
			t.Errorf("%s the reader finds %s, want nothing about the salary", when, body)
		}
	}
	hidden("with the field")
	h.editItem(t, h.owner, h.readItem(t, h.owner, ada.ID), `"customFields":{"salary":null}`, 200, "")
	h.enable(t, "projects/"+h.project.ID)
	h.undefine(t, h.owner, salary.ID, 204, "")
	hidden("without the field")
	got, _ := h.readRun(t, h.owner, run.ID, 200, "")
	if len(got.Withheld) != 0 || !strings.Contains(string(got.Definition), "ninety") || got.Run.State != "done" {
		t.Errorf("the owner reads %+v with %s, want the rule as it was", got, got.Definition)
	}
}

// testOutlivedRules reads the runs of rules that are gone, with the rights at their places.
func testOutlivedRules(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "history-deleted", "DEAD")
	closing := h.team.list(t, h.project, "Closing", "")
	rule := h.newRule(t, "Greeting", ofPlace("project", h.project.ID), `"enabled":true`, acting(onCreation, "", remarkingOn("Hello")), handingOff())
	inList := h.newRule(t, "Local", ofPlace("list", closing.ID), `"enabled":true`, acting(onCreation, "", remarkingOn("Here")), handingOff())
	unused := h.newRule(t, "Unused", acting(onChange("title"), "", remarkingOn("Never")), handingOff())
	h.newItem(t, h.list.ID, "First", "")
	moved := h.newItem(t, closing.ID, "Second", "")
	h.settle(t)
	leadID, lead := h.member(t, "history-deleted-local")
	h.assign(t, h.project.ID, leadID, h.role(t, "Local", all("folder.view", "work_item.view", "work_item.view_field", "automation.manage")...))
	_, member := h.member(t, "history-deleted-member", h.roles(t)["Member"])
	h.requireRuns(t, h.owner, "automation-rules/"+unused.ID)
	h.editRule(t, h.owner, rule, `"name":"Farewell"`, 200, "")
	for _, id := range []string{rule.ID, inList.ID, unused.ID} {
		apiHTTP(t, h.base, "DELETE", h.path("automation-rules/"+id), "", h.owner, 204, "")
	}

	for _, token := range []string{h.owner, lead} {
		found := h.requireRuns(t, token, "automation-rules/"+rule.ID, "Greeting on DEAD-2: done", "Greeting on DEAD-1: done")
		got, _ := h.readRun(t, token, found[1].ID, 200, "")
		if !got.Run.Rule.IsDeleted || got.Run.Rule.Place == nil || got.Run.Rule.Place.Name != "DEAD" || !sameJSON(t, got.Definition, string(rule.Definition)) || got.results() != "1 done" {
			t.Errorf("the run is %+v with %s, want the deleted rule as it was", got, got.Definition)
		}
	}
	h.requireRuns(t, lead, "automation-rules/"+inList.ID, "Local on DEAD-2: done")
	h.runs(t, member, "automation-rules/"+rule.ID, "", 403, "AUTH_FORBIDDEN")
	h.runs(t, h.owner, "automation-rules/"+unused.ID, "", 404, "NOT_FOUND")

	// Nobody can tell any more who could see the rule of a list that is gone as well.
	h.relocated(t, h.list.ID, moved)
	h.discard(t, h.owner, "list", closing.ID)
	h.runs(t, h.owner, "automation-rules/"+inList.ID, "", 404, "NOT_FOUND")
	h.requireRuns(t, h.owner, "work-items/"+moved.ID, "hidden on DEAD-2: withheld", "Greeting on DEAD-2: done")
}

func testRunPages(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "history-pages", "PAGE")
	rule := h.newRule(t, "Greeting", acting(onCreation, "", remarkingOn("Hello")), handingOff())
	other := h.newRule(t, "Other", acting(onChange("title"), "", remarkingOn("Hello")), handingOff())
	var items []workItem
	for _, title := range []string{"One", "Two", "Three"} {
		items = append(items, h.newItem(t, h.list.ID, title, ""))
	}
	h.editItem(t, h.owner, items[0], `"title":"Uno"`, 200, "")
	of := "automation-rules/" + rule.ID
	first, next := h.runs(t, h.owner, of, "limit=2", 200, "")
	if len(first) != 2 || first[0].WorkItem.Title != "Three" || first[1].WorkItem.Title != "Two" || next != first[1].ID {
		t.Fatalf("the first page is %+v before %q, want the two newest", first, next)
	}
	last, end := h.runs(t, h.owner, of, "limit=2&cursor="+strings.ToUpper(next), 200, "")
	if len(last) != 1 || last[0].WorkItem.Title != "Uno" || end != "" {
		t.Errorf("the last page is %+v before %q, want the oldest and no more", last, end)
	}
	if whole, end := h.runs(t, h.owner, of, "limit=3", 200, ""); len(whole) != 3 || end != "" {
		t.Errorf("a page of three is %+v before %q, want all", whole, end)
	}
	h.requireRuns(t, h.owner, "work-items/"+items[0].ID, "Other on PAGE-1: skipped rule_disabled", "Greeting on PAGE-1: skipped rule_disabled")
	h.runs(t, h.owner, "automation-rules/"+other.ID, "cursor="+next, 400, "VALIDATION_FAILED")
	h.runs(t, h.owner, "work-items/"+items[0].ID, "cursor="+next, 400, "VALIDATION_FAILED")
	h.runs(t, h.owner, of, "limit=101", 400, "VALIDATION_FAILED")

	// Runs that the reader may not know do not end a page, however many there are.
	closed, _ := h.team.project(t, h.owner, "CLOSED", selects(h.flow.ID), 201, "")
	hidden := h.team.list(t, closed, "List", "")
	for range 12 {
		h.newItem(t, hidden.ID, "Hidden", "")
	}
	h.newItem(t, h.list.ID, "Four", "")
	manager := h.role(t, "Manager", all("folder.view", "work_item.view", "work_item.view_field", "automation.manage")...)
	readerID, reader := h.member(t, "history-pages-manager", manager)
	h.assign(t, closed.ID, readerID, h.role(t, "Nothing", all("folder.view")...))
	titles, cursor := []string{}, ""
	for range 4 {
		page, next := h.runs(t, reader, of, "limit=1"+cursor, 200, "")
		for _, r := range page {
			titles = append(titles, r.WorkItem.Title)
		}
		cursor = "&cursor=" + next
	}
	if want := []string{"Four", "Three", "Two", "Uno"}; !slices.Equal(titles, want) || cursor != "&cursor=" {
		t.Errorf("the reader finds the runs about %q before %q, want %q and no more", titles, cursor, want)
	}
}

// testLiveRuns announces runs to those who may see rules around the work item, and to nobody else.
func testLiveRuns(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "history-live", "LIVE")
	h.newRule(t, "Greeting", `"enabled":true`, acting(onCreation, "", remarkingOn("Hello")), handingOff())
	h.settle(t)
	a.state.DelayEvents(t, "automation.run")
	manager, member := watch(t, h.base, h.owner, h.w.ID), watch(t, h.base, h.developer, h.w.ID)
	item := h.newItem(t, h.list.ID, "Item", "")
	runs := `{"type":"automation_runs","workspaceId":"` + h.w.ID + `","changed":["` + item.ID + `"]}`
	comments := `{"type":"comments","workspaceId":"` + h.w.ID + `","changed":["` + item.ID + `"]}`
	manager.expectChanged(t, h.team, item)
	manager.expect(t, runs)
	member.expectChanged(t, h.team, item)
	a.state.MakeAllDue(t, "automation.run")
	manager.expect(t, comments)
	manager.expect(t, runs)
	member.expect(t, comments)
	h.settle(t)
	member.expectNoneBefore(t, h.workplace, item)
}
