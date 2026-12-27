package biz

import (
	"context"
	"errors"
)

// WorkspaceNavigation is how a member arranged the sidebar of one workspace. The names
// of groups and sections belong to the web application.
type WorkspaceNavigation struct {
	// SidebarWidth is in CSS pixels.
	SidebarWidth                                  int
	Collapsed                                     bool
	CollapsedGroups, HiddenSections, SectionOrder []string
	// Favorites are in the order of the member.
	Favorites []Favorite
}

// DefaultNavigation returns the navigation of a member who never saved any.
func DefaultNavigation() WorkspaceNavigation {
	return WorkspaceNavigation{SidebarWidth: 240, CollapsedGroups: []string{}, HiddenSections: []string{}, SectionOrder: []string{}, Favorites: []Favorite{}}
}

// FavoriteType says what a favorite points to.
type FavoriteType string

// FavoriteDestination is a page of the workspace, with its name as the ID.
const FavoriteDestination FavoriteType = "destination"

// Favorite points to something a member pinned. Stored ones may point to what
// the member can no longer open.
type Favorite struct {
	Type FavoriteType
	ID   string
}

// openTo reports whether the member with userID may open what f points to. state
// holds every scope of the workspace and what the member holds there. It is the
// only place that decides it: a new FavoriteType adds its check here. What does
// not exist and what the member may not open are alike.
func (f Favorite) openTo(userID string, state AccessState) bool {
	if f.Type != FavoriteDestination {
		return false
	}
	switch f.ID {
	case "home", "members", "access":
		return true
	case "roles":
		return state.readsRoles(userID)
	case "settings":
		return state.Decide(userID, state.WorkspaceID).Allows(UpdateWorkspace)
	default:
		return false
	}
}

// visibleTo returns n without the favorites that the member with userID may not
// open in state, which openTo describes.
func (n WorkspaceNavigation) visibleTo(userID string, state AccessState) WorkspaceNavigation {
	open := []Favorite{}
	for _, f := range n.Favorites {
		if f.openTo(userID, state) {
			open = append(open, f)
		}
	}
	n.Favorites = open
	return n
}

// NavigationPatch holds the changes of a navigation. Nil leaves a field as it
// is, and a list replaces the former one.
type NavigationPatch struct {
	SidebarWidth                                  *int
	Collapsed                                     *bool
	CollapsedGroups, HiddenSections, SectionOrder *[]string
	Favorites                                     *[]Favorite
}

func (patch NavigationPatch) apply(n *WorkspaceNavigation) {
	replace(&n.SidebarWidth, patch.SidebarWidth)
	replace(&n.Collapsed, patch.Collapsed)
	replace(&n.CollapsedGroups, patch.CollapsedGroups)
	replace(&n.HiddenSections, patch.HiddenSections)
	replace(&n.SectionOrder, patch.SectionOrder)
	replace(&n.Favorites, patch.Favorites)
}

// NavigationRepo stores the navigation of members until their membership ends.
type NavigationRepo interface {
	navigationReader
	memberWorkspaceReader
	// Navigation returns what the member saved, DefaultNavigation when that is
	// nothing.
	Navigation(ctx context.Context, workspaceID, userID string) (WorkspaceNavigation, error)
	WithNavigationTransaction(context.Context, func(NavigationWriter) error) error
}

// NavigationWriter changes the navigation of a member inside one transaction.
type NavigationWriter interface {
	workspaceLocker
	navigationReader
	// LockNavigation returns what Navigation does, locked until the transaction
	// ends. Call it after LockForChange, which keeps the membership.
	LockNavigation(ctx context.Context, workspaceID, userID string) (WorkspaceNavigation, error)
	// SaveNavigation replaces the navigation that LockNavigation returned.
	SaveNavigation(ctx context.Context, workspaceID, userID string, n WorkspaceNavigation) error
}

// NavigationUsecase shows and changes how a member arranged a workspace. Its
// operations return NotFound to anyone who is not a member. A navigation is
// personal and affects nobody else, so the audit trail does not record it.
type NavigationUsecase struct {
	Repo NavigationRepo
}

// Navigation returns the navigation of the actor, without the favorites they may
// not open now.
func (uc NavigationUsecase) Navigation(ctx context.Context, actor Actor, workspaceID string) (WorkspaceNavigation, error) {
	n, err := uc.Repo.Navigation(ctx, workspaceID, actor.UserID)
	if err != nil {
		return WorkspaceNavigation{}, err
	}
	state, err := uc.Repo.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return WorkspaceNavigation{}, uc.hideFromOthers(ctx, actor, workspaceID, err)
	}
	return n.visibleTo(actor.UserID, state), nil
}

// Update applies patch to the navigation of the actor and returns it as
// Navigation does. It returns UnknownFavorite for a favorite that does not exist
// or that the actor may not open, without telling which.
func (uc NavigationUsecase) Update(ctx context.Context, actor Actor, workspaceID string, patch NavigationPatch) (WorkspaceNavigation, error) {
	var visible WorkspaceNavigation
	err := uc.Repo.WithNavigationTransaction(ctx, func(w NavigationWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		state, err := w.ActorWorkspaceAccess(ctx, actor, workspace.ID)
		if err != nil {
			return err
		}
		if patch.Favorites != nil {
			for _, f := range *patch.Favorites {
				if !f.openTo(actor.UserID, state) {
					return UnknownFavorite
				}
			}
		}
		n, err := w.LockNavigation(ctx, workspace.ID, actor.UserID)
		if err != nil {
			return err
		}
		patch.apply(&n)
		visible = n.visibleTo(actor.UserID, state)
		return w.SaveNavigation(ctx, workspace.ID, actor.UserID, n)
	})
	if err != nil {
		return WorkspaceNavigation{}, uc.hideFromOthers(ctx, actor, workspaceID, err)
	}
	return visible, nil
}

// hideFromOthers returns err, or NotFound in place of Forbidden unless the actor
// is a member. Checks of access return Forbidden also to someone whose
// membership or account ended, whom this operation tells nothing. A member whose
// Staff identity was disabled meanwhile keeps Forbidden.
func (uc NavigationUsecase) hideFromOthers(ctx context.Context, actor Actor, workspaceID string, err error) error {
	if !errors.Is(err, Forbidden) {
		return err
	}
	if _, notMember := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID); notMember != nil {
		return notMember
	}
	return err
}
