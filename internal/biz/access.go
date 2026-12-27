package biz

import (
	"context"
	"maps"
)

// Actor is the user for whom an operation runs, under one of their identities.
type Actor struct {
	UserID   string
	Identity IdentityType
}

// ScopeKind tells what part of a workspace a scope is.
type ScopeKind string

const (
	WorkspaceScope ScopeKind = "workspace"
	ProjectScope   ScopeKind = "project"
	FolderScope    ScopeKind = "folder"
)

// Scope is a part of a workspace where roles can be assigned. The scope of the
// whole workspace has the ID of the workspace.
type Scope struct {
	ID   string
	Kind ScopeKind
	// ParentID is empty for the whole workspace.
	ParentID string
	// Restricted ends inheritance: assignments above it do not reach it.
	Restricted bool
}

// Assignee is a user at one scope.
type Assignee struct{ UserID, ScopeID string }

// AccessState is what decides access in a workspace at one moment. It may cover
// only some scopes and users, as whoever returns it says.
type AccessState struct {
	WorkspaceID, OwnerID string
	Scopes               map[string]Scope
	Roles                map[string]WorkspaceRole
	// Assignments holds the IDs of the assigned roles in order. An assignee
	// without roles has no entry.
	Assignments map[Assignee][]string
}

// accessReader reads the state that decides what one actor may do.
type accessReader interface {
	// ActorAccess returns the scope with scopeID, those above it and what the
	// actor holds there. It returns NotFound when the workspace has no such
	// scope, and Forbidden unless the actor is a member who acts under an enabled
	// Staff identity.
	ActorAccess(ctx context.Context, actor Actor, workspaceID, scopeID string) (AccessState, error)
}

// Decision is what a user may do in a scope.
type Decision struct {
	// Scope is the one whose assignment decides. It is empty when none does.
	Scope Scope
	// Roles are those assigned there. Any grant of one of them counts.
	Roles []WorkspaceRole
	// Recovery is set for the owner in the scope of the whole workspace, where
	// they can manage and assign roles whatever they hold.
	Recovery bool
}

// Allows reports whether d permits the action on everything in the scope.
func (d Decision) Allows(permission string) bool {
	if d.Recovery && (permission == ManageWorkspaceRoles || permission == AssignWorkspaceRoles) {
		return true
	}
	return rolesGrant(d.Roles).covers(Grant{Permission: permission, Condition: ConditionAll})
}

func rolesGrant(roles []WorkspaceRole) grantSet {
	set := grantSet{}
	for _, r := range roles {
		maps.Copy(set, newGrantSet(r.Grants))
	}
	return set
}

// Decide resolves the access of the user in the scope with scopeID. The nearest
// scope with an assignment decides alone, and a restricted one ends the search.
func (s AccessState) Decide(userID, scopeID string) Decision {
	scope := s.decidingScope(userID, scopeID)
	return Decision{Scope: scope, Roles: s.assigned(userID, scope.ID),
		Recovery: userID == s.OwnerID && scopeID == s.WorkspaceID}
}

// decidingScope returns the empty scope when no assignment reaches scopeID.
func (s AccessState) decidingScope(userID, scopeID string) Scope {
	// No path is longer than the number of scopes, even if one led in a circle.
	for range s.Scopes {
		scope, found := s.Scopes[scopeID]
		if !found {
			break
		}
		if len(s.Assignments[Assignee{userID, scope.ID}]) > 0 {
			return scope
		}
		if scope.Restricted {
			break
		}
		scopeID = scope.ParentID
	}
	return Scope{}
}

func (s AccessState) assigned(userID, scopeID string) []WorkspaceRole {
	var roles []WorkspaceRole
	for _, id := range s.Assignments[Assignee{userID, scopeID}] {
		roles = append(roles, s.Roles[id])
	}
	return roles
}

// withRole returns s after the role with the ID of r changed to r.
func (s AccessState) withRole(r WorkspaceRole) AccessState {
	s.Roles = maps.Clone(s.Roles)
	s.Roles[r.ID] = r
	return s
}

// withAssignment returns s after roleIDs replaced what the assignee holds.
func (s AccessState) withAssignment(to Assignee, roleIDs []string) AccessState {
	s.Assignments = maps.Clone(s.Assignments)
	delete(s.Assignments, to)
	if len(roleIDs) > 0 {
		s.Assignments[to] = roleIDs
	}
	return s
}

// requirePermission returns Forbidden unless the actor holds one of permissions
// in the scope. It fails as accessReader.ActorAccess does.
func requirePermission(ctx context.Context, r accessReader, actor Actor, workspaceID, scopeID string, permissions ...string) error {
	state, err := r.ActorAccess(ctx, actor, workspaceID, scopeID)
	if err != nil {
		return err
	}
	decision := state.Decide(actor.UserID, scopeID)
	for _, permission := range permissions {
		if decision.Allows(permission) {
			return nil
		}
	}
	return Forbidden
}

// requireDelegable returns DelegationExceeded when the change from before to
// after gives one of the users with userIDs a grant in any scope that neither
// they nor the actor held there. Both states have to cover the workspace.
func requireDelegable(before, after AccessState, actorID string, userIDs []string) error {
	// sources are the scopes that decide for the user before and after, and for
	// the actor. Scopes with the same sources have the same answer.
	type sources struct{ before, after, actor string }
	for _, userID := range userIDs {
		checked := map[sources]bool{}
		for scopeID := range before.Scopes {
			from := sources{before.decidingScope(userID, scopeID).ID, after.decidingScope(userID, scopeID).ID, before.decidingScope(actorID, scopeID).ID}
			if checked[from] {
				continue
			}
			checked[from] = true
			had, own := rolesGrant(before.assigned(userID, from.before)), rolesGrant(before.assigned(actorID, from.actor))
			for grant := range rolesGrant(after.assigned(userID, from.after)) {
				if !had.covers(grant) && !own.covers(grant) {
					return DelegationExceeded
				}
			}
		}
	}
	return nil
}
