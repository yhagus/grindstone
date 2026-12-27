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
	// ActorWorkspaceAccess returns every scope of the workspace and what the actor
	// holds there. It fails as accessReader.ActorAccess does.
	ActorWorkspaceAccess(ctx context.Context, actor Actor, workspaceID string) (AccessState, error)
}

// Navigation returns the scopes that the actor reaches in the workspace and the
// ancestors of these, by ID. Every other scope is left out, so that its existence
// stays private. It fails as navigationReader.ActorWorkspaceAccess does.
func Navigation(ctx context.Context, r navigationReader, actor Actor, workspaceID string) ([]NavigationScope, error) {
	state, err := r.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return nil, err
	}
	return state.navigation(actor.UserID), nil
}

// navigation counts a scope as reached when the user may view all folders, pages
// or work items in it. A narrow condition does not reach a scope: it may hold for
// nothing there, and the user would learn of a scope without shared work.
func (s AccessState) navigation(userID string) []NavigationScope {
	found := map[string]NavigationScope{}
	add := func(id string, pathOnly bool) {
		scope := s.Scopes[id]
		found[id] = NavigationScope{ID: scope.ID, Kind: scope.Kind, ParentID: scope.ParentID, PathOnly: pathOnly}
	}
	for id, scope := range s.Scopes {
		if !slices.ContainsFunc([]string{ViewFolder, ViewPage, ViewWorkItem}, s.Decide(userID, id).Allows) {
			continue
		}
		add(id, false)
		for above := scope.ParentID; above != ""; above = s.Scopes[above].ParentID {
			if _, known := found[above]; known {
				break // Its own ancestors are there already.
			}
			add(above, true)
		}
	}
	return slices.SortedFunc(maps.Values(found), func(a, b NavigationScope) int { return cmp.Compare(a.ID, b.ID) })
}
