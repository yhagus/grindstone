package biz

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"
	"time"
)

// SubmissionState says how far a submission got.
type SubmissionState string

const (
	SubmissionPending SubmissionState = "pending"
	// SubmissionApproved, SubmissionRejected and SubmissionWithdrawn are final. The request can be submitted
	// again after the last two and SubmissionInvalidated.
	SubmissionApproved  SubmissionState = "approved"
	SubmissionRejected  SubmissionState = "rejected"
	SubmissionWithdrawn SubmissionState = "withdrawn"
	// SubmissionInvalidated ends a pending or approved submission after a change of the work item or its
	// transition. The decisions stay, and the request can be submitted again.
	SubmissionInvalidated SubmissionState = "invalidated"
)

// ApprovalOutcome is what a reviewer decides.
type ApprovalOutcome string

const (
	Approve ApprovalOutcome = "approved"
	Reject  ApprovalOutcome = "rejected"
)

// ApprovalRequest asks reviewers whether a work item may take one directed transition. It grants
// nothing itself: whoever takes the transition needs the right for it and everything that it
// requires. An approval can be among that, see ApprovalPolicy.
type ApprovalRequest struct {
	ID, WorkspaceID, ItemID string
	// From and To have the names that the statuses had at the request. They can be gone.
	From, To NamedReference
	// Requester is empty once the account is deleted.
	Requester NamedReference
	CreatedAt time.Time
	// Latest is the submission that counts. The former ones only tell what was decided then.
	Latest ApprovalSubmission
	// Current is set while the work item is in From, its workflow leads to To, and neither the work
	// item nor its project is archived.
	Current bool
}

// ApprovalSubmission is one round of a request. What it asked for and what was decided never change.
type ApprovalSubmission struct {
	// Number counts the submissions of a request from 1.
	Number int
	State  SubmissionState
	// Steps open one after the other. There is at least one.
	Steps []ApprovalStep
	// SubmittedBy is empty once the account is deleted.
	SubmittedBy NamedReference
	SubmittedAt time.Time
	// ClosedAt is nil while the submission is pending.
	ClosedAt *time.Time
	// Decisions are in the order in which they were made.
	Decisions []ApprovalDecision
	// Policy is what Transition.approvalDigest returned at the submission, and empty when the transition
	// required no approval, so that the submission counts for nothing.
	Policy string
	// Material are the WorkItem.materialDigests of the submission by the key of the field.
	Material map[string]string
	// UsedAt is when the transition was taken for which the approval counted. It counts no more.
	UsedAt *time.Time
	// Invalidation is nil unless State is SubmissionInvalidated.
	Invalidation *ApprovalInvalidation
}

// ApprovalStep is one stage of a review, in which the reviewers decide independently of one another.
type ApprovalStep struct {
	// Threshold is how many different people have to approve.
	Threshold int
	// Reviewers are named people. Somebody whose account is deleted has no name.
	Reviewers []NamedReference
	// Roles make everybody a reviewer who holds one of them where the work item is, at the moment
	// of the decision. A deleted one has no name.
	Roles []NamedReference
	// HiddenRoleIDs are those of Roles whose names the reader of an ApprovalPolicy may not know.
	HiddenRoleIDs []string
}

// NewApprovalStep returns a step without names for the people and roles with the IDs.
func NewApprovalStep(threshold int, userIDs, roleIDs []string) ApprovalStep {
	step := ApprovalStep{Threshold: threshold}
	for _, id := range userIDs {
		step.Reviewers = append(step.Reviewers, NamedReference{ID: strings.ToLower(id)})
	}
	for _, id := range roleIDs {
		step.Roles = append(step.Roles, NamedReference{ID: strings.ToLower(id)})
	}
	return step
}

// ApprovalDecision is what one reviewer decided in a step.
type ApprovalDecision struct {
	// Step is its position from 0.
	Step int
	// Reviewer is empty once the account is deleted. The decision still counts.
	Reviewer NamedReference
	Outcome  ApprovalOutcome
	// Reason is empty for an approval.
	Reason string
	At     time.Time
}

// openStep returns the position of the first step without enough approvals, or the number of steps.
func (s ApprovalSubmission) openStep() int {
	for i, step := range s.Steps {
		if s.approvals(i) < step.Threshold {
			return i
		}
	}
	return len(s.Steps)
}

func (s ApprovalSubmission) approvals(step int) int {
	count := 0
	for _, d := range s.Decisions {
		if d.Step == step && d.Outcome == Approve {
			count++
		}
	}
	return count
}

func (s ApprovalSubmission) decidedBy(userID string, step int) bool {
	return slices.ContainsFunc(s.Decisions, func(d ApprovalDecision) bool { return d.Step == step && d.Reviewer.ID == userID })
}

// decide adds d, which is about the open step, and closes the submission when nothing is left to decide.
func (s *ApprovalSubmission) decide(d ApprovalDecision) {
	s.Decisions = append(s.Decisions, d)
	switch {
	case d.Outcome == Reject:
		s.close(SubmissionRejected, d.At)
	case s.openStep() == len(s.Steps):
		s.close(SubmissionApproved, d.At)
	}
}

func (s *ApprovalSubmission) close(as SubmissionState, at time.Time) { s.State, s.ClosedAt = as, &at }

// admits reports whether somebody with these rights on the work item is a reviewer of the step now.
// Everything that asks who may decide asks this.
func (s ApprovalStep) admits(userID string, rights Decision) bool {
	if !rights.Allows(ViewWorkItem) {
		return false
	}
	named := func(id string) func(NamedReference) bool { return func(r NamedReference) bool { return r.ID == id } }
	return slices.ContainsFunc(s.Reviewers, named(userID)) ||
		slices.ContainsFunc(rights.Roles, func(r WorkspaceRole) bool { return slices.ContainsFunc(s.Roles, named(r.ID)) })
}

// askedBy reports whether the user requested the approval or submitted it last, so that they cannot
// decide about it.
func (r ApprovalRequest) askedBy(userID string) bool {
	return r.Requester.ID == userID || r.Latest.SubmittedBy.ID == userID
}

// awaits reports whether the user, who has these rights on the work item, can decide in the open step
// now.
func (r ApprovalRequest) awaits(userID string, rights Decision) bool {
	if r.Latest.State != SubmissionPending || !r.Current || r.askedBy(userID) {
		return false
	}
	open := r.Latest.openStep()
	return !r.Latest.decidedBy(userID, open) && r.Latest.Steps[open].admits(userID, rights)
}

// resubmittable reports whether a submission can follow the latest one.
func (r ApprovalRequest) resubmittable() bool {
	return slices.Contains([]SubmissionState{SubmissionRejected, SubmissionWithdrawn, SubmissionInvalidated}, r.Latest.State)
}

// ApprovalQuery chooses requests: the newest ones about ItemID after the one with the ID After, or those
// with IDs.
type ApprovalQuery struct {
	ItemID, After string
	// Limit is 0 for all of them.
	Limit int
	IDs   []string
}

// approvalReader reads approval requests. It does not ask whether the caller may see them.
type approvalReader interface {
	// ApprovalRequests returns the requests that q chooses, each with its latest submission. Those about a
	// work item in the Trash are left out. It returns UnknownCursor when the work item has no request
	// with the ID q.After.
	ApprovalRequests(ctx context.Context, workspaceID string, q ApprovalQuery) ([]ApprovalRequest, error)
	// TransitionApprovals returns the requests that can decide how far i meets the approval that t
	// requires: those that are pending, or approved and not used up, for the policy with that digest, and
	// the one that was submitted last for any policy. Their latest submissions lack the steps and
	// decisions, and Current is not set.
	TransitionApprovals(ctx context.Context, i WorkItem, t Transition, policy string) ([]ApprovalRequest, error)
	// ApprovalSubmissions returns limit submissions of the request with numbers below before, or the
	// latest ones when that is 0, the latest first.
	ApprovalSubmissions(ctx context.Context, requestID string, before, limit int) ([]ApprovalSubmission, error)
}

// approvalWriter changes approval requests. Call its methods with the workspace locked, which makes
// decisions, submissions and changes of the work item wait for one another.
type approvalWriter interface {
	approvalReader
	approvalKeeper
	policyReader
	// TransitionBetween returns the transition with its requirements, or NotFound.
	TransitionBetween(ctx context.Context, workspaceID, fromStatusID, toStatusID string) (Transition, error)
	// PendingApproval reports whether the work item has a pending request for the transition.
	PendingApproval(ctx context.Context, itemID, fromStatusID, toStatusID string) (bool, error)
	// InsertApprovalRequest stores r with its first submission. It takes the names of the statuses from
	// the workflow.
	InsertApprovalRequest(ctx context.Context, r ApprovalRequest) error
	// InsertApprovalSubmission stores the latest submission of r, whose number is new.
	InsertApprovalSubmission(ctx context.Context, r ApprovalRequest) error
	// InsertApprovalDecision stores the last decision of the latest submission of r.
	InsertApprovalDecision(ctx context.Context, r ApprovalRequest) error
	// UseApproval stores that a transition used up the approved latest submission of r.
	UseApproval(ctx context.Context, r ApprovalRequest, at time.Time) error
}

// ApprovalStepState says how far a step got.
type ApprovalStepState string

const (
	StepWaiting  ApprovalStepState = "waiting"
	StepOpen     ApprovalStepState = "open"
	StepApproved ApprovalStepState = "approved"
	StepRejected ApprovalStepState = "rejected"
	// StepClosed is one without a result, because the submission ended before.
	StepClosed ApprovalStepState = "closed"
)

// ReachedApproval is a request as one user sees it, with what they may do with it now.
type ReachedApproval struct {
	ApprovalRequest
	Submission                             ReachedSubmission
	Decidable, Withdrawable, Resubmittable bool
}

// ReachedSubmission is a submission as one user sees it.
type ReachedSubmission struct {
	ApprovalSubmission
	Steps []ReachedStep
	// Invalidation is nil unless the submission was invalidated.
	Invalidation *ReachedInvalidation
}

// ReachedInvalidation is an ApprovalInvalidation as one user sees it.
type ReachedInvalidation struct {
	Reason InvalidationReason
	// Fields are the changed fields that the user may view, and Hidden is how many more there are.
	Fields []ChangedField
	Hidden int
}

// ReachedStep is a step as one user sees it.
type ReachedStep struct {
	Threshold int
	State     ApprovalStepState
	Reviewers []ReachedReviewer
	Roles     []ReachedRole
	Decisions []ApprovalDecision
}

// ReachedReviewer is a named reviewer. Eligible is set while they may decide in such a step.
type ReachedReviewer struct {
	NamedReference
	Eligible bool
}

// ReachedRole is a role whose holders are reviewers. A hidden one has no name.
type ReachedRole struct {
	NamedReference
	Hidden bool
}

// stepState returns the state of the step at the position.
func (s ApprovalSubmission) stepState(step int) ApprovalStepState {
	open := s.openStep()
	switch {
	case step < open:
		return StepApproved
	case s.State == SubmissionRejected && step == open:
		return StepRejected
	case s.State != SubmissionPending:
		return StepClosed
	case step == open:
		return StepOpen
	default:
		return StepWaiting
	}
}

const (
	// ApprovalStepsPart is the member of a request that holds the steps to ask for.
	ApprovalStepsPart QueryPart = "steps"
	// ApprovalPart is the member of a requirement that holds an ApprovalPolicy.
	ApprovalPart QueryPart = "approval"
)

// approvalPanel tells who can review a work item at one moment.
type approvalPanel struct {
	// people are the members with an enabled Staff identity who may view the work item, by name, and
	// rights what each may do with it.
	people []Member
	rights map[string]Decision
}

// readPanel returns those who can review i, except the users who ask for that.
func readPanel(ctx context.Context, r staffReader, i WorkItem, asking ...string) (approvalPanel, error) {
	state, err := r.WorkspaceAccess(ctx, i.WorkspaceID)
	if err != nil {
		return approvalPanel{}, err
	}
	members, err := r.StaffMembers(ctx, i.WorkspaceID, "")
	if err != nil {
		return approvalPanel{}, err
	}
	panel := approvalPanel{rights: map[string]Decision{}}
	for _, m := range members {
		rights := state.DecideOn(m.UserID, i.resource())
		if !slices.Contains(asking, m.UserID) && rights.Allows(ViewWorkItem) {
			panel.people = append(panel.people, m)
			panel.rights[m.UserID] = rights
		}
	}
	return panel, nil
}

// ApprovalRole is a role that can review a work item, and how many people hold it there.
type ApprovalRole struct {
	NamedReference
	People int
}

// roles returns every role that one of the people holds where the work item is, by name.
func (p approvalPanel) roles() []ApprovalRole {
	var roles []ApprovalRole
	for _, m := range p.people {
		for _, held := range p.rights[m.UserID].Roles {
			i := slices.IndexFunc(roles, func(r ApprovalRole) bool { return r.ID == held.ID })
			if i < 0 {
				i = len(roles)
				roles = append(roles, ApprovalRole{NamedReference: NamedReference{ID: held.ID, Name: held.Name}})
			}
			roles[i].People++
		}
	}
	slices.SortFunc(roles, func(a, b ApprovalRole) int { return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID)) })
	return roles
}

// problems returns everything that is wrong with steps: a person who cannot review the work item, a role
// that nobody holds there, and a threshold above the number of people who could decide now.
func (p approvalPanel) problems(steps []ApprovalStep) RefusedQuery {
	roles := p.roles()
	var refused RefusedQuery
	for i, step := range steps {
		refuse := func(member string, failure Failure) {
			refused = append(refused, QueryProblem{ApprovalStepsPart, below(strconv.Itoa(i), member), failure})
		}
		for n, reviewer := range step.Reviewers {
			if _, found := p.rights[reviewer.ID]; !found {
				refuse(below("userIds", strconv.Itoa(n)), ReviewerIneligible)
			}
		}
		for n, role := range step.Roles {
			if !slices.ContainsFunc(roles, func(r ApprovalRole) bool { return r.ID == role.ID }) {
				refuse(below("roleIds", strconv.Itoa(n)), ReviewerRoleUnavailable)
			}
		}
		if eligible := p.reviewers(step); len(eligible) < step.Threshold {
			refuse("threshold", ThresholdOutOfReach)
		}
	}
	return refused
}

// reviewers returns the IDs of those who could decide in the step now.
func (p approvalPanel) reviewers(step ApprovalStep) []string {
	var ids []string
	for _, m := range p.people {
		if step.admits(m.UserID, p.rights[m.UserID]) {
			ids = append(ids, m.UserID)
		}
	}
	return ids
}

// Kinds of outbox events about approval requests. The payload of each is an ApprovalEvent.
const (
	// ApprovalOpenedEvent says that a step began.
	ApprovalOpenedEvent = "approval.opened"
	// ApprovalDecidedEvent says that the reviewers approved or rejected a submission.
	ApprovalDecidedEvent = "approval.decided"
	// ApprovalInvalidatedEvent says that a submission or an approval holds no longer.
	ApprovalInvalidatedEvent = "approval.invalidated"
)

// ApprovalEvent is what the consumers of the outbox learn about an approval request.
type ApprovalEvent struct {
	WorkspaceID string `json:"workspaceId"`
	ItemID      string `json:"itemId"`
	RequestID   string `json:"requestId"`
	Submission  int    `json:"submission"`
	// Step is for an ApprovalOpenedEvent.
	Step int `json:"step"`
	// ActorID is who made the last decision for an ApprovalDecidedEvent, and who made the change for an
	// ApprovalInvalidatedEvent. RunID is the run of the rule that did instead.
	// Change is the kind of the entry in the history for an ApprovalDecidedEvent, and RecipientIDs are those
	// who asked.
	ActorID      string       `json:"actorId,omitempty"`
	RunID        string       `json:"runId,omitempty"`
	Change       ActivityKind `json:"change,omitempty"`
	RecipientIDs []string     `json:"recipientIds,omitempty"`
}

// source returns what a notification about the event is about.
func (e ApprovalEvent) source(change ActivityKind, actorID string) NotificationSource {
	return NotificationSource{WorkspaceID: e.WorkspaceID, Subject: Subject{ItemID: e.ItemID}, ApprovalID: e.RequestID, Submission: e.Submission, Change: change, ActorID: actorID, RunID: e.RunID}
}
