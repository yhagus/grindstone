package biz

import (
	"context"
	"errors"
	"maps"
	"slices"
	"time"
)

// PageVisibility says who can open a page.
type PageVisibility string

const (
	// InheritedPage follows the page above it, and the roles in its folder or project when
	// no page above it chose an audience of its own.
	InheritedPage PageVisibility = "inherited"
	// PrivatePage is for its owner alone.
	PrivatePage PageVisibility = "private"
	// RestrictedPage is for its owner and the people selected for it.
	RestrictedPage PageVisibility = "restricted"
)

// pagePermissions are what somebody can hold on a page, in the order of the catalog.
// CreatePage lets them add a page directly below it. Publishing is none of them, see
// AccessState.publishesPage.
var pagePermissions = []string{ViewPage, CreatePage, CommentPage, EditPage, SharePage, DeletePage}

// Page is a document of a workspace. It lies directly in a project or folder, or below
// another page, and keeps its ID wherever it goes.
type Page struct {
	ID, WorkspaceID, ProjectID string
	// ParentID is the page above it, empty for one that lies directly in its scope.
	ParentID    string
	Title, Icon string
	Visibility  PageVisibility
	PageAccess
	// OwnerName is empty like OwnerID.
	OwnerName string
	CreatedAt time.Time
	// UpdatedAt is later after every change of the page itself, a move included. The
	// pages around and below it keep theirs.
	UpdatedAt time.Time
}

// PageAccess is what decides about access to a page besides the roles of a workspace, see
// AccessState.DecideOnPage.
type PageAccess struct {
	// ScopeID is the folder that holds the page, directly or through the pages above it, or
	// the project when no folder does.
	ScopeID string `json:"scopeId"`
	// OwnerID is empty once the account of the owner is deleted.
	OwnerID string `json:"ownerId,omitempty"`
	// Audience is that of the nearest page that does not inherit, the page itself included.
	// It is nil when there is none.
	Audience *PageAudience `json:"audience,omitempty"`
}

// PageAudience is who can open a private or restricted page and what inherits from it.
type PageAudience struct {
	PageID  string `json:"pageId"`
	OwnerID string `json:"ownerId,omitempty"`
	// People holds what each person selected for a restricted page may do, ViewPage
	// included, by the ID of the user.
	People map[string][]string `json:"people,omitempty"`
}

// audienceID returns the ID of the page that chose the audience, empty when none did.
func (a PageAccess) audienceID() string {
	if a.Audience == nil {
		return ""
	}
	return a.Audience.PageID
}

// PageRights are the names of the permissions that somebody holds on a page, in the order
// of the catalog. Without ViewPage there are none.
type PageRights []string

// Allows reports whether r contains the permission.
func (r PageRights) Allows(permission string) bool { return slices.Contains(r, permission) }

// DecideOnPage resolves what the user, who is a member, may do on a page. Without an audience the roles at
// its scope decide, as DecideOn describes. An audience replaces them: its owner may do
// everything, whoever is selected what was selected, and nobody else anything, whatever
// their roles are. Editing includes adding pages below. The owner of a page that they can
// open may do everything with it.
//
// data.VisiblePages repeats these rules in SQL. Change both together.
func (s AccessState) DecideOnPage(userID string, a PageAccess) PageRights {
	var allows func(permission string) bool
	switch {
	case a.Audience == nil:
		allows = s.Decide(userID, a.ScopeID).Allows
	case a.Audience.OwnerID == userID:
		return slices.Clone(pagePermissions)
	default:
		selected := a.Audience.People[userID]
		allows = func(permission string) bool {
			if permission == CreatePage {
				permission = EditPage
			}
			return slices.Contains(selected, permission)
		}
	}
	switch {
	case !allows(ViewPage):
		return nil
	case a.OwnerID == userID:
		return slices.Clone(pagePermissions)
	}
	return slices.DeleteFunc(slices.Clone(pagePermissions), func(p string) bool { return !allows(p) })
}

// PageAccessReader reads one page and what decides about access to it.
type PageAccessReader interface {
	accessReader
	memberWorkspaceReader
	// Page returns the page with id of the workspace, or NotFound, also for one in the
	// Trash. It does not ask whether the caller may see it.
	Page(ctx context.Context, workspaceID, id string) (Page, error)
}

// RequirePage returns the page with id and what the actor may do on it now. It returns
// NotFound when they are no member or may not view the page, like for one that does not
// exist, and Forbidden unless they hold every one of permissions there or when they do not act under an
// enabled Staff identity. Everything that shows or changes a page or what belongs to it
// asks here, a connection that stays open again after each change of access.
//
// Read from one snapshot, or in a transaction after LockForChange, so that the page and the rights belong
// to the same moment.
func RequirePage(ctx context.Context, r PageAccessReader, actor Actor, workspaceID, id string, permissions ...string) (Page, PageRights, error) {
	workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return Page{}, nil, err
	}
	page, err := r.Page(ctx, workspace.ID, id)
	if err != nil {
		return Page{}, nil, err
	}
	state, err := r.ActorAccess(ctx, actor, workspace.ID, page.ScopeID)
	if err != nil {
		return Page{}, nil, err
	}
	rights := state.DecideOnPage(actor.UserID, page.PageAccess)
	if !rights.Allows(ViewPage) {
		return Page{}, nil, NotFound
	}
	for _, permission := range permissions {
		if !rights.Allows(permission) {
			return Page{}, nil, Forbidden
		}
	}
	return page, rights, nil
}

// PagePlace is what directly contains a page: a project, a folder or another page.
type PagePlace struct {
	Kind ResourceKind
	ID   string
}

// Place returns what directly contains p.
func (p Page) Place() PagePlace {
	switch {
	case p.ParentID != "":
		return PagePlace{PageResource, p.ParentID}
	case p.ScopeID != p.ProjectID:
		return PagePlace{FolderResource, p.ScopeID}
	default:
		return PagePlace{ProjectResource, p.ProjectID}
	}
}

// in returns p at the place of another page or scope, which holder describes as a Page: its
// ProjectID, PageAccess and ID, empty for a scope. A page that inherits gets its audience there.
func (p Page) in(holder Page) Page {
	p.ProjectID, p.ScopeID, p.ParentID = holder.ProjectID, holder.ScopeID, holder.ID
	if p.Visibility == InheritedPage {
		p.Audience = holder.Audience
	}
	return p
}

// pageHolder returns the page that directly contains p, or what stands for its scope, as
// Page.in describes.
func pageHolder(ctx context.Context, r PageAccessReader, p Page) (Page, error) {
	if p.ParentID == "" {
		return Page{ProjectID: p.ProjectID, PageAccess: PageAccess{ScopeID: p.ScopeID}}, nil
	}
	return r.Page(ctx, p.WorkspaceID, p.ParentID)
}

// requirePagePlace returns what stands for the place, as Page.in describes, when the actor
// may add pages there. It returns UnknownPagePlace unless they can open the place, and
// Forbidden when they may not add pages.
func requirePagePlace(ctx context.Context, r PageAccessReader, actor Actor, workspaceID string, place PagePlace) (Page, error) {
	if place.Kind == PageResource {
		holder, _, err := RequirePage(ctx, r, actor, workspaceID, place.ID, CreatePage)
		if errors.Is(err, NotFound) {
			return Page{}, UnknownPagePlace
		}
		return holder, err
	}
	state, err := r.ActorAccess(ctx, actor, workspaceID, place.ID)
	if errors.Is(err, NotFound) {
		return Page{}, UnknownPagePlace
	}
	if err != nil {
		return Page{}, err
	}
	decision := state.Decide(actor.UserID, place.ID)
	switch {
	case ResourceKind(state.Scopes[place.ID].Kind) != place.Kind || !decision.Reaches():
		return Page{}, UnknownPagePlace
	case !decision.Allows(ViewPage) || !decision.Allows(CreatePage):
		return Page{}, Forbidden
	}
	return Page{ProjectID: state.projectOf(place.ID), PageAccess: PageAccess{ScopeID: place.ID}}, nil
}

// requirePageDelegable returns DelegationExceeded when the change of a page from before to
// after gives anybody a permission on it that neither they nor the actor held there. The
// actor may share the page as it was before. s covers the workspace.
func (s AccessState) requirePageDelegable(actorID string, before, after PageAccess) error {
	own := s.DecideOnPage(actorID, before)
	users := s.everyHolder()
	if after.Audience != nil {
		for userID := range after.Audience.People {
			users = append(users, userID)
		}
	}
	for _, userID := range append(users, after.OwnerID) {
		had := s.DecideOnPage(userID, before)
		for _, permission := range s.DecideOnPage(userID, after) {
			// Only their own page gives the owner more, which nobody hands out.
			if userID != after.OwnerID && !had.Allows(permission) && !own.Allows(permission) {
				return DelegationExceeded
			}
		}
	}
	return nil
}

// sameAudience reports whether the same users can view a page before and after. Where a
// PageAudience decides, they also have to hold the same there. s covers the workspace.
func (s AccessState) sameAudience(before, after PageAccess) bool {
	users := s.everyHolder()
	for _, a := range []PageAccess{before, after} {
		if a.Audience != nil {
			users = slices.AppendSeq(append(users, a.Audience.OwnerID), maps.Keys(a.Audience.People))
		}
	}
	byRoles := before.Audience == nil && after.Audience == nil
	return !slices.ContainsFunc(users, func(userID string) bool {
		had, has := s.DecideOnPage(userID, before), s.DecideOnPage(userID, after)
		return had.Allows(ViewPage) != has.Allows(ViewPage) || !byRoles && !slices.Equal(had, has)
	})
}

// pageMoveReader reads what decides whether a page may go to another place.
type pageMoveReader interface {
	PageAccessReader
	workspaceAccessReader
	pageBranchReader
}

// pageBranchReader reads what is below a page.
type pageBranchReader interface {
	// PagesBelow returns every page below the one with id at any depth, also those in the Trash.
	PagesBelow(ctx context.Context, workspaceID, id string) ([]PlacedPage, error)
}

// requirePageMove returns nil when the actor, who holds rights on page, may take it with everything
// below to where after decides about it. When its audience is another one there, that needs the
// right to share it and has the limit of requirePageDelegable. It returns PageOwnerExcluded when
// somebody else could not view a page of theirs any more, be it this one or one below. The latter
// inherits then, so it is no news to the actor.
func requirePageMove(ctx context.Context, r pageMoveReader, actor Actor, page Page, rights PageRights, after PageAccess) error {
	before := page.PageAccess
	if before.audienceID() == after.audienceID() && (before.Audience != nil || before.ScopeID == after.ScopeID) {
		return nil
	}
	state, err := r.WorkspaceAccess(ctx, page.WorkspaceID)
	if err != nil {
		return err
	}
	if state.sameAudience(before, after) {
		return nil
	}
	if !rights.Allows(SharePage) {
		return Forbidden
	}
	if err := state.requirePageDelegable(actor.UserID, before, after); err != nil {
		return err
	}
	below, err := r.PagesBelow(ctx, page.WorkspaceID, page.ID)
	if err != nil {
		return err
	}
	owners := []string{page.OwnerID}
	for _, p := range below {
		if p.audienceID() == before.audienceID() {
			owners = append(owners, p.OwnerID)
		}
	}
	slices.Sort(owners)
	for _, ownerID := range slices.Compact(owners) {
		if ownerID == "" || ownerID == actor.UserID || !state.DecideOnPage(ownerID, before).Allows(ViewPage) || state.DecideOnPage(ownerID, after).Allows(ViewPage) {
			continue
		}
		// Pages keep an owner who left the workspace, and who can view none of them.
		_, err := r.MemberWorkspace(ctx, page.WorkspaceID, ownerID)
		if err == nil {
			return PageOwnerExcluded
		}
		if !errors.Is(err, NotFound) {
			return err
		}
	}
	return nil
}

// ReachedPage is a page with what the user who asked may do there.
type ReachedPage struct {
	Page
	Rights PageRights
	// Ancestors lead from the project down to the parent.
	Ancestors []PageAncestor
	// Publication says who else can read the page.
	Publication PublicationState
}

// PageAncestor is a project, folder or page that contains a page.
type PageAncestor struct {
	ID   string
	Kind ResourceKind
	// PathOnly is set for one that the user may not open. Name and Identifier are empty
	// then.
	PathOnly bool
	Name     string
	// Identifier is empty for anything but a project.
	Identifier string
}

// pagePathReader reads what the breadcrumbs of pages show, and who else can read the pages.
type pagePathReader interface {
	PageAccessReader
	navigationReader
	projectLister
	publicationReader
	// Nodes is treeReader.Nodes.
	Nodes(ctx context.Context, workspaceID, projectID string) ([]Node, error)
	// PagesAbove returns the pages that contain one of those with ids at any depth, by ID.
	// The latter are among them only when they contain another one.
	PagesAbove(ctx context.Context, workspaceID string, ids []string) (map[string]Page, error)
}

// reachPages returns pages, which the actor may view, with their ancestors and publications.
func reachPages(ctx context.Context, r pagePathReader, catalog WorkspaceCatalog, actor Actor, workspaceID string, pages ...Page) ([]ReachedPage, error) {
	if len(pages) == 0 {
		return nil, nil
	}
	state, err := r.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return nil, err
	}
	projects, err := r.AllProjects(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	projectID := pages[0].ProjectID
	ids := make([]string, len(pages))
	for i, p := range pages {
		ids[i] = p.ID
		if p.ProjectID != projectID {
			projectID = ""
		}
	}
	nodes, err := r.Nodes(ctx, workspaceID, projectID)
	if err != nil {
		return nil, err
	}
	above, err := r.PagesAbove(ctx, workspaceID, ids)
	if err != nil {
		return nil, err
	}
	publications, err := state.pagePublications(ctx, r, actor.UserID, workspaceID, pages)
	if err != nil {
		return nil, err
	}
	tree := newActorTree(actor.UserID, catalog, state, projects, nodes, nil)
	reached := make([]ReachedPage, len(pages))
	for i, p := range pages {
		reached[i] = ReachedPage{Page: p, Rights: state.DecideOnPage(actor.UserID, p.PageAccess), Ancestors: tree.pageAncestors(p, above), Publication: publications[p.ID]}
	}
	return reached, nil
}

// pageAncestors returns what contains p, from the project down. above holds the pages.
func (t actorTree) pageAncestors(p Page, above map[string]Page) []PageAncestor {
	root := Node{ProjectID: p.ProjectID}
	if p.ScopeID != p.ProjectID {
		root.ParentID = p.ScopeID
	}
	var found []PageAncestor
	for _, a := range t.ancestors(root) {
		found = append(found, PageAncestor{ID: a.ID, Kind: ResourceKind(a.Kind), PathOnly: a.PathOnly, Name: a.Name, Identifier: a.Identifier})
	}
	scopes := len(found)
	for parent, below := above[p.ParentID]; below; parent, below = above[parent.ParentID] {
		a := PageAncestor{ID: parent.ID, Kind: PageResource, PathOnly: !t.access.DecideOnPage(t.actorID, parent.PageAccess).Allows(ViewPage)}
		if !a.PathOnly {
			a.Name = parent.Title
		}
		found = slices.Insert(found, scopes, a)
	}
	return found
}

// TreePage is a page in a WorkspaceTree. With PathOnly the user may not open it, and only its ID and
// place are set, because it leads to one that they may open.
type TreePage struct {
	Page
	PathOnly bool
	Rights   PageRights
}

// pageTree holds the pages of a workspace that one actor finds.
type pageTree struct {
	actorID string
	access  AccessState
	// seen are those that the actor may view, and above the others that contain one.
	seen, above map[string]bool
	// inside are the pages that a project, folder or page directly contains, by its ID.
	inside map[string][]Page
}

func newPageTree(actorID string, access AccessState, pages []Page) pageTree {
	t := pageTree{actorID: actorID, access: access, seen: map[string]bool{}, above: map[string]bool{}, inside: map[string][]Page{}}
	byID := map[string]Page{}
	for _, p := range pages {
		byID[p.ID] = p
		t.inside[p.Place().ID] = append(t.inside[p.Place().ID], p)
	}
	for _, p := range pages {
		if !access.DecideOnPage(actorID, p.PageAccess).Allows(ViewPage) {
			continue
		}
		t.seen[p.ID] = true
		for id := p.ParentID; id != "" && !t.above[id]; id = byID[id].ParentID {
			t.above[id] = true
		}
	}
	return t
}

// scopes returns the IDs of the folders and projects that hold a page which the actor may
// view.
func (t pageTree) scopes() []string {
	var ids []string
	for _, held := range t.inside {
		for _, p := range held {
			if t.seen[p.ID] {
				ids = append(ids, p.ScopeID)
			}
		}
	}
	return ids
}

// below returns the pages that the actor finds in the projects and folders of tree.
func (t pageTree) below(tree WorkspaceTree) []TreePage {
	var found []TreePage
	var add func(holderID string)
	add = func(holderID string) {
		for _, p := range t.inside[holderID] {
			switch {
			case t.seen[p.ID]:
				found = append(found, TreePage{Page: p, Rights: t.access.DecideOnPage(t.actorID, p.PageAccess)})
			case t.above[p.ID]:
				found = append(found, TreePage{Page: Page{ID: p.ID, ProjectID: p.ProjectID, ParentID: p.ParentID, PageAccess: PageAccess{ScopeID: p.ScopeID}}, PathOnly: true})
			default:
				continue
			}
			add(p.ID)
		}
	}
	for _, p := range tree.Projects {
		add(p.ID)
	}
	for _, n := range tree.Nodes {
		if n.Kind == FolderNode {
			add(n.ID)
		}
	}
	return found
}
