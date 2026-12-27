package biz

import (
	"context"
	"maps"
	"slices"
)

// restrictionWriter restricts scopes inside a transaction that has the workspace
// locked.
type restrictionWriter interface {
	workspaceAccessReader
	roleAssigner
	// SetRestricted stores whether assignments above the scope reach it.
	SetRestricted(ctx context.Context, workspaceID, scopeID string, restricted bool) error
}

// setRestricted restricts a project or folder, or opens it so that people inherit
// there again. Whether the actor may do that is checked by the caller.
//
// Somebody has to remain who can manage a restricted scope. An actor without
// roles at the scope itself therefore receives those that decided for them there,
// whose IDs setRestricted returns. Opening returns DelegationExceeded when it
// would give anybody more than the actor holds, as requireDelegable describes. Only
// grants that catalog gives a meaning in the scope concerned count for that, so
// whoever restricted a scope can usually open it again.
func setRestricted(ctx context.Context, w restrictionWriter, catalog WorkspaceCatalog, actorID, workspaceID, scopeID string, restricted bool) (copied []string, err error) {
	before, err := w.WorkspaceAccess(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if before.Scopes[scopeID].Restricted == restricted {
		return nil, nil
	}
	if restricted {
		copied = before.inheritedRoles(actorID, scopeID)
		for _, roleID := range copied {
			if err := w.AssignRole(ctx, workspaceID, RoleHolder{UserID: actorID, ScopeID: scopeID}, roleID); err != nil {
				return nil, err
			}
		}
	} else if err := requireDelegableWhere(before, before.withRestriction(scopeID, false), actorID, before.everyHolder(), catalog.countsIn); err != nil {
		return nil, err
	}
	return copied, w.SetRestricted(ctx, workspaceID, scopeID, restricted)
}

// inheritedRoles returns the IDs of the roles that decide for the user at the
// scope and are assigned above it.
func (s AccessState) inheritedRoles(userID, scopeID string) []string {
	from := s.decidingScope(userID, scopeID)
	if from.ID == scopeID {
		return nil
	}
	return s.Assignments[RoleHolder{UserID: userID, ScopeID: from.ID}]
}

// withRestriction returns s after the scope was restricted or opened.
func (s AccessState) withRestriction(scopeID string, restricted bool) AccessState {
	s.Scopes = maps.Clone(s.Scopes)
	scope := s.Scopes[scopeID]
	scope.Restricted = restricted
	s.Scopes[scopeID] = scope
	return s
}

// everyHolder returns the users who hold a role at any scope, and the open
// invitations that name one.
func (s AccessState) everyHolder() []string {
	users := map[string]bool{}
	for holder := range s.Assignments {
		users[holder.UserID] = true
	}
	return slices.Collect(maps.Keys(users))
}
