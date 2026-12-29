package biz

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ApprovalUsecase holds the approval requests of work items. Everything needs a view of the work
// item where it is now: without one it is NotFound, like a request that does not exist. A change
// returns Forbidden without the right for it, ProjectArchived and WorkItemArchived while the work
// item is set aside, and ApprovalChanged when the named submission is not the latest one or not in the
// state that the change needs.
//
// RequestApproval covers the requests of everybody. A decision needs no permission: only whoever is a
// reviewer of the open step at that moment can make it. No change here gives the work item another
// UpdatedAt.
//
// The history of the work item tells who requested, granted, rejected and withdrew an approval. The
// audit trail records refused changes.
type ApprovalUsecase struct {
	Items WorkItemUsecase
}

// reviewedItem is a work item that the actor may view, for what they do with its approval requests.
type reviewedItem struct {
	item   WorkItem
	actor  Actor
	rights Decision
	// changeable is false while the work item or its project is archived.
	changeable bool
}

// openReviewedItem returns the work item with itemID, or NotFound unless the actor may view it.
func openReviewedItem(ctx context.Context, r discussionPlaceReader, actor Actor, workspaceID, itemID string) (reviewedItem, error) {
	i, err := r.WorkItem(ctx, workspaceID, strings.ToLower(itemID))
	if err != nil {
		return reviewedItem{}, err
	}
	reached, err := reachWorkItem(ctx, r, actor, i)
	if err != nil {
		return reviewedItem{}, err
	}
	d := reviewedItem{item: i, actor: actor, rights: reached.rights}
	err = requireChangeable(ctx, r, i)
	if errors.Is(err, ProjectArchived) || errors.Is(err, WorkItemArchived) {
		return d, nil
	}
	d.changeable = err == nil
	return d, err
}

// require returns Forbidden unless the change is permitted, and then ProjectArchived or
// WorkItemArchived.
func (d reviewedItem) require(ctx context.Context, r ProjectReader, permitted bool) error {
	if !permitted {
		return Forbidden
	}
	return requireChangeable(ctx, r, d.item)
}

// read opens the work item in a snapshot, for a member of the workspace.
func (uc ApprovalUsecase) read(ctx context.Context, actor Actor, workspaceID, itemID string, take func(r WorkItemSnapshot, d reviewedItem) error) error {
	return uc.Items.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		d, err := openReviewedItem(ctx, r, actor, workspace.ID, itemID)
		if err != nil {
			return err
		}
		return take(r, d)
	})
}

// change opens the work item for a change of its requests, and records a refused one with action. First it
// ends the approvals of the work item that hold no longer although nothing ended them. That stays when
// make refuses the change, which it has to do before it writes anything.
func (uc ApprovalUsecase) change(ctx context.Context, actor Actor, action AuditAction, workspaceID, itemID, requestID string, make func(w WorkItemWriter, d reviewedItem) error) error {
	details := map[string]any{"item_id": strings.ToLower(itemID)}
	if requestID != "" {
		details["request_id"] = strings.ToLower(requestID)
	}
	var refused error
	err := uc.Items.Repo.WithWorkItemTransaction(ctx, func(w WorkItemWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		d, err := openReviewedItem(ctx, w, actor, workspace.ID, itemID)
		if err != nil {
			return err
		}
		if err := reviewApprovals(ctx, w, uc.Items.Outbox, workspace.ID, actor, StandingQuery{ItemIDs: []string{d.item.ID}}); err != nil {
			return err
		}
		err = make(w, d)
		_, failed := errors.AsType[Failure](err)
		if _, invalid := errors.AsType[RefusedQuery](err); failed || invalid {
			refused = err
			return nil
		}
		return err
	})
	if err == nil {
		err = refused
	}
	uc.Items.auditRefusal(ctx, AuditEvent{Action: action, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}, err)
	return err
}

func (d reviewedItem) requestsApprovals() bool { return d.rights.Allows(RequestApproval) }

// approvalRequest returns the request with id of the work item, or NotFound.
func (d reviewedItem) approvalRequest(ctx context.Context, r approvalReader, id string) (ApprovalRequest, error) {
	found, err := r.ApprovalRequests(ctx, d.item.WorkspaceID, ApprovalQuery{IDs: []string{strings.ToLower(id)}})
	if err != nil {
		return ApprovalRequest{}, err
	}
	if len(found) == 0 || found[0].ItemID != d.item.ID {
		return ApprovalRequest{}, NotFound
	}
	return found[0], nil
}

// approvalDetailReader reads what a reader of requests sees besides them.
type approvalDetailReader interface {
	navigationReader
	staffReader
	customFieldReader
}

// approvalViewer shows the requests of one work item to one user.
type approvalViewer struct {
	reviewedItem
	panel approvalPanel
	// readsRoles is set when the user may know every role of the workspace.
	readsRoles bool
	// fields are the custom fields of the workspace.
	fields []CustomField
}

func (d reviewedItem) approvalViewer(ctx context.Context, r approvalDetailReader) (approvalViewer, error) {
	state, err := r.ActorWorkspaceAccess(ctx, d.actor, d.item.WorkspaceID)
	if err != nil {
		return approvalViewer{}, err
	}
	fields, err := r.CustomFields(ctx, d.item.WorkspaceID)
	if err != nil {
		return approvalViewer{}, err
	}
	panel, err := readPanel(ctx, r, d.item)
	return approvalViewer{d, panel, d.requestsApprovals() || state.readsRoles(d.actor.UserID), fields}, err
}

func (v approvalViewer) reached(r ApprovalRequest) ReachedApproval {
	return ReachedApproval{ApprovalRequest: r, Submission: v.submission(r, r.Latest),
		Decidable:     r.awaits(v.actor.UserID, v.rights),
		Withdrawable:  v.changeable && r.Latest.State == SubmissionPending && v.withdraws(r),
		Resubmittable: r.Current && r.resubmittable() && v.requestsApprovals()}
}

// withdraws reports whether the actor may withdraw r, whatever its state.
func (d reviewedItem) withdraws(r ApprovalRequest) bool {
	return d.requestsApprovals() || r.askedBy(d.actor.UserID)
}

// submission returns s, which belongs to r, as the user sees it.
func (v approvalViewer) submission(r ApprovalRequest, s ApprovalSubmission) ReachedSubmission {
	shown := ReachedSubmission{ApprovalSubmission: s, Invalidation: v.invalidation(s.Invalidation)}
	for i, step := range s.Steps {
		seen := ReachedStep{Threshold: step.Threshold, State: s.stepState(i)}
		for _, reviewer := range step.Reviewers {
			_, eligible := v.panel.rights[reviewer.ID]
			seen.Reviewers = append(seen.Reviewers, ReachedReviewer{reviewer, eligible && !r.askedBy(reviewer.ID)})
		}
		for _, role := range step.Roles {
			holds := slices.ContainsFunc(v.rights.Roles, func(held WorkspaceRole) bool { return held.ID == role.ID })
			if v.readsRoles || holds {
				seen.Roles = append(seen.Roles, ReachedRole{NamedReference: role})
			} else {
				seen.Roles = append(seen.Roles, ReachedRole{NamedReference: NamedReference{ID: role.ID}, Hidden: true})
			}
		}
		for _, d := range s.Decisions {
			if d.Step == i {
				seen.Decisions = append(seen.Decisions, d)
			}
		}
		shown.Steps = append(shown.Steps, seen)
	}
	return shown
}

// invalidation returns i as the user sees it.
func (v approvalViewer) invalidation(i *ApprovalInvalidation) *ReachedInvalidation {
	if i == nil {
		return nil
	}
	shown := &ReachedInvalidation{Reason: i.Reason}
	for _, key := range i.Fields {
		if !v.rights.viewsItemField(key) {
			shown.Hidden++
			continue
		}
		changed := ChangedField{Key: key}
		if n := slices.IndexFunc(v.fields, func(f CustomField) bool { return f.Key == key }); n >= 0 {
			changed.Name = v.fields[n].Name
		}
		shown.Fields = append(shown.Fields, changed)
	}
	return shown
}

// approvalView returns the request with id as it is now.
func (d reviewedItem) approvalView(ctx context.Context, r interface {
	approvalReader
	approvalDetailReader
}, id string) (ReachedApproval, error) {
	found, err := d.approvalRequest(ctx, r, id)
	if err != nil {
		return ReachedApproval{}, err
	}
	viewer, err := d.approvalViewer(ctx, r)
	if err != nil {
		return ReachedApproval{}, err
	}
	return viewer.reached(found), nil
}

// ApprovalRequests is a page of the requests of a work item.
type ApprovalRequests struct {
	Items []ReachedApproval
	// More is set when there are older ones.
	More bool
	// Requestable reports whether the actor may request an approval now.
	Requestable bool
}

// Requests returns limit requests of the work item, the newest first, after the one with the ID after, or
// from the newest one when that is empty. It returns UnknownCursor when after is no request of it.
func (uc ApprovalUsecase) Requests(ctx context.Context, actor Actor, workspaceID, itemID, after string, limit int) (page ApprovalRequests, err error) {
	err = uc.read(ctx, actor, workspaceID, itemID, func(r WorkItemSnapshot, d reviewedItem) error {
		found, err := r.ApprovalRequests(ctx, d.item.WorkspaceID, ApprovalQuery{ItemID: d.item.ID, After: strings.ToLower(after), Limit: limit + 1})
		if err != nil {
			return err
		}
		page.Requestable = d.changeable && d.requestsApprovals()
		if len(found) == 0 {
			return nil
		}
		if page.More = len(found) > limit; page.More {
			found = found[:limit]
		}
		viewer, err := d.approvalViewer(ctx, r)
		if err != nil {
			return err
		}
		for _, request := range found {
			page.Items = append(page.Items, viewer.reached(request))
		}
		return nil
	})
	if err != nil {
		return ApprovalRequests{}, err
	}
	return page, nil
}

// Request returns the request with id of the work item.
func (uc ApprovalUsecase) Request(ctx context.Context, actor Actor, workspaceID, itemID, id string) (found ReachedApproval, err error) {
	err = uc.read(ctx, actor, workspaceID, itemID, func(r WorkItemSnapshot, d reviewedItem) error {
		found, err = d.approvalView(ctx, r, id)
		return err
	})
	return found, err
}

// Submissions returns limit submissions of the request with id with numbers below before, or the latest
// ones when that is 0, the latest first, and whether there are more.
func (uc ApprovalUsecase) Submissions(ctx context.Context, actor Actor, workspaceID, itemID, id string, before, limit int) (page []ReachedSubmission, more bool, err error) {
	err = uc.read(ctx, actor, workspaceID, itemID, func(r WorkItemSnapshot, d reviewedItem) error {
		request, err := d.approvalRequest(ctx, r, id)
		if err != nil {
			return err
		}
		found, err := r.ApprovalSubmissions(ctx, request.ID, before, limit+1)
		if err != nil {
			return err
		}
		if more = len(found) > limit; more {
			found = found[:limit]
		}
		viewer, err := d.approvalViewer(ctx, r)
		if err != nil {
			return err
		}
		for _, s := range found {
			page = append(page, viewer.submission(request, s))
		}
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	return page, more, nil
}

// ApprovalReviewers are those whom somebody can choose as reviewers of a work item.
type ApprovalReviewers struct {
	// People are a page of the people, by name, and Total how many there are.
	People []Member
	Total  int
	Roles  []ApprovalRole
}

// Reviewers returns the roles that the actor can choose and limit of the people after offset. query is a
// part of their name or address in any case. It needs RequestApproval.
func (uc ApprovalUsecase) Reviewers(ctx context.Context, actor Actor, workspaceID, itemID, query string, offset, limit int) (offered ApprovalReviewers, err error) {
	err = uc.read(ctx, actor, workspaceID, itemID, func(r WorkItemSnapshot, d reviewedItem) error {
		if !d.requestsApprovals() {
			return Forbidden
		}
		panel, err := readPanel(ctx, r, d.item, actor.UserID)
		if err != nil {
			return err
		}
		matching, err := r.StaffMembers(ctx, d.item.WorkspaceID, query)
		if err != nil {
			return err
		}
		matching = slices.DeleteFunc(matching, func(m Member) bool { _, found := panel.rights[m.UserID]; return !found })
		offered = ApprovalReviewers{Total: len(matching), Roles: panel.roles()}
		start := min(offset, len(matching))
		offered.People = matching[start:min(start+limit, len(matching))]
		return nil
	})
	return offered, err
}

// NewApproval describes a request to make.
type NewApproval struct {
	// FromStatusID is the status that the requester saw.
	FromStatusID, ToStatusID string
	// Steps need no names. There are none for a transition that requires an approval, which has its own.
	Steps []ApprovalStep
}

// Create requests an approval and tells the reviewers of the first step. It needs RequestApproval. It
// returns StatusChanged when the work item left FromStatusID, UnavailableTransition, a RefusedQuery
// with everything that is wrong with the steps, ApprovalOutOfReach when those of the transition cannot be
// met, ApprovalAlreadyMet, and ApprovalOpen while another request for the transition is pending.
func (uc ApprovalUsecase) Create(ctx context.Context, actor Actor, workspaceID, itemID string, n NewApproval) (saved ReachedApproval, err error) {
	n.FromStatusID, n.ToStatusID = strings.ToLower(n.FromStatusID), strings.ToLower(n.ToStatusID)
	err = uc.change(ctx, actor, AuditApprovalRequest, workspaceID, itemID, "", func(w WorkItemWriter, d reviewedItem) error {
		if err := d.require(ctx, w, d.requestsApprovals()); err != nil {
			return err
		}
		if d.item.Status.ID != n.FromStatusID {
			return StatusChanged
		}
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		at, requester := time.Now().UTC().Truncate(time.Microsecond), NamedReference{ID: actor.UserID}
		r := ApprovalRequest{ID: id.String(), WorkspaceID: d.item.WorkspaceID, ItemID: d.item.ID, From: NamedReference{ID: n.FromStatusID}, To: NamedReference{ID: n.ToStatusID},
			Requester: requester, CreatedAt: at}
		if r.Latest, err = d.newSubmission(ctx, w, r, n.Steps); err != nil {
			return err
		}
		r.Latest.Number, r.Latest.SubmittedAt = 1, at
		if err := w.InsertApprovalRequest(ctx, r); err != nil {
			return err
		}
		saved, err = uc.submitted(ctx, w, d, r)
		return err
	})
	return saved, err
}

// newSubmission returns a pending submission of r by the actor, to which the caller gives the number and
// the time. Its steps are those of the transition when that requires an approval, and otherwise steps or,
// without any, the former ones.
func (d reviewedItem) newSubmission(ctx context.Context, w WorkItemWriter, r ApprovalRequest, steps []ApprovalStep) (ApprovalSubmission, error) {
	edge, err := w.TransitionBetween(ctx, r.WorkspaceID, r.From.ID, r.To.ID)
	if errors.Is(err, NotFound) {
		return ApprovalSubmission{}, UnavailableTransition
	}
	if err != nil {
		return ApprovalSubmission{}, err
	}
	made := ApprovalSubmission{State: SubmissionPending, SubmittedBy: NamedReference{ID: d.actor.UserID}}
	panel, err := readPanel(ctx, w, d.item, r.Requester.ID, d.actor.UserID)
	if err != nil {
		return ApprovalSubmission{}, err
	}
	policy := edge.approval()
	switch {
	case policy != nil && len(steps) > 0:
		return ApprovalSubmission{}, RefusedQuery{{Part: ApprovalStepsPart, Failure: StepsChosen}}
	case policy != nil:
		made.Steps = policy.Steps
		if slices.ContainsFunc(made.Steps, func(s ApprovalStep) bool { return len(panel.reviewers(s)) < s.Threshold }) {
			return ApprovalSubmission{}, ApprovalOutOfReach
		}
		if made.Policy, err = edge.approvalDigest(); err != nil {
			return ApprovalSubmission{}, err
		}
		if made.Material, err = d.item.materialDigests(policy.materialKeys()); err != nil {
			return ApprovalSubmission{}, err
		}
	default:
		if made.Steps = steps; len(steps) == 0 {
			made.Steps = r.Latest.Steps
		}
		if len(made.Steps) == 0 {
			return ApprovalSubmission{}, RefusedQuery{{Part: ApprovalStepsPart, Failure: StepsMissing}}
		}
		if refused := panel.problems(made.Steps); len(refused) > 0 {
			return ApprovalSubmission{}, refused
		}
	}
	open, err := w.PendingApproval(ctx, r.ItemID, r.From.ID, r.To.ID)
	if err != nil {
		return ApprovalSubmission{}, err
	}
	if open {
		return ApprovalSubmission{}, ApprovalOpen
	}
	if policy == nil {
		return made, nil
	}
	// With two approvals the second would outlast the transition that uses up the first.
	standing, _, err := approvalStanding(ctx, w, edge, d.item)
	if err == nil && standing == ApprovalMet {
		err = ApprovalAlreadyMet
	}
	return made, err
}

// submitted tells the history and the first reviewers about the latest submission of r, and returns r.
func (uc ApprovalUsecase) submitted(ctx context.Context, w WorkItemWriter, d reviewedItem, r ApprovalRequest) (ReachedApproval, error) {
	if err := uc.Items.recordItemActivity(ctx, w, ApprovalRequested, d.item, d.actor, nil); err != nil {
		return ReachedApproval{}, err
	}
	if err := uc.announce(ctx, w, ApprovalOpenedEvent, r.event()); err != nil {
		return ReachedApproval{}, err
	}
	return d.approvalView(ctx, w, r.ID)
}

// event returns what an outbox event tells about the open step of r.
func (r ApprovalRequest) event() ApprovalEvent {
	return ApprovalEvent{WorkspaceID: r.WorkspaceID, ItemID: r.ItemID, RequestID: r.ID, Submission: r.Latest.Number, Step: r.Latest.openStep()}
}

func (uc ApprovalUsecase) announce(ctx context.Context, w OutboxWriter, kind string, about ApprovalEvent) error {
	payload, err := json.Marshal(about)
	if err != nil {
		return err
	}
	return uc.Items.Outbox.RecordAll(ctx, w, []OutboxMessage{{Kind: kind, Payload: payload}})
}

// Resubmit starts another review for the request with id, after the submission with that number was
// rejected, withdrawn or invalidated. Without steps it asks for those of that submission again, unless the
// transition requires its own. It fails as Create
// does, and nobody decides who requested or submitted it.
func (uc ApprovalUsecase) Resubmit(ctx context.Context, actor Actor, workspaceID, itemID, id string, submission int, steps []ApprovalStep) (saved ReachedApproval, err error) {
	err = uc.change(ctx, actor, AuditApprovalResubmit, workspaceID, itemID, id, func(w WorkItemWriter, d reviewedItem) error {
		r, err := d.approvalRequest(ctx, w, id)
		if err != nil {
			return err
		}
		if err := d.require(ctx, w, d.requestsApprovals()); err != nil {
			return err
		}
		if r.Latest.Number != submission || !r.resubmittable() {
			return ApprovalChanged
		}
		if !r.Current {
			return StatusChanged
		}
		if r.Latest, err = d.newSubmission(ctx, w, r, steps); err != nil {
			return err
		}
		r.Latest.Number, r.Latest.SubmittedAt = submission+1, time.Now().UTC().Truncate(time.Microsecond)
		if err := w.InsertApprovalSubmission(ctx, r); err != nil {
			return err
		}
		saved, err = uc.submitted(ctx, w, d, r)
		return err
	})
	return saved, err
}

// Withdraw ends the pending submission with that number without a result. It needs RequestApproval, or
// to be who asked.
func (uc ApprovalUsecase) Withdraw(ctx context.Context, actor Actor, workspaceID, itemID, id string, submission int) (saved ReachedApproval, err error) {
	err = uc.change(ctx, actor, AuditApprovalWithdraw, workspaceID, itemID, id, func(w WorkItemWriter, d reviewedItem) error {
		r, err := d.approvalRequest(ctx, w, id)
		if err != nil {
			return err
		}
		if err := d.require(ctx, w, d.withdraws(r)); err != nil {
			return err
		}
		if r.Latest.Number != submission || r.Latest.State != SubmissionPending {
			return ApprovalChanged
		}
		r.Latest.close(SubmissionWithdrawn, time.Now().UTC())
		if err := w.CloseApprovals(ctx, r); err != nil {
			return err
		}
		if err := uc.Items.recordItemActivity(ctx, w, ApprovalWithdrawn, d.item, actor, nil); err != nil {
			return err
		}
		saved, err = d.approvalView(ctx, w, r.ID)
		return err
	})
	return saved, err
}

// NewDecision is what a reviewer decides about a submission.
type NewDecision struct {
	// Submission and Step are those that the reviewer saw.
	Submission, Step int
	Outcome          ApprovalOutcome
	// Reason is needed for a rejection, and refused for an approval.
	Reason string
}

// Decide records the decision of the actor in the open step of the request with id. The step is over with
// enough approvals, and then the next one opens or the submission is approved. One rejection ends the
// submission. It returns MisplacedReason, ApprovalDecided when the actor decided in the step before,
// Forbidden unless they are a reviewer of the step now, ApprovalStepNotOpen for a later step, and
// StatusChanged when the work item or its workflow left the transition.
func (uc ApprovalUsecase) Decide(ctx context.Context, actor Actor, workspaceID, itemID, id string, n NewDecision) (saved ReachedApproval, err error) {
	n.Reason = strings.TrimSpace(n.Reason)
	if (n.Outcome == Reject) != (n.Reason != "") {
		return ReachedApproval{}, MisplacedReason
	}
	err = uc.change(ctx, actor, AuditApprovalDecide, workspaceID, itemID, id, func(w WorkItemWriter, d reviewedItem) error {
		r, err := d.approvalRequest(ctx, w, id)
		if err != nil {
			return err
		}
		if err := d.requireDecision(ctx, w, r, n); err != nil {
			return err
		}
		r.Latest.decide(ApprovalDecision{Step: n.Step, Reviewer: NamedReference{ID: actor.UserID}, Outcome: n.Outcome, Reason: n.Reason, At: time.Now().UTC().Truncate(time.Microsecond)})
		if err := w.InsertApprovalDecision(ctx, r); err != nil {
			return err
		}
		if err := uc.decided(ctx, w, d, r, n.Step); err != nil {
			return err
		}
		saved, err = d.approvalView(ctx, w, r.ID)
		return err
	})
	return saved, err
}

// requireDecision returns nil when the actor can make the decision about r now.
func (d reviewedItem) requireDecision(ctx context.Context, w WorkItemWriter, r ApprovalRequest, n NewDecision) error {
	latest := r.Latest
	if n.Submission != latest.Number {
		return ApprovalChanged
	}
	if n.Step >= len(latest.Steps) {
		return UnknownApprovalStep
	}
	if latest.decidedBy(d.actor.UserID, n.Step) {
		return ApprovalDecided
	}
	if latest.State != SubmissionPending {
		return ApprovalChanged
	}
	reviews := !r.askedBy(d.actor.UserID) && latest.Steps[n.Step].admits(d.actor.UserID, d.rights)
	if err := d.require(ctx, w, reviews); err != nil {
		return err
	}
	switch open := latest.openStep(); {
	case n.Step > open:
		return ApprovalStepNotOpen
	case n.Step < open:
		return ApprovalChanged
	case !r.Current:
		return StatusChanged
	}
	return nil
}

// decided follows up the last decision of r, which was about the step: it closes the submission or opens
// the next step.
func (uc ApprovalUsecase) decided(ctx context.Context, w WorkItemWriter, d reviewedItem, r ApprovalRequest, step int) error {
	event, change := r.event(), ActivityKind("")
	switch r.Latest.State {
	case SubmissionPending:
		if event.Step == step {
			return nil
		}
		return uc.announce(ctx, w, ApprovalOpenedEvent, event)
	case SubmissionApproved:
		change = ApprovalGranted
	case SubmissionRejected:
		change = ApprovalRejected
	default:
		return errors.New("a decision left a submission " + string(r.Latest.State))
	}
	if err := w.CloseApprovals(ctx, r); err != nil {
		return err
	}
	if err := uc.Items.recordItemActivity(ctx, w, change, d.item, d.actor, nil); err != nil {
		return err
	}
	event.Step, event.ActorID, event.Change = step, d.actor.UserID, change
	event.RecipientIDs = canonicalIDs([]string{r.Requester.ID, r.Latest.SubmittedBy.ID})
	return uc.announce(ctx, w, ApprovalDecidedEvent, event)
}
