package biz

import (
	"context"
	"slices"
	"strings"
)

// maxRoleGrants is how many grants a role can have. The requests that create and
// edit roles have room for no more.
const maxRoleGrants = 1000

// TransitionGrants returns the grants of the transitions of the workflow to those who
// manage the roles or the workflows of the workspace.
func (uc WorkspaceRoleUsecase) TransitionGrants(ctx context.Context, actor Actor, workspaceID, workflowID string) (found TransitionGrants, err error) {
	err = uc.Repo.WithWorkflowSnapshot(ctx, func(r WorkflowSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		if err := requirePermission(ctx, r, actor, workspace.ID, workspace.ID, ManageWorkspaceRoles, ManageWorkflows); err != nil {
			return err
		}
		wf, err := r.Workflow(ctx, workspace.ID, workflowID)
		if err != nil {
			return err
		}
		found, err = readTransitionGrants(ctx, r, wf)
		return err
	})
	if err != nil {
		return TransitionGrants{}, err
	}
	return found, nil
}

// ChangeTransitionGrants makes all changes, which name each role and transition
// together once, or none of them, and returns the result. It returns a
// RefusedEntry for a role or transition that is not there and for more grants
// than a role can have, and RoleChanged when a role is no longer as a change expected.
func (uc WorkspaceRoleUsecase) ChangeTransitionGrants(ctx context.Context, actor Actor, workspaceID, workflowID string, changes []TransitionGrantChange) (_ TransitionGrants, err error) {
	workflowID = strings.ToLower(workflowID)
	requested, details := make([]TransitionGrantChange, len(changes)), make([]map[string]any, len(changes))
	for i, c := range changes {
		requested[i] = TransitionGrantChange{RoleID: strings.ToLower(c.RoleID), TransitionID: strings.ToLower(c.TransitionID),
			Conditions: orderedConditions(c.Conditions), Expected: orderedConditions(c.Expected)}
		details[i] = map[string]any{"role_id": requested[i].RoleID, "transition_id": requested[i].TransitionID, "after": requested[i].Conditions}
	}
	event := AuditEvent{Action: AuditTransitionGrantsUpdate, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"workflow_id": workflowID, "changes": details}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved TransitionGrants
	err = uc.manage(ctx, actor, workspaceID, func(w WorkspaceRoleWriter, state AccessState) error {
		wf, err := w.Workflow(ctx, state.WorkspaceID, workflowID)
		if err != nil {
			return err
		}
		held, err := state.heldGrants(wf, requested)
		if err != nil {
			return err
		}
		for i, h := range held {
			details[i]["before"] = h.conditions
		}
		changed, err := state.applyGrantChanges(held, requested)
		if err != nil {
			return err
		}
		if err := requireRoleChange(state, actor, changed.roles...); err != nil {
			return err
		}
		if err := w.ChangeTransitionGrants(ctx, state.WorkspaceID, changed.removed, changed.added); err != nil {
			return err
		}
		saved, err = readTransitionGrants(ctx, w, wf)
		return err
	})
	if err != nil {
		return TransitionGrants{}, err
	}
	return saved, nil
}

// heldGrant is what the role of a TransitionGrantChange has for the transition with
// target before the change.
type heldGrant struct {
	target     string
	conditions []GrantCondition
}

// heldGrants returns what the roles have now for each of changes. It returns a
// RefusedEntry for the first change whose role or transition is not there.
func (s AccessState) heldGrants(wf Workflow, changes []TransitionGrantChange) ([]heldGrant, error) {
	grants := map[string]grantSet{}
	held := make([]heldGrant, len(changes))
	for i, c := range changes {
		role, known := s.Roles[c.RoleID]
		if !known {
			return nil, RefusedEntry{GrantChangeEntry, i, UnknownGrantedRole}
		}
		edge, found := wf.transitionByID(c.TransitionID)
		if !found {
			return nil, RefusedEntry{GrantChangeEntry, i, UnknownTransition}
		}
		if grants[role.ID] == nil {
			grants[role.ID] = newGrantSet(role.Grants)
		}
		held[i] = heldGrant{edge.Target(), grants[role.ID].transitionConditions(edge.Target())}
	}
	return held, nil
}

// grantChanges is the difference that a request makes.
type grantChanges struct {
	// roles are those that become different, as they are afterwards.
	roles          []WorkspaceRole
	removed, added []RoleGrant
}

// applyGrantChanges returns what changes make different, given what heldGrants returns
// for them. It returns RoleChanged when one of them expected something else, and a
// RefusedEntry with RoleGrantLimit.
func (s AccessState) applyGrantChanges(held []heldGrant, changes []TransitionGrantChange) (grantChanges, error) {
	for i, c := range changes {
		if !slices.Equal(held[i].conditions, c.Expected) {
			return grantChanges{}, RoleChanged
		}
	}
	var changed grantChanges
	after := map[string]WorkspaceRole{}
	// last is the last change of each role that becomes different.
	last := map[string]int{}
	for i, c := range changes {
		target, before := held[i].target, held[i].conditions
		if slices.Equal(before, c.Conditions) {
			continue
		}
		for _, condition := range everyCondition {
			grant := RoleGrant{c.RoleID, Grant{TransitionWorkItem, condition, target}}
			switch had, wanted := slices.Contains(before, condition), slices.Contains(c.Conditions, condition); {
			case had && !wanted:
				changed.removed = append(changed.removed, grant)
			case wanted && !had:
				changed.added = append(changed.added, grant)
			}
		}
		role, known := after[c.RoleID]
		if !known {
			role = s.Roles[c.RoleID]
		}
		role.Grants = withTransition(role.Grants, target, c.Conditions)
		after[c.RoleID], last[c.RoleID] = role, i
	}
	for i, c := range changes {
		if at, different := last[c.RoleID]; !different || at != i {
			continue
		}
		role := after[c.RoleID]
		if n := len(role.Grants); n > maxRoleGrants && n > len(s.Roles[role.ID].Grants) {
			return grantChanges{}, RefusedEntry{GrantChangeEntry, i, RoleGrantLimit}
		}
		changed.roles = append(changed.roles, role)
	}
	return changed, nil
}
