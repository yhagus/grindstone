package biz

import "context"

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

// openTo reports whether the member of workspace with userID may open what f
// points to. It is the only place that decides it: a new FavoriteType adds its
// check here. What does not exist and what the member may not open are alike.
func (f Favorite) openTo(userID string, workspace Workspace) bool {
	if f.Type != FavoriteDestination {
		return false
	}
	switch f.ID {
	case "home", "members":
		return true
	case "settings":
		return workspace.OwnerID == userID
	default:
		return false
	}
}

// visibleTo returns n without the favorites that the member of workspace with
// userID may not open now.
func (n WorkspaceNavigation) visibleTo(userID string, workspace Workspace) WorkspaceNavigation {
	open := []Favorite{}
	for _, f := range n.Favorites {
		if f.openTo(userID, workspace) {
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
	// MemberWorkspace returns the workspace with id to a member and NotFound to
	// anyone else.
	MemberWorkspace(ctx context.Context, id, userID string) (Workspace, error)
	// Navigation returns what the member saved, DefaultNavigation when that is
	// nothing.
	Navigation(ctx context.Context, workspaceID, userID string) (WorkspaceNavigation, error)
	// ChangeNavigation runs change on the navigation of the member and saves it,
	// unless change returns an error, which it passes on. The workspace stays
	// locked meanwhile, so its owner stays the one that change sees, and each
	// change starts from the result of the previous one. It returns NotFound to
	// anyone who is not a member.
	ChangeNavigation(ctx context.Context, workspaceID, userID string, change func(Workspace, *WorkspaceNavigation) error) error
}

// NavigationUsecase shows and changes how a member arranged a workspace. Its
// operations return NotFound to anyone who is not a member. A navigation is
// personal and affects nobody else, so the audit trail does not record it.
type NavigationUsecase struct {
	Repo NavigationRepo
}

// Navigation returns the navigation of the member with userID, without the
// favorites they may not open now.
func (uc NavigationUsecase) Navigation(ctx context.Context, userID, workspaceID string) (WorkspaceNavigation, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, userID)
	if err != nil {
		return WorkspaceNavigation{}, err
	}
	n, err := uc.Repo.Navigation(ctx, workspaceID, userID)
	if err != nil {
		return WorkspaceNavigation{}, err
	}
	return n.visibleTo(userID, workspace), nil
}

// Update applies patch to the navigation of the member with userID and returns
// it as Navigation does. It returns UnknownFavorite for a favorite that does
// not exist or that the member may not open, without telling which.
func (uc NavigationUsecase) Update(ctx context.Context, userID, workspaceID string, patch NavigationPatch) (WorkspaceNavigation, error) {
	var visible WorkspaceNavigation
	err := uc.Repo.ChangeNavigation(ctx, workspaceID, userID, func(workspace Workspace, n *WorkspaceNavigation) error {
		if patch.Favorites != nil {
			for _, f := range *patch.Favorites {
				if !f.openTo(userID, workspace) {
					return UnknownFavorite
				}
			}
		}
		patch.apply(n)
		visible = n.visibleTo(userID, workspace)
		return nil
	})
	if err != nil {
		return WorkspaceNavigation{}, err
	}
	return visible, nil
}
