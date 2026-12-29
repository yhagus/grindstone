package migration_test

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// testApprovalEnforcement lets transitions require approvals, on a server of its own.
func testApprovalEnforcement(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("a material change", func(t *testing.T) { testMaterialChange(t, a) })
	t.Run("every way to change a field", func(t *testing.T) { testMaterialPaths(t, a) })
	t.Run("the Trash", func(t *testing.T) { testTrashedApprovals(t, a) })
	t.Run("a change that nothing told", func(t *testing.T) { testOverlookedApprovals(t, a) })
	t.Run("a rule changes a field", func(t *testing.T) { testMaterialRule(t, a) })
	t.Run("a change at the same time", func(t *testing.T) { testStaleApprovals(t, a) })
	t.Run("one approval for one transition", func(t *testing.T) { testUsedApproval(t, a) })
	t.Run("grant, value and approval", func(t *testing.T) { testApprovalAlone(t, a) })
	t.Run("another policy", func(t *testing.T) { testChangedPolicy(t, a) })
	t.Run("a transition that goes", func(t *testing.T) { testLostTransition(t, a) })
	t.Run("another list", func(t *testing.T) { testMovedApprovals(t, a) })
	t.Run("the steps of the transition", func(t *testing.T) { testRequiredSteps(t, a) })
	t.Run("refused policies", func(t *testing.T) { testRefusedPolicies(t, a) })
	t.Run("people and roles that go", func(t *testing.T) { testLostReviewers(t, a) })
	t.Run("hidden fields and roles", func(t *testing.T) { testHiddenMaterial(t, a) })
}

// gate is a project in which the transition edge, from Pending to Ready to Test, needs the approval of ada
// and then of bob. The description and the acceptance criteria are material to it. The Members may
// take the transition.
type gate struct {
	workplace
	edge       transition
	devID, dev string
	adaID, ada string
	bobID, bob string
	criteria   string
}

// newGate returns the project with the requirement.
func (a identityAdmin) newGate(t *testing.T, slug, identifier string) gate {
	t.Helper()
	g := gate{workplace: a.newWorkplace(t, slug, identifier), criteria: "acceptance_criteria"}
	member := g.roles(t)["Member"]
	g.devID, g.dev = g.member(t, slug+"-dev", member)
	g.adaID, g.ada = g.member(t, slug+"-ada", member)
	g.bobID, g.bob = g.member(t, slug+"-bob", member)
	g.field(t, g.criteria, "Acceptance criteria", "long_text", "")
	g.enableEvery(t, "projects/"+g.project.ID)
	g.flow, g.edge = g.draw(t, g.flow, "Pending", "Ready to Test")
	g.permit(t, g.owner, g.flow, []matrixChange{allow(member, g.edge), allow(g.roles(t)["Owner"], g.edge)}, 200, "")
	g.gate(t, needsApproval([]string{reviewStep(1, g.adaID), reviewStep(1, g.bobID)}, "custom_field acceptance_criteria", "field description"))
	return g
}

// needsApproval writes the requirement of an approval with the steps. Each of the material fields is a
// kind and a key.
func needsApproval(steps []string, material ...string) string {
	fields := make([]string, len(material))
	for i, f := range material {
		kind, key, _ := strings.Cut(f, " ")
		fields[i] = `{"kind":"` + kind + `","key":"` + key + `"}`
	}
	return `{"kind":"approval","approval":{"steps":[` + strings.Join(steps, ",") + `],"materialFields":[` + strings.Join(fields, ",") + `]}}`
}

// gate makes requirements the only ones of the edge.
func (g *gate) gate(t *testing.T, requirements ...string) {
	t.Helper()
	g.flow = g.require(t, g.reread(t, g.flow), g.edge, requirements...)
}

// asks requests the approval that the edge requires.
func (g gate) asks(t *testing.T, i workItem) approvalRequest {
	t.Helper()
	r, _ := g.requestApproval(t, g.dev, i.ID, `{"fromStatusId":"`+g.edge.FromStatusID+`","toStatusId":"`+g.edge.ToStatusID+`"}`, 201, "")
	return r
}

// grants has ada and bob approve the submission.
func (g gate) grants(t *testing.T, i workItem, id string, submission int) {
	t.Helper()
	g.decide(t, g.ada, i.ID, id, decision(submission, 0, ""), 201, "")
	g.decide(t, g.bob, i.ID, id, decision(submission, 1, ""), 201, "")
}

// approved returns a new work item with the approval.
func (g gate) approved(t *testing.T, title string) (workItem, approvalRequest) {
	t.Helper()
	i := g.newItem(t, g.list.ID, title, setting(g.criteria, `"It works"`))
	r := g.asks(t, i)
	g.grants(t, i, r.ID, 1)
	return i, r
}

// refusesMove requires that the approval alone stops the transition, for the reason.
func (g gate) refusesMove(t *testing.T, token string, i workItem, members, standing string) {
	t.Helper()
	b := g.refuseSubmission(t, token, i, g.edge, members, 409, "TRANSITION_REQUIREMENTS_UNMET")
	if got := standings(t, b); got != standing {
		t.Errorf("the refusal says %q, want %q: %s", got, standing, b)
	}
}

// standings writes what the details of a refusal name, such as "approval pending, review_link".
func standings(t *testing.T, body []byte) string {
	t.Helper()
	var named []string
	for _, d := range decoded[struct {
		Details []struct {
			Requirement struct{ Kind, Key, ApprovalState string }
		}
	}](t, body).Details {
		named = append(named, strings.Join(strings.Fields(d.Requirement.Kind+" "+d.Requirement.Key+" "+d.Requirement.ApprovalState), " "))
	}
	if err := checkValue("body", decoded[any](t, body), *problem); err != nil {
		t.Error(err)
	}
	return strings.Join(named, ", ")
}

// approvedBy writes the steps of a gate with all approvals.
func approvedBy(slug string) string {
	return strings.ReplaceAll("approved (%-ada approved), approved (%-bob approved)", "%", slug)
}

// standing returns how far the check says that the approval of the work item is.
func (g gate) standing(t *testing.T, token string, i workItem) string {
	t.Helper()
	b := g.examine(t, token, g.flow, g.edge.FromStatusID, g.edge.ToStatusID, `"itemId":"`+i.ID+`"`, "{}", 200, "")
	for _, r := range decoded[struct {
		Requirements []struct {
			Kind, ApprovalState string
			IsMet               bool
		}
	}](t, b).Requirements {
		if r.Kind == "approval" {
			if r.IsMet != (r.ApprovalState == "met") {
				t.Errorf("the check says %s, want only a met approval to be met", b)
			}
			return r.ApprovalState
		}
	}
	return "not required"
}

// requireStanding requires the latest submission, and what the check says about the approval.
func (g gate) requireStanding(t *testing.T, i workItem, id, submission, standing string) {
	t.Helper()
	g.requireReview(t, i.ID, id, submission)
	if got := g.standing(t, g.dev, i); got != standing {
		t.Errorf("the check says that the approval is %s, want %s", got, standing)
	}
}

func testMaterialChange(t *testing.T, a identityAdmin) {
	g := a.newGate(t, "gate-change", "CHG")
	i := g.newItem(t, g.list.ID, "Release", setting(g.criteria, `"It works"`))
	g.refusesMove(t, g.dev, i, "", "approval missing")
	r := g.asks(t, i)
	if r.Submission.String() != "1 pending: open, waiting" || r.Submission.Steps[0].Reviewers[0].Name != "gate-change-ada" || !r.Submission.IsRequired {
		t.Errorf("the request is %+v, want the steps of the transition", r)
	}
	g.refusesMove(t, g.dev, i, "", "approval pending")
	g.settle(t)
	g.decide(t, g.ada, i.ID, r.ID, decision(1, 0, ""), 201, "")
	g.settle(t)
	g.decide(t, g.bob, i.ID, r.ID, decision(1, 1, ""), 201, "")

	// Neither a comment nor a field that is not material takes the approval away.
	g.said(t, g.dev, i.ID, "", "One more thought")
	i, _ = g.editItem(t, g.dev, i, `"title":"Release 2","dueDate":"2031-01-01"`, 200, "")
	g.requireReview(t, i.ID, r.ID, "1 approved: "+approvedBy("gate-change"))
	g.settle(t)
	const asked = "approval_requested by gate-change-dev on CHG-1: approval_requested of Pending to Ready to Test, submission 1 step "
	g.requireInbox(t, g.ada, "all", asked+"0 approved")

	i, _ = g.editItem(t, g.dev, i, setting(g.criteria, `"It works twice"`), 200, "")
	g.requireReview(t, i.ID, r.ID, "1 invalidated: "+approvedBy("gate-change"))
	g.requireLatestHistory(t, i.ID, "approval_invalidated by gate-change-dev", `updated by gate-change-dev: acceptance_criteria "It works" to "It works twice"`)
	g.settle(t)
	const lost = "approval_invalidated by gate-change-dev on CHG-1: approval_invalidated of Pending to Ready to Test, submission 1 invalidated"
	g.requireInbox(t, g.ada, "all", lost+" | "+asked+"0 invalidated")
	g.requireInbox(t, g.bob, "all", lost+" | "+asked+"1 invalidated")
	// What they decided stays, and says what the change was about.
	seen := g.approval(t, g.ada, i.ID, r.ID)
	if v := seen.Submission.Invalidation; v == nil || v.Reason != "material_change" || len(v.Fields) != 1 || v.Fields[0].Key != g.criteria || v.Fields[0].Name != "Acceptance criteria" || v.HiddenFieldCount != 0 || !seen.CanResubmit {
		t.Errorf("the request is %+v, want one that a change of the acceptance criteria ended", seen)
	}
	g.refusesMove(t, g.dev, i, "", "approval invalidated")
	g.decide(t, g.ada, i.ID, r.ID, decision(1, 0, ""), 409, "APPROVAL_ALREADY_DECIDED")

	// The next round starts anew, and the former one stays.
	g.resubmit(t, g.dev, i.ID, r.ID, 1, "", 201, "")
	g.refusesMove(t, g.dev, i, "", "approval pending")
	g.grants(t, i, r.ID, 2)
	g.requireSubmissions(t, g.ada, i.ID, r.ID, "2 approved: "+approvedBy("gate-change"), "1 invalidated: "+approvedBy("gate-change"))
	i, _ = g.submit(t, g.dev, i, g.edge, "", 200, "")
	if used := g.approval(t, g.dev, i.ID, r.ID).Submission; used.UsedAt == nil || used.UsedAt.After(time.Now().Add(time.Minute)) || used.State != "approved" {
		t.Errorf("the submission is %+v, want an approval that is used up", used)
	}

	// The transition used it up, so the next time needs another.
	g.deliver(t, i, "Pending")
	i = g.readItem(t, g.dev, i.ID)
	g.refusesMove(t, g.dev, i, "", "approval missing")
}

// testMaterialPaths changes a material field by each operation that can, also where nobody edits the work
// item itself.
func testMaterialPaths(t *testing.T, a identityAdmin) {
	g := a.newGate(t, "gate-paths", "PATH")
	points := g.scales(t)[0]
	g.chooseScale(t, g.project.ID, points.ID)
	member := g.roles(t)["Member"]
	helperID, _ := g.member(t, "gate-paths-helper", member)
	leaverID, leaver := g.member(t, "gate-paths-leaver", member)
	goneID, _ := g.member(t, "gate-paths-gone", member)
	tester := g.field(t, "tester", "Tester", "users", "")
	urgent, _ := g.label(t, g.owner, g.project.ID, `{"name":"Urgent","color":"#e5484d"}`, 201, "")
	g.enableEvery(t, "projects/"+g.project.ID)
	every := []string{"custom_field acceptance_criteria", "custom_field " + tester.Key}
	for _, key := range []string{"title", "description", "type", "priority", "estimate", "labels", "assignees", "primary_assignee", "start_date", "due_date", "review_link"} {
		every = append(every, "field "+key)
	}
	g.gate(t, needsApproval([]string{reviewStep(1, g.adaID), reviewStep(1, g.bobID)}, every...))
	types, priorities := g.choices(t, typeCatalog), g.choices(t, priorityCatalog)
	edit := func(changes string) func(*testing.T, workItem) {
		return func(t *testing.T, i workItem) { g.editItem(t, g.dev, i, changes, 200, "") }
	}
	full := setting(g.criteria, `"It works"`) + `,"description":"Before","typeId":"` + types[0].ID + `","priorityId":"` + priorities[0].ID + `",` + estimate(points.value(t, "3")) + `,"labelIds":["` + urgent.ID + `"]`
	for _, c := range []struct {
		name, members string
		change        func(*testing.T, workItem)
		fields        string
	}{
		{"title", full, edit(`"title":"Else"`), "title"},
		{"description", full, edit(`"description":"After"`), "description"},
		{"type", full, edit(`"typeId":"` + types[1].ID + `"`), "type"},
		{"priority", full, edit(`"priorityId":"` + priorities[1].ID + `"`), "priority"},
		{"estimate", full, edit(estimate(points.value(t, "5"))), "estimate"},
		{"labels", full, edit(`"labelIds":[]`), "labels"},
		{"assignees", full, edit(assignment("", helperID)), "assignees"},
		{"primary assignee", full + "," + assignment("", helperID), edit(assignment(helperID, helperID)), "primary_assignee"},
		{"dates", full, edit(`"startDate":"2031-01-01","dueDate":"2031-02-01"`), "due_date, start_date"},
		{"review link", full, edit(`"reviewLink":"https://example.test/1"`), "review_link"},
		{"custom field", full, edit(setting(tester.Key, `["`+helperID+`"]`)), "tester"},
		{"several at once", full, func(t *testing.T, i workItem) { g.editItems(t, g.dev, `"description":"All"`, i) }, "description"},
		{"a member who is removed", full + "," + assignment(helperID, helperID), func(t *testing.T, _ workItem) {
			apiHTTP(t, g.base, "DELETE", g.path("members/"+helperID), "", g.owner, 204, "")
		}, "assignees, primary_assignee"},
		{"a member who leaves", strings.Replace(full, `"It works"`, `"It works","tester":["`+leaverID+`"]`, 1), func(t *testing.T, _ workItem) {
			apiHTTP(t, g.base, "POST", g.path("leave"), "", leaver, 204, "")
		}, "tester"},
		{"another scale", full, func(t *testing.T, _ workItem) { g.chooseScale(t, g.project.ID, g.scales(t)[2].ID) }, "estimate"},
		{"a deleted label", strings.Replace(full, `,`+estimate(points.value(t, "3")), "", 1), func(t *testing.T, _ workItem) { g.unlabel(t, g.owner, g.project.ID, urgent.ID, 204, "") }, "labels"},
	} {
		t.Run(c.name, func(t *testing.T) {
			i := g.newItem(t, g.list.ID, "Release", c.members)
			r := g.asks(t, i)
			g.grants(t, i, r.ID, 1)
			g.requireStanding(t, i, r.ID, "1 approved: "+approvedBy("gate-paths"), "met")
			c.change(t, i)
			g.requireStanding(t, i, r.ID, "1 invalidated: "+approvedBy("gate-paths"), "invalidated")
			keys := []string{}
			for _, f := range g.approval(t, g.dev, i.ID, r.ID).Submission.Invalidation.Fields {
				keys = append(keys, f.Key)
			}
			if got := strings.Join(keys, ", "); got != c.fields {
				t.Errorf("the change was about %q, want %q", got, c.fields)
			}
			g.refusesMove(t, g.dev, g.readItem(t, g.dev, i.ID), "", "approval invalidated")
		})
	}

	// The end of an account takes it out of the work items without a trace in their history, but not
	// out of the reviews.
	i := g.newItem(t, g.list.ID, "Release", assignment("", goneID))
	r := g.asks(t, i)
	g.grants(t, i, r.ID, 1)
	tested := g.newItem(t, g.list.ID, "Tested", setting(tester.Key, `["`+goneID+`"]`))
	pending := g.asks(t, tested)
	untouched := g.newItem(t, g.list.ID, "Untouched", assignment("", g.devID))
	kept := g.asks(t, untouched)
	apiHTTP(t, a.base, "DELETE", "users/"+goneID, "", a.token, 204, "")
	g.requireReview(t, i.ID, r.ID, "1 invalidated: "+approvedBy("gate-paths"))
	g.requireReview(t, tested.ID, pending.ID, "1 invalidated: closed, closed")
	g.requireReview(t, untouched.ID, kept.ID, "1 pending: open, waiting")
	g.requireLatestHistory(t, i.ID, "approval_invalidated by ", "approval_granted by gate-paths-bob")
	g.settle(t)
	g.requireNews(t, g.bob, i, "approval_invalidated")
	g.requireNews(t, g.ada, tested, "approval_invalidated")
	g.refusesMove(t, g.dev, g.readItem(t, g.dev, i.ID), "", "approval invalidated")
	next := g.asks(t, i)
	g.grants(t, i, next.ID, 1)

	// Other names of what the work item has are no change of it, and neither are the fields that no form edits.
	g.rechoose(t, typeCatalog, g.owner, g.choices(t, typeCatalog)[0], `"name":"Chore"`, 200, "")
	other := g.newItem(t, g.list.ID, "Other", "")
	g.link(t, g.dev, i.ID, g.kindNamed(t, "Relates to"), "outward", other.ID, 201, "")
	if got := g.standing(t, g.dev, i); got != "met" {
		t.Errorf("the approval is %s after a rename and a relationship, want met", got)
	}
}

// requireNews requires the kind of the latest notification about the work item.
func (g gate) requireNews(t *testing.T, token string, i workItem, want string) {
	t.Helper()
	news := g.arrived(t, token)
	latest := slices.IndexFunc(news, func(n string) bool { return strings.HasSuffix(n, " "+i.Key) })
	if latest < 0 || news[latest] != want+" "+i.Key {
		t.Errorf("the news are %q, want the latest one about %s to be %s", news, i.Key, want)
	}
}

// testTrashedApprovals changes what a review is about while its work item is in the Trash, or by a purge.
func testTrashedApprovals(t *testing.T, a identityAdmin) {
	g := a.newGate(t, "gate-trash", "BIN")
	related := g.field(t, "related", "Related", "work_items", "")
	g.enableEvery(t, "projects/"+g.project.ID)
	g.gate(t, needsApproval([]string{reviewStep(1, g.adaID), reviewStep(1, g.bobID)}, "field labels", "custom_field related"))
	labelled := func(title string) (workItem, label) {
		urgent, _ := g.label(t, g.owner, g.project.ID, `{"name":"`+title+`","color":"#e5484d"}`, 201, "")
		return g.newItem(t, g.list.ID, title, `"labelIds":["`+urgent.ID+`"]`), urgent
	}

	// The review of a work item that comes back ends with it, unless nothing changed.
	pending, first := labelled("Pending")
	open := g.asks(t, pending)
	same, _ := labelled("Same")
	kept := g.asks(t, same)
	g.settle(t)
	deletion, unchanged := g.discard(t, g.owner, "work_item", pending.ID), g.discard(t, g.owner, "work_item", same.ID)
	g.unlabel(t, g.owner, g.project.ID, first.ID, 204, "")
	g.restore(t, g.owner, deletion, "", 204, "")
	g.restore(t, g.owner, unchanged, "", 204, "")
	g.requireStanding(t, pending, open.ID, "1 invalidated: closed, closed", "invalidated")
	g.requireStanding(t, same, kept.ID, "1 pending: open, waiting", "pending")
	g.requireLatestHistory(t, pending.ID, "approval_invalidated by gate-trash", "restored by gate-trash")
	g.settle(t)
	g.requireNews(t, g.ada, pending, "approval_invalidated")
	g.decide(t, g.ada, pending.ID, open.ID, decision(1, 0, ""), 409, "APPROVAL_CHANGED")

	// The same goes for a list with everything in it.
	approved, second := labelled("Approved")
	granted := g.asks(t, approved)
	g.grants(t, approved, granted.ID, 1)
	deletion = g.discard(t, g.owner, "list", g.list.ID)
	g.unlabel(t, g.owner, g.project.ID, second.ID, 204, "")
	g.restore(t, g.owner, deletion, "", 204, "")
	g.requireStanding(t, approved, granted.ID, "1 invalidated: "+approvedBy("gate-trash"), "invalidated")
	g.requireStanding(t, same, kept.ID, "1 pending: open, waiting", "pending")
	g.refusesMove(t, g.dev, g.readItem(t, g.dev, approved.ID), "", "approval invalidated")

	// A purge takes the work item out of the fields of others.
	target := g.newItem(t, g.list.ID, "Target", "")
	source := g.newItem(t, g.list.ID, "Source", setting(related.Key, `["`+target.ID+`"]`))
	review := g.asks(t, source)
	deletion = g.discard(t, g.owner, "work_item", target.ID)
	g.requireStanding(t, source, review.ID, "1 pending: open, waiting", "pending")
	g.purge(t, g.owner, deletion, 204, "")
	g.requireStanding(t, source, review.ID, "1 invalidated: closed, closed", "invalidated")
	if ended := g.approval(t, g.dev, source.ID, review.ID).Submission.Invalidation; ended == nil || len(ended.Fields) != 1 || ended.Fields[0].Key != "related" {
		t.Errorf("the review ended with %+v, want a change of the related work items", ended)
	}
	g.requireLatestHistory(t, source.ID, "approval_invalidated by gate-trash", "approval_requested by gate-trash-dev")
}

// testOverlookedApprovals has a review whose work item changed without anybody ending it. Whoever meets it
// is refused, and that ends it for good.
func testOverlookedApprovals(t *testing.T, a identityAdmin) {
	g := a.newGate(t, "gate-stale", "STALE")
	pending := g.newItem(t, g.list.ID, "Pending", "")
	open := g.asks(t, pending)
	approved, granted := g.approved(t, "Approved")
	g.settle(t)
	g.state.DescribeWorkItem(t, pending.ID, "Something else")
	g.state.DescribeWorkItem(t, approved.ID, "Something else")
	g.requireReview(t, pending.ID, open.ID, "1 pending: open, waiting")

	g.decide(t, g.ada, pending.ID, open.ID, decision(1, 0, ""), 409, "APPROVAL_CHANGED")
	g.requireStanding(t, pending, open.ID, "1 invalidated: closed, closed", "invalidated")
	g.requireLatestHistory(t, pending.ID, "approval_invalidated by gate-stale-ada", "approval_requested by gate-stale-dev")
	// A refusal for another reason ends it just as well.
	g.requestApproval(t, g.dev, approved.ID, `{"fromStatusId":"`+g.edge.FromStatusID+`","toStatusId":"`+g.edge.ToStatusID+`","steps":[`+reviewStep(1, g.adaID)+`]}`, 400, "VALIDATION_FAILED")
	g.requireStanding(t, approved, granted.ID, "1 invalidated: "+approvedBy("gate-stale"), "invalidated")
	g.settle(t)
	g.requireNews(t, g.bob, approved, "approval_invalidated")
	g.resubmit(t, g.dev, pending.ID, open.ID, 1, "", 201, "")
	g.decide(t, g.ada, pending.ID, open.ID, decision(2, 0, ""), 201, "")
	g.requireReview(t, pending.ID, open.ID, "2 pending: approved (gate-stale-ada approved), open")
}

// testMaterialRule has a rule change a material field with its own grant, and fail without it.
func testMaterialRule(t *testing.T, a identityAdmin) {
	g := a.newGate(t, "gate-rule", "RULE")
	g.gate(t, needsApproval([]string{reviewStep(1, g.adaID), reviewStep(1, g.bobID)}, "field due_date"))
	rule := g.newRule(t, "Plan", `"enabled":true`, acting(onChange("title"), "", dueTomorrow), granting(remarking(grant("view_field", "ALL", ""), grant("edit_field", "ALL", "due_date"))...))
	first, asked := g.approved(t, "First")
	second, kept := g.approved(t, "Second")
	g.settle(t)

	first, _ = g.editItem(t, g.dev, first, `"title":"First again"`, 200, "")
	g.settle(t)
	g.requireRuns(t, g.owner, "work-items/"+first.ID, "Plan on RULE-1: done")
	g.requireStanding(t, first, asked.ID, "1 invalidated: "+approvedBy("gate-rule"), "invalidated")
	g.refusesMove(t, g.dev, g.readItem(t, g.dev, first.ID), "", "approval invalidated")
	entries, _ := g.history(t, g.owner, first.ID, "limit=1")
	if got := entries[0].describe(); got != "approval_invalidated by Plan for gate-rule-dev" {
		t.Errorf("the history has %q, want the end of the approval by the rule", got)
	}
	const lost = "approval_invalidated by rule Plan for gate-rule-dev on RULE-1: approval_invalidated of Pending to Ready to Test, submission 1 invalidated"
	if got := g.inbox(t, g.bob, "").Items[0].Notifications[0].String(); got != lost {
		t.Errorf("the latest news of bob is\n%s\nwant\n%s", got, lost)
	}

	// Without its grant the rule changes nothing, and the approval stays.
	g.editRule(t, g.owner, g.readRule(t, g.owner, rule.ID, 200, ""), granting(remarking()...), 200, "")
	second, _ = g.editItem(t, g.dev, second, `"title":"Second again"`, 200, "")
	g.settle(t)
	if got := g.readItem(t, g.dev, second.ID); got.DueDate == nil || *got.DueDate != "" {
		t.Errorf("the work item is %+v, want no due date", got)
	}
	g.requireStanding(t, second, kept.ID, "1 approved: "+approvedBy("gate-rule"), "met")
	g.submit(t, g.dev, second, g.edge, "", 200, "")
}

// testStaleApprovals has an edit meet the last approval and the transition, each first once. The changed
// work item never moves without another review.
func testStaleApprovals(t *testing.T, a identityAdmin) {
	g := a.newGate(t, "gate-races", "RACE")
	for name, editFirst := range map[string]bool{"edit before approval": true, "approval before edit": false} {
		t.Run(name, func(t *testing.T) {
			i := g.newItem(t, g.list.ID, "Release", setting(g.criteria, `"It works"`))
			r := g.asks(t, i)
			g.decide(t, g.ada, i.ID, r.ID, decision(1, 0, ""), 201, "")
			g.settle(t)
			edit := sent{"PATCH", "work-items/" + i.ID, `{"updatedAt":"` + written(i.UpdatedAt) + `",` + setting(g.criteria, `"It breaks"`) + `}`}
			approve := sent{"POST", "work-items/" + i.ID + "/approval-requests/" + r.ID + "/decisions", decision(1, 1, "")}
			if editFirst {
				if got := g.raceAs(t, [2]sent{edit, approve}, [2]string{g.dev, g.bob}); got != [2]int{200, 409} {
					t.Errorf("the edit and the approval answer %v, want 200 and 409", got)
				}
				g.requireReview(t, i.ID, r.ID, "1 invalidated: approved (gate-races-ada approved), closed")
			} else {
				if got := g.raceAs(t, [2]sent{approve, edit}, [2]string{g.bob, g.dev}); got != [2]int{201, 200} {
					t.Errorf("the approval and the edit answer %v, want 201 and 200", got)
				}
				g.requireReview(t, i.ID, r.ID, "1 invalidated: "+approvedBy("gate-races"))
			}
			g.refusesMove(t, g.dev, g.readItem(t, g.dev, i.ID), "", "approval invalidated")
		})
	}
	for name, editFirst := range map[string]bool{"edit before transition": true, "transition before edit": false} {
		t.Run(name, func(t *testing.T) {
			i, r := g.approved(t, "Release")
			g.settle(t)
			members := func(changes string) string { return `{"updatedAt":"` + written(i.UpdatedAt) + `",` + changes + `}` }
			edit := sent{"PATCH", "work-items/" + i.ID, members(setting(g.criteria, `"It breaks"`))}
			move := sent{"PATCH", "work-items/" + i.ID, members(moving(g.edge))}
			requests, want := [2]sent{move, edit}, "1 approved: "+approvedBy("gate-races")
			if editFirst {
				requests, want = [2]sent{edit, move}, "1 invalidated: "+approvedBy("gate-races")
			}
			if got := g.raceAs(t, requests, [2]string{g.dev, g.dev}); got != [2]int{200, 409} {
				t.Errorf("the requests answer %v, want 200 and 409", got)
			}
			g.requireReview(t, i.ID, r.ID, want)
			now := g.readItem(t, g.dev, i.ID)
			if moved := now.StatusID == g.edge.ToStatusID; moved == editFirst {
				t.Errorf("the work item is in %s, want it moved only when the transition was first", now.StatusID)
			}
			if editFirst {
				g.refusesMove(t, g.dev, now, "", "approval invalidated")
			}
		})
	}
	// A change of several races the same way.
	i, r := g.approved(t, "Together")
	g.settle(t)
	got := g.raceAs(t, [2]sent{{"POST", "work-item-edits", editsBody(`"description":"Changed"`, i)}, {"POST", "work-item-edits", editsBody(`"statusId":"`+g.edge.ToStatusID+`"`, i)}}, [2]string{g.dev, g.dev})
	if got != [2]int{200, 409} {
		t.Errorf("the changes of several answer %v, want 200 and 409", got)
	}
	g.requireReview(t, i.ID, r.ID, "1 invalidated: "+approvedBy("gate-races"))
}

// testUsedApproval changes the work item in the request of the transition, and takes the transition twice.
func testUsedApproval(t *testing.T, a identityAdmin) {
	g := a.newGate(t, "gate-once", "ONCE")
	i, r := g.approved(t, "Release")
	g.requestApproval(t, g.dev, i.ID, `{"fromStatusId":"`+g.edge.FromStatusID+`","toStatusId":"`+g.edge.ToStatusID+`"}`, 409, "APPROVAL_ALREADY_MET")
	changed := setting(g.criteria, `"It breaks"`)
	g.refusesMove(t, g.dev, i, changed, "approval invalidated")
	g.refuseItems(t, g.dev, `"statusId":"`+g.edge.ToStatusID+`",`+changed, []workItem{i}, "items.0.statusId TRANSITION_REQUIREMENTS_UNMET: Get the approval of the reviewers")
	// A refusal leaves the approval as it was, which still allows the change of another field.
	g.requireStanding(t, i, r.ID, "1 approved: "+approvedBy("gate-once"), "met")
	i, _ = g.submit(t, g.dev, i, g.edge, `"title":"Release 2",`+setting(g.criteria, `"It works"`), 200, "")
	g.requireStanding(t, i, r.ID, "1 approved: "+approvedBy("gate-once"), "missing")

	g.deliver(t, i, "Pending")
	i = g.readItem(t, g.dev, i.ID)
	g.refusesMove(t, g.dev, i, "", "approval missing")
	next := g.asks(t, i)
	g.decide(t, g.ada, i.ID, next.ID, decision(1, 0, "Not again"), 201, "")
	g.refusesMove(t, g.dev, i, "", "approval rejected")
	g.resubmit(t, g.dev, i.ID, next.ID, 1, "", 201, "")
	g.withdrawApproval(t, g.dev, i.ID, next.ID, 2, 200, "")
	g.refusesMove(t, g.dev, i, "", "approval missing")
	// A change of a used approval is nobody's concern any more.
	g.settle(t)
	before := len(g.inbox(t, g.bob, "").Items)
	i, _ = g.editItem(t, g.dev, i, changed, 200, "")
	g.settle(t)
	if after := len(g.inbox(t, g.bob, "").Items); after != before {
		t.Errorf("the inbox went from %d to %d entries, want no news", before, after)
	}
	g.requireReview(t, i.ID, r.ID, "1 approved: "+approvedBy("gate-once"))
}

// testApprovalAlone lacks the grant, a value and the approval in turn, at every way to take a transition. The
// board sends the request of a single edit.
func testApprovalAlone(t *testing.T, a identityAdmin) {
	g := a.newGate(t, "gate-alone", "ALONE")
	_, outsider := g.member(t, "gate-alone-outsider", g.role(t, "Editor", all("folder.view", "work_item.view", "work_item.view_field", "work_item.edit_field", "approval.request")...))
	policy := needsApproval([]string{reviewStep(1, g.adaID), reviewStep(1, g.bobID)}, "field description")
	g.gate(t, needsPriority, policy)
	g.enableEvery(t, "projects/"+g.project.ID)
	priority := `"priorityId":"` + g.choices(t, priorityCatalog)[1].ID + `"`
	reviewed := func(members string) workItem {
		t.Helper()
		i := g.newItem(t, g.list.ID, "Release", members)
		g.grants(t, i, g.asks(t, i).ID, 1)
		return i
	}
	complete, valueless, unreviewed := reviewed(priority), reviewed(`"priorityId":""`), g.newItem(t, g.list.ID, "Release", priority)
	neither := g.newItem(t, g.list.ID, "Release", `"priorityId":""`)

	// An approval moves nobody without the grant.
	g.refuseSubmission(t, outsider, complete, g.edge, "", 403, "AUTH_FORBIDDEN")
	g.refuseItems(t, outsider, `"statusId":"`+g.edge.ToStatusID+`"`, []workItem{complete}, "items.0"+forbiddenItem)
	g.refusesMove(t, g.dev, valueless, "", "field priority")
	g.refusesMove(t, g.dev, unreviewed, "", "approval missing")
	g.refusesMove(t, g.dev, neither, "", "field priority, approval missing")
	g.refuseItems(t, g.dev, `"statusId":"`+g.edge.ToStatusID+`"`, []workItem{complete, valueless, unreviewed, neither},
		"items.1.statusId TRANSITION_REQUIREMENTS_UNMET: Fill in the field priority", "items.2.statusId TRANSITION_REQUIREMENTS_UNMET: Get the approval of the reviewers",
		"items.3.statusId TRANSITION_REQUIREMENTS_UNMET: Fill in the field priority", "items.3.statusId TRANSITION_REQUIREMENTS_UNMET: Get the approval of the reviewers")
	// The form explains the same before it submits.
	item := `{"fields":{"priority":"High"}}`
	for _, c := range []struct{ token, of, item, want string }{
		{g.dev, `,"itemId":"` + complete.ID + `"`, item, "allowed; +field priority; +approval"},
		{g.dev, `,"itemId":"` + complete.ID + `"`, `{}`, "refused; -field priority; +approval"},
		{g.dev, `,"itemId":"` + unreviewed.ID + `"`, item, "refused; +field priority; -approval"},
		{g.dev, "", item, "refused; +field priority; -approval"},
		{outsider, `,"itemId":"` + complete.ID + `"`, item, "refused; no grant; +field priority; +approval"},
	} {
		g.requireCheck(t, c.token, g.flow, "Pending", "Ready to Test", `"listId":"`+g.list.ID+`"`+c.of, c.item, c.want)
	}
	g.examine(t, g.dev, g.flow, g.edge.FromStatusID, g.edge.ToStatusID, `"itemId":"`+unknownID+`"`, item, 404, "NOT_FOUND")
	blindID, blind := g.member(t, "gate-alone-blind", g.roles(t)["Member"])
	g.assign(t, g.project.ID, blindID, g.role(t, "Nothing", all("folder.view")...))
	g.examine(t, blind, g.flow, g.edge.FromStatusID, g.edge.ToStatusID, `"itemId":"`+complete.ID+`"`, item, 404, "NOT_FOUND")

	// The missing value can come with the transition, and with all three it goes through everywhere.
	g.submit(t, g.dev, valueless, g.edge, priority, 200, "")
	if done := g.editItems(t, g.dev, `"statusId":"`+g.edge.ToStatusID+`"`, complete); done.Items[0].StatusID != g.edge.ToStatusID {
		t.Errorf("the work item is %+v, want it moved", done.Items[0])
	}
	if used := g.requests(t, g.dev, complete.ID, "").Items[0].Submission.UsedAt; used == nil {
		t.Error("the change of several left the approval unused")
	}
}

// testChangedPolicy changes what the transition requires while reviews are pending and approved.
func testChangedPolicy(t *testing.T, a identityAdmin) {
	g := a.newGate(t, "gate-policy", "POL")
	steps := []string{reviewStep(1, g.adaID), reviewStep(1, g.bobID)}
	const criteria, description = "custom_field acceptance_criteria", "field description"
	i, r := g.approved(t, "Approved")
	waiting := g.newItem(t, g.list.ID, "Waiting", "")
	pending := g.asks(t, waiting)
	g.settle(t)

	// The same approval in another order, or with other requirements, is the same.
	g.gate(t, needsApproval(steps, description, criteria), needsReview)
	g.gate(t, needsApproval(steps, criteria, description))
	g.requireStanding(t, i, r.ID, "1 approved: "+approvedBy("gate-policy"), "met")
	g.requireStanding(t, waiting, pending.ID, "1 pending: open, waiting", "pending")

	submission := 1
	for _, c := range []struct {
		name, requirement, ended string
	}{
		{"one material field less", needsApproval(steps, criteria), "1 invalidated: approved (gate-policy-ada approved), approved (gate-policy-bob approved)"},
		{"one step less", needsApproval(steps[:1], criteria), "2 invalidated: approved (gate-policy-ada approved), approved (gate-policy-bob approved)"},
		{"another reviewer", needsApproval([]string{reviewStep(1, g.bobID)}, criteria), "3 invalidated: approved (gate-policy-ada approved)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			g.gate(t, c.requirement)
			g.requireStanding(t, i, r.ID, c.ended, "invalidated")
			ended := g.approval(t, g.dev, i.ID, r.ID).Submission.Invalidation
			if ended == nil || ended.Reason != "policy_change" || len(ended.Fields) != 0 {
				t.Errorf("the approval ended with %+v, want a change of the policy", ended)
			}
			g.refusesMove(t, g.dev, g.readItem(t, g.dev, i.ID), "", "approval invalidated")
			next, _ := g.resubmit(t, g.dev, i.ID, r.ID, submission, "", 201, "")
			submission++
			for n, step := range next.Submission.Steps {
				token := map[string]string{"gate-policy-ada": g.ada, "gate-policy-bob": g.bob}[step.Reviewers[0].Name]
				g.decide(t, token, i.ID, r.ID, decision(submission, n, ""), 201, "")
			}
			if got := g.standing(t, g.dev, i); got != "met" {
				t.Errorf("the approval is %s after another review, want met", got)
			}
		})
	}
	g.requireStanding(t, waiting, pending.ID, "1 invalidated: closed, closed", "invalidated")
	g.decide(t, g.ada, waiting.ID, pending.ID, decision(1, 0, ""), 409, "APPROVAL_CHANGED")
	g.settle(t)
	news := slices.DeleteFunc(g.arrived(t, g.ada), func(n string) bool { return !strings.HasSuffix(n, " "+waiting.Key) })
	if want := []string{"approval_invalidated POL-2", "approval_requested POL-2"}; !slices.Equal(news, want) {
		t.Errorf("ada hears %q about the pending review, want %q", news, want)
	}

	// Without the requirement nothing is needed, and an approval from before does not count for a later one.
	g.gate(t)
	g.requireReview(t, i.ID, r.ID, "4 invalidated: approved (gate-policy-bob approved)")
	g.gate(t, needsApproval([]string{reviewStep(1, g.bobID)}, criteria))
	g.refusesMove(t, g.dev, g.readItem(t, g.dev, i.ID), "", "approval invalidated")
	g.gate(t)
	g.submit(t, g.dev, g.readItem(t, g.dev, i.ID), g.edge, "", 200, "")
}

// testLostTransition ends approvals with their transition, so that nobody waits for a review that can never end.
func testLostTransition(t *testing.T, a identityAdmin) {
	g := a.newGate(t, "gate-lost", "LOST")
	approved, r := g.approved(t, "Approved")
	pending := g.newItem(t, g.list.ID, "Pending", "")
	open := g.asks(t, pending)
	requireGone := func(i workItem, id, submission string) {
		t.Helper()
		g.requireReview(t, i.ID, id, submission)
		if got := g.approval(t, g.dev, i.ID, id); got.Submission.Invalidation == nil || got.Submission.Invalidation.Reason != "transition_gone" || got.CanWithdraw {
			t.Errorf("the request is %+v, want one whose transition is gone", got)
		}
	}
	apiHTTP(t, g.base, "DELETE", g.path("workflows/"+g.flow.ID+"/transitions/"+g.edge.ID), "", g.owner, 204, "")
	requireGone(approved, r.ID, "1 invalidated: "+approvedBy("gate-lost"))
	requireGone(pending, open.ID, "1 invalidated: closed, closed")

	// Drawn again, the transition with the same approval is another one.
	redraw := func(from, to string) {
		t.Helper()
		g.flow, g.edge = g.draw(t, g.reread(t, g.flow), from, to)
		g.permit(t, g.owner, g.flow, []matrixChange{allow(g.roles(t)["Member"], g.edge)}, 200, "")
		g.gate(t, needsApproval([]string{reviewStep(1, g.adaID), reviewStep(1, g.bobID)}, "custom_field acceptance_criteria", "field description"))
	}
	redraw("Pending", "Ready to Test")
	g.refusesMove(t, g.dev, g.readItem(t, g.dev, approved.ID), "", "approval invalidated")
	g.resubmit(t, g.dev, approved.ID, r.ID, 1, "", 201, "")
	g.resubmit(t, g.dev, pending.ID, open.ID, 1, "", 201, "")

	// A retired status takes its transitions along, and the work items with it move without one.
	impact := g.foresee(t, g.owner, g.flow, "Pending")
	g.flow, _ = g.retire(t, g.owner, g.flow, impact.ImpactRevision, []string{replacing(g.edge.FromStatusID, g.flow.status(t, "Ready to Test"))}, 200, "")
	requireGone(approved, r.ID, "2 invalidated: closed, closed")
	requireGone(pending, open.ID, "2 invalidated: closed, closed")

	// Another workflow for the project leaves nothing of the former one.
	redraw("Ready to Test", "Done")
	i, last := g.approvedAs(t, approved)
	other := g.delivery(t, "Other")
	switching := g.foreseeChoice(t, g.owner, "projects/"+g.project.ID, other.ID)
	g.patch(t, g.owner, g.project, selects(other.ID)+`,"impactRevision":"`+switching.ImpactRevision+`","statusReplacements":[`+replacing(g.edge.FromStatusID, other.status(t, "Pending"))+`]`, 200, "")
	requireGone(i, last.ID, "1 invalidated: "+approvedBy("gate-lost"))
}

// approvedAs has ada and bob approve the present transition of the work item.
func (g gate) approvedAs(t *testing.T, i workItem) (workItem, approvalRequest) {
	t.Helper()
	i = g.readItem(t, g.dev, i.ID)
	r := g.asks(t, i)
	g.grants(t, i, r.ID, 1)
	return i, r
}

// testMovedApprovals carries an approval into another list, with and without a material change.
func testMovedApprovals(t *testing.T, a identityAdmin) {
	g := a.newGate(t, "gate-moves", "MOVE")
	near := g.team.list(t, g.project, "Near", "")
	other := g.itemsIn(t, "OTHER", g.flow)
	g.enableEvery(t, "projects/"+other.project.ID)
	i, r := g.approved(t, "Release")
	i = g.moveOne(t, near.ID, i)
	g.requireStanding(t, i, r.ID, "1 approved: "+approvedBy("gate-moves"), "met")
	i = g.moveOne(t, other.list.ID, i)
	g.requireStanding(t, i, r.ID, "1 approved: "+approvedBy("gate-moves"), "met")
	g.gate(t, needsApproval([]string{reviewStep(1, g.adaID), reviewStep(1, g.bobID)}, "field labels"))
	urgent, _ := g.label(t, g.owner, other.project.ID, `{"name":"Urgent","color":"#e5484d"}`, 201, "")
	i, _ = g.editItem(t, g.owner, g.readItem(t, g.owner, i.ID), `"labelIds":["`+urgent.ID+`"]`, 200, "")
	i, r = g.approvedAs(t, i)
	done, _ := g.relocate(t, g.owner, near.ID, acceptingLoss, 200, "", i)
	g.requireStanding(t, done.Items[0], r.ID, "1 invalidated: "+approvedBy("gate-moves"), "invalidated")
	g.refusesMove(t, g.dev, done.Items[0], "", "approval invalidated")

	// A list with another workflow has none of the transitions, so its reviews end.
	i, r = g.approvedAs(t, done.Items[0])
	pending := g.newItem(t, near.ID, "Pending", "")
	open := g.asks(t, pending)
	foreign := g.delivery(t, "Foreign")
	away := g.itemsIn(t, "AWAY", foreign)
	g.relocate(t, g.owner, away.list.ID, mapped(replacing(g.edge.FromStatusID, foreign.status(t, "Pending")))+","+acceptingLoss, 200, "", i, pending)
	g.requireReview(t, i.ID, r.ID, "1 invalidated: "+approvedBy("gate-moves"))
	g.requireReview(t, pending.ID, open.ID, "1 invalidated: closed, closed")
	if got := g.approval(t, g.dev, i.ID, r.ID); got.Submission.Invalidation.Reason != "transition_gone" || got.CanResubmit {
		t.Errorf("the request is %+v, want one whose transition is gone", got)
	}

	// There and back again is no transition, so it needs no approval. Who does not manage workflows can
	// only come back in a status that counts as before, and Ready to Test counts as started work.
	free := g.newItem(t, near.ID, "Free", "")
	waiting := g.asks(t, free)
	out, _ := g.relocate(t, g.dev, away.list.ID, mapped(replacing(g.edge.FromStatusID, foreign.status(t, "Pending")))+","+acceptingLoss, 200, "", free)
	returning := mapped(replacing(foreign.status(t, "Pending"), g.edge.ToStatusID)) + "," + acceptingLoss
	g.relocate(t, g.dev, near.ID, returning, 409, "STATUS_EFFECT_MISMATCH", out.Items[0])
	back, _ := g.relocate(t, g.owner, near.ID, returning, 200, "", out.Items[0])
	if got := back.Items[0].StatusID; got != g.edge.ToStatusID {
		t.Errorf("the work item came back in %s, want the status behind the transition", got)
	}
	g.requireReview(t, free.ID, waiting.ID, "1 invalidated: closed, closed")
	entries, _ := g.history(t, g.owner, free.ID, "limit=100")
	moves := 0
	for _, e := range entries {
		if e.Kind == "transitioned" {
			t.Errorf("the history has %q, want no transition", e.describe())
		}
		if e.Kind == "moved" {
			moves++
		}
	}
	if moves != 2 {
		t.Errorf("the history has %d moves, want both", moves)
	}
}

// testRequiredSteps tells the requests for a transition that requires an approval from all others.
func testRequiredSteps(t *testing.T, a identityAdmin) {
	g := a.newGate(t, "gate-steps", "STEPS")
	i := g.newItem(t, g.list.ID, "Release", "")
	_, b := g.requestApproval(t, g.dev, i.ID, requesting(g.edge, reviewStep(1, g.w.OwnerID)), 400, "VALIDATION_FAILED")
	requireFields(t, b, "steps")
	r := g.asks(t, i)
	g.decide(t, g.ada, i.ID, r.ID, decision(1, 0, "No"), 201, "")
	_, b = g.resubmit(t, g.dev, i.ID, r.ID, 1, `,"steps":[`+reviewStep(1, g.w.OwnerID)+`]`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "steps")
	g.requireReview(t, i.ID, r.ID, `1 rejected: rejected (gate-steps-ada rejected "No"), closed`)
	// Whoever asks is no reviewer, and here nobody could replace ada.
	asked, _ := g.resubmit(t, g.dev, i.ID, r.ID, 1, "", 201, "")
	if asked.Submission.String() != "2 pending: open, waiting" || asked.Submission.Steps[0].Reviewers[0].ID != g.adaID || !asked.Submission.IsRequired {
		t.Errorf("the submission is %+v, want the steps of the transition", asked.Submission)
	}
	g.withdrawApproval(t, g.dev, i.ID, r.ID, 2, 200, "")
	if _, b := g.resubmit(t, g.ada, i.ID, r.ID, 2, "", 409, "APPROVAL_OUT_OF_REACH"); strings.Contains(string(b), g.adaID) {
		t.Errorf("the refusal is %s, want no names", b)
	}

	// Elsewhere the requester chooses, and the answer gates nothing.
	flow, free := g.draw(t, g.reread(t, g.flow), "Pending", "Done")
	g.permit(t, g.owner, flow, []matrixChange{allow(g.roles(t)["Member"], free)}, 200, "")
	_, b = g.requestApproval(t, g.dev, i.ID, requesting(free), 400, "VALIDATION_FAILED")
	requireFields(t, b, "steps")
	loose, _ := g.requestApproval(t, g.dev, i.ID, requesting(free, reviewStep(1, g.adaID)), 201, "")
	if loose.Submission.IsRequired {
		t.Errorf("the request is %+v, want one that gates nothing", loose)
	}
	g.decide(t, g.ada, i.ID, loose.ID, decision(1, 0, ""), 201, "")
	i, _ = g.editItem(t, g.dev, i, `"description":"Changed"`, 200, "")
	g.requireReview(t, i.ID, loose.ID, "1 approved: approved (gate-steps-ada approved)")

	// An approval of the free kind does not count once the transition requires one, and nobody has to finish it.
	unfinished, _ := g.requestApproval(t, g.dev, i.ID, requesting(free, reviewStep(1, g.adaID)), 201, "")
	g.flow = g.require(t, g.reread(t, g.flow), free, needsApproval([]string{reviewStep(1, g.bobID)}))
	b = g.refuseSubmission(t, g.dev, i, free, "", 409, "TRANSITION_REQUIREMENTS_UNMET")
	if got := standings(t, b); got != "approval missing" {
		t.Errorf("the refusal says %q, want a missing approval", got)
	}
	g.requireReview(t, i.ID, unfinished.ID, "1 invalidated: closed")
	g.requireReview(t, i.ID, loose.ID, "1 approved: approved (gate-steps-ada approved)")
	g.flow = g.require(t, g.reread(t, g.flow), free)
	second, _ := g.requestApproval(t, g.dev, i.ID, requesting(free, reviewStep(1, g.adaID)), 201, "")
	i, _ = g.submit(t, g.dev, i, free, "", 200, "")
	g.requireReview(t, i.ID, second.ID, "1 pending: open")
}

func testRefusedPolicies(t *testing.T, a identityAdmin) {
	g := a.newGate(t, "gate-refused", "REFUSED")
	foreign := a.newTeam(t, "gate-refused-elsewhere")
	strangerID, _ := foreign.member(t, "gate-refused-stranger", foreign.roles(t)["Member"])
	i, r := g.approved(t, "Release")
	ada := reviewStep(1, g.adaID)
	for name, c := range map[string]struct {
		requirement string
		fields      []string
	}{
		"no policy":                     {`{"kind":"approval"}`, []string{"requirements.0.approval"}},
		"a policy of a field":           {`{"kind":"field","key":"priority","approval":{"steps":[` + ada + `]}}`, []string{"requirements.0.approval"}},
		"a key":                         {strings.Replace(needsApproval([]string{ada}), `"approval",`, `"approval","key":"all",`, 1), []string{"requirements.0.key"}},
		"somebody of another workspace": {needsApproval([]string{reviewStep(1, g.adaID, strangerID)}), []string{"requirements.0.approval.steps.0.userIds.1"}},
		"a role of another workspace":   {needsApproval([]string{ada, roleStep(1, foreign.roles(t)["Member"])}), []string{"requirements.0.approval.steps.1.roleIds.0"}},
		"more approvals than people":    {needsApproval([]string{reviewStep(2, g.adaID)}), []string{"requirements.0.approval.steps.0.threshold"}},
		"an unknown custom field":       {needsApproval([]string{ada}, "field title", "custom_field invented"), []string{"requirements.0.approval.materialFields.1.key"}},
		"the parent":                    {needsApproval([]string{ada}, "field parent"), []string{"requirements.0.approval.materialFields.0.key"}},
		"cycles and modules":            {needsApproval([]string{ada}, "field cycles", "field modules"), []string{"requirements.0.approval.materialFields.0.key", "requirements.0.approval.materialFields.1.key"}},
		"status and list":               {needsApproval([]string{ada}, "field status", "field list"), []string{"requirements.0.approval.materialFields.0.key", "requirements.0.approval.materialFields.1.key"}},
		"files and relationships":       {needsApproval([]string{ada}, "field attachments", "field relationships"), []string{"requirements.0.approval.materialFields.0.key", "requirements.0.approval.materialFields.1.key"}},
	} {
		t.Run(name, func(t *testing.T) {
			_, b := g.demand(t, g.owner, g.flow, g.edge, []string{c.requirement}, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.fields...)
		})
	}
	for name, requirements := range map[string][]string{
		"no steps":              {needsApproval(nil)},
		"no reviewers":          {needsApproval([]string{`{"threshold":1}`})},
		"no threshold":          {needsApproval([]string{reviewStep(0, g.adaID)})},
		"one field twice":       {needsApproval([]string{ada}, "field title", "field title")},
		"two approvals":         {needsApproval([]string{ada}), needsApproval([]string{ada}, "field title")},
		"another kind of field": {needsApproval([]string{ada}, "relationship blocks")},
	} {
		t.Run(name, func(t *testing.T) {
			_, b := g.demand(t, g.owner, g.flow, g.edge, requirements, 400, "VALIDATION_FAILED")
			requireFields(t, b, "requirements")
		})
	}
	// Who may only read the workflow changes no approval.
	open := []string{needsApproval([]string{ada})}
	g.demand(t, g.dev, g.flow, g.edge, open, 403, "AUTH_FORBIDDEN")
	g.demand(t, g.dev, g.flow, g.edge, nil, 403, "AUTH_FORBIDDEN")
	g.demand(t, foreign.owner, g.flow, g.edge, open, 404, "NOT_FOUND")
	g.requireWorkflow(t, g.flow)
	g.requireStanding(t, i, r.ID, "1 approved: "+approvedBy("gate-refused"), "met")

	// A material field stays while an approval is about it.
	criteria := g.customFields(t, g.owner)[0]
	g.editItem(t, g.dev, i, setting(g.criteria, "null"), 200, "")
	g.enable(t, "projects/"+g.project.ID)
	g.undefine(t, g.owner, criteria.ID, 409, "CUSTOM_FIELD_IN_USE")
	seen := a.audited(t)
	g.gate(t, needsApproval([]string{ada}, "field title"))
	requireAudit(t, a, seen, "workflow_transition.requirements_update", `success `+g.w.ID+` {"approval": {"steps": [{"role_ids": [], "user_ids": ["`+g.adaID+`"], "threshold": 1}], "material_fields": ["title"]}, "workflow_id": "`+g.flow.ID+
		`", "requirements": ["approval"], "transition_id": "`+g.edge.ID+`"}`)
	g.undefine(t, g.owner, criteria.ID, 204, "")
}

// testLostReviewers takes away the people and the role that an approval names.
func testLostReviewers(t *testing.T, a identityAdmin) {
	g := a.newGate(t, "gate-people", "GONE")
	quality := g.role(t, "Quality", all("folder.view", "work_item.view")...)
	caraID, cara := g.member(t, "gate-people-cara", quality)
	g.gate(t, needsApproval([]string{roleStep(1, quality)}, "field description"))
	i := g.newItem(t, g.list.ID, "Release", "")
	r := g.asks(t, i)
	g.decide(t, cara, i.ID, r.ID, decision(1, 0, ""), 201, "")
	later := g.newItem(t, g.list.ID, "Later", "")
	waiting := g.asks(t, later)
	apiHTTP(t, g.base, "DELETE", g.path("members/"+caraID), "", g.owner, 204, "")
	apiHTTP(t, g.base, "DELETE", g.path("roles/"+quality.ID), "", g.owner, 204, "")

	// What cara decided counts on, as long as nothing else changes.
	g.requireStanding(t, i, r.ID, "1 approved: approved (gate-people-cara approved)", "met")
	g.submit(t, g.dev, i, g.edge, "", 200, "")
	// Nobody can review the rest until somebody repairs the transition, which shows a role without a name.
	g.withdrawApproval(t, g.dev, later.ID, waiting.ID, 1, 200, "")
	g.resubmit(t, g.dev, later.ID, waiting.ID, 1, "", 409, "APPROVAL_OUT_OF_REACH")
	g.requestApproval(t, g.dev, later.ID, `{"fromStatusId":"`+g.edge.FromStatusID+`","toStatusId":"`+g.edge.ToStatusID+`"}`, 409, "APPROVAL_OUT_OF_REACH")
	if step := g.policy(t, g.owner).Steps[0]; len(step.Roles) != 1 || step.Roles[0].ID != quality.ID || step.Roles[0].Name != "" || step.Roles[0].IsHidden {
		t.Errorf("the step is %+v, want the deleted role without a name", step)
	}
	g.demand(t, g.owner, g.flow, g.edge, []string{needsApproval([]string{roleStep(1, quality)})}, 400, "VALIDATION_FAILED")
	g.gate(t, needsApproval([]string{reviewStep(1, g.adaID)}, "field description"))
	g.resubmit(t, g.dev, later.ID, waiting.ID, 1, "", 201, "")
	g.decide(t, g.ada, later.ID, waiting.ID, decision(2, 0, ""), 201, "")
	g.submit(t, g.dev, later, g.edge, "", 200, "")
}

// approvalPolicy is what a transition requires, as its reader sees it.
type approvalPolicy struct {
	Steps []struct {
		Threshold int
		Reviewers []struct{ ID, Name string }
		Roles     []struct {
			ID, Name string
			IsHidden bool
		}
	}
	MaterialFields []struct {
		Kind, Key, Name string
		IsHidden        bool
	}
}

// policy reads the approval that the transition requires in the list, as the owner of token.
func (g gate) policy(t *testing.T, token string) approvalPolicy {
	t.Helper()
	b, _ := apiHTTP(t, g.base, "GET", g.path("lists/"+g.list.ID+"/workflow"), "", token, 200, "")
	for _, e := range decoded[struct {
		Workflow struct {
			Transitions []struct {
				ID           string
				Requirements []struct{ Approval *approvalPolicy }
			}
		}
	}](t, b).Workflow.Transitions {
		for _, r := range e.Requirements {
			if e.ID == g.edge.ID && r.Approval != nil {
				return *r.Approval
			}
		}
	}
	t.Fatalf("the workflow is %s, want an approval", b)
	return approvalPolicy{}
}

// testHiddenMaterial keeps a field from who may not view it, in the policy, the review and the inbox.
func testHiddenMaterial(t *testing.T, a identityAdmin) {
	g := a.newGate(t, "gate-hidden", "HID")
	basics := all("folder.view", "work_item.view")
	quality := g.role(t, "Quality", basics...)
	reader := g.role(t, "Reader", append(basics, grant("view_field", "ALL", "description"))...)
	_, cara := g.member(t, "gate-hidden-cara", quality)
	danID, dan := g.member(t, "gate-hidden-dan", reader)
	g.gate(t, needsApproval([]string{`{"threshold":2,"userIds":["` + danID + `"],"roleIds":["` + quality.ID + `"]}`}, "custom_field acceptance_criteria", "field description", "field title"))
	full, hidden := g.policy(t, g.owner), g.policy(t, dan)
	if f := full.MaterialFields; len(f) != 3 || f[0].Key != "acceptance_criteria" || f[0].Name != "Acceptance criteria" || f[1].Key != "description" || f[2].Key != "title" || full.Steps[0].Roles[0].Name != "Quality" || full.Steps[0].Reviewers[0].Name != "gate-hidden-dan" {
		t.Errorf("the owner reads %+v, want everything", full)
	}
	if f := hidden.MaterialFields; len(f) != 3 || f[0].Kind != "field" || f[0].Key != "" || f[0].Name != "" || !f[0].IsHidden || f[1].Key != "description" || f[2].Key != "title" || hidden.Steps[0].Roles[0].Name != "" || !hidden.Steps[0].Roles[0].IsHidden {
		t.Errorf("the reader reads %+v, want neither the hidden field nor the role", hidden)
	}
	if step := g.policy(t, cara).Steps[0]; step.Roles[0].Name != "Quality" {
		t.Errorf("cara reads %+v, want the name of her own role", step)
	}

	i := g.newItem(t, g.list.ID, "Release", setting(g.criteria, `"Secret"`))
	r := g.asks(t, i)
	g.settle(t)
	g.decide(t, cara, i.ID, r.ID, decision(1, 0, ""), 201, "")
	g.editItem(t, g.dev, i, setting(g.criteria, `"Other secret"`)+`,"description":"Shown"`, 200, "")
	g.settle(t)
	// cara decided and dan was asked. The news says to both only that the review is over.
	const lost = "approval_invalidated by gate-hidden-dev on HID-1: approval_invalidated of Pending to Ready to Test, submission 1 invalidated"
	const asked = "approval_requested by gate-hidden-dev on HID-1: approval_requested of Pending to Ready to Test, submission 1 step 0 invalidated"
	g.requireInbox(t, dan, "all", lost+" | "+asked)
	g.requireInbox(t, cara, "all", lost+" | "+asked)
	for name, c := range map[string]struct {
		token, keys string
		hidden      int
	}{"the owner": {g.owner, "acceptance_criteria description", 0}, "dan": {dan, "description", 1}, "cara": {cara, "", 2}} {
		b, _ := apiHTTP(t, g.base, "GET", g.approvals(i.ID, "/"+r.ID), "", c.token, 200, "")
		seen, keys := decoded[approvalRequest](t, b).Submission.Invalidation, []string{}
		for _, f := range seen.Fields {
			keys = append(keys, f.Key)
		}
		if strings.Join(keys, " ") != c.keys || seen.HiddenFieldCount != c.hidden {
			t.Errorf("%s sees %+v, want %q and %d hidden", name, seen, c.keys, c.hidden)
		}
		inbox, _ := apiHTTP(t, g.base, "GET", g.path("inbox"), "", c.token, 200, "")
		if c.hidden > 0 && (strings.Contains(string(b)+string(inbox), "riteria") || strings.Contains(string(b)+string(inbox), "ecret")) {
			t.Errorf("%s learns of a hidden field: %s %s", name, b, inbox)
		}
	}
	g.requireSubmissions(t, cara, i.ID, r.ID, "1 invalidated: closed (gate-hidden-cara approved)")

	// Who muted approvals hears nothing.
	g.settings(t, cara, `{"events":[`+chosen("approvals", "false", "off", "off")+`]}`)
	g.resubmit(t, g.dev, i.ID, r.ID, 1, "", 201, "")
	g.settle(t)
	g.editItem(t, g.dev, g.readItem(t, g.dev, i.ID), `"title":"Release 2"`, 200, "")
	g.settle(t)
	g.requireArrived(t, cara, "approval_invalidated HID-1", "approval_requested HID-1")
	g.requireArrived(t, dan, "approval_invalidated HID-1", "approval_invalidated HID-1", "approval_requested HID-1", "approval_requested HID-1")
}
