package biz

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
)

// TransitionOutcome says how a transition is decided.
type TransitionOutcome string

const (
	TransitionAllowed TransitionOutcome = "allowed"
	// NeedsConfirmation lets the transition proceed once somebody accepts the
	// unfinished sub-items.
	NeedsConfirmation TransitionOutcome = "confirmation_required"
	TransitionRefused TransitionOutcome = "refused"
)

// TransitionCheck is the decision about one transition of a work item with all of its
// reasons, also those that no longer matter because another one refuses it.
type TransitionCheck struct {
	Outcome TransitionOutcome
	// HasTransition tells that the workflow has the edge, and Granted that the user
	// holds a grant for it.
	HasTransition, Granted bool
	Requirements           []CheckedRequirement
	// Approval is how far the work item meets the RequiredApproval among Requirements, and empty without one.
	Approval ApprovalStanding
	// Policy is empty unless it counts: when the item enters a completed status from
	// another one.
	Policy ChildrenPolicy
	// Unfinished are the sub-items that the policy or a requirement asks to finish.
	Unfinished []SubItem
}

// CheckedRequirement is a requirement with whether the work item meets it.
type CheckedRequirement struct {
	Requirement
	Met bool
}

// decideTransition judges the change of item from one status of w to another by a user
// with these rights on it. confirmed tells that they accept unfinished sub-items. Every
// check and every change of a status is decided here.
func (w Workflow) decideTransition(rights Decision, fromStatusID, toStatusID string, item TransitionItem, confirmed bool) TransitionCheck {
	edge, found := w.transition(fromStatusID, toStatusID)
	check := TransitionCheck{HasTransition: found,
		Granted: rights.Permits(Action{Permission: TransitionWorkItem, Target: transitionTarget(fromStatusID, toStatusID)})}
	refused := !check.HasTransition || !check.Granted
	unfinished := item.unfinished()
	for _, r := range edge.Requirements {
		met := item.meets(r)
		refused = refused || !met
		check.Requirements = append(check.Requirements, CheckedRequirement{r, met})
		switch r.Kind {
		case ChildrenFinished:
			check.Unfinished = unfinished
		case RequiredApproval:
			check.Approval = cmp.Or(item.Approval, ApprovalMissing)
		}
	}
	from, _ := w.status(fromStatusID)
	to, _ := w.status(toStatusID)
	unconfirmed := false
	if to.Effect == EffectCompleted && from.Effect != EffectCompleted {
		check.Policy, check.Unfinished = w.ChildrenPolicy, unfinished
		refused = refused || len(unfinished) > 0 && w.ChildrenPolicy == BlockUnfinished
		unconfirmed = len(unfinished) > 0 && w.ChildrenPolicy == WarnUnfinished && !confirmed
	}
	switch {
	case refused:
		check.Outcome = TransitionRefused
	case unconfirmed:
		check.Outcome = NeedsConfirmation
	default:
		check.Outcome = TransitionAllowed
	}
	return check
}

// unmet returns what a work item still needs, including the finished sub-items that a
// blocking policy asks for without a requirement. That entry has no ID.
func (c TransitionCheck) unmet() []Requirement {
	var unmet []Requirement
	asksForChildren := false
	for _, r := range c.Requirements {
		if !r.Met {
			unmet = append(unmet, r.Requirement)
			asksForChildren = asksForChildren || r.Kind == ChildrenFinished
		}
	}
	if c.Policy == BlockUnfinished && len(c.Unfinished) > 0 && !asksForChildren {
		unmet = append(unmet, Requirement{Kind: ChildrenFinished})
	}
	return unmet
}

// ProposedTransition is a transition to judge for a work item that nobody stored.
type ProposedTransition struct {
	WorkflowID, FromStatusID, ToStatusID string
	// ItemID names a stored work item whose approval counts, as it is now. Without one there is none.
	ItemID string
	// ListID names a list with the workflow, in which the item is imagined. Without
	// one the item is directly in the workspace.
	ListID string
	// Item needs no Effect in its SubItems. Their statuses are of the workflow.
	Item TransitionItem
	// CreatedByActor and AssignedToActor tell which conditions of grants hold.
	CreatedByActor, AssignedToActor bool
	Confirmed                       bool
}

// CheckTransition judges p for the actor and stores nothing. A requirement about a field
// that the actor may not view is hidden and not met. A later submission is
// decided again, by RequireTransition. Without a list the actor needs to see the
// workflows, as WorkflowUsecase describes, and otherwise only the list. The work item with ItemID they have to
// view, or it is NotFound. CheckTransition returns OtherWorkflow unless the list has the workflow, UnknownFromStatus,
// UnknownToStatus, TransitionToItself, UnknownRelationshipKey, and a RefusedEntry for the
// first sub-item in a status that the workflow does not have.
func (uc TreeUsecase) CheckTransition(ctx context.Context, actor Actor, workspaceID string, p ProposedTransition) (check TransitionCheck, err error) {
	p.WorkflowID, p.ListID = strings.ToLower(p.WorkflowID), strings.ToLower(p.ListID)
	p.FromStatusID, p.ToStatusID = strings.ToLower(p.FromStatusID), strings.ToLower(p.ToStatusID)
	err = uc.Repo.WithTreeSnapshot(ctx, func(r TreeSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		access, scopeID, err := uc.proposedPlace(ctx, r, actor, workspace.ID, p)
		if err != nil {
			return err
		}
		wf, err := r.Workflow(ctx, workspace.ID, p.WorkflowID)
		if err != nil {
			return err
		}
		if err := wf.requireEnds(p.FromStatusID, p.ToStatusID); err != nil {
			return err
		}
		if p.Item.Approval, err = proposedApproval(ctx, r, actor, wf, p); err != nil {
			return err
		}
		kinds, err := r.RelationshipKinds(ctx, workspace.ID)
		if err != nil {
			return err
		}
		known := relationshipKeys(kinds)
		if slices.ContainsFunc(p.Item.Relationships, func(key string) bool { return !slices.Contains(known, key) }) {
			return UnknownRelationshipKey
		}
		for i, child := range p.Item.SubItems {
			status, found := wf.status(strings.ToLower(child.StatusID))
			if !found {
				return RefusedEntry{SubItemEntry, i, UnknownSubItemStatus}
			}
			p.Item.SubItems[i].Effect = status.Effect
		}
		on := Resource{Kind: WorkItemResource, ScopeID: scopeID}
		if p.CreatedByActor {
			on.CreatorID = actor.UserID
		}
		if p.AssignedToActor {
			on.AssigneeIDs = []string{actor.UserID}
		}
		// What the actor may not view stays unmet whatever they send, or the answer would
		// confirm a guessed key.
		wf = access.readWorkflowOn(actor.UserID, on, wf)
		check = wf.decideTransition(access.DecideOn(actor.UserID, on), p.FromStatusID, p.ToStatusID, p.Item, p.Confirmed)
		return nil
	})
	if err != nil {
		return TransitionCheck{}, err
	}
	return check, nil
}

// proposedApproval returns the standing of the approval of the work item that p names, for an actor who may
// view it.
func proposedApproval(ctx context.Context, r TreeSnapshot, actor Actor, wf Workflow, p ProposedTransition) (ApprovalStanding, error) {
	if p.ItemID == "" {
		return ApprovalMissing, nil
	}
	i, err := r.WorkItem(ctx, wf.WorkspaceID, strings.ToLower(p.ItemID))
	if err != nil {
		return "", err
	}
	if _, err := reachWorkItem(ctx, r, actor, i); err != nil {
		return "", err
	}
	edge, _ := wf.transition(p.FromStatusID, p.ToStatusID)
	if edge.approval() == nil {
		return ApprovalMissing, nil
	}
	standing, _, err := approvalStanding(ctx, r, edge, i)
	return standing, err
}

// proposedPlace returns the scope that p imagines the work item in, and what the actor
// holds there. It fails as CheckTransition does for the list and its workflow.
func (uc TreeUsecase) proposedPlace(ctx context.Context, r TreeSnapshot, actor Actor, workspaceID string, p ProposedTransition) (AccessState, string, error) {
	if p.ListID == "" {
		access, err := r.ActorWorkspaceAccess(ctx, actor, workspaceID)
		if err != nil {
			return AccessState{}, "", err
		}
		if !access.readsWorkflows(actor.UserID) {
			return AccessState{}, "", Forbidden
		}
		return access, workspaceID, nil
	}
	tree, project, list, err := uc.node(ctx, r, actor, workspaceID, ListNode, p.ListID)
	if err != nil {
		return AccessState{}, "", err
	}
	if id, _ := project.effectiveWorkflowID(list); id != p.WorkflowID {
		return AccessState{}, "", OtherWorkflow
	}
	return tree.access, list.ScopeID(), nil
}

// transitionReader reads what decides about a transition in a list.
type transitionReader interface {
	ProjectReader
	workflowReader
	nodeReader
	itemReferenceReader
	approvalReader
}

// SubmittedTransition is a change of the status of a stored work item. Everything but
// ExpectedStatusID, ToStatusID and Confirmed is the state inside the transaction of the
// change, not what the client sent.
type SubmittedTransition struct {
	// Resource is the work item, and ListID the list that it is in.
	Resource Resource
	// After is the work item with the other changes of the same request, with its custom fields. The approval
	// has to be about exactly that.
	After    WorkItem
	ListID   string
	StatusID string
	// ExpectedStatusID is the status that the actor saw.
	ExpectedStatusID, ToStatusID string
	Item                         TransitionItem
	// Along are the IDs of work items that get ToStatusID in the same transaction. Those among
	// the sub-items count as if they had it already, which the answer can tell the actor.
	Along     []string
	Confirmed bool
}

// PermittedTransition is a transition that somebody may make now.
type PermittedTransition struct {
	To WorkflowStatus
	// Approval is the request whose approval the transition uses up, and nil when it requires none.
	Approval *ApprovalRequest
}

// RequireTransition returns the transition when the actor may make the change now, whatever
// a check said before. Call it after LockForChange and inside the transaction of the
// change, so that neither the workflow nor a right changes meanwhile. It returns
//   - NotFound for a work item that the actor may neither view nor move,
//   - StatusChanged when the item left ExpectedStatusID,
//   - Forbidden without the edge in the effective workflow or without its grant,
//   - ProjectArchived,
//   - UnmetRequirements, also for an approval that the change itself would make invalid, and
//   - UnconfirmedSubItems.
func RequireTransition(ctx context.Context, r transitionReader, actor Actor, workspaceID string, t SubmittedTransition) (PermittedTransition, error) {
	t.ExpectedStatusID, t.ToStatusID = strings.ToLower(t.ExpectedStatusID), strings.ToLower(t.ToStatusID)
	state, err := r.ActorAccess(ctx, actor, workspaceID, t.Resource.ScopeID)
	if err != nil {
		return PermittedTransition{}, err
	}
	rights := state.DecideOn(actor.UserID, t.Resource)
	move := Action{Permission: TransitionWorkItem, Target: transitionTarget(t.ExpectedStatusID, t.ToStatusID)}
	if !rights.Allows(ViewWorkItem) && !rights.Permits(move) {
		return PermittedTransition{}, NotFound
	}
	if t.StatusID != t.ExpectedStatusID {
		return PermittedTransition{}, StatusChanged
	}
	list, err := r.Node(ctx, workspaceID, ListNode, t.ListID)
	if err != nil {
		return PermittedTransition{}, err
	}
	project, err := r.Project(ctx, workspaceID, list.ProjectID)
	if err != nil {
		return PermittedTransition{}, err
	}
	workflowID, source := project.effectiveWorkflowID(list)
	if source == NoWorkflow {
		return PermittedTransition{}, Forbidden
	}
	wf, err := r.Workflow(ctx, workspaceID, workflowID)
	if err != nil {
		return PermittedTransition{}, err
	}
	to, _ := wf.status(t.ToStatusID)
	t.Item.SubItems = slices.Clone(t.Item.SubItems)
	for n, s := range t.Item.SubItems {
		if slices.Contains(t.Along, s.ID) {
			t.Item.SubItems[n].Effect = to.Effect
		}
	}
	var approval *ApprovalRequest
	if edge, _ := wf.transition(t.StatusID, t.ToStatusID); edge.approval() != nil {
		if t.Item.Approval, approval, err = approvalStanding(ctx, r, edge, t.After); err != nil {
			return PermittedTransition{}, err
		}
	}
	check := wf.decideTransition(rights, t.StatusID, t.ToStatusID, t.Item, t.Confirmed)
	if !check.HasTransition || !check.Granted {
		return PermittedTransition{}, Forbidden
	}
	if err := project.requireActive(); err != nil {
		return PermittedTransition{}, err
	}
	switch check.Outcome {
	case TransitionAllowed:
		return PermittedTransition{To: to, Approval: approval}, nil
	case NeedsConfirmation:
		unfinished, err := readUnfinished(ctx, r, actor, workspaceID, rights, check.Unfinished)
		if err != nil {
			return PermittedTransition{}, err
		}
		return PermittedTransition{}, UnconfirmedSubItems{unfinished}
	case TransitionRefused:
		unmet := check.unmet()
		refusal := UnmetRequirements{Requirements: state.readRequirements(actor.UserID, t.Resource, unmet)}
		if rights.Allows(ViewWorkItem) {
			// Without a view a review is as unknown as everything else about the work item.
			refusal.Approval = check.Approval
		}
		if slices.ContainsFunc(unmet, func(r Requirement) bool { return r.Kind == ChildrenFinished }) {
			if refusal.Unfinished, err = readUnfinished(ctx, r, actor, workspaceID, rights, check.Unfinished); err != nil {
				return PermittedTransition{}, err
			}
		}
		return PermittedTransition{}, refusal
	default:
		return PermittedTransition{}, errors.New("undecided transition")
	}
}

// KnownItems are work items about which a refusal tells, as one user may know them.
type KnownItems struct {
	// Visible are the first maxNamedItems that the user may view, in the order of their
	// creation.
	Visible []ItemReference
	// Total is how many they may view, and Hidden how many more there are.
	Total, Hidden int
}

// maxNamedItems is how many work items a refusal names.
const maxNamedItems = 50

// readUnfinished returns the sub-items as the actor, who has rights on their parent, may
// know them. Without a view of the parent they learn only how many there are.
func readUnfinished(ctx context.Context, r itemReferenceReader, actor Actor, workspaceID string, rights Decision, subItems []SubItem) (KnownItems, error) {
	if !rights.Allows(ViewWorkItem) {
		return KnownItems{Hidden: len(subItems)}, nil
	}
	ids := make([]string, len(subItems))
	for i, s := range subItems {
		ids[i] = s.ID
	}
	visible, err := r.ItemReferences(ctx, actor, workspaceID, ids)
	return KnownItems{Visible: visible[:min(len(visible), maxNamedItems)], Total: len(visible), Hidden: len(ids) - len(visible)}, err
}
