package migration_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

// automationSource says which rule did something, and for whom.
type automationSource struct {
	IdentityID, RuleID, RuleName, RunID string
	IsHidden                            bool
	Initiator                           *person
}

// initiated writes who caused the rule to do it, such as " for ada".
func (a *automationSource) initiated() string {
	switch {
	case a == nil:
		return ""
	case a.Initiator == nil:
		return " for nobody"
	default:
		return " for " + a.Initiator.Name
	}
}

// testAutomationRuns lets rules act on a server of its own.
func testAutomationRuns(t *testing.T) {
	t.Run("a killed worker", testKilledRun)
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("incoming", func(t *testing.T) { testIncoming(t, a) })
	t.Run("a handoff to QA", func(t *testing.T) { testHandoffRun(t, a) })
	t.Run("a refused change", func(t *testing.T) { testUnstartedRuns(t, a) })
	t.Run("a failure partway", func(t *testing.T) { testResumedRun(t, a) })
	t.Run("a lasting failure", func(t *testing.T) { testFailedRun(t, a) })
	t.Run("a purge at the end", func(t *testing.T) { testPurgedRun(t, a) })
	t.Run("a night in between", func(t *testing.T) { testLateRun(t, a) })
	t.Run("rules that start each other", func(t *testing.T) { testRuleLoops(t, a) })
	t.Run("what changed since the event", func(t *testing.T) { testObsoleteRuns(t, a) })
	t.Run("what the rule changed itself", func(t *testing.T) { testSelfEndingRun(t, a) })
	t.Run("a refused action", func(t *testing.T) { testRefusedAction(t, a) })
	t.Run("every trigger", func(t *testing.T) { testRunTriggers(t, a) })
	t.Run("several at once", func(t *testing.T) { testBulkRuns(t, a) })
	t.Run("the rule of a list", func(t *testing.T) { testListRuns(t, a) })
	t.Run("what outlives a rule", func(t *testing.T) { testLastingRuns(t, a) })
}

// testDesk is a project where a rule hands urgent bugs to QA once they are ready to test.
type testDesk struct {
	workplace
	// edge leads from Pending to Ready to Test. The Developer may move work items along it and
	// change nothing else.
	edge              transition
	developer         string
	qaID, qa          string
	leadID, lead      string
	bugType, priority string
}

// newDesk returns the project without the rule.
func (a identityAdmin) newDesk(t *testing.T, slug, identifier string) testDesk {
	t.Helper()
	h := testDesk{workplace: a.newWorkplace(t, slug, identifier)}
	h.flow, h.edge = h.draw(t, h.flow, "Pending", "Ready to Test")
	role := h.role(t, "Developer", all("folder.view", "work_item.view", "work_item.view_field", "comment.create")...)
	h.permit(t, h.owner, h.flow, []matrixChange{allow(role, h.edge), allow(h.roles(t)["Owner"], h.edge)}, 200, "")
	_, h.developer = h.member(t, slug+"-dev", role)
	h.qaID, h.qa = h.member(t, slug+"-qa", h.roles(t)["Member"])
	h.leadID, h.lead = h.member(t, slug+"-lead", h.roles(t)["Member"])
	h.bugType, h.priority = h.choices(t, typeCatalog)[1].ID, h.choices(t, priorityCatalog)[1].ID
	return h
}

// handingOff are the grants of a rule that does everything a rule can do.
func handingOff() string {
	return granting(remarking(grant("view_field", "ALL", ""), grant("edit_field", "ALL", "assignees"), grant("edit_field", "ALL", "due_date"))...)
}

func assigning(userID string) string { return `{"kind":"assign","userIds":["` + userID + `"]}` }
func notifying(userID string) string { return `{"kind":"notify","userIds":["` + userID + `"]}` }
func remarkingOn(text string) string { return `{"kind":"comment","text":` + jsonOf(text) + `}` }

const dueTomorrow = `{"kind":"set_due_date","days":1}`

// newBug adds a work item that the rule is about.
func (h testDesk) newBug(t *testing.T, title string) workItem {
	t.Helper()
	return h.newItem(t, h.list.ID, title, `"typeId":"`+h.bugType+`","priorityId":"`+h.priority+`"`)
}

// newHandoffRule adds the enabled rule for urgent bugs.
func (h testDesk) newHandoffRule(t *testing.T) automationRule {
	t.Helper()
	filter := allOf(condition("type", "is_any_of", word(h.bugType)), condition("priority", "is_any_of", word(h.priority)))
	return h.newRule(t, "Handoff", ofPlace("project", h.project.ID), `"enabled":true`,
		acting(entering(h.edge.ToStatusID), filter, assigning(h.qaID), remarkingOn("Ready for QA"), notifying(h.leadID), dueTomorrow), handingOff())
}

// dayAfter returns the day after the entry as a due date.
func dayAfter(e activityEntry) string { return e.At.UTC().AddDate(0, 0, 1).Format(time.DateOnly) }

// requireRunHistory requires these entries of the work item, the newest first, as
// activityEntry.describe writes them.
func (s team) requireRunHistory(t *testing.T, itemID string, want ...string) []activityEntry {
	t.Helper()
	entries, _ := s.history(t, s.owner, itemID, "limit=100")
	got := []string{}
	for _, e := range entries {
		got = append(got, e.describe())
	}
	if !slices.Equal(got, want) {
		t.Fatalf("the history is\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	return entries
}

// testPurgedRun deletes a run between its last action and the end of the attempt, which is no reason to
// try again.
func testPurgedRun(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "runs-purged", "PURGED")
	h.newRule(t, "Greeting", `"enabled":true`, acting(onCreation, "", remarkingOn("Hello")), handingOff())
	a.state.DelayEvents(t, "automation.run")
	item := h.newItem(t, h.list.ID, "Item", "")
	event := a.state.LatestEventOf(t, "automation.run")
	release := a.state.HoldRowNow(t, "workspaces", h.w.ID)
	a.state.MakeOutboxDue(t, event)
	a.state.AwaitBlocked(t, 1)
	purge := a.state.HoldAttempts(t, item.ID)
	release()
	support.Poll(t, 30*time.Second, "the last action", func() bool {
		runs, _ := h.runs(t, h.owner, "work-items/"+item.ID, "", 200, "")
		return runs[0].State == "done"
	})
	a.state.AwaitBlocked(t, 1)
	purge()
	support.Poll(t, 30*time.Second, "the end of the event", func() bool { e, _ := a.state.OutboxEvent(t, event); return e.State != "processing" })
	if e, _ := a.state.OutboxEvent(t, event); e.State != "delivered" || e.Attempts != 1 {
		t.Errorf("the event is %s after %d attempts with %q, want it delivered at once", e.State, e.Attempts, e.LastError)
	}
	h.settle(t)
}

// testHandoffRun has somebody move a work item who could do nothing of what follows.
func testHandoffRun(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "runs-handoff", "HAND")
	rule := h.newHandoffRule(t)
	bug := h.newBug(t, "Crash")
	calm := h.newItem(t, h.list.ID, "Wish", `"typeId":"`+h.bugType+`"`)
	h.editItem(t, h.developer, bug, assignment("", h.qaID), 403, "AUTH_FORBIDDEN")
	h.editItem(t, h.developer, bug, `"dueDate":"2031-01-01"`, 403, "AUTH_FORBIDDEN")
	h.settle(t)

	h.submit(t, h.developer, bug, h.edge, "", 200, "")
	h.submit(t, h.developer, calm, h.edge, "", 200, "")
	h.settle(t)

	entries, _ := h.history(t, h.owner, bug.ID, "limit=100")
	moved := entries[len(entries)-2]
	pending, ready := reference(h.edge.FromStatusID, "Pending"), reference(h.edge.ToStatusID, "Ready to Test")
	created := h.requireHistoryStart(t, bug.ID)
	entries = h.requireRunHistory(t, bug.ID,
		`updated by Handoff for runs-handoff-dev: due_date null to "`+dayAfter(moved)+`"`,
		"commented by Handoff for runs-handoff-dev",
		"updated by Handoff for runs-handoff-dev: assignees null to ["+reference(h.qaID, "runs-handoff-qa")+"]",
		"transitioned by runs-handoff-dev: status "+pending+" to "+ready, created)
	for n, e := range entries {
		if byRule := n < 3; byRule != (e.Actor.Kind == "automation") || byRule != (e.Automation != nil) {
			t.Errorf("the entry %s is by %+v with %+v", e.describe(), e.Actor, e.Automation)
		}
	}
	source := *entries[0].Automation
	if source.RuleID != rule.ID || source.RuleName != "Handoff" || source.IdentityID == "" || source.IdentityID != entries[0].Actor.ID || source.RunID == "" || source.RunID != entries[2].Automation.RunID {
		t.Errorf("the source is %+v, want the rule, its identity and one run", source)
	}
	if got := h.readItem(t, h.owner, bug.ID); got.people() != "runs-handoff-qa" || got.DueDate == nil || *got.DueDate != dayAfter(moved) || got.StatusID != h.edge.ToStatusID {
		t.Errorf("the work item is %+v, want it with QA until the next day", got)
	}

	discussed := h.threads(t, h.owner, bug.ID, "").Items
	if len(discussed) != 1 || discussed[0].String() != "Ready for QA" || discussed[0].Comment.Author != nil || discussed[0].Comment.Automation == nil || discussed[0].Comment.Automation.RunID != source.RunID ||
		discussed[0].Comment.Automation.initiated() != " for runs-handoff-dev" {
		t.Errorf("the discussion is %+v, want one comment of the rule", discussed)
	}
	// Who caused the comment did not write it.
	if mine := h.threads(t, h.developer, bug.ID, "").Items[0].Comment; mine.CanEdit || mine.CanDelete {
		t.Errorf("the developer finds %+v, want no right to change it", mine)
	}
	h.rephrase(t, h.developer, bug.ID, discussed[0].Comment, "Mine", 403, "AUTH_FORBIDDEN")

	h.requireInbox(t, h.lead, "all", "automation by rule Handoff for runs-handoff-dev on HAND-1")
	h.requireInbox(t, h.qa, "assigned_work_items", "assigned_item by rule Handoff for runs-handoff-dev on HAND-1: updated assignees")

	// The filter left this one alone.
	h.requireRunHistory(t, calm.ID, "transitioned by runs-handoff-dev: status "+pending+" to "+ready, h.requireHistoryStart(t, calm.ID))
	h.requireThreads(t, h.owner, calm.ID)
}

// requireHistoryStart returns how the work item began, which its owner did.
func (s team) requireHistoryStart(t *testing.T, itemID string) string {
	t.Helper()
	entries, _ := s.history(t, s.owner, itemID, "limit=100")
	first := entries[len(entries)-1]
	if first.Kind != "created" || first.Actor.Name != s.w.Slug {
		t.Fatalf("the history begins with %s, want the creation", first.describe())
	}
	return first.describe()
}

// byRule are what the rule Handoff left on a work item, in the order of its actions.
const byRule = "updated commented updated"

// requireHandedOff requires one of each effect of the rule Handoff, whatever stopped it meanwhile.
func (h testDesk) requireHandedOff(t *testing.T, bug workItem, dueDate string) {
	t.Helper()
	entries, _ := h.history(t, h.owner, bug.ID, "limit=100")
	kinds := []string{}
	for _, e := range slices.Backward(entries) {
		if e.Automation != nil {
			kinds = append(kinds, e.Kind)
		}
	}
	if got := strings.Join(kinds, " "); got != byRule {
		t.Errorf("the rule left %q, want %q", got, byRule)
	}
	if got := h.readItem(t, h.owner, bug.ID); got.people() != h.w.Slug+"-qa" || got.DueDate == nil || *got.DueDate != dueDate {
		t.Errorf("the work item is with %q until %v, want QA until %s", got.people(), got.DueDate, dueDate)
	}
	h.requireThreads(t, h.owner, bug.ID, "Ready for QA")
	h.requireInbox(t, h.lead, "all", "automation by rule Handoff for "+h.w.Slug+"-dev on "+bug.Key)
	h.requireInbox(t, h.qa, "assigned_work_items", "assigned_item by rule Handoff for "+h.w.Slug+"-dev on "+bug.Key+": updated assignees")
}

// transitionDay returns the day after the latest transition of the work item.
func (h testDesk) transitionDay(t *testing.T, itemID string) string {
	t.Helper()
	entries, _ := h.history(t, h.owner, itemID, "limit=100")
	i := slices.IndexFunc(entries, func(e activityEntry) bool { return e.Kind == "transitioned" })
	if i < 0 {
		t.Fatal("the work item made no transition")
	}
	return dayAfter(entries[i])
}

// testKilledRun ends a server between two actions, and lets two others take over.
func testKilledRun(t *testing.T) {
	addr, _, process, stop := startProcess(t, "", generousLimits...)
	a := newRoleAdmin(t, addr)
	h := a.newDesk(t, "runs-killed", "KILL")
	h.newRule(t, "Handoff", ofPlace("project", h.project.ID), `"enabled":true`,
		acting(entering(h.edge.ToStatusID), "", dueTomorrow, remarkingOn("Ready for QA"), assigning(h.qaID), notifying(h.leadID)), handingOff())
	bug := h.newBug(t, "Crash")
	h.settle(t)
	release := a.state.HoldInserts(t, "work_item_assignees")
	h.submit(t, h.developer, bug, h.edge, "", 200, "")
	event := a.state.LatestEventOf(t, "automation.run")
	a.state.AwaitBlocked(t, 1)
	h.requireThreads(t, h.owner, bug.ID, "Ready for QA")
	if err := process.Kill(); err != nil {
		t.Fatal(err)
	}
	stop()
	release()
	a.state.ExpireClaim(t, event)

	addr, _, _ = startServer(t, generousLimits...)
	_, _, _ = startServer(t, generousLimits...)
	h.base = "http://" + addr
	h.settle(t)
	h.requireHandedOff(t, bug, h.transitionDay(t, bug.ID))
}

// testUnstartedRuns lets nothing happen without the change that a rule waits for.
func testUnstartedRuns(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "runs-refused", "NONE")
	h.newHandoffRule(t)
	bug := h.newBug(t, "Crash")
	_, viewer := h.member(t, "runs-refused-viewer", h.role(t, "Viewer", all("folder.view", "work_item.view", "work_item.view_field")...))
	h.settle(t)
	before, runs := h.itemState(t, bug.ID), a.state.CountEvents(t, "automation.run")
	unchanged := func(when string) {
		t.Helper()
		h.settle(t)
		if got := h.itemState(t, bug.ID); got != before {
			t.Errorf("after %s the work item is\n%s\nwant\n%s", when, got, before)
		}
		if got := a.state.CountEvents(t, "automation.run"); got != runs {
			t.Errorf("after %s %d runs wait, want %d", when, got, runs)
		}
		h.requireInbox(t, h.lead, "all")
	}
	h.submit(t, viewer, bug, h.edge, "", 403, "AUTH_FORBIDDEN")
	unchanged("a transition without a grant")
	h.submit(t, h.developer, bug, h.edge, `"dueDate":"2031-01-01"`, 403, "AUTH_FORBIDDEN")
	unchanged("a transition with a field that is not allowed")
	stale := bug
	stale.UpdatedAt = stale.UpdatedAt.Add(-time.Second)
	h.submit(t, h.developer, stale, h.edge, "", 409, "WORK_ITEM_CHANGED")
	unchanged("a transition from an earlier state")

	// The run is part of the change: without one there is not the other.
	repair := a.state.FailRows(t, "INSERT", "automation_runs")
	h.submit(t, h.developer, bug, h.edge, "", 500, "INTERNAL_ERROR")
	repair()
	unchanged("a run that could not be recorded")
	h.submit(t, h.developer, bug, h.edge, "", 200, "")
	h.settle(t)
	h.requireHandedOff(t, bug, h.transitionDay(t, bug.ID))
}

// testResumedRun has the database refuse the assignment after the comment is there, and then the
// record of an action after its effect.
func testResumedRun(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "runs-resumed", "AGAIN")
	h.newRule(t, "Handoff", ofPlace("project", h.project.ID), `"enabled":true`,
		acting(entering(h.edge.ToStatusID), "", dueTomorrow, remarkingOn("Ready for QA"), assigning(h.qaID), notifying(h.leadID)), handingOff())
	bug := h.newBug(t, "Crash")
	h.settle(t)
	repair := a.state.FailRows(t, "INSERT", "work_item_assignees")
	h.submit(t, h.developer, bug, h.edge, "", 200, "")
	event := a.state.LatestEventOf(t, "automation.run")
	h.awaitRetry(t, event, 1)
	h.requireThreads(t, h.owner, bug.ID, "Ready for QA")
	if got := h.readItem(t, h.owner, bug.ID); got.people() != "" {
		t.Errorf("the work item is with %q, want nobody yet", got.people())
	}
	repair()

	repair = a.state.FailRows(t, "INSERT", "automation_run_actions")
	a.state.MakeOutboxDue(t, event)
	h.awaitRetry(t, event, 2)
	if got := h.readItem(t, h.owner, bug.ID); got.people() != "" {
		t.Errorf("the work item is with %q, want no effect without its record", got.people())
	}
	repair()
	a.state.MakeOutboxDue(t, event)
	h.settle(t)
	h.requireHandedOff(t, bug, h.transitionDay(t, bug.ID))
}

// testFailedRun has every attempt fail after the first action.
func testFailedRun(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "runs-failed", "FAIL")
	h.newRule(t, "Handoff", `"enabled":true`, acting(entering(h.edge.ToStatusID), "", remarkingOn("Ready for QA"), assigning(h.qaID)), handingOff())
	bug := h.newBug(t, "Crash")
	h.settle(t)
	repair := a.state.FailRows(t, "INSERT", "work_item_assignees")
	h.submit(t, h.developer, bug, h.edge, "", 200, "")
	event := a.state.LatestEventOf(t, "automation.run")
	for attempt := range 4 {
		h.awaitRetry(t, event, attempt+1)
		a.state.MakeOutboxDue(t, event)
	}
	h.settle(t)
	repair()
	if e, _ := a.state.OutboxEvent(t, event); e.State != "failed" || e.Attempts != 5 || e.LastError != "attempts_exhausted" {
		t.Errorf("the event is %+v, want it given up after five attempts", e)
	}
	h.requireHistoryKinds(t, bug.ID, "commented", "transitioned", "created")
	next := h.newBug(t, "Next")
	h.submit(t, h.developer, next, h.edge, "", 200, "")
	h.settle(t)
	h.requireHistoryKinds(t, next.ID, "updated", "commented", "transitioned", "created")
	h.requireHistoryKinds(t, bug.ID, "commented", "transitioned", "created")
}

// awaitRetry waits until the attempt with that number of the outbox event failed.
func (s team) awaitRetry(t *testing.T, event string, attempt int) {
	t.Helper()
	support.Poll(t, 30*time.Second, "a failed attempt", func() bool {
		e, found := s.state.OutboxEvent(t, event)
		return found && e.State == "pending" && e.Attempts == attempt
	})
}

// testLateRun runs a rule on the day after its event.
func testLateRun(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "runs-late", "LATE")
	h.newHandoffRule(t)
	bug := h.newBug(t, "Crash")
	h.settle(t)
	a.state.DelayEvents(t, "automation.run")
	h.submit(t, h.developer, bug, h.edge, "", 200, "")
	a.state.AgeRuns(t, bug.ID)
	a.state.MakeOutboxDue(t, a.state.LatestEventOf(t, "automation.run"))
	h.settle(t)
	entries, _ := h.history(t, h.owner, bug.ID, "limit=100")
	moved := entries[slices.IndexFunc(entries, func(e activityEntry) bool { return e.Kind == "transitioned" })]
	h.requireHandedOff(t, bug, moved.At.UTC().Format(time.DateOnly))
}

// testRuleLoops has rules cause the events that they wait for.
func testRuleLoops(t *testing.T, a identityAdmin) {
	due := func(days string) string { return `{"kind":"set_due_date","days":` + days + `}` }
	t.Run("itself", func(t *testing.T) {
		h := a.newDesk(t, "runs-self", "SELF")
		h.newRule(t, "Postpone", `"enabled":true`, acting(onChange("due_date"), "", due("3"), remarkingOn("Postponed")), handingOff())
		item := h.newItem(t, h.list.ID, "Plan", "")
		h.editItem(t, h.owner, item, `"dueDate":"2031-01-01"`, 200, "")
		h.settle(t)
		h.requireThreads(t, h.owner, item.ID, "Postponed")
		h.requireHistoryKinds(t, item.ID, "commented", "updated", "updated", "created")
	})
	t.Run("each other", func(t *testing.T) {
		h := a.newDesk(t, "runs-mutual", "BOTH")
		h.newRule(t, "Staff", `"enabled":true`, acting(onChange("due_date"), "", assigning(h.qaID), remarkingOn("Staffed")), handingOff())
		h.newRule(t, "Plan", `"enabled":true`, acting(onChange("assignees"), "", due("5"), remarkingOn("Planned")), handingOff())
		item := h.newItem(t, h.list.ID, "Plan", "")
		edited, _ := h.editItem(t, h.owner, item, `"dueDate":"2031-01-01"`, 200, "")
		h.settle(t)
		threads := []string{}
		for _, d := range h.threads(t, h.owner, item.ID, "").Items {
			threads = append(threads, d.String()+d.Comment.Automation.initiated())
		}
		slices.Sort(threads)
		if want := []string{"Planned for runs-mutual", "Staffed for runs-mutual"}; !slices.Equal(threads, want) {
			t.Errorf("the rules wrote %q, want %q", threads, want)
		}
		if got := h.readItem(t, h.owner, item.ID); got.people() != "runs-mutual-qa" || *got.DueDate != edited.UpdatedAt.UTC().AddDate(0, 0, 5).Format(time.DateOnly) {
			t.Errorf("the work item is with %q until %s, want QA and 5 days", got.people(), *got.DueDate)
		}
		// Another change of a person begins another chain.
		h.editItem(t, h.owner, h.readItem(t, h.owner, item.ID), `"dueDate":"2031-01-02"`, 200, "")
		h.settle(t)
		if got := len(h.threads(t, h.owner, item.ID, "").Items); got != 3 {
			t.Errorf("there are %d comments, want one more, because nobody was assigned", got)
		}
	})
	t.Run("in every order", func(t *testing.T) {
		h := a.newDesk(t, "runs-spreading", "SPREAD")
		for _, days := range []string{"1", "2", "3", "4", "5"} {
			h.newRule(t, "In "+days, `"enabled":true`, acting(onChange("due_date"), "", due(days), remarkingOn(days)), handingOff())
		}
		item := h.newItem(t, h.list.ID, "Plan", "")
		h.settle(t)
		before := a.state.CountEvents(t, "automation.run")
		h.editItem(t, h.owner, item, `"dueDate":"2031-01-01"`, 200, "")
		support.Poll(t, 2*time.Minute, "the end of the chains", func() bool { return a.state.UnfinishedEvents(t) == 0 })
		if got := a.state.CountEvents(t, "automation.run") - before; got <= 5 || got > 100 {
			t.Errorf("one change caused %d runs, want the rules to answer each other, 100 times at most", got)
		}
	})
}

// testObsoleteRuns changes what decides about a run after its event and before its first action.
func testObsoleteRuns(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "runs-obsolete", "OLD")
	folder := h.folder(t, h.project, "Folder", "")
	inside := h.team.list(t, h.project, "Inside", folder.ID)
	filter := allOf(condition("priority", "is_any_of", word(h.priority)))
	definition := acting(entering(h.edge.ToStatusID), filter, assigning(h.qaID), remarkingOn("Ready for QA"), notifying(h.leadID), dueTomorrow)
	h.settle(t)
	a.state.DelayEvents(t, "automation.run")
	remove := func(t *testing.T, r automationRule) {
		t.Helper()
		apiHTTP(t, h.base, "DELETE", h.path("automation-rules/"+r.ID), "", h.owner, 204, "")
	}
	for name, change := range map[string]func(t *testing.T, r automationRule, i workItem){
		"a revoked grant": func(t *testing.T, r automationRule, _ workItem) {
			h.editRule(t, h.owner, r, granting(remarking(grant("view_field", "ALL", ""), grant("edit_field", "ALL", "due_date"))...), 200, "")
		},
		"a disabled rule": func(t *testing.T, r automationRule, _ workItem) {
			h.editRule(t, h.owner, r, `"enabled":false`, 200, "")
		},
		"another rule": func(t *testing.T, r automationRule, _ workItem) {
			h.editRule(t, h.owner, r, acting(entering(h.edge.ToStatusID), "", remarkingOn("Else")), 200, "")
		},
		"a deleted rule": func(t *testing.T, r automationRule, _ workItem) { remove(t, r) },
		"an excluded list": func(t *testing.T, r automationRule, _ workItem) {
			h.exclude(t, h.owner, "PUT", r.ID, ofPlace("list", inside.ID), 200, "")
		},
		"another place": func(t *testing.T, _ automationRule, i workItem) { h.relocated(t, h.list.ID, i) },
		"another priority": func(t *testing.T, _ automationRule, i workItem) {
			h.editItem(t, h.owner, i, `"priorityId":""`, 200, "")
		},
		"the archive": func(t *testing.T, _ automationRule, i workItem) { h.shelve(t, h.owner, i, true, 200, "") },
	} {
		t.Run(name, func(t *testing.T) {
			r := h.newRule(t, "Handoff", ofPlace("folder", folder.ID), `"enabled":true`, definition, handingOff())
			bug := h.newItem(t, inside.ID, "Crash", `"priorityId":"`+h.priority+`"`)
			h.submit(t, h.developer, bug, h.edge, "", 200, "")
			event := a.state.LatestEventOf(t, "automation.run")
			change(t, r, h.readItem(t, h.owner, bug.ID))
			before := h.itemState(t, bug.ID)
			a.state.MakeOutboxDue(t, event)
			h.settle(t)
			if got := h.itemState(t, bug.ID); got != before {
				t.Errorf("the work item became\n%s\nwant\n%s", got, before)
			}
			h.requireThreads(t, h.owner, bug.ID)
			h.requireInbox(t, h.lead, "all")
			if e, _ := a.state.OutboxEvent(t, event); e.State != "delivered" || e.Attempts != 1 {
				t.Errorf("the event is %+v, want it finished at once", e)
			}
			if name != "a deleted rule" {
				remove(t, r)
			}
		})
	}
	t.Run("another name", func(t *testing.T) {
		r := h.newRule(t, "Handover", ofPlace("folder", folder.ID), `"enabled":true`, definition, handingOff())
		bug := h.newItem(t, inside.ID, "Crash", `"priorityId":"`+h.priority+`"`)
		h.submit(t, h.developer, bug, h.edge, "", 200, "")
		h.editRule(t, h.owner, r, `"name":"Handoff"`, 200, "")
		a.state.MakeOutboxDue(t, a.state.LatestEventOf(t, "automation.run"))
		h.settle(t)
		h.requireHistoryKinds(t, bug.ID, "updated", "commented", "updated", "transitioned", "created")
	})
	t.Run("the Trash", func(t *testing.T) {
		bug := h.newItem(t, inside.ID, "Crash", `"priorityId":"`+h.priority+`"`)
		h.submit(t, h.developer, bug, h.edge, "", 200, "")
		event := a.state.LatestEventOf(t, "automation.run")
		deletion := h.discard(t, h.owner, "work_item", bug.ID)
		a.state.MakeOutboxDue(t, event)
		h.settle(t)
		h.restore(t, h.owner, deletion, "", 204, "")
		h.requireHistoryKinds(t, bug.ID, "restored", "deleted", "transitioned", "created")
	})
}

// testSelfEndingRun has an action end the condition of its own rule.
func testSelfEndingRun(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "runs-ending", "END")
	h.newRule(t, "Staff", `"enabled":true`, acting(onCreation, condition("assignees", "is_empty"), assigning(h.qaID), remarkingOn("Staffed"), dueTomorrow), handingOff())
	item := h.newItem(t, h.list.ID, "Alone", "")
	taken := h.newItem(t, h.list.ID, "Taken", assignment("", h.leadID))
	h.settle(t)
	h.requireHistoryKinds(t, item.ID, "updated", "commented", "updated", "created")
	h.requireThreads(t, h.owner, item.ID, "Staffed")
	h.requireHistoryKinds(t, taken.ID, "created")
}

// testRefusedAction has one action that the work item does not allow, between others.
func testRefusedAction(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "runs-partial", "PART")
	h.newRule(t, "Handoff", `"enabled":true`, acting(onCreation, "", dueTomorrow, assigning(h.qaID), remarkingOn("Ready")), handingOff())
	h.replace(t, h.owner, h.w.ID, h.qaID, []workspaceRole{h.role(t, "Outsider", all("project.create")...)}, []workspaceRole{h.roles(t)["Member"]}, 200, "")
	// It starts after the day on which it would be due.
	item := h.newItem(t, h.list.ID, "Later", `"startDate":"2041-01-01"`)
	h.settle(t)
	h.requireHistoryKinds(t, item.ID, "commented", "created")
	h.requireThreads(t, h.owner, item.ID, "Ready")
	if got := h.readItem(t, h.owner, item.ID); got.people() != "" || got.DueDate == nil || *got.DueDate != "" {
		t.Errorf("the work item is %+v, want nobody and no due date", got)
	}
}

// testRunTriggers starts rules by each kind of event, and by none that looks similar.
func testRunTriggers(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "runs-triggers", "START")
	score := h.field(t, "score", "Score", "number", "")
	h.enable(t, "projects/"+h.project.ID, activation(score, true, false, ""))
	pending, ready, done := h.edge.FromStatusID, h.edge.ToStatusID, h.flow.status(t, "Done")
	for name, trigger := range map[string]string{
		"created": onCreation, "ready": entering(ready), "ready from done": `{"kind":"status.entered","fromStatusId":"` + done + `","toStatusId":"` + ready + `"}`,
		"ready from pending": `{"kind":"status.entered","fromStatusId":"` + pending + `","toStatusId":"` + ready + `"}`, "titled": onChange("title"), "scored": onChange("score"),
	} {
		h.newRule(t, name, `"enabled":true`, acting(trigger, "", remarkingOn(name)), handingOff())
	}
	h.newRule(t, "off", acting(onCreation, "", remarkingOn("off")), handingOff())
	h.newRule(t, "tell", `"enabled":true`, acting(onChange("title"), "", notifying(h.w.OwnerID)), handingOff())
	said := func(itemID string) string {
		h.settle(t)
		words := []string{}
		for _, d := range h.threads(t, h.owner, itemID, "").Items {
			words = append(words, d.String())
		}
		slices.Sort(words)
		return strings.Join(words, ", ")
	}
	item := h.newItem(t, h.list.ID, "Plan", "")
	steps := []struct{ changes, want string }{
		{`"description":"Else"`, "created"},
		{`"title":"Plans"`, "created, titled"},
		{`"title":"Plans"`, "created, titled"},
		{`"customFields":{"score":"5"}`, "created, scored, titled"},
		{moving(h.edge), "created, ready, ready from pending, scored, titled"},
	}
	if got := said(item.ID); got != "created" {
		t.Errorf("a new work item has the comments %q, want one", got)
	}
	for _, step := range steps {
		h.editItem(t, h.owner, h.readItem(t, h.owner, item.ID), step.changes, 200, "")
		if got := said(item.ID); got != step.want {
			t.Errorf("after {%s} the comments are %q, want %q", step.changes, got, step.want)
		}
	}
	// Whom a rule names hears of it, also of what they caused.
	told := 0
	for _, e := range h.inbox(t, h.owner, "").Items {
		for _, n := range e.Notifications {
			if n.String() == "automation by rule tell for runs-triggers on START-1" {
				told++
			}
		}
	}
	if told != 1 {
		t.Errorf("the owner was told %d times, want once", told)
	}
}

// testBulkRuns moves several work items in one request.
func testBulkRuns(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "runs-several", "MANY")
	h.newHandoffRule(t)
	bugs := []workItem{h.newBug(t, "One"), h.newBug(t, "Two"), h.newBug(t, "Three")}
	wish := h.newItem(t, h.list.ID, "Wish", "")
	h.settle(t)
	runs := map[string]bool{}
	h.editItems(t, h.developer, `"statusId":"`+h.edge.ToStatusID+`"`, append(bugs, wish)...)
	h.settle(t)
	for _, bug := range bugs {
		h.requireHistoryKinds(t, bug.ID, "updated", "commented", "updated", "transitioned", "created")
		h.requireThreads(t, h.owner, bug.ID, "Ready for QA")
		entries, _ := h.history(t, h.owner, bug.ID, "limit=1")
		runs[entries[0].Automation.RunID] = true
	}
	if len(runs) != 3 {
		t.Errorf("there are %d runs, want one for each bug", len(runs))
	}
	h.requireHistoryKinds(t, wish.ID, "transitioned", "created")
}

// testListRuns keeps the rule of a list in that list, whatever the work items there refer to.
func testListRuns(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "runs-list", "LIST")
	beside := h.team.list(t, h.project, "Beside", "")
	near, far := h.newItem(t, h.list.ID, "Near", ""), h.newItem(t, beside.ID, "Far", "")
	at := []string{ofPlace("list", h.list.ID), `"enabled":true`, handingOff()}
	h.newRule(t, "Any", append(at, acting(onCreation, "", assigning(h.qaID), remarkingOn("any"), dueTomorrow))...)
	h.newRule(t, "Below near", append(at, acting(onCreation, condition("parent", "is_any_of", word(near.ID)), remarkingOn("near")))...)
	h.newRule(t, "Below far", append(at, acting(onCreation, condition("parent", "is_any_of", word(far.ID)), remarkingOn("far")))...)
	below, belowFar, elsewhere := h.newItem(t, h.list.ID, "Below near", childOf(near.ID)), h.newItem(t, h.list.ID, "Below far", childOf(far.ID)), h.newItem(t, beside.ID, "Elsewhere", "")
	h.settle(t)
	for id, want := range map[string]string{below.ID: "any near", belowFar.ID: "any", elsewhere.ID: ""} {
		words := []string{}
		for _, d := range h.threads(t, h.owner, id, "").Items {
			words = append(words, d.String())
		}
		slices.Sort(words)
		if got := strings.Join(words, " "); got != want {
			t.Errorf("the rules wrote %q, want %q, because they see nothing outside their list", got, want)
		}
	}
	h.requireHistoryKinds(t, elsewhere.ID, "created")

	a.state.DelayEvents(t, "automation.run")
	leaving := h.newItem(t, h.list.ID, "Leaving", "")
	h.relocated(t, beside.ID, leaving)
	a.state.MakeAllDue(t, "automation.run")
	h.settle(t)
	h.requireHistoryKinds(t, leaving.ID, "moved", "created")
	h.requireThreads(t, h.owner, leaving.ID)
}

// testLastingRuns takes away the rule, the account and the work item of a run.
func testLastingRuns(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "runs-lasting", "LAST")
	rule := h.newHandoffRule(t)
	bug := h.newBug(t, "Crash")
	h.settle(t)
	h.submit(t, h.developer, bug, h.edge, "", 200, "")
	h.settle(t)
	entries, _ := h.history(t, h.owner, bug.ID, "limit=100")
	source := entries[0].Automation
	require := func(when, initiator string) {
		t.Helper()
		again, _ := h.history(t, h.owner, bug.ID, "limit=100")
		comment := h.threads(t, h.owner, bug.ID, "").Items[0].Comment
		notified := h.inbox(t, h.lead, "").Items[0].Notifications[0]
		if len(again) != len(entries) || again[0].Actor != entries[0].Actor || again[0].Actor.Name != "Handoff" {
			t.Errorf("%s the entry is by %+v, want %+v", when, again[0].Actor, entries[0].Actor)
		}
		for what, got := range map[string]*automationSource{"entry": again[0].Automation, "comment": comment.Automation, "notification": notified.Automation} {
			if got == nil || got.RunID != source.RunID || got.RuleID != rule.ID || got.RuleName != "Handoff" || got.initiated() != initiator {
				t.Errorf("%s the %s is of %+v, want the rule Handoff%s", when, what, got, initiator)
			}
		}
	}
	require("at first", " for runs-lasting-dev")
	renamed, _ := h.editRule(t, h.owner, h.readRule(t, h.owner, rule.ID, 200, ""), `"name":"Other"`, 200, "")
	require("with another name of the rule", " for runs-lasting-dev")
	apiHTTP(t, h.base, "DELETE", h.path("automation-rules/"+renamed.ID), "", h.owner, 204, "")
	require("without the rule", " for runs-lasting-dev")
	apiHTTP(t, h.base, "DELETE", "users/"+source.Initiator.ID, "", a.token, 204, "")
	require("without the account", " for nobody")

	// A place without its comment names nobody, and the moderator removes what a rule wrote.
	remark := h.threads(t, h.owner, bug.ID, "").Items[0].Comment
	h.said(t, h.lead, bug.ID, remark.ID, "Thanks")
	h.unsay(t, h.lead, bug.ID, remark.ID, 403, "AUTH_FORBIDDEN")
	h.unsay(t, h.owner, bug.ID, remark.ID, 204, "")
	if got := h.threads(t, h.owner, bug.ID, "").Items[0].Comment; !got.IsDeleted || got.Automation != nil || got.Author != nil {
		t.Errorf("the deleted comment is %+v, want only its place", got)
	}
	h.settle(t)
	h.purge(t, h.owner, h.discard(t, h.owner, "work_item", bug.ID), 204, "")
	apiHTTP(t, h.base, "GET", h.path("work-items/"+bug.ID), "", h.owner, 404, "NOT_FOUND")
}
