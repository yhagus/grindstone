package biz

import (
	"context"
	"errors"
	"strings"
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
	// ExpandedBranches are the IDs of the projects and folders that the member left
	// open, whether they still exist or not.
	ExpandedBranches []string
}

// DefaultNavigation returns the navigation of a member who never saved any.
func DefaultNavigation() WorkspaceNavigation {
	return WorkspaceNavigation{SidebarWidth: 316, CollapsedGroups: []string{}, HiddenSections: []string{}, SectionOrder: []string{}, Favorites: []Favorite{}, ExpandedBranches: []string{}}
}

// FavoriteType says what a favorite points to.
type FavoriteType string

const (
	// FavoriteDestination is a page of the workspace, with its name as the ID.
	FavoriteDestination FavoriteType = "destination"
	FavoriteProject     FavoriteType = "project"
	FavoriteFolder                   = FavoriteType(FolderNode)
	FavoriteList                     = FavoriteType(ListNode)
	FavoritePage                     = FavoriteType(PageResource)
)

// Favorite points to something a member pinned. Stored ones may point to what
// the member can no longer open.
type Favorite struct {
	Type FavoriteType
	ID   string
}

// canonical returns f with its ID as PostgreSQL writes it. The name of a
// destination stays as it is.
func (f Favorite) canonical() Favorite {
	if f.Type != FavoriteDestination {
		f.ID = strings.ToLower(f.ID)
	}
	return f
}

// favoriteAccess is what decides which favorites a member may open.
type favoriteAccess struct {
	userID string
	// state holds every scope of the workspace and what the member holds there.
	state AccessState
	// nodes are the folders and lists that the favorites name, by ID, as far as
	// the workspace has them.
	nodes map[string]Node
	// pages are likewise the pages.
	pages map[string]Page
}

// openTo reports whether the member may open what f points to. It is the only
// place that decides it: a new FavoriteType adds its check here. What does not
// exist and what the member may not open are alike.
func (f Favorite) openTo(member favoriteAccess) bool {
	state, userID := member.state, member.userID
	switch f.Type {
	case FavoriteDestination:
		switch f.ID {
		case "home", "inbox", "my-work", "work-items", "projects", "timesheets", "analytics", "members", "access", "trash":
			return true
		case "roles":
			return state.readsRoles(userID)
		case "workflows":
			return state.readsWorkflows(userID)
		case "work-item-settings":
			return state.Decide(userID, state.WorkspaceID).Allows(ConfigureWorkItems)
		case "recurring-work-items":
			return state.managesRecurringItems(userID)
		case "custom-fields":
			return state.Decide(userID, state.WorkspaceID).Allows(ManageFields)
		case "settings":
			return state.Decide(userID, state.WorkspaceID).Allows(UpdateWorkspace)
		case "automation":
			d := state.Decide(userID, state.WorkspaceID)
			return d.Allows(ViewAutomations) || d.Allows(ManageAutomations)
		}
	case FavoriteProject:
		return state.Scopes[f.ID].Kind == ProjectScope && state.Decide(userID, f.ID).Reaches()
	case FavoriteFolder, FavoriteList:
		n, found := member.nodes[f.ID]
		return found && FavoriteType(n.Kind) == f.Type && state.Decide(userID, n.ScopeID()).Reaches()
	case FavoritePage:
		p, found := member.pages[f.ID]
		return found && state.DecideOnPage(userID, p.PageAccess).Allows(ViewPage)
	}
	return false
}

// managesRecurringItems reports whether the user may manage the schedules of any place.
func (s AccessState) managesRecurringItems(userID string) bool {
	for scopeID := range s.Scopes {
		if s.Decide(userID, scopeID).Allows(ManageRecurringItems) {
			return true
		}
	}
	return s.Decide(userID, s.WorkspaceID).Allows(ManageRecurringItems)
}

// visibleTo returns n without the favorites that the actor may not open now,
// which openTo describes. It fails as navigationReader.ActorWorkspaceAccess does.
func (n WorkspaceNavigation) visibleTo(ctx context.Context, r favoriteReader, actor Actor, workspaceID string) (WorkspaceNavigation, error) {
	state, err := r.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return WorkspaceNavigation{}, err
	}
	var ids, pageIDs []string
	for _, f := range n.Favorites {
		switch f.Type {
		case FavoriteFolder, FavoriteList:
			ids = append(ids, f.ID)
		case FavoritePage:
			pageIDs = append(pageIDs, f.ID)
		}
	}
	member := favoriteAccess{userID: actor.UserID, state: state, nodes: map[string]Node{}, pages: map[string]Page{}}
	if len(pageIDs) > 0 {
		pages, err := r.PagesByID(ctx, workspaceID, pageIDs)
		if err != nil {
			return WorkspaceNavigation{}, err
		}
		for _, p := range pages {
			member.pages[p.ID] = p
		}
	}
	if len(ids) > 0 {
		nodes, err := r.NodesByID(ctx, workspaceID, ids)
		if err != nil {
			return WorkspaceNavigation{}, err
		}
		for _, node := range nodes {
			member.nodes[node.ID] = node
		}
	}
	open := []Favorite{}
	for _, f := range n.Favorites {
		if f.openTo(member) {
			open = append(open, f)
		}
	}
	n.Favorites = open
	return n, nil
}

// NavigationPatch holds the changes of a navigation. Nil leaves a field as it
// is, and a list replaces the former one.
type NavigationPatch struct {
	SidebarWidth                                  *int
	Collapsed                                     *bool
	CollapsedGroups, HiddenSections, SectionOrder *[]string
	Favorites                                     *[]Favorite
	ExpandedBranches                              *[]string
}

func (patch NavigationPatch) apply(n *WorkspaceNavigation) {
	replace(&n.SidebarWidth, patch.SidebarWidth)
	replace(&n.Collapsed, patch.Collapsed)
	replace(&n.CollapsedGroups, patch.CollapsedGroups)
	replace(&n.HiddenSections, patch.HiddenSections)
	replace(&n.SectionOrder, patch.SectionOrder)
	if patch.Favorites != nil {
		n.Favorites = make([]Favorite, len(*patch.Favorites))
		for i, f := range *patch.Favorites {
			n.Favorites[i] = f.canonical()
		}
	}
	if patch.ExpandedBranches != nil {
		n.ExpandedBranches = make([]string, len(*patch.ExpandedBranches))
		for i, id := range *patch.ExpandedBranches {
			n.ExpandedBranches[i] = strings.ToLower(id)
		}
	}
}

// favoriteReader reads what decides which favorites an actor may open.
type favoriteReader interface {
	navigationReader
	// NodesByID returns the folders and lists of the workspace with ids, in any
	// order. It leaves out an ID that the workspace does not have, also one that is
	// no UUID.
	NodesByID(ctx context.Context, workspaceID string, ids []string) ([]Node, error)
	// PagesByID is NodesByID for pages.
	PagesByID(ctx context.Context, workspaceID string, ids []string) ([]Page, error)
}

// NavigationSnapshot reads the navigation of a member and what decides access to
// their favorites at one moment.
type NavigationSnapshot interface {
	favoriteReader
	// Navigation returns what the member saved, DefaultNavigation when that is
	// nothing.
	Navigation(ctx context.Context, workspaceID, userID string) (WorkspaceNavigation, error)
}

// NavigationRepo stores the navigation of members until their membership ends.
type NavigationRepo interface {
	memberWorkspaceReader
	WithNavigationSnapshot(context.Context, func(NavigationSnapshot) error) error
	WithNavigationTransaction(context.Context, func(NavigationWriter) error) error
}

// NavigationWriter changes the navigation of a member inside one transaction.
type NavigationWriter interface {
	workspaceLocker
	favoriteReader
	// LockNavigation returns what NavigationSnapshot.Navigation does, locked until
	// the transaction ends. Call it after LockForChange, which keeps the membership.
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
	var visible WorkspaceNavigation
	err := uc.Repo.WithNavigationSnapshot(ctx, func(r NavigationSnapshot) error {
		n, err := r.Navigation(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		visible, err = n.visibleTo(ctx, r, actor, workspaceID)
		return err
	})
	if err != nil {
		return WorkspaceNavigation{}, uc.hideFromOthers(ctx, actor, workspaceID, err)
	}
	return visible, nil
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
		n, err := w.LockNavigation(ctx, workspace.ID, actor.UserID)
		if err != nil {
			return err
		}
		patch.apply(&n)
		visible, err = n.visibleTo(ctx, w, actor, workspace.ID)
		if err != nil {
			return err
		}
		// Stored favorites may be out of reach, but new ones may not.
		if patch.Favorites != nil && len(visible.Favorites) < len(n.Favorites) {
			return UnknownFavorite
		}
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
