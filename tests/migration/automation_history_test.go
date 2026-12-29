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
