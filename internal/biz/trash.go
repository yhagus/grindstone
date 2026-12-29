package biz

import (
	"context"
	"slices"
	"time"
)

// TrashKind tells what was deleted.
type TrashKind string

const (
	TrashedProject TrashKind = "project"
	TrashedFolder            = TrashKind(FolderNode)
	TrashedList              = TrashKind(ListNode)
	// TrashedWorkItem is a work item with the sub-items that were not in the Trash yet.
	TrashedWorkItem TrashKind = "work_item"
	// TrashedPage is a page with everything below it that was not in the Trash yet.
	TrashedPage TrashKind = "page"
)

// operations returns those of a folder or list. A project has only the ones of a
// deletion here, because it returns to no parent, and a work item the permissions of a
// deletion and of the return to its list.
func (k TrashKind) operations() nodeOperations {
	switch k {
	case TrashedProject:
		return nodeOperations{delete: DeleteProject, auditDelete: AuditProjectDelete}
	case TrashedWorkItem:
		return nodeOperations{create: CreateWorkItem, delete: DeleteWorkItem, auditDelete: AuditWorkItemDelete}
	case TrashedPage:
		return nodeOperations{create: CreatePage, delete: DeletePage, auditDelete: AuditPageDelete}
	default:
		return NodeKind(k).operations()
	}
}

// Deletion is what went to the Trash together: a project, folder, list, work item or page and
// everything in or below it that was not there before. What was deleted earlier keeps a
// Deletion of its own.
type Deletion struct {
	ID, WorkspaceID, ProjectID string
	Kind                       TrashKind
	// ResourceID is what was deleted, the project itself for a TrashedProject. A purge that
	// removes a work item but not all that went with it leaves the rest with deletions of
	// their own.
	ResourceID string
	// DeletedBy is empty once the user is deleted.
	DeletedBy string
	DeletedAt time.Time
}

// purgeAt returns when d expires in a workspace that keeps deletions for days.
func (d Deletion) purgeAt(days int) time.Time {
	return d.DeletedAt.Add(time.Duration(days) * 24 * time.Hour)
}

// details describes d for the audit trail.
func (d Deletion) details() map[string]any {
	details := map[string]any{"project_id": d.ProjectID, "deletion_id": d.ID}
	switch d.Kind {
	case TrashedProject:
	case TrashedWorkItem:
		details["item_id"] = d.ResourceID
	default:
		details[string(d.Kind)+"_id"] = d.ResourceID
	}
	return details
}

// TrashedResource is a Deletion with what it deleted.
type TrashedResource struct {
	Deletion
	Name string
	// ParentID is the folder that held a folder or list, empty at the root.
	ParentID                   string
	ProjectName, DeletedByName string
	// Key is the current one of a work item, and Items are the work items that went with it,
	// itself included. Both are empty for anything else.
	Key   string
	Items []TrashedItem
	// Page is the page of a TrashedPage, and PageAbove the one that held it, also when that is
	// in the Trash. Both are nil for anything else.
	Page, PageAbove *Page
}

// TrashedItem is a work item in the Trash as it decides about access.
type TrashedItem struct {
	Resource
	// ListTrashed reports whether its list is there too.
	ListTrashed bool
}

// itemIDs returns the IDs of Items.
func (r TrashedResource) itemIDs() []string {
	ids := make([]string, len(r.Items))
	for i, item := range r.Items {
		ids[i] = item.ID
	}
	return ids
}

// node returns the folder or list as it was.
func (r TrashedResource) node() Node {
	return Node{ID: r.ResourceID, WorkspaceID: r.WorkspaceID, ProjectID: r.ProjectID, Kind: NodeKind(r.Kind), ParentID: r.ParentID, Name: r.Name}
}

// scopeID returns the ID of the scope that decides who may do what with r.
func (r TrashedResource) scopeID() string {
	switch r.Kind {
	case TrashedProject:
		return r.ResourceID
	case TrashedPage:
		return r.Page.ScopeID
	}
	return r.node().ScopeID()
}

// reaches reports whether the user may know of r in the Trash.
func (s AccessState) reaches(userID string, r TrashedResource) bool {
	switch r.Kind {
	case TrashedWorkItem:
		return s.decideOnTrashed(userID, r).Allows(ViewWorkItem)
	case TrashedPage:
		return s.DecideOnPage(userID, r.Page.PageAccess).Allows(ViewPage)
	default:
		return s.Decide(userID, r.scopeID()).Reaches()
	}
}

// mayDelete reports whether the user holds the permission to delete what r deleted.
func (s AccessState) mayDelete(userID string, r TrashedResource) bool {
	if r.Kind == TrashedPage {
		return s.DecideOnPage(userID, r.Page.PageAccess).Allows(DeletePage)
	}
	return s.decideOnTrashed(userID, r).Allows(r.Kind.operations().delete)
}

// decideOnTrashed resolves the access of the user to what r deleted, without what went with
// it.
func (s AccessState) decideOnTrashed(userID string, r TrashedResource) Decision {
	for _, i := range r.Items {
		if i.ID == r.ResourceID {
			return s.DecideOn(userID, i.Resource)
		}
	}
	return s.Decide(userID, r.scopeID())
}

// requireTrashedItems returns Forbidden unless the user, who may view the work item that r
// deleted, holds permissions there. It returns HiddenSubItems unless they may also view each
// one that went with it and hold them there.
func (s AccessState) requireTrashedItems(userID string, r TrashedResource, permissions ...string) error {
	allowsAll := func(d Decision) bool {
		return !slices.ContainsFunc(permissions, func(p string) bool { return !d.Allows(p) })
	}
	if !allowsAll(s.decideOnTrashed(userID, r)) {
		return Forbidden
	}
	for _, i := range r.Items {
		if d := s.DecideOn(userID, i.Resource); !d.Allows(ViewWorkItem) || !allowsAll(d) {
			return HiddenSubItems
		}
	}
	return nil
}

// TrashItem is a TrashedResource with what the user who asked may do with it.
type TrashItem struct {
	TrashedResource
	// ProjectReached is false for a project of which the user may know no name.
	ProjectReached bool
	// CanRestore says that the user holds the rights to restore it, to another
	// parent at least. The state of its project can still stand in the way.
	CanRestore, CanPurge bool
	PurgeAt              time.Time
}

// trashReader reads the Trash of a workspace and what decides access to it. It
// does not ask whether the caller may see it.
type trashReader interface {
	// ActorTrashAccess is navigationReader.ActorWorkspaceAccess with the scopes
	// in the Trash, which decide as they did before. Use it for operations on the
	// Trash and nothing else.
	ActorTrashAccess(ctx context.Context, actor Actor, workspaceID string) (AccessState, error)
	// TrashRetention returns how many days the workspace keeps what was deleted.
	TrashRetention(ctx context.Context, workspaceID string) (days int, err error)
}

// TrashSnapshot reads the Trash and what decides access to it at one moment.
type TrashSnapshot interface {
	trashReader
	memberWorkspaceReader
	// TrashedResources returns every deletion of the workspace, the latest first.
	TrashedResources(ctx context.Context, workspaceID string) ([]TrashedResource, error)
}

// TrashRepo stores what was deleted until it is purged.
type TrashRepo interface {
	WithTrashSnapshot(context.Context, func(TrashSnapshot) error) error
	WithTrashTransaction(context.Context, func(TrashWriter) error) error
}

// TrashWriter changes the Trash inside one transaction. PeopleAround and
// DeletionWorkspace find what to lock. Call the other methods with the workspace
// locked.
type TrashWriter interface {
	peopleLocker
	trashReader
	treeReader
	nodePlacer
	workItemReader
	branchReader
	ReferenceKeeper
	pageMoveReader
	pagePlacer
	// DeletionWorkspace returns the ID of the workspace that has the deletion, or
	// NotFound.
	DeletionWorkspace(ctx context.Context, id string) (string, error)
	// LockWorkspaceForCleanup locks the workspace as LockWorkspace does, in nobody's
	// name.
	LockWorkspaceForCleanup(ctx context.Context, id string) error

	// TrashedResource returns the deletion with id of the workspace, or NotFound.
	TrashedResource(ctx context.Context, workspaceID, id string) (TrashedResource, error)
	// Trash stores d and marks with it what it deletes and everything below that is
	// not in the Trash yet.
	Trash(ctx context.Context, d Deletion) error
	// Untrash ends d. Everything it took is back at its former place.
	Untrash(ctx context.Context, d Deletion) error
	// TrashWorkItems is Trash for a TrashedWorkItem that takes the work items with ids. Each
	// gets a later UpdatedAt and an entry in its history.
	TrashWorkItems(ctx context.Context, d Deletion, ids []string) ([]RecordedActivity, error)
	// UntrashWorkItems is Untrash for a TrashedWorkItem. Each work item gets a later UpdatedAt
	// and an entry in its history.
	UntrashWorkItems(ctx context.Context, d Deletion, actorID string, at time.Time) ([]RecordedActivity, error)
	// TrashPage is Trash for a TrashedPage. The pages below that are not in the Trash yet go along.
	TrashPage(ctx context.Context, d Deletion) error
	// UntrashPage is Untrash for a TrashedPage.
	UntrashPage(ctx context.Context, d Deletion) error
	// EndParents makes each work item top-level that stays after the purge of d while its
	// parent does not, also one that is in the Trash because of another deletion. Each gets a
	// later UpdatedAt and an entry in its history. actorID is empty for nobody. Call it before
	// Purge.
	EndParents(ctx context.Context, d Deletion, actorID string, at time.Time) ([]RecordedActivity, error)
	// Purge removes what d deleted and everything in it for good, also what was
	// deleted there earlier, with the scopes and all that refers to them. For a
	// TrashedWorkItem these are the work items that it took and no others, and for a TrashedPage
	// all pages below it.
	Purge(ctx context.Context, d Deletion) error
	// SetTrashRetention stores how many days the workspace keeps what was deleted.
	SetTrashRetention(ctx context.Context, workspaceID string, days int) error
}
