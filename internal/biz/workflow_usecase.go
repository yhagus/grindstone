package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// WorkflowUsecase shows the workflows of a workspace to those whom
// AccessState.readsWorkflows names, and lets those who hold ManageWorkflows there
// change them. To anyone who is not a member, its operations return NotFound, and
// to a member without the permission Forbidden.
type WorkflowUsecase struct {
	Repo WorkflowRepo
	// Outbox announces the work items that move to other statuses.
	Outbox *Outbox
	Audit  *Auditor
}

// Workflows returns limit of the workflows of the workspace after offset, by name,
// and how many there are.
func (uc WorkflowUsecase) Workflows(ctx context.Context, actor Actor, workspaceID string, offset, limit int) (page []Workflow, total int64, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r WorkflowSnapshot, state AccessState) error {
		page, total, err = r.Workflows(ctx, state.WorkspaceID, offset, limit)
		for i, wf := range page {
			page[i] = state.readWorkflow(actor.UserID, state.WorkspaceID, wf)
		}
		return err
	})
	if err != nil {
		return nil, 0, err
	}
	return page, total, nil
}

// Workflow returns the workflow with id.
func (uc WorkflowUsecase) Workflow(ctx context.Context, actor Actor, workspaceID, id string) (found Workflow, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r WorkflowSnapshot, state AccessState) error {
		wf, err := r.Workflow(ctx, state.WorkspaceID, id)
		found = state.readWorkflow(actor.UserID, state.WorkspaceID, wf)
		return err
	})
	if err != nil {
		return Workflow{}, err
	}
	return found, nil
}

// read runs find on one snapshot, if the actor may see the workflows. state is what
// they hold in the workspace.
func (uc WorkflowUsecase) read(ctx context.Context, actor Actor, workspaceID string, find func(r WorkflowSnapshot, state AccessState) error) error {
	return uc.Repo.WithWorkflowSnapshot(ctx, func(r WorkflowSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		state, err := r.ActorWorkspaceAccess(ctx, actor, workspace.ID)
		if err != nil {
			return err
		}
		if !state.readsWorkflows(actor.UserID) {
			return Forbidden
		}
		return find(r, state)
	})
}

// Create adds wf with its statuses, which have a name, a color and a category. It
// returns WorkflowNameTaken, StatusNameTaken when two statuses share a name, and a
// RefusedEntry with UnknownStatusCategory for the first status whose category the
// workspace does not have.
func (uc WorkflowUsecase) Create(ctx context.Context, actor Actor, workspaceID string, wf Workflow) (_ Workflow, err error) {
	event := AuditEvent{Action: AuditWorkflowCreate, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"name": wf.Name, "statuses": len(wf.Statuses)}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	id, err := uuid.NewV7()
	if err != nil {
		return Workflow{}, err
	}
	wf.ID, wf.CreatedBy, wf.ChildrenPolicy = id.String(), actor.UserID, WarnUnfinished
	wf.Statuses = slices.Clone(wf.Statuses)
	for i, s := range wf.Statuses {
		if wf.Statuses[i], err = newWorkflowStatus(s); err != nil {
			return Workflow{}, err
		}
	}
	var saved Workflow
	err = uc.manage(ctx, actor, workspaceID, func(w WorkflowWriter, workspaceID string) error {
		wf.WorkspaceID = workspaceID
		categories, err := w.StatusCategories(ctx, workspaceID)
		if err != nil {
			return err
		}
		for i, s := range wf.Statuses {
			id := strings.ToLower(s.CategoryID)
			if !slices.ContainsFunc(categories, func(c StatusCategory) bool { return c.ID == id }) {
				return RefusedEntry{StatusEntry, i, UnknownStatusCategory}
			}
		}
		if err := w.InsertWorkflow(ctx, wf); err != nil {
			return err
		}
		saved, err = w.Workflow(ctx, workspaceID, wf.ID)
		return err
	})
	if err != nil {
		return Workflow{}, err
	}
	event.Details["workflow_id"] = saved.ID
	return saved, nil
}

// WorkflowPatch holds the changes of a workflow. Nil leaves a field as it is.
type WorkflowPatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From              time.Time
	Name, Description *string
	ChildrenPolicy    *ChildrenPolicy
}

// Update applies patch to the workflow with id. It returns WorkflowChanged when the
// workflow is no longer as the patch started from, and WorkflowNameTaken.
func (uc WorkflowUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch WorkflowPatch) (Workflow, error) {
	details := map[string]any{}
	if patch.Name != nil {
		details["name"] = *patch.Name
	}
	if patch.Description != nil {
		details["description_changed"] = true
	}
	if patch.ChildrenPolicy != nil {
		details["children_policy"] = *patch.ChildrenPolicy
	}
	return uc.change(ctx, actor, workspaceID, id, workflowChange{
		from: &patch.From, action: AuditWorkflowUpdate, details: details,
		apply: func(_ WorkflowWriter, wf *Workflow) error {
			replace(&wf.Name, patch.Name)
			replace(&wf.Description, patch.Description)
			replace(&wf.ChildrenPolicy, patch.ChildrenPolicy)
			return nil
		},
	})
}

// AddStatus adds s to the workflow with id as its last status. from is the UpdatedAt
// of the state that the change started from. AddStatus returns WorkflowChanged as
// Update does, UnknownStatusCategory, StatusNameTaken and WorkflowStatusLimit.
func (uc WorkflowUsecase) AddStatus(ctx context.Context, actor Actor, workspaceID, id string, from time.Time, s WorkflowStatus) (Workflow, error) {
	details := map[string]any{"name": s.Name, "color": s.Color, "category_id": strings.ToLower(s.CategoryID)}
	return uc.change(ctx, actor, workspaceID, id, workflowChange{
		from: &from, action: AuditWorkflowStatusCreate, details: details,
		apply: func(w WorkflowWriter, wf *Workflow) error {
			if len(wf.Statuses) >= maxWorkflowStatuses {
				return WorkflowStatusLimit
			}
			if err := requireCategory(ctx, w, wf.WorkspaceID, s.CategoryID); err != nil {
				return err
			}
			added, err := newWorkflowStatus(s)
			if err != nil {
				return err
			}
			details["status_id"] = added.ID
			wf.Statuses = append(wf.Statuses, added)
			return nil
		},
	})
}

// StatusPatch holds the changes of a status. Nil leaves a field as it is.
type StatusPatch struct {
	// From is the UpdatedAt of the workflow that the changes started from.
	From                    time.Time
	Name, Color, CategoryID *string
}

// UpdateStatus applies patch to the status with statusID of the workflow with id. It
// returns NotFound for a status of another workflow, and otherwise fails as
// AddStatus does.
func (uc WorkflowUsecase) UpdateStatus(ctx context.Context, actor Actor, workspaceID, id, statusID string, patch StatusPatch) (Workflow, error) {
	statusID, patch.CategoryID = strings.ToLower(statusID), lowered(patch.CategoryID)
	details := map[string]any{"status_id": statusID}
	for key, value := range map[string]*string{"name": patch.Name, "color": patch.Color, "category_id": patch.CategoryID} {
		if value != nil {
			details[key] = *value
		}
	}
	return uc.change(ctx, actor, workspaceID, id, workflowChange{
		from: &patch.From, action: AuditWorkflowStatusUpdate, details: details,
		apply: func(w WorkflowWriter, wf *Workflow) error {
			i := wf.statusIndex(statusID)
			if i < 0 {
				return NotFound
			}
			if patch.CategoryID != nil {
				if err := requireCategory(ctx, w, wf.WorkspaceID, *patch.CategoryID); err != nil {
					return err
				}
			}
			replace(&wf.Statuses[i].Name, patch.Name)
			replace(&wf.Statuses[i].Color, patch.Color)
			replace(&wf.Statuses[i].CategoryID, patch.CategoryID)
			return nil
		},
	})
}

// ArrangeStatuses gives the statuses of the workflow with id the order of ids. from
// is as for AddStatus. ArrangeStatuses returns WorkflowChanged as Update does, and
// IncompleteStatusOrder unless ids name every status of the workflow once.
func (uc WorkflowUsecase) ArrangeStatuses(ctx context.Context, actor Actor, workspaceID, id string, from time.Time, ids []string) (Workflow, error) {
	ids = loweredIDs(ids)
	return uc.change(ctx, actor, workspaceID, id, workflowChange{
		from: &from, action: AuditWorkflowStatusReorder, details: map[string]any{"status_ids": ids},
		apply: func(_ WorkflowWriter, wf *Workflow) error {
			current := make([]string, len(wf.Statuses))
			for i, s := range wf.Statuses {
				current[i] = s.ID
			}
			if !nameEachOnce(ids, current) {
				return IncompleteStatusOrder
			}
			arranged := make([]WorkflowStatus, len(ids))
			for i, statusID := range ids {
				arranged[i], _ = wf.status(statusID)
			}
			wf.Statuses = arranged
			return nil
		},
	})
}

// AddTransition draws an edge between two different statuses of the workflow with id.
// No role grants it yet, whoever asks. from is as for AddStatus. AddTransition returns
// WorkflowChanged as Update does, UnknownFromStatus and UnknownToStatus for a status
// of another workflow, TransitionToItself, TransitionExists and
// WorkflowTransitionLimit.
func (uc WorkflowUsecase) AddTransition(ctx context.Context, actor Actor, workspaceID, id string, from time.Time, fromStatusID, toStatusID string) (Workflow, error) {
	fromStatusID, toStatusID = strings.ToLower(fromStatusID), strings.ToLower(toStatusID)
	details := map[string]any{"from_status_id": fromStatusID, "to_status_id": toStatusID}
	return uc.change(ctx, actor, workspaceID, id, workflowChange{
		from: &from, action: AuditWorkflowTransitionCreate, details: details,
		apply: func(w WorkflowWriter, wf *Workflow) error {
			if err := wf.requireEnds(fromStatusID, toStatusID); err != nil {
				return err
			}
			if _, exists := wf.transition(fromStatusID, toStatusID); exists {
				return TransitionExists
			}
			if len(wf.Transitions) >= maxWorkflowTransitions {
				return WorkflowTransitionLimit
			}
			added, err := newTransition(fromStatusID, toStatusID)
			if err != nil {
				return err
			}
			details["transition_id"] = added.ID
			return w.InsertTransition(ctx, *wf, added)
		},
	})
}

// SetRequirements makes requirements the only ones of the edge with transitionID. from
// is as for AddStatus. SetRequirements returns WorkflowChanged as Update does, NotFound
// for an edge of another workflow, and a RefusedEntry for the first one whose key
// or name does not fit its kind, or whose custom field or kind of relationship the
// workspace does not have. A custom field gives its requirement the name. An entry for an approval is also
// refused for what ApprovalPolicy.defined says. With another approval than before, all pending requests
// and approvals for the edge end.
func (uc WorkflowUsecase) SetRequirements(ctx context.Context, actor Actor, workspaceID, id, transitionID string, from time.Time, requirements []Requirement) (Workflow, error) {
	transitionID = strings.ToLower(transitionID)
	named := make([]string, len(requirements))
	for i, r := range requirements {
		// Before the audit event, which would keep a key of any length. A Protobuf rule
		// could not name the requirement: it reports the list as a whole.
		if err := r.validate(); err != nil {
			return Workflow{}, RefusedEntry{RequirementEntry, i, err}
		}
		named[i] = r.String()
	}
	details := map[string]any{"transition_id": transitionID, "requirements": named}
	asked := Transition{Requirements: requirements}.approval()
	if asked != nil {
		details["approval"] = asked.details()
	}
	return uc.change(ctx, actor, workspaceID, id, workflowChange{
		from: &from, action: AuditWorkflowTransitionRequire, details: details,
		apply: func(w WorkflowWriter, wf *Workflow) error {
			edge, found := wf.transitionByID(transitionID)
			if !found {
				return NotFound
			}
			fields, err := w.CustomFields(ctx, wf.WorkspaceID)
			if err != nil {
				return err
			}
			kinds, err := w.RelationshipKinds(ctx, wf.WorkspaceID)
			if err != nil {
				return err
			}
			before := edge.Requirements
			edge.Requirements = make([]Requirement, len(requirements))
			for i, r := range requirements {
				if r, err = r.defined(fields, kinds, before); err != nil {
					return RefusedEntry{RequirementEntry, i, err}
				}
				if r.Approval != nil {
					if r.Approval, err = r.Approval.defined(ctx, w, wf.WorkspaceID, fields); err != nil {
						return RefusedEntry{RequirementEntry, i, err}
					}
				}
				if edge.Requirements[i], err = newRequirement(r); err != nil {
					return err
				}
			}
			if err := w.SetRequirements(ctx, wf.WorkspaceID, edge); err != nil {
				return err
			}
			policy, err := edge.approvalDigest()
			if err != nil {
				return err
			}
			return dropApprovals(ctx, w, uc.Outbox, wf.WorkspaceID, actor, StandingQuery{Transitions: []Transition{edge}}, PolicyChange, &policy)
		},
	})
}

// dropTransitions ends the approvals for transitions that are about to go.
func (uc WorkflowUsecase) dropTransitions(ctx context.Context, w WorkflowWriter, actor Actor, workspaceID string, gone []Transition) error {
	if len(gone) == 0 {
		return nil
	}
	return dropApprovals(ctx, w, uc.Outbox, workspaceID, actor, StandingQuery{Transitions: gone}, TransitionGone, nil)
}

// DeleteTransition removes the edge with transitionID, its grants in every role and its approvals.
// Taking away needs no right over the roles. It returns NotFound for an edge of
// another workflow.
func (uc WorkflowUsecase) DeleteTransition(ctx context.Context, actor Actor, workspaceID, id, transitionID string) error {
	transitionID = strings.ToLower(transitionID)
	details := map[string]any{"transition_id": transitionID}
	_, err := uc.change(ctx, actor, workspaceID, id, workflowChange{
		action: AuditWorkflowTransitionDelete, details: details,
		apply: func(w WorkflowWriter, wf *Workflow) error {
			edge, found := wf.transitionByID(transitionID)
			if !found {
				return NotFound
			}
			details["from_status_id"], details["to_status_id"] = edge.FromStatusID, edge.ToStatusID
			revoked, err := w.RevokeTransitions(ctx, wf.WorkspaceID, []Transition{edge})
			if err != nil {
				return err
			}
			details["grants"] = roleGrantDetails(revoked)
			if err := uc.dropTransitions(ctx, w, actor, wf.WorkspaceID, []Transition{edge}); err != nil {
				return err
			}
			return w.DeleteTransition(ctx, wf.WorkspaceID, edge.ID)
		},
	})
	return err
}

// PreviewRetirement returns what retiring the statuses with statusIDs would touch, and
// changes nothing. It returns UnknownStatus when the workflow does not have one of them.
func (uc WorkflowUsecase) PreviewRetirement(ctx context.Context, actor Actor, workspaceID, id string, statusIDs []string) (impact WorkflowImpact, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r WorkflowSnapshot, state AccessState) error {
		if !state.Decide(actor.UserID, state.WorkspaceID).Allows(ManageWorkflows) {
			return Forbidden
		}
		wf, err := r.Workflow(ctx, state.WorkspaceID, id)
		if err != nil {
			return err
		}
		places, err := r.WorkflowPlaces(ctx, state.WorkspaceID, "")
		if err != nil {
			return err
		}
		affected, found := places.retire(wf, loweredIDs(statusIDs))
		if !found {
			return UnknownStatus
		}
		impact, err = affected.preview(ctx, r, actor)
		return err
	})
	if err != nil {
		return WorkflowImpact{}, err
	}
	return impact, nil
}

// Retire removes the statuses that retired names, each once, all of them or none. Work
// items in one of them move to its replacement, also those in the Trash. The transitions
// of a retired status end with their grants, and the replacement receives neither. A
// workflow can lose all of its statuses.
//
// from is as for AddStatus, and revision that of the impact that the actor saw. Retire
// returns WorkflowChanged as Update does, InvalidRetirement for a status or replacement
// that the workflow does not have or that is retired itself, ImpactChanged,
// StatusReplacementRequired for a status with work items and no replacement, and
// StatusEffectMismatch as AccessState.mayReplaceStatus decides.
func (uc WorkflowUsecase) Retire(ctx context.Context, actor Actor, workspaceID, id string, from time.Time, revision string, retired []StatusReplacement) (Workflow, error) {
	move := statusMove{replacements: loweredReplacements(retired), refused: InvalidRetirement, revision: &revision}
	statusIDs := make([]string, len(retired))
	for i, r := range move.replacements {
		statusIDs[i] = r.StatusID
	}
	details := map[string]any{"statuses": move.details(nil, nil)}
	return uc.change(ctx, actor, workspaceID, id, workflowChange{
		from: &from, action: AuditWorkflowStatusRetire, details: details, movesItems: true,
		apply: func(w WorkflowWriter, wf *Workflow) error {
			places, err := w.WorkflowPlaces(ctx, wf.WorkspaceID, "")
			if err != nil {
				return err
			}
			affected, found := places.retire(*wf, statusIDs)
			if !found {
				return InvalidRetirement
			}
			err = affected.carryOut(ctx, w, uc.Outbox, actor, move, func(named []map[string]any) { details["statuses"] = named })
			if err != nil {
				return err
			}
			revoked, err := w.RevokeTransitions(ctx, wf.WorkspaceID, affected.workflow.Transitions)
			if err != nil {
				return err
			}
			details["grants"] = roleGrantDetails(revoked)
			if err := uc.dropTransitions(ctx, w, actor, wf.WorkspaceID, affected.workflow.Transitions); err != nil {
				return err
			}
			wf.Statuses = affected.statuses
			return w.DeleteStatuses(ctx, wf.WorkspaceID, statusIDs)
		},
	})
}

// Delete removes the workflow with id, its statuses and its transitions with their
// grants. It returns WorkflowInUse while a project or list names it, also one in the
// Trash, because that can return.
func (uc WorkflowUsecase) Delete(ctx context.Context, actor Actor, workspaceID, id string) (err error) {
	id = strings.ToLower(id)
	event := AuditEvent{Action: AuditWorkflowDelete, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"workflow_id": id}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.manage(ctx, actor, workspaceID, func(w WorkflowWriter, workspaceID string) error {
		wf, err := w.Workflow(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		event.Details["name"] = wf.Name
		used, err := w.WorkflowInUse(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		if used {
			return WorkflowInUse
		}
		revoked, err := w.RevokeTransitions(ctx, workspaceID, wf.Transitions)
		if err != nil {
			return err
		}
		event.Details["grants"] = roleGrantDetails(revoked)
		if err := uc.dropTransitions(ctx, w, actor, workspaceID, wf.Transitions); err != nil {
			return err
		}
		return w.DeleteWorkflow(ctx, workspaceID, id)
	})
}

// workflowChange is a change of one workflow or of what it contains.
type workflowChange struct {
	// from is the UpdatedAt of the state that the change started from, nil when the
	// request does not name one.
	from   *time.Time
	action AuditAction
	// details go to the audit trail, with the ID of the workflow.
	details map[string]any
	// movesItems is true for a change that also touches work items.
	movesItems bool
	// apply changes the workflow, which change stores then. It runs after the state
	// was compared with from.
	apply func(WorkflowWriter, *Workflow) error
}

// change makes c on the workflow with id, records it and returns the result.
func (uc WorkflowUsecase) change(ctx context.Context, actor Actor, workspaceID, id string, c workflowChange) (_ Workflow, err error) {
	id = strings.ToLower(id)
	c.details["workflow_id"] = id
	event := AuditEvent{Action: c.action, TargetType: TargetWorkspace, TargetID: workspaceID, Details: c.details}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved Workflow
	around := ""
	if c.movesItems {
		around = id
	}
	err = uc.manageAround(ctx, actor, workspaceID, around, func(w WorkflowWriter, workspaceID string) error {
		wf, err := w.Workflow(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		if c.from != nil && !sameRevision(*c.from, wf.UpdatedAt) {
			return WorkflowChanged
		}
		if err := c.apply(w, &wf); err != nil {
			return err
		}
		if err := w.UpdateWorkflow(ctx, wf); err != nil {
			return err
		}
		saved, err = w.Workflow(ctx, workspaceID, id)
		return err
	})
	if err != nil {
		return Workflow{}, err
	}
	return saved, nil
}

// manage runs change with the workspace locked, if the actor may manage workflows.
func (uc WorkflowUsecase) manage(ctx context.Context, actor Actor, workspaceID string, change func(w WorkflowWriter, workspaceID string) error) error {
	return uc.manageAround(ctx, actor, workspaceID, "", change)
}

// manageAround is manage for a change that also touches the work items with the workflow
// that id names. An empty id stands for none.
func (uc WorkflowUsecase) manageAround(ctx context.Context, actor Actor, workspaceID, id string, change func(w WorkflowWriter, workspaceID string) error) error {
	return uc.Repo.WithWorkflowTransaction(ctx, func(w WorkflowWriter) error {
		var people []string
		if id != "" {
			var err error
			if people, err = w.PeopleAround(ctx, workspaceID, id); err != nil {
				return err
			}
		}
		workspace, err := lockWorkspaceFor(ctx, w, actor, workspaceID, ManageWorkflows, people...)
		if err != nil {
			return err
		}
		return change(w, workspace.ID)
	})
}

// requireCategory returns UnknownStatusCategory unless the workspace has the category
// with id.
func requireCategory(ctx context.Context, w WorkflowWriter, workspaceID, id string) error {
	_, err := w.StatusCategory(ctx, workspaceID, id)
	if errors.Is(err, NotFound) {
		return UnknownStatusCategory
	}
	return err
}
