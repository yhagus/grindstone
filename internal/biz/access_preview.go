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
// resource that the workspace does not have and a user who is not a member.
func (uc EffectiveAccessUsecase) Preview(ctx context.Context, actor Actor, workspaceID, userID string, kind ResourceKind, id string) (EffectiveAccess, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return EffectiveAccess{}, err
	}
	resource, err := uc.find(ctx, workspace.ID, kind, strings.ToLower(id))
	if err != nil {
		return EffectiveAccess{}, err
	}
	subject := Actor{UserID: strings.ToLower(userID), Identity: StaffIdentity}
	if subject.UserID != actor.UserID {
		if err := requirePermission(ctx, uc.Repo, actor, workspace.ID, resource.ScopeID, AssignWorkspaceRoles); err != nil {
			return EffectiveAccess{}, err
		}
		if _, err := uc.Repo.MemberWorkspace(ctx, workspace.ID, subject.UserID); err != nil {
			return EffectiveAccess{}, err
		}
	}
	access := EffectiveAccess{UserID: subject.UserID, Resource: resource}
	state, err := uc.Repo.ActorAccess(ctx, subject, workspace.ID, resource.ScopeID)
	if errors.Is(err, Forbidden) {
		// A member whose Staff identity is disabled may do nothing.
		return access, nil
	}
	if err != nil {
		return EffectiveAccess{}, err
	}
	access.Decision = state.DecideOn(subject.UserID, resource)
	access.Permissions = uc.Catalog.effective(access.Decision, resource)
	return access, nil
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
