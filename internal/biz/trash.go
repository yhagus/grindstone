package biz

import (
	"context"
	"time"
)

// TrashKind tells what was deleted.
type TrashKind string

const (
	TrashedProject TrashKind = "project"
	TrashedFolder            = TrashKind(FolderNode)
	TrashedList              = TrashKind(ListNode)
)

// trashOperations are the permissions and the audit action for one kind.
type trashOperations struct {
	delete      string
	auditDelete AuditAction
	// create is needed at the parent that something returns to. A project has none.
	create string
}

func (k TrashKind) operations() trashOperations {
	switch k {
	case TrashedProject:
		return trashOperations{delete: DeleteProject, auditDelete: AuditProjectDelete}
	case TrashedFolder:
		return trashOperations{delete: DeleteFolder, auditDelete: AuditFolderDelete, create: CreateFolder}
	default:
		return trashOperations{delete: DeleteList, auditDelete: AuditListDelete, create: CreateList}
	}
}

// Deletion is what went to the Trash together: a project, folder or list and
// everything in it that was not there before. What was deleted earlier keeps a
// Deletion of its own.
type Deletion struct {
	ID, WorkspaceID, ProjectID string
	Kind                       TrashKind
	// ResourceID is what was deleted, the project itself for a TrashedProject.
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
	if d.Kind != TrashedProject {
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
}

// node returns the folder or list as it was.
func (r TrashedResource) node() Node {
	return Node{ID: r.ResourceID, WorkspaceID: r.WorkspaceID, ProjectID: r.ProjectID, Kind: NodeKind(r.Kind), ParentID: r.ParentID, Name: r.Name}
}

// scopeID returns the ID of the scope that decides who may do what with r.
func (r TrashedResource) scopeID() string {
	if r.Kind == TrashedProject {
		return r.ResourceID
	}
	return r.node().ScopeID()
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
	workspaceLocker
	trashReader
	treeReader
	nodePlacer
	// PeopleAround returns the users that the project of the project, folder, list
	// or deletion with id mentions anywhere. Deleting one of them changes the same
	// records, so lock them as LockUsers describes before the workspace.
	PeopleAround(ctx context.Context, workspaceID, id string) ([]string, error)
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
	// Purge removes what d deleted and everything below for good, also what was
	// deleted there earlier, with the scopes and all that refers to them.
	Purge(ctx context.Context, d Deletion) error
	// SetTrashRetention stores how many days the workspace keeps what was deleted.
	SetTrashRetention(ctx context.Context, workspaceID string, days int) error
}
