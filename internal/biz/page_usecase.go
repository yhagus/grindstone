package biz

import (
	"context"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// PageSnapshot reads pages and what decides access to them at one moment.
type PageSnapshot interface {
	pagePathReader
	staffReader
	// FindPages returns limit of the pages that the actor may view and whose title or text
	// contains query after offset, by title, and how many there are.
	FindPages(ctx context.Context, actor Actor, workspaceID, query string, offset, limit int) ([]Page, int, error)
	// VisitedPages returns up to limit of the pages that the actor visited and may view now,
	// the latest first.
	VisitedPages(ctx context.Context, actor Actor, workspaceID string, limit int) ([]VisitedPage, error)
	// PagePeople returns who is selected for the page itself, by name.
	PagePeople(ctx context.Context, pageID string) ([]PagePerson, error)
	// PublicationsOf returns every publication of the resource, the latest first.
	PublicationsOf(ctx context.Context, workspaceID string, of PublishedResource) ([]Publication, error)
}

// VisitedPage is a page with the time when somebody last opened it.
type VisitedPage struct {
	Page
	OpenedAt time.Time
}

// PagePerson is somebody selected for a restricted page.
type PagePerson struct {
	UserID, Name, Email string
	Rights              PageRights
}

// PageRepo stores the pages of workspaces.
type PageRepo interface {
	WithPageSnapshot(context.Context, func(PageSnapshot) error) error
	WithPageTransaction(context.Context, func(PageWriter) error) error
	// SaveVisit stores when the user opened the page. It returns NotFound when the page or
	// the membership ended meanwhile.
	SaveVisit(ctx context.Context, workspaceID, userID, pageID string, at time.Time) error
}

// PageWriter changes pages inside one transaction. Call its methods with the workspace
// locked.
type PageWriter interface {
	peopleLocker
	staffReader
	pagePathReader
	pageBranchReader
	ProjectReader
	pagePlacer
	pageStarter
	publicationWriter
	// PagePeople is that of PageSnapshot.
	PagePeople(ctx context.Context, pageID string) ([]PagePerson, error)
	// InsertPage adds p, last among the pages with the same parent.
	InsertPage(ctx context.Context, p Page) error
	// UpdatePage stores the title and the icon of p.
	UpdatePage(ctx context.Context, p Page) error
	// SetPageAudience stores the visibility and the audience of p, with the people in it when
	// p is restricted, and gives the audience to everything that inherits it. Call it with the
	// users locked whom PeopleAround returns and those in the audience.
	SetPageAudience(ctx context.Context, p Page) error
}

type pagePlacer interface {
	// SiblingPages returns the pages of the workspace that lie directly in the place, in
	// their order and without those in the Trash.
	SiblingPages(ctx context.Context, workspaceID string, place PagePlace) ([]Page, error)
	// PlacePage stores the place of p, with everything below it. siblings are the IDs of all
	// pages there in their new order, p among them, see nodePlacer.PlaceNode. Call it with the
	// users locked whom PeopleAround returns for p and for the place.
	PlacePage(ctx context.Context, p Page, siblings []string) error
}

// PageUsecase shows and changes the pages of a workspace. It returns NotFound to anyone who is
// not a member and for a page that the actor may not view, and Forbidden where they may view
// it without the permission they need. AccessState.DecideOnPage says who holds which. A
// change in an archived project returns ProjectArchived, except for Withdraw.
type PageUsecase struct {
	Repo    PageRepo
	Catalog WorkspaceCatalog
	// Contents writes what a page from a template starts with.
	Contents PageContents
	Audit    *Auditor
}

// Page returns the page with id.
func (uc PageUsecase) Page(ctx context.Context, actor Actor, workspaceID, id string) (found ReachedPage, err error) {
	err = uc.Repo.WithPageSnapshot(ctx, func(r PageSnapshot) error {
		page, _, err := RequirePage(ctx, r, actor, workspaceID, id)
		if err != nil {
			return err
		}
		found, err = uc.reached(ctx, r, actor, page)
		return err
	})
	return found, err
}

func (uc PageUsecase) reached(ctx context.Context, r pagePathReader, actor Actor, page Page) (ReachedPage, error) {
	pages, err := reachPages(ctx, r, uc.Catalog, actor, page.WorkspaceID, page)
	if err != nil {
		return ReachedPage{}, err
	}
	return pages[0], nil
}

// Find returns limit of the pages that the actor may view and whose title or text contains query
// after offset, by title, and how many there are. The text is a moment behind what is written.
func (uc PageUsecase) Find(ctx context.Context, actor Actor, workspaceID, query string, offset, limit int) (found []ReachedPage, total int, err error) {
	err = uc.Repo.WithPageSnapshot(ctx, func(r PageSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		var pages []Page
		if pages, total, err = r.FindPages(ctx, actor, workspace.ID, query, offset, limit); err != nil {
			return err
		}
		found, err = reachPages(ctx, r, uc.Catalog, actor, workspace.ID, pages...)
		return err
	})
	if err != nil {
		return nil, 0, err
	}
	return found, total, nil
}

// RecentPage is a ReachedPage with the time when the actor last opened it.
type RecentPage struct {
	ReachedPage
	OpenedAt time.Time
}

// Recent returns up to limit of the pages that the actor visited, the latest first. Those
// that they may not view now are left out.
func (uc PageUsecase) Recent(ctx context.Context, actor Actor, workspaceID string, limit int) (recent []RecentPage, err error) {
	err = uc.Repo.WithPageSnapshot(ctx, func(r PageSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		visited, err := r.VisitedPages(ctx, actor, workspace.ID, limit)
		if err != nil {
			return err
		}
		pages := make([]Page, len(visited))
		for i, v := range visited {
			pages[i] = v.Page
		}
		reached, err := reachPages(ctx, r, uc.Catalog, actor, workspace.ID, pages...)
		if err != nil {
			return err
		}
		recent = make([]RecentPage, len(reached))
		for i, p := range reached {
			recent[i] = RecentPage{ReachedPage: p, OpenedAt: visited[i].OpenedAt}
		}
		return nil
	})
	return recent, err
}

// Visit remembers for the actor alone that they opened the page now. It is personal and
// affects nobody else, so the audit trail does not record it.
func (uc PageUsecase) Visit(ctx context.Context, actor Actor, workspaceID, id string) error {
	var page Page
	err := uc.Repo.WithPageSnapshot(ctx, func(r PageSnapshot) (err error) {
		page, _, err = RequirePage(ctx, r, actor, workspaceID, id)
		return err
	})
	if err != nil {
		return err
	}
	return uc.Repo.SaveVisit(ctx, page.WorkspaceID, actor.UserID, page.ID, time.Now().UTC())
}

// NewPage describes a page to create.
type NewPage struct {
	Title, Icon string
	Inside      PagePlace
	// Visibility is InheritedPage or PrivatePage.
	Visibility PageVisibility
	// TemplateID names what the page starts with. It is empty for an empty page.
	TemplateID string
}

// Create adds a page that the actor owns, last among those in the same place. It needs
// ViewPage and CreatePage there, and returns UnknownPagePlace unless the actor can open the
// place. A page from a template is a copy with files of its own. For one, Create returns
// UnknownPageTemplate and OversizedPageTemplate too.
func (uc PageUsecase) Create(ctx context.Context, actor Actor, workspaceID string, n NewPage) (_ ReachedPage, err error) {
	n.Inside.ID = strings.ToLower(n.Inside.ID)
	// The audit trail has other readers than the page, so it never names the title.
	details := map[string]any{"parent_kind": n.Inside.Kind, "parent_id": n.Inside.ID, "visibility": n.Visibility}
	if n.TemplateID != "" {
		details["template_id"] = strings.ToLower(n.TemplateID)
	}
	event := AuditEvent{Action: AuditPageCreate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	id, err := uuid.NewV7()
	if err != nil {
		return ReachedPage{}, err
	}
	var created ReachedPage
	err = uc.Repo.WithPageTransaction(ctx, func(w PageWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		holder, err := requirePagePlace(ctx, w, actor, workspace.ID, n.Inside)
		if err != nil {
			return err
		}
		if err := requireActiveProject(ctx, w, workspace.ID, holder.ProjectID); err != nil {
			return err
		}
		page := Page{ID: id.String(), WorkspaceID: workspace.ID, Title: n.Title, Icon: n.Icon, Visibility: n.Visibility,
			PageAccess: PageAccess{OwnerID: actor.UserID}}.in(holder)
		if page.Visibility != InheritedPage {
			page.Audience = &PageAudience{PageID: page.ID, OwnerID: page.OwnerID}
		}
		if err := w.InsertPage(ctx, page); err != nil {
			return err
		}
		if n.TemplateID != "" {
			if err := uc.Contents.startFromTemplate(ctx, w, actor, page, n.TemplateID); err != nil {
				return err
			}
		}
		created, err = uc.stored(ctx, w, actor, page)
		return err
	})
	if err != nil {
		return ReachedPage{}, err
	}
	details["page_id"], details["project_id"] = created.ID, created.ProjectID
	return created, nil
}

// requireActiveProject returns ProjectArchived when the project is set aside.
func requireActiveProject(ctx context.Context, r ProjectReader, workspaceID, id string) error {
	project, err := r.Project(ctx, workspaceID, id)
	if err != nil {
		return err
	}
	return project.requireActive()
}

// stored returns page as it is now, with what the actor may do there.
func (uc PageUsecase) stored(ctx context.Context, w PageWriter, actor Actor, page Page) (ReachedPage, error) {
	saved, _, err := RequirePage(ctx, w, actor, page.WorkspaceID, page.ID)
	if err != nil {
		return ReachedPage{}, err
	}
	return uc.reached(ctx, w, actor, saved)
}

// pageChange is a change of one page.
type pageChange struct {
	action AuditAction
	// permission is what the change needs on the page.
	permission string
	// whenArchived allows the change in a project that is set aside.
	whenArchived bool
	// around are the IDs of projects, folders and pages whose records the change touches, and
	// people the users that it stores, see peopleLocker.PeopleAround.
	around, people []string
	// details go to the audit trail, with the IDs of the page and its project.
	details map[string]any
	apply   func(PageWriter, Page, PageRights) error
}

// change makes c on the page with id and records it.
func (uc PageUsecase) change(ctx context.Context, actor Actor, workspaceID, id string, c pageChange) (_ ReachedPage, err error) {
	c.details["page_id"] = strings.ToLower(id)
	event := AuditEvent{Action: c.action, TargetType: TargetWorkspace, TargetID: workspaceID, Details: c.details}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved ReachedPage
	err = uc.Repo.WithPageTransaction(ctx, func(w PageWriter) error {
		people := slices.Clone(c.people)
		for _, id := range c.around {
			found, err := w.PeopleAround(ctx, workspaceID, id)
			if err != nil {
				return err
			}
			people = append(people, found...)
		}
		workspace, err := LockForChange(ctx, w, actor, workspaceID, people...)
		if err != nil {
			return err
		}
		page, rights, err := RequirePage(ctx, w, actor, workspace.ID, id, c.permission)
		if err != nil {
			return err
		}
		c.details["project_id"] = page.ProjectID
		if !c.whenArchived {
			if err := requireActiveProject(ctx, w, workspace.ID, page.ProjectID); err != nil {
				return err
			}
		}
		if err := c.apply(w, page, rights); err != nil {
			return err
		}
		saved, err = uc.stored(ctx, w, actor, page)
		return err
	})
	if err != nil {
		return ReachedPage{}, err
	}
	return saved, nil
}

// PagePatch holds the changes of a page. Nil leaves a field as it is.
type PagePatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From        time.Time
	Title, Icon *string
}

// Update applies patch to the page with id. It needs EditPage and returns PageChanged when the
// page is no longer as the patch started from.
func (uc PageUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch PagePatch) (ReachedPage, error) {
	return uc.change(ctx, actor, workspaceID, id, pageChange{
		action: AuditPageUpdate, permission: EditPage, details: map[string]any{},
		apply: func(w PageWriter, page Page, _ PageRights) error {
			if !sameRevision(patch.From, page.UpdatedAt) {
				return PageChanged
			}
			replace(&page.Title, patch.Title)
			replace(&page.Icon, patch.Icon)
			return w.UpdatePage(ctx, page)
		},
	})
}

// PageMove is where to move a page.
type PageMove struct {
	// From is the UpdatedAt of the state that the move started from.
	From   time.Time
	Inside PagePlace
	// BeforeID is the page there that follows the moved one. When it is empty, the moved
	// one is last.
	BeforeID string
}

// Move puts the page with id at another place in the workspace, with everything below it. A
// page that chose its audience keeps it, with the people selected. One that inherits follows
// what is above it at the new place, and so does what inherits from it.
//
// Move needs EditPage. Another place needs ViewPage and CreatePage there. When the page
// inherits and others can view it there, or not all who could, Move also needs SharePage and
// returns DelegationExceeded and PageOwnerExcluded as requirePageMove does. It returns
// UnknownPagePlace unless the actor can open the place, PageChanged when the page is no longer
// as the move started from and when the actor does not see BeforeID there, and
// MoveIntoDescendant when the place is the page itself or below it.
func (uc PageUsecase) Move(ctx context.Context, actor Actor, workspaceID, id string, to PageMove) (ReachedPage, error) {
	to.Inside.ID, to.BeforeID = strings.ToLower(to.Inside.ID), strings.ToLower(to.BeforeID)
	details := map[string]any{"parent_kind": to.Inside.Kind, "parent_id": to.Inside.ID}
	if to.BeforeID != "" {
		details["before_id"] = to.BeforeID
	}
	return uc.change(ctx, actor, workspaceID, id, pageChange{
		action: AuditPageMove, permission: EditPage, details: details, around: []string{id, to.Inside.ID},
		apply: func(w PageWriter, page Page, rights PageRights) error {
			details["former_parent_id"] = page.Place().ID
			moved := page
			if to.Inside != page.Place() {
				holder, err := requirePagePlace(ctx, w, actor, page.WorkspaceID, to.Inside)
				if err != nil {
					return err
				}
				if err := requireActiveProject(ctx, w, page.WorkspaceID, holder.ProjectID); err != nil {
					return err
				}
				moved = page.in(holder)
			}
			if !sameRevision(to.From, page.UpdatedAt) {
				return PageChanged
			}
			if moved.ParentID != page.ParentID && moved.ParentID != "" {
				above, err := w.PagesAbove(ctx, page.WorkspaceID, []string{moved.ParentID})
				if err != nil {
					return err
				}
				if _, circle := above[page.ID]; circle || moved.ParentID == page.ID {
					return MoveIntoDescendant
				}
			}
			if err := requirePageMove(ctx, w, actor, page, rights, moved.PageAccess); err != nil {
				return err
			}
			siblings, err := w.SiblingPages(ctx, page.WorkspaceID, to.Inside)
			if err != nil {
				return err
			}
			state, err := w.ActorAccess(ctx, actor, page.WorkspaceID, moved.ScopeID)
			if err != nil {
				return err
			}
			ids := make([]string, len(siblings))
			for i, p := range siblings {
				ids[i] = p.ID
				if p.ID == to.BeforeID && !state.DecideOnPage(actor.UserID, p.PageAccess).Allows(ViewPage) {
					return PageChanged
				}
			}
			ordered, found := placeBefore(ids, page.ID, to.BeforeID)
			if !found {
				return PageChanged
			}
			return w.PlacePage(ctx, moved, ordered)
		},
	})
}

// PageSharing is who can open a page, as those see it who may change it.
type PageSharing struct {
	Page Page
	// People are those selected for the page itself, by name, and none unless it is restricted.
	People []PagePerson
}

// Sharing returns who can open the page with id. It needs SharePage.
func (uc PageUsecase) Sharing(ctx context.Context, actor Actor, workspaceID, id string) (sharing PageSharing, err error) {
	err = uc.Repo.WithPageSnapshot(ctx, func(r PageSnapshot) (err error) {
		if sharing.Page, _, err = RequirePage(ctx, r, actor, workspaceID, id, SharePage); err != nil {
			return err
		}
		sharing.People, err = r.PagePeople(ctx, sharing.Page.ID)
		return err
	})
	if err != nil {
		return PageSharing{}, err
	}
	return sharing, nil
}

// PageShare says who can open a page from now on.
type PageShare struct {
	// From is the UpdatedAt of the state that the change started from.
	From       time.Time
	Visibility PageVisibility
	// People replace those selected for a restricted page. Each gets ViewPage and what their
	// Rights add. The owner needs no entry, and one for them changes nothing.
	People []PagePerson
}

// Share chooses the audience of the page with id. Everything below that inherits follows. It
// needs SharePage, and only the owner can make a page private. Nobody can shut themselves out. When somebody else restricts
// it and does not select themselves, they keep what they hold.
//
// Share returns InvalidPagePeople, PageChanged when the page is no longer as the change
// started from, and DelegationExceeded when it would give anybody more than the actor holds on
// the page. The permissions that members get back from their roles count too. A page that is as asked already stays unchanged.
func (uc PageUsecase) Share(ctx context.Context, actor Actor, workspaceID, id string, to PageShare) (sharing PageSharing, err error) {
	selected, valid := to.selected()
	details := map[string]any{"visibility": to.Visibility, "people": to.details()}
	_, err = uc.change(ctx, actor, workspaceID, id, pageChange{
		action: AuditPageShare, permission: SharePage, details: details, around: []string{id}, people: slices.Sorted(maps.Keys(selected)),
		apply: func(w PageWriter, page Page, rights PageRights) error {
			if to.Visibility == PrivatePage && page.OwnerID != actor.UserID {
				return Forbidden
			}
			if !sameRevision(to.From, page.UpdatedAt) {
				return PageChanged
			}
			if !valid {
				return InvalidPagePeople
			}
			// Whoever is there already can stay, also with a disabled identity.
			added := maps.Clone(selected)
			if page.Visibility == RestrictedPage {
				maps.DeleteFunc(added, func(id string, _ []string) bool { return page.Audience.People[id] != nil })
			}
			if err := requireStaffMembers(ctx, w, page.WorkspaceID, added); err != nil {
				return err
			}
			delete(selected, page.OwnerID)
			if _, named := selected[actor.UserID]; !named && to.Visibility == RestrictedPage && page.OwnerID != actor.UserID {
				selected[actor.UserID] = slices.DeleteFunc(slices.Clone(rights), func(p string) bool { return p == CreatePage })
			}
			after := page
			after.Visibility = to.Visibility
			if to.Visibility == InheritedPage {
				holder, err := pageHolder(ctx, w, page)
				if err != nil {
					return err
				}
				after = after.in(holder)
			} else {
				after.Audience = &PageAudience{PageID: page.ID, OwnerID: page.OwnerID, People: selected}
			}
			if page.Visibility != after.Visibility || !samePeople(page.PageAccess, after.PageAccess) {
				state, err := w.WorkspaceAccess(ctx, page.WorkspaceID)
				if err != nil {
					return err
				}
				if err := state.requirePageDelegable(actor.UserID, page.PageAccess, after.PageAccess); err != nil {
					return err
				}
				if !state.DecideOnPage(actor.UserID, after.PageAccess).Allows(ViewPage) {
					return Forbidden
				}
				if err := w.SetPageAudience(ctx, after); err != nil {
					return err
				}
			}
			if sharing.Page, err = w.Page(ctx, page.WorkspaceID, page.ID); err != nil {
				return err
			}
			sharing.People, err = w.PagePeople(ctx, page.ID)
			return err
		},
	})
	if err != nil {
		return PageSharing{}, err
	}
	return sharing, nil
}

// selected returns what each person may do, by the ID of the user. valid is false when
// somebody is there twice or although the page is not to be restricted.
func (to PageShare) selected() (selected map[string][]string, valid bool) {
	selected = map[string][]string{}
	for _, person := range to.People {
		held := append(PageRights{ViewPage}, person.Rights...)
		selected[strings.ToLower(person.UserID)] = slices.DeleteFunc(slices.Clone(pagePermissions), func(p string) bool { return p == CreatePage || !held.Allows(p) })
	}
	return selected, len(selected) == len(to.People) && (len(selected) == 0 || to.Visibility == RestrictedPage)
}

// details describes the people for the audit trail.
func (to PageShare) details() []string {
	selected, _ := to.selected()
	details := make([]string, 0, len(selected))
	for _, id := range slices.Sorted(maps.Keys(selected)) {
		details = append(details, id+" "+strings.Join(selected[id], " "))
	}
	return details
}

func samePeople(a, b PageAccess) bool {
	return a.audienceID() == b.audienceID() && (a.Audience == nil || maps.EqualFunc(a.Audience.People, b.Audience.People, slices.Equal[[]string]))
}

// requireStaffMembers returns InvalidPagePeople unless every person is a member with an
// enabled Staff identity.
func requireStaffMembers(ctx context.Context, w PageWriter, workspaceID string, people map[string][]string) error {
	if len(people) == 0 {
		return nil
	}
	members, err := w.StaffMembers(ctx, workspaceID, "")
	if err != nil {
		return err
	}
	for id := range people {
		if !slices.ContainsFunc(members, func(m Member) bool { return m.UserID == id }) {
			return InvalidPagePeople
		}
	}
	return nil
}
