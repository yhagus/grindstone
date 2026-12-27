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
// RefusedGrantChange for a role or transition that is not there and for more grants
// than a role can have, and RoleChanged when a role is no longer as a change expected.
func (uc WorkspaceRoleUsecase) ChangeTransitionGrants(ctx context.Context, actor Actor, workspaceID, workflowID string, changes []TransitionGrantChange) (_ TransitionGrants, err error) {
	workflowID = strings.ToLower(workflowID)
	requested, details := make([]TransitionGrantChange, len(changes)), make([]map[string]any, len(changes))
	for i, c := range changes {
		requested[i] = TransitionGrantChange{RoleID: strings.ToLower(c.RoleID), TransitionID: strings.ToLower(c.TransitionID),
			Conditions: orderedConditions(c.Conditions), Expected: orderedConditions(c.Expected)}
		details[i] = map[string]any{"role_id": requested[i].RoleID, "transition_id": requested[i].TransitionID,
			"before": requested[i].Expected, "after": requested[i].Conditions}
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
		changed, err := state.applyGrantChanges(wf, requested)
		if err != nil {
			return err
		}
		if err := requireRoleChange(state, actor, changed...); err != nil {
			return err
		}
		for _, role := range changed {
			if err := w.UpdateWorkspaceRole(ctx, role); err != nil {
				return err
			}
		}
		saved, err = readTransitionGrants(ctx, w, wf)
		return err
	})
	if err != nil {
		return TransitionGrants{}, err
	}
	return saved, nil
}

// applyGrantChanges returns the roles that changes make different, as they are
// afterwards. It fails as ChangeTransitionGrants does.
func (s AccessState) applyGrantChanges(wf Workflow, changes []TransitionGrantChange) ([]WorkspaceRole, error) {
	after := map[string]WorkspaceRole{}
	// last is the last change of each role that becomes different.
	last := map[string]int{}
	expected := true
	for i, c := range changes {
		role, known := after[c.RoleID]
		if !known {
			role, known = s.Roles[c.RoleID]
		}
		if !known {
			return nil, RefusedGrantChange{Index: i, Failure: UnknownGrantedRole}
		}
		edge := slices.IndexFunc(wf.Transitions, func(t Transition) bool { return t.ID == c.TransitionID })
		if edge < 0 {
			return nil, RefusedGrantChange{Index: i, Failure: UnknownTransition}
		}
		target := wf.Transitions[edge].Target()
		held := newGrantSet(role.Grants).transitionConditions(target)
		expected = expected && slices.Equal(held, c.Expected)
		if slices.Equal(held, c.Conditions) {
			continue
		}
		role.Grants = withTransition(role.Grants, target, c.Conditions)
		after[role.ID], last[role.ID] = role, i
	}
	if !expected {
		return nil, RoleChanged
	}
	var changed []WorkspaceRole
	for i, c := range changes {
		if at, different := last[c.RoleID]; !different || at != i {
			continue
		}
		role := after[c.RoleID]
		if n := len(role.Grants); n > maxRoleGrants && n > len(s.Roles[role.ID].Grants) {
			return nil, RefusedGrantChange{Index: i, Failure: RoleGrantLimit}
		}
		changed = append(changed, role)
	}
	return changed, nil
}
