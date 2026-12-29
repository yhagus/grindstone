package migration_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// testApprovals reviews work items on a server of its own.
func testApprovals(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("two reviewers and then one", func(t *testing.T) { testApprovalSteps(t, a) })
	t.Run("inbox", func(t *testing.T) { testApprovalInbox(t, a) })
}

// approvalStep is a step as its reader sees it.
type approvalStep struct {
	Threshold int
	State     string
	Reviewers []struct {
		ID, Name   string
		IsEligible bool
	}
	Roles []struct {
		ID, Name string
		IsHidden bool
	}
	Decisions []struct {
		Reviewer         *person
		Decision, Reason string
		DecidedAt        time.Time
	}
}

type approvalSubmission struct {
	Number      int
	State       string
	SubmittedBy *person
	SubmittedAt time.Time
	ClosedAt    *time.Time
	Steps       []approvalStep
}

type approvalRequest struct {
	ID                                  string
	FromStatus, ToStatus                struct{ ID, Name string }
	Requester                           *person
	CreatedAt                           time.Time
	Submission                          approvalSubmission
	IsCurrent                           bool
	CanDecide, CanWithdraw, CanResubmit bool
}

// String writes the submission as its number, its state and each step with what was decided, such
// as `1 pending: approved (Ada approved), open, waiting`.
func (s approvalSubmission) String() string {
	steps := make([]string, len(s.Steps))
	for i, step := range s.Steps {
		steps[i] = step.State
		var decided []string
		for _, d := range step.Decisions {
			name := "nobody"
			if d.Reviewer != nil {
				name = d.Reviewer.Name
			}
			text := name + " " + d.Decision
			if d.Reason != "" {
				text += ` "` + d.Reason + `"`
			}
			decided = append(decided, text)
		}
		if len(decided) > 0 {
			steps[i] += " (" + strings.Join(decided, ", ") + ")"
		}
	}
	return strconv.Itoa(s.Number) + " " + s.State + ": " + strings.Join(steps, ", ")
}

// approvals returns the path of the approval requests of the work item, or of what rest names below.
func (s team) approvals(itemID, rest string) string {
	return s.path("work-items/" + itemID + "/approval-requests" + rest)
}

// reviewStep writes a step that needs threshold approvals of the people.
func reviewStep(threshold int, userIDs ...string) string {
	return `{"threshold":` + strconv.Itoa(threshold) + `,"userIds":` + jsonList(userIDs) + `}`
}

// roleStep writes a step that needs threshold approvals of holders of the roles.
func roleStep(threshold int, roles ...workspaceRole) string {
	ids := make([]string, len(roles))
	for i, r := range roles {
		ids[i] = r.ID
	}
	return `{"threshold":` + strconv.Itoa(threshold) + `,"roleIds":` + jsonList(ids) + `}`
}

// requesting asks for an approval of the transition with these steps.
func requesting(e transition, steps ...string) string {
	return `{"fromStatusId":"` + e.FromStatusID + `","toStatusId":"` + e.ToStatusID + `","steps":[` + strings.Join(steps, ",") + `]}`
}

// requestApproval sends the body as the owner of token.
func (s team) requestApproval(t *testing.T, token, itemID, body string, status int, code string) (approvalRequest, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.approvals(itemID, ""), body, token, status, code)
	return decoded[approvalRequest](t, b), b
}

// approval reads the request as the owner of token.
func (s team) approval(t *testing.T, token, itemID, id string) approvalRequest {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.approvals(itemID, "/"+id), "", token, 200, "")
	return decoded[approvalRequest](t, b)
}

// decision writes a decision in a step of the submission. An empty reason approves.
func decision(submission, step int, reason string) string {
	at := `{"submission":` + strconv.Itoa(submission) + `,"step":` + strconv.Itoa(step)
	if reason == "" {
		return at + `,"decision":"approved"}`
	}
	return at + `,"decision":"rejected","reason":"` + reason + `"}`
}

// decide sends the decision as the owner of token.
func (s team) decide(t *testing.T, token, itemID, id, body string, status int, code string) (approvalRequest, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.approvals(itemID, "/"+id+"/decisions"), body, token, status, code)
	return decoded[approvalRequest](t, b), b
}

// requireReview requires the latest submission as approvalSubmission.String writes it.
func (s team) requireReview(t *testing.T, itemID, id, want string) {
	t.Helper()
	if got := s.approval(t, s.owner, itemID, id).Submission.String(); got != want {
		t.Errorf("the review is\n%s\nwant\n%s", got, want)
	}
}

// requireLatestHistory requires the latest entries in the history of the work item, the newest first.
func (s team) requireLatestHistory(t *testing.T, itemID string, want ...string) {
	t.Helper()
	entries, _ := s.history(t, s.owner, itemID, "limit="+strconv.Itoa(len(want)))
	got := []string{}
	for _, e := range entries {
		got = append(got, e.describe())
	}
	if !slices.Equal(got, want) {
		t.Errorf("the history has %q, want %q", got, want)
	}
}

func testApprovalSteps(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "approval-steps", "STEP")
	member := s.roles(t)["Member"]
	_, dev := s.member(t, "steps-dev", member)
	ada, adaToken := s.member(t, "steps-ada", member)
	bob, bobToken := s.member(t, "steps-bob", member)
	cleo, cleoToken := s.member(t, "steps-cleo", member)
	_, stranger := s.member(t, "steps-stranger", member)
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	item := s.newItem(t, s.list.ID, "Release", "")

	r, b := s.requestApproval(t, dev, item.ID, requesting(edge, reviewStep(2, ada, bob), reviewStep(1, cleo)), 201, "")
	if r.Submission.String() != "1 pending: open, waiting" || r.FromStatus.Name != "Pending" || r.ToStatus.Name != "Done" || r.FromStatus.ID != edge.FromStatusID || r.ToStatus.ID != edge.ToStatusID ||
		r.Requester == nil || r.Requester.Name != "steps-dev" || !r.IsCurrent || r.CanDecide || !r.CanWithdraw || r.CanResubmit {
		t.Errorf("the request is %s, want a pending review of Pending to Done by steps-dev", b)
	}
	if step := r.Submission.Steps[0]; step.Threshold != 2 || len(step.Reviewers) != 2 || step.Reviewers[0].Name != "steps-ada" || step.Reviewers[1].Name != "steps-bob" || !step.Reviewers[0].IsEligible {
		t.Errorf("the first step is %+v, want 2 approvals of steps-ada and steps-bob", step)
	}
	if !s.approval(t, adaToken, item.ID, r.ID).CanDecide || s.approval(t, cleoToken, item.ID, r.ID).CanDecide {
		t.Error("only a reviewer of the open step can decide")
	}

	// The second step waits for the first one, which needs two people.
	s.decide(t, cleoToken, item.ID, r.ID, decision(1, 1, ""), 409, "APPROVAL_STEP_NOT_OPEN")
	s.decide(t, adaToken, item.ID, r.ID, decision(1, 1, ""), 403, "AUTH_FORBIDDEN")
	s.decide(t, stranger, item.ID, r.ID, decision(1, 0, ""), 403, "AUTH_FORBIDDEN")
	s.decide(t, dev, item.ID, r.ID, decision(1, 0, ""), 403, "AUTH_FORBIDDEN")
	after, b := s.decide(t, adaToken, item.ID, r.ID, decision(1, 0, ""), 201, "")
	if after.Submission.String() != "1 pending: open (steps-ada approved), waiting" || after.CanDecide {
		t.Errorf("the decision answers %s, want the first step open for one more", b)
	}
	s.decide(t, adaToken, item.ID, r.ID, decision(1, 0, ""), 409, "APPROVAL_ALREADY_DECIDED")
	s.decide(t, adaToken, item.ID, r.ID, decision(1, 0, "On second thought"), 409, "APPROVAL_ALREADY_DECIDED")
	s.decide(t, cleoToken, item.ID, r.ID, decision(1, 1, ""), 409, "APPROVAL_STEP_NOT_OPEN")
	s.requireReview(t, item.ID, r.ID, "1 pending: open (steps-ada approved), waiting")
	s.decide(t, bobToken, item.ID, r.ID, decision(1, 0, ""), 201, "")
	s.requireReview(t, item.ID, r.ID, "1 pending: approved (steps-ada approved, steps-bob approved), open")

	done, b := s.decide(t, cleoToken, item.ID, r.ID, decision(1, 1, ""), 201, "")
	if done.Submission.String() != "1 approved: approved (steps-ada approved, steps-bob approved), approved (steps-cleo approved)" || done.Submission.ClosedAt == nil || done.CanDecide || done.CanWithdraw {
		t.Errorf("the last decision answers %s, want an approved request", b)
	}
	s.decide(t, bobToken, item.ID, r.ID, decision(1, 1, ""), 409, "APPROVAL_CHANGED")
	// The request gates nothing and moves nothing.
	if got := s.readItem(t, s.owner, item.ID); got.StatusID != edge.FromStatusID || !got.UpdatedAt.Equal(item.UpdatedAt) {
		t.Errorf("the work item is %+v, want it as it was", got)
	}
	s.requireLatestHistory(t, item.ID, "approval_granted by steps-cleo", "approval_requested by steps-dev")
}

// testApprovalInbox tells reviewers when their step opens, and who asked of the result.
func testApprovalInbox(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "approval-inbox", "BOX")
	member := s.roles(t)["Member"]
	quality := s.role(t, "Quality", all("folder.view", "work_item.view")...)
	_, dev := s.member(t, "box-dev", member)
	_, adaToken := s.member(t, "box-ada", quality)
	_, muted := s.member(t, "box-muted", quality)
	bob, bobToken := s.member(t, "box-bob", member)
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	item := s.newItem(t, s.list.ID, "Release", "")
	s.settings(t, muted, `{"events":[`+chosen("approvals", "false", "off", "off")+`]}`)
	s.follow(t, bobToken, "PUT", item.ID, 200, "")

	steps := requesting(edge, roleStep(1, quality), reviewStep(1, bob))
	r, _ := s.requestApproval(t, dev, item.ID, steps, 201, "")
	s.settle(t)
	const asked = "approval_requested by box-dev on BOX-1: approval_requested of Pending to Done, submission "
	s.requireInbox(t, adaToken, "all", asked+"1 step 0 pending, to decide")
	// The step of bob waits, and following the work item tells nothing about its review.
	s.requireInbox(t, bobToken, "all")
	s.requireInbox(t, muted, "all")
	s.requireInbox(t, dev, "all")

	s.decide(t, adaToken, item.ID, r.ID, decision(1, 0, ""), 201, "")
	s.settle(t)
	s.requireInbox(t, adaToken, "all", asked+"1 step 0 pending")
	s.requireInbox(t, bobToken, "all", asked+"1 step 1 pending, to decide")
	s.requireInbox(t, dev, "all")
	entry := s.inbox(t, bobToken, "").Items[0]
	if entry.GroupKey != "approval:"+r.ID || entry.Notifications[0].Approval.RequestID != r.ID || entry.Notifications[0].Item.ID != item.ID {
		t.Errorf("the entry is %+v, want one of the request", entry)
	}

	s.decide(t, bobToken, item.ID, r.ID, decision(1, 1, "Notes are missing"), 201, "")
	s.settle(t)
	const result = "approval_decided by box-bob on BOX-1: approval_rejected of Pending to Done, submission 1 rejected"
	s.requireInbox(t, dev, "all", result)
	s.requireInbox(t, bobToken, "all", asked+"1 step 1 rejected")

	// Another submission is another event, and the former ones keep their state.
	apiHTTP(t, s.base, "POST", s.approvals(item.ID, "/"+r.ID+"/submissions"), `{"submission":1}`, dev, 201, "")
	s.settle(t)
	s.requireInbox(t, adaToken, "all", asked+"2 step 0 pending, to decide | "+asked+"1 step 0 rejected")
	s.decide(t, adaToken, item.ID, r.ID, decision(2, 0, ""), 201, "")
	s.decide(t, bobToken, item.ID, r.ID, decision(2, 1, ""), 201, "")
	s.settle(t)
	s.requireInbox(t, dev, "all", "approval_decided by box-bob on BOX-1: approval_granted of Pending to Done, submission 2 approved | "+result)
	s.requireInbox(t, muted, "all")
}
