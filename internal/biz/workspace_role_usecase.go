package biz

import (
	"context"
	"maps"
	"slices"
	"strings"
	"time"
)

// WorkspaceRoleUsecase manages the roles of a workspace and who holds them. To
// anyone who is not a member, its operations return NotFound, and to a member
// without the permission they need Forbidden.
//
// No change gives anyone a grant in a scope that they did not have there, unless
// the actor holds it there too: it returns DelegationExceeded and changes
// nothing. Only the owner is exempt, when managing roles and assigning them in
// the scope of the whole workspace, to recover a workspace nobody can manage.
type WorkspaceRoleUsecase struct {
	Repo    WorkspaceRoleRepo
	Catalog WorkspaceCatalog
	Audit   *Auditor
}

// Permissions lists what roles can grant to a member of the workspace.
func (uc WorkspaceRoleUsecase) Permissions(ctx context.Context, actor Actor, workspaceID string) (WorkspaceCatalog, error) {
	if _, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID); err != nil {
		return nil, err
	}
	return uc.Catalog, nil
}

// Roles lists the roles of a workspace to those who manage or hand them out.
func (uc WorkspaceRoleUsecase) Roles(ctx context.Context, actor Actor, workspaceID string, offset, limit int) ([]WorkspaceRole, int64, error) {
	workspace, err := uc.readable(ctx, actor, workspaceID)
	if err != nil {
		return nil, 0, err
	}
	return uc.Repo.WorkspaceRoles(ctx, workspace.ID, offset, limit)
}

// Role returns one role as Roles does.
func (uc WorkspaceRoleUsecase) Role(ctx context.Context, actor Actor, workspaceID, id string) (WorkspaceRole, error) {
	workspace, err := uc.readable(ctx, actor, workspaceID)
	if err != nil {
		return WorkspaceRole{}, err
	}
	return uc.Repo.WorkspaceRole(ctx, workspace.ID, id)
}

// readable returns the workspace if the actor may see its roles: those who
// manage them or invite in the whole workspace, or assign them in any scope.
func (uc WorkspaceRoleUsecase) readable(ctx context.Context, actor Actor, workspaceID string) (Workspace, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return Workspace{}, err
	}
	state, err := uc.Repo.ActorWorkspaceAccess(ctx, actor, workspace.ID)
	if err != nil {
		return Workspace{}, err
	}
	whole := state.Decide(actor.UserID, workspace.ID)
	if whole.Allows(ManageWorkspaceRoles) || whole.Allows(InviteMembers) {
		return workspace, nil
	}
	for scopeID := range state.Scopes {
		if state.Decide(actor.UserID, scopeID).Allows(AssignWorkspaceRoles) {
			return workspace, nil
		}
	}
	return Workspace{}, Forbidden
}

// Create adds a custom role to the workspace. It returns UnknownGrant for a grant
// outside the catalog, PermissionUnavailable for one that nothing enforces yet
// and RoleNameTaken.
func (uc WorkspaceRoleUsecase) Create(ctx context.Context, actor Actor, workspaceID, name, description string, grants []Grant) (_ WorkspaceRole, err error) {
	event := AuditEvent{Action: AuditWorkspaceRoleCreate, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"name": name, "grants": grantDetails(grants)}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.add(ctx, actor, workspaceID, &event, func(AccessState) (WorkspaceRole, error) {
		if err := uc.Catalog.requireAddable(nil, grants); err != nil {
			return WorkspaceRole{}, err
		}
		return newWorkspaceRole(workspaceID, name, description, grants)
	})
}

// Duplicate adds a custom role called name with the description and grants of the
// role with id, also those that are not available yet. It returns RoleNameTaken
// as Create does.
func (uc WorkspaceRoleUsecase) Duplicate(ctx context.Context, actor Actor, workspaceID, id, name string) (_ WorkspaceRole, err error) {
	event := AuditEvent{Action: AuditWorkspaceRoleDuplicate, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"source_role_id": id, "name": name}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.add(ctx, actor, workspaceID, &event, func(state AccessState) (WorkspaceRole, error) {
		source, err := state.role(id)
		if err != nil {
			return WorkspaceRole{}, err
		}
		return newWorkspaceRole(workspaceID, name, source.Description, source.Grants)
	})
}

// add stores the role that build returns and notes its ID in event.
func (uc WorkspaceRoleUsecase) add(ctx context.Context, actor Actor, workspaceID string, event *AuditEvent, build func(AccessState) (WorkspaceRole, error)) (WorkspaceRole, error) {
	var saved WorkspaceRole
	err := uc.manage(ctx, actor, workspaceID, func(w WorkspaceRoleWriter, state AccessState) error {
		role, err := build(state)
		if err != nil {
			return err
		}
		if err := requireOwnGrants(state, actor, nil, role.Grants); err != nil {
			return err
		}
		if err := w.InsertWorkspaceRole(ctx, role); err != nil {
			return err
		}
		saved, err = w.WorkspaceRole(ctx, workspaceID, role.ID)
		return err
	})
	if err != nil {
		return WorkspaceRole{}, err
	}
	event.Details["role_id"] = saved.ID
	return saved, nil
}

// WorkspaceRolePatch holds the changes of a role. Nil leaves a field as it is.
type WorkspaceRolePatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From              time.Time
	Name, Description *string
	Grants            *[]Grant
}

// details lists the changes p requests for the audit trail.
func (p WorkspaceRolePatch) details() map[string]any {
	details := map[string]any{}
	if p.Name != nil {
		details["name"] = *p.Name
	}
	if p.Description != nil {
		details["description_changed"] = true
	}
	if p.Grants != nil {
		details["grants"] = grantDetails(*p.Grants)
	}
	return details
}

// Update applies patch to the role with id, for everyone who holds it. It
// returns RoleChanged when the role is no longer as the patch started from and
// fails for new grants and the name as Create does. A grant that is not
// available yet can stay in a role that has it.
func (uc WorkspaceRoleUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch WorkspaceRolePatch) (_ WorkspaceRole, err error) {
	details := patch.details()
	details["role_id"] = id
	event := AuditEvent{Action: AuditWorkspaceRoleUpdate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved WorkspaceRole
	err = uc.manage(ctx, actor, workspaceID, func(w WorkspaceRoleWriter, state AccessState) error {
		role, err := state.role(id)
		if err != nil {
			return err
		}
		// PostgreSQL keeps microseconds, and a client may send more digits.
		if !patch.From.Truncate(time.Microsecond).Equal(role.UpdatedAt) {
			return RoleChanged
		}
		if patch.Name != nil {
			role.Name = *patch.Name
		}
		if patch.Description != nil {
			role.Description = *patch.Description
		}
		if patch.Grants != nil {
			before := role.Grants
			role.Grants = distinctGrants(*patch.Grants)
			if err := uc.Catalog.requireAddable(before, role.Grants); err != nil {
				return err
			}
			if err := requireRoleChange(state, actor, before, role); err != nil {
				return err
			}
		}
		if err := w.UpdateWorkspaceRole(ctx, role); err != nil {
			return err
		}
		saved, err = w.WorkspaceRole(ctx, workspaceID, role.ID)
		return err
	})
	if err != nil {
		return WorkspaceRole{}, err
	}
	return saved, nil
}

// Delete removes the role with id. It returns RoleInUse while somebody holds it
// or an open invitation names it, so nobody loses or gains access.
func (uc WorkspaceRoleUsecase) Delete(ctx context.Context, actor Actor, workspaceID, id string) (err error) {
	event := AuditEvent{Action: AuditWorkspaceRoleDelete, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"role_id": id}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.manage(ctx, actor, workspaceID, func(w WorkspaceRoleWriter, state AccessState) error {
		role, err := state.role(id)
		if err != nil {
			return err
		}
		if len(state.holders(role.ID)) > 0 {
			return RoleInUse
		}
		return w.DeleteWorkspaceRole(ctx, workspaceID, role.ID)
	})
}

// Assignments lists who holds roles at the scope itself to those who may assign
// them there. It returns NotFound for a scope of another workspace and for a
// project or folder where the actor has no permission at all.
func (uc WorkspaceRoleUsecase) Assignments(ctx context.Context, actor Actor, workspaceID, scopeID string, offset, limit int) ([]ScopeAssignment, int64, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return nil, 0, err
	}
	scopeID = strings.ToLower(scopeID)
	if err := requireAssigner(ctx, uc.Repo, uc.Catalog, actor, workspace.ID, scopeID); err != nil {
		return nil, 0, err
	}
	return uc.Repo.ScopeAssignments(ctx, workspace.ID, scopeID, offset, limit)
}

// ReplaceAssignment makes roleIDs the only roles of the member at the scope and
// leaves every other scope alone. Without roles the member inherits there. It
// returns NotFound for a scope as Assignments does and a user who is not a member,
// AssignmentsChanged unless the member holds expected now, and UnknownRole for a
// role of another workspace.
func (uc WorkspaceRoleUsecase) ReplaceAssignment(ctx context.Context, actor Actor, workspaceID string, to Assignee, roleIDs, expected []string) (_ ScopeAssignment, err error) {
	to = Assignee{UserID: strings.ToLower(to.UserID), ScopeID: strings.ToLower(to.ScopeID)}
	roleIDs, expected = canonicalIDs(roleIDs), canonicalIDs(expected)
	event := AuditEvent{Action: AuditWorkspaceAssignmentsReplace, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"scope_id": to.ScopeID, "user_id": to.UserID, "after": roleIDs}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved ScopeAssignment
	err = uc.Repo.WithWorkspaceRoleTransaction(ctx, func(w WorkspaceRoleWriter) error {
		if err := w.LockUsers(ctx, to.UserID); err != nil {
			return err
		}
		workspace, err := w.LockWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		if err := requireAssigner(ctx, w, uc.Catalog, actor, workspace.ID, to.ScopeID); err != nil {
			return err
		}
		member, err := w.IsMember(ctx, workspace.ID, to.UserID)
		if err != nil {
			return err
		}
		if !member {
			return NotFound
		}
		state, err := w.WorkspaceAccess(ctx, workspace.ID)
		if err != nil {
			return err
		}
		held := state.Assignments[to]
		event.Details["before"] = append([]string{}, held...)
		if !slices.Equal(held, expected) {
			return AssignmentsChanged
		}
		if _, err := state.reassign(actor.UserID, to, roleIDs); err != nil {
			return err
		}
		if err := w.ReplaceAssignment(ctx, workspace.ID, to, roleIDs); err != nil {
			return err
		}
		saved, err = w.ScopeAssignment(ctx, to)
		return err
	})
	if err != nil {
		return ScopeAssignment{}, err
	}
	return saved, nil
}

// manage runs change with the workspace locked and its whole access state, if
// the actor may manage roles.
func (uc WorkspaceRoleUsecase) manage(ctx context.Context, actor Actor, workspaceID string, change func(WorkspaceRoleWriter, AccessState) error) error {
	return uc.Repo.WithWorkspaceRoleTransaction(ctx, func(w WorkspaceRoleWriter) error {
		workspace, err := lockWorkspaceFor(ctx, w, actor, workspaceID, ManageWorkspaceRoles)
		if err != nil {
			return err
		}
		state, err := w.WorkspaceAccess(ctx, workspace.ID)
		if err != nil {
			return err
		}
		return change(w, state)
	})
}

// role returns the role with id, which a client can write in capitals, or
// NotFound.
func (s AccessState) role(id string) (WorkspaceRole, error) {
	role, found := s.Roles[strings.ToLower(id)]
	if !found {
		return WorkspaceRole{}, NotFound
	}
	return role, nil
}

// reassign returns s after the actor, who may assign roles at the scope, made
// roleIDs the only ones of the assignee. It returns UnknownRole for a role of
// another workspace, and DelegationExceeded as WorkspaceRoleUsecase describes.
func (s AccessState) reassign(actorID string, to Assignee, roleIDs []string) (AccessState, error) {
	if err := s.requireRoles(roleIDs); err != nil {
		return AccessState{}, err
	}
	after := s.withAssignment(to, roleIDs)
	if s.Decide(actorID, to.ScopeID).Recovery {
		return after, nil
	}
	return after, requireDelegable(s, after, actorID, []string{to.UserID})
}

// requireRoles returns UnknownRole unless the workspace has all roles with ids.
func (s AccessState) requireRoles(ids []string) error {
	for _, id := range ids {
		if _, found := s.Roles[id]; !found {
			return UnknownRole
		}
	}
	return nil
}

// holders returns the users who hold the role at any scope, and the open
// invitations that name it.
func (s AccessState) holders(roleID string) []string {
	users := map[string]bool{}
	for assignee, roles := range s.Assignments {
		if slices.Contains(roles, roleID) {
			users[assignee.UserID] = true
		}
	}
	return slices.Collect(maps.Keys(users))
}

// requireOwnGrants returns DelegationExceeded when a role that granted before is
// to grant something new that the actor does not hold in the whole workspace,
// also while nobody holds the role.
func requireOwnGrants(state AccessState, actor Actor, before, after []Grant) error {
	decision := state.Decide(actor.UserID, state.WorkspaceID)
	if decision.Recovery {
		return nil
	}
	had, own := newGrantSet(before), decision.grants
	for _, grant := range after {
		if !had.covers(grant) && !own.covers(grant) {
			return DelegationExceeded
		}
	}
	return nil
}

// requireRoleChange returns DelegationExceeded unless the actor may change a role
// that granted before to changed, given everyone who holds it and where.
func requireRoleChange(state AccessState, actor Actor, before []Grant, changed WorkspaceRole) error {
	if state.Decide(actor.UserID, state.WorkspaceID).Recovery {
		return nil
	}
	if err := requireOwnGrants(state, actor, before, changed.Grants); err != nil {
		return err
	}
	return requireDelegable(state, state.withRole(changed), actor.UserID, state.holders(changed.ID))
}
