package biz

import (
	"context"
	"slices"

	"github.com/google/uuid"
)

// maxWorkflowTransitions is how many transitions a workflow can have.
const maxWorkflowTransitions = 1000

// Transition is an edge of a workflow from one status to another. The way back is a
// transition of its own. Drawing one gives no role a grant for it.
type Transition struct {
	ID, FromStatusID, ToStatusID string
	// Requirements are what a work item needs for the transition, in the order in
	// which they were set. Whoever takes it needs the grant besides.
	Requirements []Requirement
}

func newTransition(fromStatusID, toStatusID string) (Transition, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return Transition{}, err
	}
	return Transition{ID: id.String(), FromStatusID: fromStatusID, ToStatusID: toStatusID}, nil
}

// Target names t in a grant of TransitionWorkItem.
func (t Transition) Target() string { return transitionTarget(t.FromStatusID, t.ToStatusID) }

// transitionTarget names the change from one status to another in a grant.
func transitionTarget(fromStatusID, toStatusID string) string {
	return fromStatusID + ":" + toStatusID
}

// transitionConditions returns the conditions under which s grants the transition with
// that target, in the order of everyCondition and never nil.
func (s grantSet) transitionConditions(target string) []GrantCondition {
	conditions := []GrantCondition{}
	for _, c := range everyCondition {
		if s[Grant{TransitionWorkItem, c, target}] {
			conditions = append(conditions, c)
		}
	}
	return conditions
}

// RoleGrant is a grant together with the role that has it.
type RoleGrant struct {
	RoleID string
	Grant  Grant
}

func roleGrantDetails(grants []RoleGrant) []map[string]string {
	details := make([]map[string]string, len(grants))
	for i, g := range grants {
		details[i] = map[string]string{"role_id": g.RoleID, "condition": string(g.Grant.Condition), "target": g.Grant.Target}
	}
	return details
}

// TransitionGrants tells which roles grant which transitions of one workflow.
type TransitionGrants struct {
	// Roles are all of the workspace, by name.
	Roles []WorkspaceRole
	// Grants follow the order of the roles, then that of the transitions.
	Grants []TransitionGrant
}

// TransitionGrant holds the conditions under which a role grants a transition. There
// is at least one.
type TransitionGrant struct {
	RoleID, TransitionID string
	Conditions           []GrantCondition
}

// TransitionGrantChange makes Conditions the only ones of the role for the
// transition, which had Expected when the change started.
type TransitionGrantChange struct {
	RoleID, TransitionID string
	Conditions, Expected []GrantCondition
}

// transitionGrantReader reads what TransitionGrants shows.
type transitionGrantReader interface {
	workflowReader
	// AllWorkspaceRoles returns every role of the workspace by name.
	AllWorkspaceRoles(ctx context.Context, workspaceID string) ([]WorkspaceRole, error)
}

// readTransitionGrants returns the grants of the transitions of wf.
func readTransitionGrants(ctx context.Context, r transitionGrantReader, wf Workflow) (TransitionGrants, error) {
	roles, err := r.AllWorkspaceRoles(ctx, wf.WorkspaceID)
	if err != nil {
		return TransitionGrants{}, err
	}
	found := TransitionGrants{Roles: roles}
	for _, role := range roles {
		held := newGrantSet(role.Grants)
		for _, t := range wf.Transitions {
			if conditions := held.transitionConditions(t.Target()); len(conditions) > 0 {
				found.Grants = append(found.Grants, TransitionGrant{RoleID: role.ID, TransitionID: t.ID, Conditions: conditions})
			}
		}
	}
	return found, nil
}

// withTransition returns the grants with conditions as the only ones for the
// transition with that target. It leaves grants itself as it is.
func withTransition(grants []Grant, target string, conditions []GrantCondition) []Grant {
	changed := slices.DeleteFunc(slices.Clone(grants), func(g Grant) bool {
		return g.Permission == TransitionWorkItem && g.Target == target
	})
	for _, c := range conditions {
		changed = append(changed, Grant{TransitionWorkItem, c, target})
	}
	return changed
}
