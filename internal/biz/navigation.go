package biz

import (
	"cmp"
	"context"
	"maps"
	"slices"
)

// NavigationScope is a scope that a user finds on the way to what they may see.
type NavigationScope struct {
	ID   string
	Kind ScopeKind
	// ParentID is empty for the whole workspace. The parent is part of the same
	// navigation.
	ParentID string
	// PathOnly is set for a scope that the user may not look into. Show nothing
	// about it but its place above the scopes that they reach.
	PathOnly bool
}

// navigationReader reads what one actor holds in a whole workspace.
type navigationReader interface {
	// ActorWorkspaceAccess returns every scope of the workspace that is not in the
	// Trash, and what the actor holds there. It fails as accessReader.ActorAccess
	// does.
	ActorWorkspaceAccess(ctx context.Context, actor Actor, workspaceID string) (AccessState, error)
}

// Navigation returns the scopes that the actor reaches in the workspace and the
// ancestors of these, by ID. Every other scope is left out, so that its existence
// stays private.
//
// holding are the IDs of the scopes with work items that the actor may view, as
// data.VisibleRecords finds them. They lead to an item that the actor may view
// only because they created it or are assigned to it. Read both from one
// snapshot. Navigation fails as navigationReader.ActorWorkspaceAccess does.
func Navigation(ctx context.Context, r navigationReader, actor Actor, workspaceID string, holding []string) ([]NavigationScope, error) {
	state, err := r.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return nil, err
	}
	return state.navigation(actor.UserID, holding), nil
}

// reachedScopes returns the IDs of the scopes that the user reaches, as Decision.Reaches
// describes. Only of these they may know the names.
func (s AccessState) reachedScopes(userID string) []string {
	reached := []string{}
	for id := range s.Scopes {
		if s.Decide(userID, id).Reaches() {
			reached = append(reached, id)
		}
	}
	return reached
}

// navigation holds the scopes that the user reaches, as Decision.Reaches
// describes, and the path to them. Those in holding appear as part of the path to
// their items.
func (s AccessState) navigation(userID string, holding []string) []NavigationScope {
	found := map[string]NavigationScope{}
	add := func(id string, pathOnly bool) {
		scope := s.Scopes[id]
		found[id] = NavigationScope{ID: scope.ID, Kind: scope.Kind, ParentID: scope.ParentID, PathOnly: pathOnly}
	}
	// addPath adds the scope with id and those above it that are missing.
	addPath := func(id string) {
		for ; id != ""; id = s.Scopes[id].ParentID {
			if _, known := found[id]; known {
				return // Its own ancestors are there already.
			}
			add(id, true)
		}
	}
	for id, scope := range s.Scopes {
		if s.Decide(userID, id).Reaches() {
			add(id, false)
			addPath(scope.ParentID)
		}
	}
	for _, id := range holding {
		addPath(id)
	}
	return slices.SortedFunc(maps.Values(found), func(a, b NavigationScope) int { return cmp.Compare(a.ID, b.ID) })
}
