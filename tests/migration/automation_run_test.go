package migration_test

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// automationSource says which rule did something, and for whom.
type automationSource struct {
	IdentityID, RuleID, RuleName, RunID string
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
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("a handoff to QA", func(t *testing.T) { testHandoffRun(t, a) })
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

// newHandoff returns the project without the rule.
func (a identityAdmin) newHandoff(t *testing.T, slug, identifier string) testDesk {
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

// testHandoffRun has somebody move a work item who could do nothing of what follows.
func testHandoffRun(t *testing.T, a identityAdmin) {
	h := a.newHandoff(t, "runs-handoff", "HAND")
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
