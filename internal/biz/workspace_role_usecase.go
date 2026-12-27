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
// nothing. The owner is exempt from this only in the grants that a role may
// name, and in what people gain where their assignment in the scope of the whole
// workspace decides, to recover a workspace nobody can manage.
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

// readable returns the workspace if the actor may see its roles, as
// AccessState.readsRoles decides.
func (uc WorkspaceRoleUsecase) readable(ctx context.Context, actor Actor, workspaceID string) (Workspace, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return Workspace{}, err
	}
	state, err := uc.Repo.ActorWorkspaceAccess(ctx, actor, workspace.ID)
	if err != nil {
		return Workspace{}, err
	}
	if !state.readsRoles(actor.UserID) {
		return Workspace{}, Forbidden
	}
	return workspace, nil
}

// readsRoles reports whether the user may see the roles of the workspace: those
// who manage them or invite in the whole workspace, or assign them in any scope.
// s has to hold every scope and what the user holds there.
func (s AccessState) readsRoles(userID string) bool {
	whole := s.Decide(userID, s.WorkspaceID)
	if whole.Allows(ManageWorkspaceRoles) || whole.Allows(InviteMembers) {
		return true
	}
	for scopeID := range s.Scopes {
		if s.Decide(userID, scopeID).Allows(AssignWorkspaceRoles) {
			return true
		}
	}
	return false
}

// Create adds a custom role to the workspace. It returns UnknownGrant for a grant
// outside the catalog and for a transition that no workflow of the workspace has,
// PermissionUnavailable for one that nothing enforces yet and RoleNameTaken.
func (uc WorkspaceRoleUsecase) Create(ctx context.Context, actor Actor, workspaceID, name, description string, grants []Grant) (_ WorkspaceRole, err error) {
	event := AuditEvent{Action: AuditWorkspaceRoleCreate, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"name": name, "grants": grantDetails(grants)}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.add(ctx, actor, workspaceID, &event, func(w WorkspaceRoleWriter, _ AccessState) (WorkspaceRole, error) {
		if err := uc.requireAddable(ctx, w, workspaceID, nil, grants); err != nil {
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
	return uc.add(ctx, actor, workspaceID, &event, func(_ WorkspaceRoleWriter, state AccessState) (WorkspaceRole, error) {
		source, err := state.role(id)
		if err != nil {
			return WorkspaceRole{}, err
		}
		return newWorkspaceRole(workspaceID, name, source.Description, source.Grants)
	})
}

// add stores the role that build returns and notes its ID in event.
func (uc WorkspaceRoleUsecase) add(ctx context.Context, actor Actor, workspaceID string, event *AuditEvent, build func(WorkspaceRoleWriter, AccessState) (WorkspaceRole, error)) (WorkspaceRole, error) {
	var saved WorkspaceRole
	err := uc.manage(ctx, actor, workspaceID, func(w WorkspaceRoleWriter, state AccessState) error {
		role, err := build(w, state)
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
// fails for new grants and the name as Create does. A role keeps a grant that it
// could not get now.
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
		if !sameRevision(patch.From, role.UpdatedAt) {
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
			if err := uc.requireAddable(ctx, w, workspaceID, before, role.Grants); err != nil {
				return err
			}
			if err := requireRoleChange(state, actor, role); err != nil {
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
func (uc WorkspaceRoleUsecase) ReplaceAssignment(ctx context.Context, actor Actor, workspaceID string, to RoleHolder, roleIDs, expected []string) (_ ScopeAssignment, err error) {
	to = RoleHolder{UserID: strings.ToLower(to.UserID), ScopeID: strings.ToLower(to.ScopeID)}
	roleIDs, expected = canonicalIDs(roleIDs), canonicalIDs(expected)
	event := AuditEvent{Action: AuditWorkspaceAssignmentsReplace, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"scope_id": to.ScopeID, "user_id": to.UserID, "after": roleIDs}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved ScopeAssignment
	err = uc.Repo.WithWorkspaceRoleTransaction(ctx, func(w WorkspaceRoleWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID, to.UserID)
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

// requireAddable returns UnknownGrant or PermissionUnavailable unless a role that
// granted before may get grants, as Create describes.
func (uc WorkspaceRoleUsecase) requireAddable(ctx context.Context, w WorkspaceRoleWriter, workspaceID string, before, grants []Grant) error {
	if err := uc.Catalog.requireAddable(before, grants); err != nil {
		return err
	}
	held := newGrantSet(before)
	var added []Grant
	var targets []string
	for _, g := range grants {
		if g.Permission == TransitionWorkItem && !held[g] {
			added, targets = append(added, g), append(targets, g.Target)
		}
	}
	if len(added) == 0 {
		return nil
	}
	existing, err := w.ExistingTransitions(ctx, workspaceID, targets)
	if err != nil {
		return err
	}
	for _, g := range added {
		if !slices.Contains(existing, g.Target) {
			return UnknownGrant{g}
		}
	}
	return nil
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

// holders returns the users who hold the role at any scope, and the open
// invitations that name it.
func (s AccessState) holders(roleID string) []string {
	users := map[string]bool{}
	for holder, roles := range s.Assignments {
		if slices.Contains(roles, roleID) {
			users[holder.UserID] = true
		}
	}
	return slices.Collect(maps.Keys(users))
}

// requireOwnGrants returns DelegationExceeded when a role that granted before is
// to grant something new that the actor does not hold in the whole workspace,
// also while nobody holds the role. The owner may name any grant.
func requireOwnGrants(state AccessState, actor Actor, before, after []Grant) error {
	decision := state.Decide(actor.UserID, state.WorkspaceID)
	if decision.Recovery {
		return nil
	}
	return requireCovered(newGrantSet(after), newGrantSet(before), decision.grants)
}

// requireRoleChange returns DelegationExceeded unless the actor may change the roles
// of state to changed, given everyone who holds one of them and where. Changes that
// belong together are judged together: what one of them gives the actor does not count
// for the others.
func requireRoleChange(state AccessState, actor Actor, changed ...WorkspaceRole) error {
	after := state
	var holders []string
	for _, r := range changed {
		if err := requireOwnGrants(state, actor, state.Roles[r.ID].Grants, r.Grants); err != nil {
			return err
		}
		after = after.withRole(r)
		holders = append(holders, state.holders(r.ID)...)
	}
	slices.Sort(holders)
	return requireDelegable(state, after, actor.UserID, slices.Compact(holders))
}
