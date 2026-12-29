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
	t.Run("a rejection and another submission", func(t *testing.T) { testApprovalRejection(t, a) })
	t.Run("a withdrawal", func(t *testing.T) { testApprovalWithdrawal(t, a) })
	t.Run("roles at the decision", func(t *testing.T) { testApprovalRoles(t, a) })
	t.Run("refused requests", func(t *testing.T) { testRefusedApprovals(t, a) })
	t.Run("another status", func(t *testing.T) { testMovedApproval(t, a) })
	t.Run("archived and deleted", func(t *testing.T) { testShelvedApproval(t, a) })
	t.Run("who sees a request", func(t *testing.T) { testApprovalAccess(t, a) })
	t.Run("two decisions at once", func(t *testing.T) { testApprovalRaces(t, a) })
	t.Run("deleted people and roles", func(t *testing.T) { testApprovalWithoutPeople(t, a) })
	t.Run("pages", func(t *testing.T) { testApprovalPages(t, a) })
	t.Run("live", func(t *testing.T) { testLiveApprovals(t, a) })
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
	// IsRequired is set for what the transition requires, UsedAt once that was taken, and Invalidation when
	// a change ended the submission.
	IsRequired   bool
	UsedAt       *time.Time
	Invalidation *struct {
		Reason           string
		Fields           []struct{ Kind, Key, Name string }
		HiddenFieldCount int
	}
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

// resubmit starts another review after the submission, with rest as further JSON members.
func (s team) resubmit(t *testing.T, token, itemID, id string, submission int, rest string, status int, code string) (approvalRequest, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.approvals(itemID, "/"+id+"/submissions"), `{"submission":`+strconv.Itoa(submission)+rest+`}`, token, status, code)
	return decoded[approvalRequest](t, b), b
}

// withdrawApproval ends the submission as the owner of token.
func (s team) withdrawApproval(t *testing.T, token, itemID, id string, submission, status int, code string) approvalRequest {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PUT", s.approvals(itemID, "/"+id+"/withdrawal"), `{"submission":`+strconv.Itoa(submission)+`}`, token, status, code)
	return decoded[approvalRequest](t, b)
}

// submissions returns a page of the submissions of the request, and the cursor of the next one.
func (s team) submissions(t *testing.T, token, itemID, id, query string) ([]string, int) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.approvals(itemID, "/"+id+"/submissions?"+query), "", token, 200, "")
	page := decoded[struct {
		Items      []approvalSubmission
		NextCursor int
	}](t, b)
	found := []string{}
	for _, submitted := range page.Items {
		found = append(found, submitted.String())
	}
	return found, page.NextCursor
}

// requireSubmissions requires every submission of the request, the latest first.
func (s team) requireSubmissions(t *testing.T, token, itemID, id string, want ...string) {
	t.Helper()
	if got, _ := s.submissions(t, token, itemID, id, "limit=100"); !slices.Equal(got, want) {
		t.Errorf("the submissions are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

type approvalPage struct {
	Items      []approvalRequest
	NextCursor string
	CanRequest bool
}

// requests returns a page of the requests of the work item. query is such as "?limit=2".
func (s team) requests(t *testing.T, token, itemID, query string) approvalPage {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.approvals(itemID, query), "", token, 200, "")
	return decoded[approvalPage](t, b)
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

func testApprovalRejection(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "approval-rejection", "REJ")
	member := s.roles(t)["Member"]
	_, dev := s.member(t, "rejection-dev", member)
	lead, leadToken := s.member(t, "rejection-lead", member)
	ada, adaToken := s.member(t, "rejection-ada", member)
	bob, bobToken := s.member(t, "rejection-bob", member)
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	item := s.newItem(t, s.list.ID, "Release", "")
	r, _ := s.requestApproval(t, dev, item.ID, requesting(edge, reviewStep(2, ada, bob, lead), reviewStep(1, bob)), 201, "")

	for _, body := range []string{`{"submission":1,"step":0,"decision":"rejected"}`, `{"submission":1,"step":0,"decision":"rejected","reason":" \n"}`,
		`{"submission":1,"step":0,"decision":"approved","reason":"Fine"}`} {
		_, b := s.decide(t, adaToken, item.ID, r.ID, body, 400, "VALIDATION_FAILED")
		requireFields(t, b, "reason")
	}
	s.resubmit(t, dev, item.ID, r.ID, 1, "", 409, "APPROVAL_CHANGED")
	s.decide(t, adaToken, item.ID, r.ID, decision(1, 0, ""), 201, "")
	s.decide(t, bobToken, item.ID, r.ID, decision(1, 0, " Notes are missing "), 201, "")
	const first = `1 rejected: rejected (rejection-ada approved, rejection-bob rejected "Notes are missing"), closed`
	s.requireReview(t, item.ID, r.ID, first)
	s.requireLatestHistory(t, item.ID, "approval_rejected by rejection-bob", "approval_requested by rejection-dev")
	s.decide(t, leadToken, item.ID, r.ID, decision(1, 0, ""), 409, "APPROVAL_CHANGED")
	s.withdrawApproval(t, dev, item.ID, r.ID, 1, 409, "APPROVAL_CHANGED")
	if got := s.approval(t, dev, item.ID, r.ID); !got.CanResubmit || got.CanWithdraw {
		t.Errorf("the rejected request is %+v, want one to submit again", got)
	}

	// The next submission starts from nothing, and whoever submits it cannot decide either.
	s.resubmit(t, leadToken, item.ID, r.ID, 1, `,"steps":[`+reviewStep(1, lead)+`]`, 400, "VALIDATION_FAILED")
	again, b := s.resubmit(t, leadToken, item.ID, r.ID, 1, `,"steps":[`+reviewStep(2, ada, bob)+`]`, 201, "")
	if again.ID != r.ID || again.Submission.String() != "2 pending: open" || again.Requester.Name != "rejection-dev" || again.Submission.SubmittedBy.Name != "rejection-lead" {
		t.Errorf("the submission answers %s, want a second round of the same request", b)
	}
	s.resubmit(t, dev, item.ID, r.ID, 1, "", 409, "APPROVAL_CHANGED")
	s.decide(t, adaToken, item.ID, r.ID, decision(1, 0, ""), 409, "APPROVAL_CHANGED")
	s.decide(t, dev, item.ID, r.ID, decision(2, 0, ""), 403, "AUTH_FORBIDDEN")
	s.decide(t, leadToken, item.ID, r.ID, decision(2, 0, ""), 403, "AUTH_FORBIDDEN")
	s.decide(t, adaToken, item.ID, r.ID, decision(2, 0, ""), 201, "")
	s.decide(t, bobToken, item.ID, r.ID, decision(2, 0, ""), 201, "")
	s.requireSubmissions(t, dev, item.ID, r.ID, "2 approved: approved (rejection-ada approved, rejection-bob approved)", first)
	s.resubmit(t, dev, item.ID, r.ID, 2, "", 409, "APPROVAL_CHANGED")
	s.decide(t, adaToken, item.ID, r.ID, decision(2, 1, ""), 400, "VALIDATION_FAILED")

	// Without other steps the former ones count again.
	other, _ := s.requestApproval(t, dev, item.ID, requesting(edge, reviewStep(1, ada), reviewStep(1, bob)), 201, "")
	s.decide(t, adaToken, item.ID, other.ID, decision(1, 0, "No"), 201, "")
	if got, b := s.resubmit(t, dev, item.ID, other.ID, 1, "", 201, ""); got.Submission.String() != "2 pending: open, waiting" || got.Submission.Steps[1].Reviewers[0].ID != bob {
		t.Errorf("the submission answers %s, want the former steps", b)
	}
}

func testApprovalWithdrawal(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "approval-withdrawal", "WDR")
	member := s.roles(t)["Member"]
	reader := s.role(t, "Reader", all("folder.view", "work_item.view")...)
	devID, dev := s.member(t, "withdrawal-dev", member)
	ada, adaToken := s.member(t, "withdrawal-ada", reader)
	_, colleague := s.member(t, "withdrawal-colleague", member)
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	item := s.newItem(t, s.list.ID, "Release", "")
	body := requesting(edge, reviewStep(1, ada))
	r, _ := s.requestApproval(t, dev, item.ID, body, 201, "")
	s.settle(t)
	if got := s.approval(t, adaToken, item.ID, r.ID); got.CanWithdraw || got.CanResubmit || !got.CanDecide {
		t.Errorf("the request of a reviewer is %+v, want only a decision", got)
	}
	s.withdrawApproval(t, adaToken, item.ID, r.ID, 1, 403, "AUTH_FORBIDDEN")
	s.withdrawApproval(t, dev, item.ID, r.ID, 2, 409, "APPROVAL_CHANGED")
	// Whoever asked can always take it back, also without the permission.
	s.replace(t, s.owner, s.w.ID, devID, []workspaceRole{reader}, []workspaceRole{member}, 200, "")
	got := s.withdrawApproval(t, dev, item.ID, r.ID, 1, 200, "")
	if got.Submission.String() != "1 withdrawn: closed" || got.Submission.ClosedAt == nil || got.CanResubmit {
		t.Errorf("the withdrawn request is %+v, want one that dev cannot submit again", got)
	}
	s.requireLatestHistory(t, item.ID, "approval_withdrawn by withdrawal-dev", "approval_requested by withdrawal-dev")
	s.decide(t, adaToken, item.ID, r.ID, decision(1, 0, ""), 409, "APPROVAL_CHANGED")
	s.withdrawApproval(t, dev, item.ID, r.ID, 1, 409, "APPROVAL_CHANGED")
	s.resubmit(t, dev, item.ID, r.ID, 1, "", 403, "AUTH_FORBIDDEN")

	// So can everybody who may request approvals.
	a.state.DelayEvents(t, "approval.opened")
	s.resubmit(t, colleague, item.ID, r.ID, 1, "", 201, "")
	s.withdrawApproval(t, s.owner, item.ID, r.ID, 2, 200, "")
	a.state.MakeAllDue(t, "approval.opened")
	s.requireSubmissions(t, adaToken, item.ID, r.ID, "2 withdrawn: closed", "1 withdrawn: closed")
	// Nobody is asked to review what was withdrawn before.
	s.settle(t)
	s.requireArrived(t, adaToken, "approval_requested WDR-1")
	s.requireArrived(t, dev)
}

func testApprovalRoles(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "approval-roles", "ROL")
	member := s.roles(t)["Member"]
	basics := all("folder.view", "work_item.view")
	quality, reader := s.role(t, "Quality", basics...), s.role(t, "Reader", basics...)
	_, dev := s.member(t, "roles-dev", member, quality)
	_, hana := s.member(t, "roles-hana", member, quality)
	eve, eveToken := s.member(t, "roles-eve", quality)
	fay, fayToken := s.member(t, "roles-fay", reader)
	gil, gilToken := s.member(t, "roles-gil", quality)
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	item := s.newItem(t, s.list.ID, "Release", "")
	r, _ := s.requestApproval(t, dev, item.ID, requesting(edge, roleStep(2, quality), `{"threshold":1,"userIds":["`+eve+`"],"roleIds":["`+quality.ID+`"]}`), 201, "")

	// The role makes nobody a reviewer of what they asked for themselves.
	s.decide(t, dev, item.ID, r.ID, decision(1, 0, ""), 403, "AUTH_FORBIDDEN")
	if s.approval(t, dev, item.ID, r.ID).CanDecide || !s.approval(t, hana, item.ID, r.ID).CanDecide {
		t.Error("hana can decide by her role, and dev cannot, who asked")
	}

	// What counts are the roles at the moment of the decision, where the work item is.
	s.replace(t, s.owner, s.w.ID, eve, []workspaceRole{reader}, []workspaceRole{quality}, 200, "")
	s.decide(t, eveToken, item.ID, r.ID, decision(1, 0, ""), 403, "AUTH_FORBIDDEN")
	s.decide(t, fayToken, item.ID, r.ID, decision(1, 0, ""), 403, "AUTH_FORBIDDEN")
	s.replace(t, s.owner, s.w.ID, fay, []workspaceRole{reader, quality}, []workspaceRole{reader}, 200, "")
	s.decide(t, fayToken, item.ID, r.ID, decision(1, 0, ""), 201, "")
	s.assign(t, s.project.ID, gil, reader)
	s.decide(t, gilToken, item.ID, r.ID, decision(1, 0, ""), 403, "AUTH_FORBIDDEN")
	s.requireReview(t, item.ID, r.ID, "1 pending: open (roles-fay approved), waiting")
	s.replace(t, s.owner, s.project.ID, gil, nil, []workspaceRole{reader}, 200, "")
	s.decide(t, gilToken, item.ID, r.ID, decision(1, 0, ""), 201, "")

	// Somebody who is a reviewer by name and by role counts once, but in each step anew.
	s.replace(t, s.owner, s.w.ID, eve, []workspaceRole{quality}, []workspaceRole{reader}, 200, "")
	s.decide(t, eveToken, item.ID, r.ID, decision(1, 1, ""), 201, "")
	s.requireReview(t, item.ID, r.ID, "1 approved: approved (roles-fay approved, roles-gil approved), approved (roles-eve approved)")
	both, _ := s.requestApproval(t, dev, item.ID, requesting(edge, `{"threshold":2,"userIds":["`+eve+`"],"roleIds":["`+quality.ID+`"]}`), 201, "")
	s.decide(t, eveToken, item.ID, both.ID, decision(1, 0, ""), 201, "")
	s.decide(t, eveToken, item.ID, both.ID, decision(1, 0, ""), 409, "APPROVAL_ALREADY_DECIDED")
	s.requireReview(t, item.ID, both.ID, "1 pending: open (roles-eve approved)")

	// Whoever submits the request again cannot decide either, beside who made it.
	s.withdrawApproval(t, dev, item.ID, both.ID, 1, 200, "")
	s.resubmit(t, hana, item.ID, both.ID, 1, "", 201, "")
	s.decide(t, hana, item.ID, both.ID, decision(2, 0, ""), 403, "AUTH_FORBIDDEN")
	s.decide(t, dev, item.ID, both.ID, decision(2, 0, ""), 403, "AUTH_FORBIDDEN")
	s.withdrawApproval(t, dev, item.ID, both.ID, 2, 200, "")

	// Whoever left the workspace or lost the work item decides no more, and what they decided stays.
	last, _ := s.requestApproval(t, dev, item.ID, requesting(edge, `{"threshold":2,"userIds":["`+gil+`","`+eve+`"],"roleIds":["`+quality.ID+`"]}`), 201, "")
	s.decide(t, eveToken, item.ID, last.ID, decision(1, 0, ""), 201, "")
	s.replace(t, s.owner, s.w.ID, fay, nil, []workspaceRole{reader, quality}, 200, "")
	s.decide(t, fayToken, item.ID, last.ID, decision(1, 0, ""), 404, "NOT_FOUND")
	for _, id := range []string{gil, eve} {
		apiHTTP(t, s.base, "DELETE", s.path("members/"+id), "", s.owner, 204, "")
	}
	s.decide(t, gilToken, item.ID, last.ID, decision(1, 0, ""), 404, "NOT_FOUND")
	seen := s.approval(t, dev, item.ID, last.ID).Submission
	if seen.String() != "1 pending: open (roles-eve approved)" || seen.Steps[0].Reviewers[0].Name != "roles-gil" || seen.Steps[0].Reviewers[0].IsEligible {
		t.Errorf("the review is %+v, want gil without eligibility", seen)
	}
}

func testRefusedApprovals(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "approval-refused", "REF")
	member := s.roles(t)["Member"]
	basics := all("folder.view", "work_item.view")
	quality, unheld := s.role(t, "Quality", basics...), s.role(t, "Unheld", basics...)
	devID, dev := s.member(t, "refused-dev", member)
	ada, _ := s.member(t, "refused-ada", quality)
	bob, bobToken := s.member(t, "refused-bob", quality)
	outside, _ := s.member(t, "refused-outside")
	disabled, _ := s.member(t, "refused-disabled", quality)
	apiHTTP(t, a.base, "PUT", "users/"+disabled+"/identities/staff", `{"enabled":false}`, a.token, 200, "")
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	item := s.newItem(t, s.list.ID, "Release", "")

	for name, c := range map[string]struct {
		body   string
		fields []string
	}{
		"more approvals than people":     {requesting(edge, reviewStep(1, ada), reviewStep(3, ada, bob)), []string{"steps.1.threshold"}},
		"more than holders":              {requesting(edge, roleStep(3, quality)), []string{"steps.0.threshold"}},
		"one person twice":               {requesting(edge, `{"threshold":3,"userIds":["`+ada+`"],"roleIds":["`+quality.ID+`"]}`), []string{"steps.0.threshold"}},
		"the requester":                  {requesting(edge, reviewStep(1, ada, devID)), []string{"steps.0.userIds.1"}},
		"somebody without access":        {requesting(edge, reviewStep(1, outside, ada)), []string{"steps.0.userIds.0"}},
		"a disabled identity":            {requesting(edge, reviewStep(1, disabled)), []string{"steps.0.threshold", "steps.0.userIds.0"}},
		"nobody known":                   {requesting(edge, reviewStep(1, unknownID)), []string{"steps.0.threshold", "steps.0.userIds.0"}},
		"a role that nobody holds":       {requesting(edge, roleStep(1, unheld)), []string{"steps.0.roleIds.0", "steps.0.threshold"}},
		"a role of the requester":        {requesting(edge, roleStep(1, member)), []string{"steps.0.roleIds.0", "steps.0.threshold"}},
		"no reviewers":                   {requesting(edge, `{"threshold":1}`), []string{"steps.0"}},
		"no threshold":                   {requesting(edge, reviewStep(0, ada)), []string{"steps.0.threshold"}},
		"no steps":                       {requesting(edge), []string{"steps"}},
		"a transition that is not there": {requesting(transition{FromStatusID: edge.FromStatusID, ToStatusID: s.flow.status(t, "Ready to Test")}, reviewStep(1, ada)), []string{"toStatusId"}},
	} {
		t.Run(name, func(t *testing.T) {
			_, b := s.requestApproval(t, dev, item.ID, c.body, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.fields...)
		})
	}
	valid := requesting(edge, reviewStep(1, ada))
	back := transition{FromStatusID: edge.ToStatusID, ToStatusID: edge.FromStatusID}
	s.requestApproval(t, dev, item.ID, requesting(back, reviewStep(1, ada)), 409, "STATUS_CHANGED")
	s.requestApproval(t, bobToken, item.ID, valid, 403, "AUTH_FORBIDDEN")
	s.requestApproval(t, dev, unknownID, valid, 404, "NOT_FOUND")
	mine, theirs := s.requests(t, dev, item.ID, ""), s.requests(t, bobToken, item.ID, "")
	if len(mine.Items) != 0 || !mine.CanRequest || theirs.CanRequest {
		t.Errorf("the requests are %+v for dev and %+v for bob, want none and only dev to ask", mine, theirs)
	}
	s.requireHistoryKinds(t, item.ID, "created")

	// One request is open for a transition at a time. Another transition has its own.
	first, _ := s.requestApproval(t, dev, item.ID, valid, 201, "")
	s.requestApproval(t, s.owner, item.ID, valid, 409, "APPROVAL_OPEN")
	_, other := s.draw(t, s.reread(t, s.flow), "Pending", "Ready to Test")
	s.requestApproval(t, dev, item.ID, requesting(other, reviewStep(1, ada)), 201, "")
	s.withdrawApproval(t, dev, item.ID, first.ID, 1, 200, "")
	s.requestApproval(t, dev, item.ID, valid, 201, "")
	s.resubmit(t, dev, item.ID, first.ID, 1, "", 409, "APPROVAL_OPEN")

	// The offer has exactly what a request can name.
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+item.ID+"/approval-reviewers"), "", dev, 200, "")
	want := `{"people":[{"id":"` + s.w.OwnerID + `","name":"approval-refused","email":"approval-refused@people.test"},
		{"id":"` + ada + `","name":"refused-ada","email":"refused-ada@people.test"},{"id":"` + bob + `","name":"refused-bob","email":"refused-bob@people.test"}],"total":3,"page":1,"limit":20,
		"roles":[{"id":"` + s.roles(t)["Owner"].ID + `","name":"Owner","peopleCount":1},{"id":"` + quality.ID + `","name":"Quality","peopleCount":2}]}`
	if !sameJSON(t, b, want) {
		t.Errorf("the offer is %s, want %s", b, want)
	}
	b, _ = apiHTTP(t, s.base, "GET", s.path("work-items/"+item.ID+"/approval-reviewers?query=BOB@&page=1&limit=1"), "", dev, 200, "")
	if found := decoded[struct{ People []person }](t, b).People; len(found) != 1 || found[0].ID != bob {
		t.Errorf("the search finds %s, want bob", b)
	}
	apiHTTP(t, s.base, "GET", s.path("work-items/"+item.ID+"/approval-reviewers"), "", bobToken, 403, "AUTH_FORBIDDEN")
}

// testMovedApproval leaves the status that a request is about, and takes the transition away.
func testMovedApproval(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "approval-moved", "MOV")
	ada, adaToken := s.member(t, "moved-ada", s.role(t, "Reader", all("folder.view", "work_item.view")...))
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	item := s.newItem(t, s.list.ID, "Release", "")
	r, _ := s.requestApproval(t, s.owner, item.ID, requesting(edge, reviewStep(1, ada)), 201, "")
	s.settle(t)
	const asked = "approval_requested by approval-moved on MOV-1: approval_requested of Pending to Done, submission 1 step 0 pending"
	s.requireInbox(t, adaToken, "all", asked+", to decide")

	s.deliver(t, item, "Ready to Test")
	s.decide(t, adaToken, item.ID, r.ID, decision(1, 0, ""), 409, "STATUS_CHANGED")
	if got := s.approval(t, adaToken, item.ID, r.ID); got.IsCurrent || got.CanDecide || got.Submission.String() != "1 pending: open" {
		t.Errorf("the request is %+v, want a pending one that is not current", got)
	}
	s.requireInbox(t, adaToken, "all", asked)
	s.withdrawApproval(t, s.owner, item.ID, r.ID, 1, 200, "")
	s.resubmit(t, s.owner, item.ID, r.ID, 1, "", 409, "STATUS_CHANGED")
	s.deliver(t, item, "Pending")
	s.resubmit(t, s.owner, item.ID, r.ID, 1, "", 201, "")

	// A workflow without the transition has nothing to approve, and the names stay in the history.
	apiHTTP(t, s.base, "DELETE", s.path("workflows/"+s.flow.ID+"/transitions/"+edge.ID), "", s.owner, 204, "")
	s.decide(t, adaToken, item.ID, r.ID, decision(2, 0, ""), 409, "APPROVAL_CHANGED")
	s.requestApproval(t, s.owner, item.ID, requesting(edge, reviewStep(1, ada)), 400, "VALIDATION_FAILED")
	if got := s.approval(t, adaToken, item.ID, r.ID); got.IsCurrent || got.ToStatus.Name != "Done" || got.Submission.String() != "2 invalidated: closed" || got.CanWithdraw || got.CanResubmit {
		t.Errorf("the request is %+v, want one to Done that ended with the transition", got)
	}
}

func testShelvedApproval(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "approval-shelved", "SHE")
	ada, adaToken := s.member(t, "shelved-ada", s.role(t, "Reader", all("folder.view", "work_item.view")...))
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	item := s.newItem(t, s.list.ID, "Release", "")
	body := requesting(edge, reviewStep(1, ada))
	refused, _ := s.requestApproval(t, s.owner, item.ID, body, 201, "")
	s.settle(t)
	s.decide(t, adaToken, item.ID, refused.ID, decision(1, 0, "No"), 201, "")
	r, _ := s.requestApproval(t, s.owner, item.ID, body, 201, "")
	s.settle(t)
	requireStill := func(code string) {
		t.Helper()
		s.requestApproval(t, s.owner, item.ID, body, 409, code)
		s.resubmit(t, s.owner, item.ID, refused.ID, 1, "", 409, code)
		s.decide(t, adaToken, item.ID, r.ID, decision(1, 0, ""), 409, code)
		s.withdrawApproval(t, s.owner, item.ID, r.ID, 1, 409, code)
		page := s.requests(t, s.owner, item.ID, "")
		if page.CanRequest || len(page.Items) != 2 || page.Items[0].CanWithdraw || page.Items[1].CanResubmit || s.approval(t, adaToken, item.ID, r.ID).CanDecide {
			t.Errorf("the requests are %+v, want two that nobody can change", page)
		}
		s.requireReview(t, item.ID, r.ID, "1 pending: open")
	}
	s.shelve(t, s.owner, s.readItem(t, s.owner, item.ID), true, 200, "")
	requireStill("WORK_ITEM_ARCHIVED")
	s.shelve(t, s.owner, s.readItem(t, s.owner, item.ID), false, 200, "")

	deletion := s.discard(t, s.owner, "work_item", item.ID)
	apiHTTP(t, s.base, "GET", s.approvals(item.ID, ""), "", s.owner, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "GET", s.approvals(item.ID, "/"+r.ID), "", s.owner, 404, "NOT_FOUND")
	s.decide(t, adaToken, item.ID, r.ID, decision(1, 0, ""), 404, "NOT_FOUND")
	s.requireInbox(t, adaToken, "all")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireArrived(t, adaToken, "approval_requested SHE-1", "approval_requested SHE-1")

	apiHTTP(t, s.base, "POST", s.path("projects/"+s.project.ID+"/archive"), `{"updatedAt":"`+written(s.project.UpdatedAt)+`"}`, s.owner, 200, "")
	requireStill("PROJECT_ARCHIVED")
	s.purge(t, s.owner, s.discard(t, s.owner, "project", s.project.ID), 204, "")
	s.requireInbox(t, adaToken, "all")
}

// testApprovalAccess hides requests with their work item, and roles from who may not know them.
func testApprovalAccess(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "approval-access", "ACC")
	basics := all("folder.view", "work_item.view")
	quality, reader, nothing := s.role(t, "Quality", basics...), s.role(t, "Reader", basics...), s.role(t, "Nothing", all("folder.view")...)
	ada, adaToken := s.member(t, "access-ada", quality)
	_, readerToken := s.member(t, "access-reader", reader)
	_, blind := s.member(t, "access-blind", nothing)
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	item, other := s.newItem(t, s.list.ID, "Release", ""), s.newItem(t, s.list.ID, "Other", "")
	r, _ := s.requestApproval(t, s.owner, item.ID, requesting(edge, `{"threshold":1,"userIds":["`+ada+`"],"roleIds":["`+quality.ID+`"]}`), 201, "")
	s.settle(t)

	role := func(token string) string {
		t.Helper()
		shown := s.approval(t, token, item.ID, r.ID).Submission.Steps[0].Roles[0]
		if shown.ID != quality.ID {
			t.Errorf("the role is %+v, want the ID of Quality", shown)
		}
		return shown.Name + " " + strconv.FormatBool(shown.IsHidden)
	}
	if got := []string{role(s.owner), role(adaToken), role(readerToken)}; !slices.Equal(got, []string{"Quality false", "Quality false", " true"}) {
		t.Errorf("the role shows as %q, want it hidden from the reader alone", got)
	}
	s.requireSubmissions(t, readerToken, item.ID, r.ID, "1 pending: open")

	foreign := a.newWorkplace(t, "approval-foreign", "FOR")
	requireNothing := func(who, token, itemID string) {
		t.Helper()
		below := s.approvals(itemID, "/"+r.ID)
		for _, c := range []sent{{"GET", s.approvals(itemID, "/"+r.ID), ""}, {"GET", below + "/submissions", ""}, {"POST", below + "/decisions", decision(1, 0, "")},
			{"POST", below + "/submissions", `{"submission":1}`}, {"PUT", below + "/withdrawal", `{"submission":1}`}} {
			t.Run(who+" "+c.method+strings.TrimPrefix(c.path, below), func(t *testing.T) { apiHTTP(t, s.base, c.method, c.path, c.body, token, 404, "NOT_FOUND") })
		}
	}
	requireNothing("blind", blind, item.ID)
	requireNothing("foreign", foreign.owner, item.ID)
	requireNothing("other item", s.owner, other.ID)
	apiHTTP(t, s.base, "GET", foreign.approvals(item.ID, "/"+r.ID), "", foreign.owner, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "GET", s.approvals(item.ID, ""), "", blind, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "GET", s.approvals(item.ID, ""), "", a.token, 403, "AUTH_FORBIDDEN")

	// A reviewer without access loses the request, also in the inbox, and gets it back with the access.
	s.assign(t, s.project.ID, ada, nothing)
	requireNothing("revoked", adaToken, item.ID)
	s.requireInbox(t, adaToken, "all")
	if seen := s.approval(t, s.owner, item.ID, r.ID).Submission.Steps[0].Reviewers[0]; seen.IsEligible {
		t.Errorf("the reviewer is %+v, want nobody eligible", seen)
	}
	s.replace(t, s.owner, s.project.ID, ada, nil, []workspaceRole{nothing}, 200, "")
	s.requireArrived(t, adaToken, "approval_requested ACC-1")
	s.requireReview(t, item.ID, r.ID, "1 pending: open")

	// Access that was lost before the delivery brings nothing at all.
	a.state.DelayEvents(t, "approval.opened")
	s.requestApproval(t, s.owner, other.ID, requesting(edge, reviewStep(1, ada)), 201, "")
	s.assign(t, s.project.ID, ada, nothing)
	a.state.MakeAllDue(t, "approval.opened")
	s.settle(t)
	s.replace(t, s.owner, s.project.ID, ada, nil, []workspaceRole{nothing}, 200, "")
	s.requireArrived(t, adaToken, "approval_requested ACC-1")
}

func testApprovalRaces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "approval-races", "RAC")
	member := s.roles(t)["Member"]
	ada, adaToken := s.member(t, "races-ada", member)
	bob, bobToken := s.member(t, "races-bob", member)
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	item := s.newItem(t, s.list.ID, "Release", "")
	r, _ := s.requestApproval(t, s.owner, item.ID, requesting(edge, reviewStep(2, ada, bob)), 201, "")
	path := strings.TrimPrefix(s.approvals(item.ID, "/"+r.ID), s.path(""))
	approve := sent{"POST", path + "/decisions", decision(1, 0, "")}
	if got := s.raceAs(t, [2]sent{approve, approve}, [2]string{adaToken, adaToken}); got != [2]int{201, 409} && got != [2]int{409, 201} {
		t.Errorf("two decisions of one person answer %v, want one 201 and one 409", got)
	}
	s.requireReview(t, item.ID, r.ID, "1 pending: open (races-ada approved)")
	got := s.raceAs(t, [2]sent{approve, {"PUT", path + "/withdrawal", `{"submission":1}`}}, [2]string{bobToken, s.owner})
	switch state := s.approval(t, s.owner, item.ID, r.ID).Submission.State; {
	case got == [2]int{201, 409} && state == "approved", got == [2]int{409, 200} && state == "withdrawn":
	default:
		t.Errorf("a decision and a withdrawal answer %v and leave the request %s, want one of them alone", got, state)
	}
	// One request is made for a transition, whoever is faster.
	asking := sent{"POST", strings.TrimSuffix(path, "/"+r.ID), requesting(edge, reviewStep(1, bob))}
	if got := s.raceAs(t, [2]sent{asking, asking}, [2]string{s.owner, adaToken}); got != [2]int{201, 409} && got != [2]int{409, 201} {
		t.Errorf("two requests answer %v, want one 201 and one 409", got)
	}
}

// testApprovalWithoutPeople keeps a review when the accounts and roles in it are deleted.
func testApprovalWithoutPeople(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "approval-gone", "GON")
	member := s.roles(t)["Member"]
	quality := s.role(t, "Quality", all("folder.view", "work_item.view")...)
	devID, dev := s.member(t, "gone-dev", member)
	ada, adaToken := s.member(t, "gone-ada", quality)
	bob, bobToken := s.member(t, "gone-bob", member)
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	item := s.newItem(t, s.list.ID, "Release", "")
	r, _ := s.requestApproval(t, dev, item.ID, requesting(edge, `{"threshold":2,"userIds":["`+ada+`","`+bob+`"],"roleIds":["`+quality.ID+`"]}`), 201, "")
	s.decide(t, adaToken, item.ID, r.ID, decision(1, 0, ""), 201, "")
	for _, id := range []string{devID, ada} {
		apiHTTP(t, a.base, "DELETE", "users/"+id, "", a.token, 204, "")
	}
	apiHTTP(t, s.base, "DELETE", s.path("roles/"+quality.ID), "", s.owner, 204, "")
	got := s.approval(t, bobToken, item.ID, r.ID)
	step := got.Submission.Steps[0]
	if got.Requester != nil || got.Submission.SubmittedBy != nil || got.Submission.String() != "1 pending: open (nobody approved)" || step.Reviewers[0].Name != "" || step.Reviewers[0].IsEligible || step.Roles[0].Name != "" || step.Roles[0].IsHidden {
		t.Errorf("the request is %+v, want one without the deleted people and the deleted role", got)
	}
	s.decide(t, bobToken, item.ID, r.ID, decision(1, 0, ""), 201, "")
	s.requireReview(t, item.ID, r.ID, "1 approved: approved (nobody approved, gone-bob approved)")
	s.settle(t)
}

func testApprovalPages(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "approval-pages", "PAG")
	ada, adaToken := s.member(t, "pages-ada", s.roles(t)["Member"])
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	item, other := s.newItem(t, s.list.ID, "Release", ""), s.newItem(t, s.list.ID, "Other", "")
	body := requesting(edge, reviewStep(1, ada))
	made := []string{}
	for range 3 {
		r, _ := s.requestApproval(t, s.owner, item.ID, body, 201, "")
		s.withdrawApproval(t, s.owner, item.ID, r.ID, 1, 200, "")
		made = append(made, r.ID)
	}
	elsewhere, _ := s.requestApproval(t, s.owner, other.ID, body, 201, "")
	first := s.requests(t, adaToken, item.ID, "?limit=2")
	if len(first.Items) != 2 || first.Items[0].ID != made[2] || first.Items[1].ID != made[1] || first.NextCursor != made[1] {
		t.Fatalf("the first page is %+v, want the two newest requests", first)
	}
	second := s.requests(t, adaToken, item.ID, "?limit=2&cursor="+first.NextCursor)
	if len(second.Items) != 1 || second.Items[0].ID != made[0] || second.NextCursor != "" {
		t.Errorf("the second page is %+v, want the oldest request", second)
	}
	for _, cursor := range []string{unknownID, elsewhere.ID} {
		b, _ := apiHTTP(t, s.base, "GET", s.approvals(item.ID, "?cursor="+cursor), "", adaToken, 400, "VALIDATION_FAILED")
		requireFields(t, b, "cursor")
	}
	for n := range 2 {
		s.resubmit(t, s.owner, item.ID, made[0], n+1, "", 201, "")
		s.decide(t, adaToken, item.ID, made[0], decision(n+2, 0, "No "+strconv.Itoa(n+2)), 201, "")
	}
	page, next := s.submissions(t, adaToken, item.ID, made[0], "limit=2")
	if want := []string{`3 rejected: rejected (pages-ada rejected "No 3")`, `2 rejected: rejected (pages-ada rejected "No 2")`}; !slices.Equal(page, want) || next != 2 {
		t.Errorf("the first page is %q with the cursor %d, want %q and 2", page, next, want)
	}
	page, next = s.submissions(t, adaToken, item.ID, made[0], "limit=2&cursor=2")
	if want := []string{"1 withdrawn: closed"}; !slices.Equal(page, want) || next != 0 {
		t.Errorf("the second page is %q with the cursor %d, want %q and none", page, next, want)
	}
}

// testLiveApprovals announces each change of a request to those who may view the work item.
func testLiveApprovals(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "approval-live", "LIV")
	ada, adaToken := s.member(t, "live-ada", s.roles(t)["Member"])
	_, blind := s.member(t, "live-blind", s.role(t, "Nothing", all("folder.view")...))
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	item := s.newItem(t, s.list.ID, "Release", "")
	viewer, other := watch(t, s.base, adaToken, s.w.ID), watch(t, s.base, blind, s.w.ID)
	changed := `{"type":"approvals","workspaceId":"` + s.w.ID + `","changed":["` + item.ID + `"]}`
	r, _ := s.requestApproval(t, s.owner, item.ID, requesting(edge, reviewStep(1, ada), reviewStep(1, ada)), 201, "")
	viewer.expect(t, changed)
	s.decide(t, adaToken, item.ID, r.ID, decision(1, 0, ""), 201, "")
	viewer.expect(t, changed)
	s.decide(t, adaToken, item.ID, r.ID, decision(1, 1, "No"), 201, "")
	viewer.expect(t, changed)
	s.resubmit(t, s.owner, item.ID, r.ID, 1, "", 201, "")
	viewer.expect(t, changed)
	s.withdrawApproval(t, s.owner, item.ID, r.ID, 2, 200, "")
	viewer.expect(t, changed)
	viewer.expectNoneBefore(t, s, item)
	// The next thing that the other member learns is about their roles.
	s.replace(t, s.owner, s.w.ID, s.idOf(t, "live-blind"), []workspaceRole{s.roles(t)["Guest"]}, []workspaceRole{s.roles(t)["Nothing"]}, 200, "")
	other.expectRefresh(t, s.team)
}
