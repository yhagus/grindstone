package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
)

// PermissionState tells how far a permission reaches on a resource.
type PermissionState string

const (
	PermissionAllowed PermissionState = "ALLOWED"
	// PermissionConditional covers only some of the work items in a scope, those
	// that meet a condition of the grants.
	PermissionConditional PermissionState = "CONDITIONAL"
)

// EffectivePermission is an action that a user may take on a resource.
type EffectivePermission struct {
	Action
	// Conditions are those of the grants behind it, for a work item only of the
	// grants that it meets. Recovery alone needs no grant and has none.
	Conditions []GrantCondition
	State      PermissionState
}

// EffectiveAccess explains what a user may do with a resource.
type EffectiveAccess struct {
	UserID   string
	Resource Resource
	Decision Decision
	// Permissions follow the order of the catalog, then their targets. What is
	// denied is missing.
	Permissions []EffectivePermission
}

// effective lists what d permits on r. Decision.Permits decides, as it does for
// the operations, and the rest explains its answers.
func (c WorkspaceCatalog) effective(d Decision, r Resource) []EffectivePermission {
	var permitted []EffectivePermission
	for _, p := range c {
		if !slices.Contains(p.On, r.Kind) {
			continue
		}
		targets := []string{""}
		for g := range d.grants {
			if g.Permission == p.Name {
				targets = append(targets, g.Target)
			}
		}
		slices.Sort(targets)
		for _, target := range slices.Compact(targets) {
			e := EffectivePermission{Action: Action{Permission: p.Name, Target: target}, State: PermissionAllowed}
			for _, condition := range p.Conditions {
				granted := d.grants[Grant{p.Name, condition, target}] || d.grants[Grant{p.Name, condition, ""}]
				if granted && (r.isScope() || slices.Contains(d.met, condition)) {
					e.Conditions = append(e.Conditions, condition)
				}
			}
			if !d.Permits(e.Action) {
				if len(e.Conditions) == 0 {
					continue
				}
				e.State = PermissionConditional
			}
			permitted = append(permitted, e)
		}
	}
	return permitted
}

// requireAssign returns nil when the user may assign roles in the scope that
// contains r, and Forbidden otherwise. When they have no permission at all on r,
// it returns NotFound, because nothing tells them that r exists. Every member
// knows the workspace itself.
func (c WorkspaceCatalog) requireAssign(state AccessState, userID string, r Resource) error {
	if state.Decide(userID, r.ScopeID).Allows(AssignWorkspaceRoles) {
		return nil
	}
	if r.Kind != WorkspaceResource && len(c.effective(state.DecideOn(userID, r), r)) == 0 {
		return NotFound
	}
	return Forbidden
}

// requireAssigner is requireAssign for the scope with scopeID, by the state that
// r reads. It fails as accessReader.ActorAccess does.
func requireAssigner(ctx context.Context, r accessReader, c WorkspaceCatalog, actor Actor, workspaceID, scopeID string) error {
	state, err := r.ActorAccess(ctx, actor, workspaceID, scopeID)
	if err != nil {
		return err
	}
	return c.requireAssign(state, actor.UserID, scopeResource(state.Scopes[scopeID]))
}

// FindResource returns the resource of one kind with id in the workspace, or
// NotFound.
type FindResource func(ctx context.Context, workspaceID, id string) (Resource, error)

// EffectiveAccessRepo reads what a preview explains.
type EffectiveAccessRepo interface {
	accessReader
	// MemberWorkspace returns the workspace with id to a member and NotFound to
	// anyone else.
	MemberWorkspace(ctx context.Context, id, userID string) (Workspace, error)
	// Scope returns the scope with id of the workspace, or NotFound.
	Scope(ctx context.Context, workspaceID, id string) (Scope, error)
	// WorkspaceAccess returns the state of the workspace at one moment, as
	// WorkspaceRoleWriter.WorkspaceAccess does.
	WorkspaceAccess(ctx context.Context, workspaceID string) (AccessState, error)
}

// EffectiveAccessUsecase explains what members may do, with the decisions that
// the operations themselves use.
type EffectiveAccessUsecase struct {
	Repo    EffectiveAccessRepo
	Catalog WorkspaceCatalog
	// Resources finds the kinds of resources other than scopes.
	Resources map[ResourceKind]FindResource
}

// Preview explains what the member with userID may do as Staff with the resource
// of that kind and ID. Members may ask about themselves, and about others with
// AssignWorkspaceRoles in the scope of the resource. It returns NotFound for a
// user who is not a member, a resource that the workspace does not have, and one
// other than the workspace itself where the actor has no permission at all.
func (uc EffectiveAccessUsecase) Preview(ctx context.Context, actor Actor, workspaceID, userID string, kind ResourceKind, id string) (EffectiveAccess, error) {
	userID = strings.ToLower(userID)
	state, resource, err := uc.ask(ctx, actor, workspaceID, userID, kind, id)
	if err != nil {
		return EffectiveAccess{}, err
	}
	return uc.explain(state, userID, resource), nil
}

// PreviewAssignment is Preview for the moment after proposed became the only
// roles of the user at its scope. It stores nothing. The actor needs the
// authority for the change as well, and PreviewAssignment fails as
// WorkspaceRoleUsecase.ReplaceAssignment does.
func (uc EffectiveAccessUsecase) PreviewAssignment(ctx context.Context, actor Actor, workspaceID, userID string, kind ResourceKind, id string, proposed ScopeRoles) (EffectiveAccess, error) {
	userID = strings.ToLower(userID)
	current, resource, err := uc.ask(ctx, actor, workspaceID, userID, kind, id)
	if err != nil {
		return EffectiveAccess{}, err
	}
	to := Assignee{UserID: userID, ScopeID: strings.ToLower(proposed.ScopeID)}
	if err := requireAssigner(ctx, uc.Repo, uc.Catalog, actor, workspaceID, to.ScopeID); err != nil {
		return EffectiveAccess{}, err
	}
	state, err := uc.Repo.WorkspaceAccess(ctx, workspaceID)
	if err != nil {
		return EffectiveAccess{}, err
	}
	after, err := state.reassign(actor.UserID, to, canonicalIDs(proposed.RoleIDs))
	if err != nil {
		return EffectiveAccess{}, err
	}
	if current.WorkspaceID == "" {
		// No role helps a member whose Staff identity is disabled.
		after = current
	}
	return uc.explain(after, userID, resource), nil
}

// ask finds the resource and what decides the access of the member with userID
// to it, if the actor may know, as Preview describes. The state is empty for a
// member whose Staff identity is disabled, who may do nothing.
func (uc EffectiveAccessUsecase) ask(ctx context.Context, actor Actor, workspaceID, userID string, kind ResourceKind, id string) (AccessState, Resource, error) {
	if _, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID); err != nil {
		return AccessState{}, Resource{}, err
	}
	resource, err := uc.find(ctx, workspaceID, kind, strings.ToLower(id))
	if err != nil {
		return AccessState{}, Resource{}, err
	}
	own, err := uc.Repo.ActorAccess(ctx, actor, workspaceID, resource.ScopeID)
	if err != nil {
		return AccessState{}, Resource{}, err
	}
	err = uc.Catalog.requireAssign(own, actor.UserID, resource)
	if userID == actor.UserID && (err == nil || errors.Is(err, Forbidden)) {
		return own, resource, nil
	}
	if err != nil {
		return AccessState{}, Resource{}, err
	}
	if _, err := uc.Repo.MemberWorkspace(ctx, workspaceID, userID); err != nil {
		return AccessState{}, Resource{}, err
	}
	state, err := uc.Repo.ActorAccess(ctx, Actor{UserID: userID, Identity: StaffIdentity}, workspaceID, resource.ScopeID)
	if errors.Is(err, Forbidden) {
		return AccessState{}, resource, nil
	}
	return state, resource, err
}

func (uc EffectiveAccessUsecase) explain(state AccessState, userID string, r Resource) EffectiveAccess {
	decision := state.DecideOn(userID, r)
	return EffectiveAccess{UserID: userID, Resource: r, Decision: decision, Permissions: uc.Catalog.effective(decision, r)}
}

func (uc EffectiveAccessUsecase) find(ctx context.Context, workspaceID string, kind ResourceKind, id string) (Resource, error) {
	if find, known := uc.Resources[kind]; known {
		return find(ctx, workspaceID, id)
	}
	scope, err := uc.Repo.Scope(ctx, workspaceID, id)
	if err != nil {
		return Resource{}, err
	}
	if resource := scopeResource(scope); resource.Kind == kind {
		return resource, nil
	}
	return Resource{}, NotFound
}
