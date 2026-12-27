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

// unconditional names what d permits on r without a condition or a target, in the
// order of the catalog.
func (c WorkspaceCatalog) unconditional(d Decision, r Resource) []string {
	names := []string{}
	for _, p := range c.effective(d, r) {
		if p.State == PermissionAllowed && p.Target == "" {
			names = append(names, p.Permission)
		}
	}
	return names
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
	memberWorkspaceReader
	workspaceAccessReader
	// Scope returns the scope with id of the workspace, or NotFound, also for one in
	// the Trash.
	Scope(ctx context.Context, workspaceID, id string) (Scope, error)
}

// EffectiveAccessUsecase explains what members may do, with the decisions that
// the operations themselves use.
type EffectiveAccessUsecase struct {
	Repo    EffectiveAccessRepo
	Catalog WorkspaceCatalog
	// Resources finds the kinds of resources other than scopes.
	Resources map[ResourceKind]FindResource
}

// AccessQuery asks what one user may do with one resource.
type AccessQuery struct {
	UserID     string
	Kind       ResourceKind
	ResourceID string
}

// canonical returns q with IDs as PostgreSQL writes them.
func (q AccessQuery) canonical() AccessQuery {
	q.UserID, q.ResourceID = strings.ToLower(q.UserID), strings.ToLower(q.ResourceID)
	return q
}

// Preview explains what the user of q may do as Staff with its resource. Members
// may ask about themselves, and about others with AssignWorkspaceRoles in the
// scope of the resource. It returns NotFound for a user who is not a member, a
// resource that the workspace does not have, and one other than the workspace
// itself where the actor has no permission at all.
func (uc EffectiveAccessUsecase) Preview(ctx context.Context, actor Actor, workspaceID string, q AccessQuery) (EffectiveAccess, error) {
	q = q.canonical()
	state, resource, err := uc.ask(ctx, actor, workspaceID, q)
	if err != nil {
		return EffectiveAccess{}, err
	}
	return uc.explain(state, q.UserID, resource), nil
}

// PreviewAssignment is Preview for the moment after proposed became the only
// roles of the user at its scope. It stores nothing. The actor needs the
// authority for the change as well, and PreviewAssignment fails as
// WorkspaceRoleUsecase.ReplaceAssignment does.
func (uc EffectiveAccessUsecase) PreviewAssignment(ctx context.Context, actor Actor, workspaceID string, q AccessQuery, proposed ScopeRoles) (EffectiveAccess, error) {
	q = q.canonical()
	current, resource, err := uc.ask(ctx, actor, workspaceID, q)
	if err != nil {
		return EffectiveAccess{}, err
	}
	to := RoleHolder{UserID: q.UserID, ScopeID: strings.ToLower(proposed.ScopeID)}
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
	return uc.explain(after, q.UserID, resource), nil
}

// ask finds the resource of q and what decides the access of its user to it, if
// the actor may know, as Preview describes. q is canonical. The state is empty
// for a member whose Staff identity is disabled, who may do nothing.
func (uc EffectiveAccessUsecase) ask(ctx context.Context, actor Actor, workspaceID string, q AccessQuery) (AccessState, Resource, error) {
	if _, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID); err != nil {
		return AccessState{}, Resource{}, err
	}
	resource, err := uc.find(ctx, workspaceID, q.Kind, q.ResourceID)
	if err != nil {
		return AccessState{}, Resource{}, err
	}
	own, err := uc.Repo.ActorAccess(ctx, actor, workspaceID, resource.ScopeID)
	if err != nil {
		return AccessState{}, Resource{}, err
	}
	err = uc.Catalog.requireAssign(own, actor.UserID, resource)
	if q.UserID == actor.UserID && (err == nil || errors.Is(err, Forbidden)) {
		return own, resource, nil
	}
	if err != nil {
		return AccessState{}, Resource{}, err
	}
	if _, err := uc.Repo.MemberWorkspace(ctx, workspaceID, q.UserID); err != nil {
		return AccessState{}, Resource{}, err
	}
	state, err := uc.Repo.ActorAccess(ctx, Actor{UserID: q.UserID, Identity: StaffIdentity}, workspaceID, resource.ScopeID)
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
