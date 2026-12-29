package biz

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
)

// maxWorkflowStatuses is how many statuses a workflow can have. The requests that
// create and order them have room for no more.
const maxWorkflowStatuses = 100

// Workflow is a process that projects and lists of a workspace can use.
type Workflow struct {
	ID, WorkspaceID, Name, Description string
	ChildrenPolicy                     ChildrenPolicy
	// CreatedBy is empty once the user is deleted.
	CreatedBy string
	// Statuses are in their order.
	Statuses []WorkflowStatus
	// Transitions are from the oldest to the newest.
	Transitions []Transition
	CreatedAt   time.Time
	// UpdatedAt is later after every change of the workflow, its statuses, transitions
	// and requirements included, but not of the grants, which belong to the roles.
	UpdatedAt time.Time
}

// WorkflowStatus is a stage of the work in a workflow. Its ID stays when its name,
// color, category or place changes, so whatever refers to the status keeps it.
type WorkflowStatus struct {
	ID, Name, Color, CategoryID string
	// Effect is that of the category. Storing a workflow ignores it.
	Effect CategoryEffect
}

// statusIndex returns the place of the status with id, or -1.
func (w Workflow) statusIndex(id string) int {
	return slices.IndexFunc(w.Statuses, func(s WorkflowStatus) bool { return s.ID == id })
}

// status returns the status with id.
func (w Workflow) status(id string) (_ WorkflowStatus, found bool) {
	i := w.statusIndex(id)
	if i < 0 {
		return WorkflowStatus{}, false
	}
	return w.Statuses[i], true
}

// requireEnds returns nil for two different statuses of w. Otherwise it returns
// UnknownFromStatus and UnknownToStatus, joined when both hold, or TransitionToItself.
func (w Workflow) requireEnds(fromStatusID, toStatusID string) error {
	var unknown error
	if _, found := w.status(fromStatusID); !found {
		unknown = UnknownFromStatus
	}
	if _, found := w.status(toStatusID); !found {
		unknown = errors.Join(unknown, UnknownToStatus)
	}
	if unknown == nil && fromStatusID == toStatusID {
		return TransitionToItself
	}
	return unknown
}

// transition returns the edge between the statuses in this direction.
func (w Workflow) transition(fromStatusID, toStatusID string) (_ Transition, found bool) {
	i := slices.IndexFunc(w.Transitions, func(t Transition) bool { return t.FromStatusID == fromStatusID && t.ToStatusID == toStatusID })
	if i < 0 {
		return Transition{}, false
	}
	return w.Transitions[i], true
}

// transitionByID returns the edge with id.
func (w Workflow) transitionByID(id string) (_ Transition, found bool) {
	i := slices.IndexFunc(w.Transitions, func(t Transition) bool { return t.ID == id })
	if i < 0 {
		return Transition{}, false
	}
	return w.Transitions[i], true
}

// newWorkflowStatus gives a status to store a new UUIDv7.
func newWorkflowStatus(s WorkflowStatus) (WorkflowStatus, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return WorkflowStatus{}, err
	}
	s.ID = id.String()
	return s, nil
}

// WorkflowSource says where the effective workflow of a list comes from.
type WorkflowSource string

const (
	WorkflowOfList    WorkflowSource = "list"
	WorkflowOfProject WorkflowSource = "project"
	NoWorkflow        WorkflowSource = "none"
)

// EffectiveWorkflow is the workflow that counts for the work in a list. With
// NoWorkflow as its Source, Workflow is the zero value.
type EffectiveWorkflow struct {
	Source   WorkflowSource
	Workflow Workflow
	// Granted holds, by the ID of the transition, the conditions of the grants that
	// the actor has for it at the list. It has no entry without a grant.
	Granted map[string][]GrantCondition
}

// effectiveWorkflowID returns the ID of the workflow that counts in a list of p,
// empty for none, and where it comes from. It is the only place that decides this.
func (p Project) effectiveWorkflowID(list Node) (string, WorkflowSource) {
	switch {
	case list.WorkflowID != "":
		return list.WorkflowID, WorkflowOfList
	case p.WorkflowID != "":
		return p.WorkflowID, WorkflowOfProject
	default:
		return "", NoWorkflow
	}
}

// readsWorkflows reports whether the user may see the workflows of the workspace:
// those who manage them, who see its roles as readsRoles decides, who can
// choose a workflow for a project or list in any scope, and who manage automation rules in
// one, which name statuses. s has to hold every scope
// and what the user holds there. Whoever reaches a list sees its effective workflow
// without this.
func (s AccessState) readsWorkflows(userID string) bool {
	if s.Decide(userID, s.WorkspaceID).Allows(ManageWorkflows) || s.readsRoles(userID) {
		return true
	}
	for scopeID := range s.Scopes {
		decision := s.Decide(userID, scopeID)
		if decision.Allows(CreateProject) || decision.Allows(UpdateProject) || decision.Allows(UpdateList) || decision.Allows(ManageAutomations) {
			return true
		}
	}
	return false
}

// workflowReader reads one workflow. It does not ask whether the caller may see it.
type workflowReader interface {
	// Workflow returns the workflow with id of the workspace, or NotFound.
	Workflow(ctx context.Context, workspaceID, id string) (Workflow, error)
}

// requireWorkflow returns nil for no workflow, which is an empty id, and
// UnknownWorkflow unless the workspace has the one with id. With the workspace
// locked, nobody deletes it meanwhile.
func requireWorkflow(ctx context.Context, r workflowReader, workspaceID, id string) error {
	if id == "" {
		return nil
	}
	_, err := r.Workflow(ctx, workspaceID, id)
	if errors.Is(err, NotFound) {
		return UnknownWorkflow
	}
	return err
}

// WorkflowSnapshot reads workflows and what decides access to them at one moment.
type WorkflowSnapshot interface {
	memberWorkspaceReader
	navigationReader
	accessReader
	impactReader
	// Workflows returns limit of the workflows of the workspace after offset, by
	// name, and how many there are.
	Workflows(ctx context.Context, workspaceID string, offset, limit int) ([]Workflow, int64, error)
}

// WorkflowRepo stores the workflows of workspaces.
type WorkflowRepo interface {
	WithWorkflowSnapshot(context.Context, func(WorkflowSnapshot) error) error
	WithWorkflowTransaction(context.Context, func(WorkflowWriter) error) error
}

// WorkflowWriter changes workflows inside one transaction. Call its methods with
// the workspace locked.
type WorkflowWriter interface {
	peopleLocker
	impactWriter
	customFieldReader
	relationshipKindReader
	policyReader
	// StatusCategory returns the category with id of the workspace, or NotFound.
	StatusCategory(ctx context.Context, workspaceID, id string) (StatusCategory, error)
	// StatusCategories returns all categories of the workspace.
	StatusCategories(ctx context.Context, workspaceID string) ([]StatusCategory, error)
	// InsertWorkflow stores w with its statuses. It returns WorkflowNameTaken when
	// the workspace has a workflow of that name, and StatusNameTaken when two
	// statuses share one.
	InsertWorkflow(ctx context.Context, w Workflow) error
	// UpdateWorkflow stores the name, the description and the ChildrenPolicy of w and
	// its statuses in their order, new ones too, and makes UpdatedAt later. It leaves
	// the removal of a status to DeleteStatuses and the transitions to InsertTransition,
	// SetRequirements and DeleteTransition, and fails as InsertWorkflow does. Call it
	// once in a transaction: a second time PostgreSQL locks the author, whom a deletion
	// can hold.
	UpdateWorkflow(ctx context.Context, w Workflow) error
	// InsertTransition stores an edge that the workflow does not have yet.
	InsertTransition(ctx context.Context, wf Workflow, t Transition) error
	// SetRequirements stores the requirements of t, which the workspace has.
	SetRequirements(ctx context.Context, workspaceID string, t Transition) error
	// DeleteTransition removes an edge. Call RevokeTransitions as well.
	DeleteTransition(ctx context.Context, workspaceID, id string) error
	// DeleteStatuses removes statuses that no work item is in, with their transitions.
	// Call RevokeTransitions as well.
	DeleteStatuses(ctx context.Context, workspaceID string, ids []string) error
	// RevokeTransitions removes every grant for one of transitions from the roles of
	// the workspace, whose UpdatedAt becomes later, and returns what it removed by
	// role. Without it a role would keep a grant for an edge that is gone, and have
	// it again when somebody draws the edge again.
	RevokeTransitions(ctx context.Context, workspaceID string, transitions []Transition) ([]RoleGrant, error)
	// WorkflowInUse reports whether a project or list names the workflow, also one
	// in the Trash.
	WorkflowInUse(ctx context.Context, workspaceID, id string) (bool, error)
	// DeleteWorkflow removes a workflow that is not in use, with its statuses and
	// transitions. Call RevokeTransitions as well.
	DeleteWorkflow(ctx context.Context, workspaceID, id string) error
}
