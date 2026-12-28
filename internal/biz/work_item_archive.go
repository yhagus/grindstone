package biz

import (
	"context"
	"slices"
	"strings"
	"time"
)

// branchReader reads a work item with everything below it.
type branchReader interface {
	navigationReader
	hierarchyReader
	// WorkItems is relationshipReader.WorkItems.
	WorkItems(ctx context.Context, workspaceID string, ids []string) ([]WorkItem, error)
	// BranchItems returns the work items with ids of the workspace, however many there are, in
	// the order of their creation. One in the Trash is not among them.
	BranchItems(ctx context.Context, workspaceID string, ids []string) ([]BranchItem, error)
}

// BranchItem is as much of a work item as decides whether a change of one above takes it
// along.
type BranchItem struct {
	Resource
	// ArchivedAt is nil unless the work item is set aside.
	ArchivedAt *time.Time
}

// itemArchiver sets work items aside.
type itemArchiver interface {
	// SetArchived archives the work items with ids at the moment at, or brings them back. Each
	// gets a later UpdatedAt and an entry in its history. Call it with the users locked whom
	// lockBranch locks.
	SetArchived(ctx context.Context, workspaceID string, ids []string, archived bool, actorID string, at time.Time) ([]RecordedActivity, error)
}

// Archive sets the work item with id aside, as the actor last saw it at from, with the
// sub-items at any depth that are not archived yet. All get the same ArchivedAt, which tells
// Unarchive what went together. An archived work item is read only, except that it can
// return, be deleted, follow its parent to another project and get another status with its
// workflow.
//
// The actor needs ArchiveWorkItem on every one. Whoever holds it needs no view of the work
// item with id, see ReachedWorkItem.Viewable. Archive returns, in this order, NotFound and
// Forbidden, WorkItemChanged, ProjectArchived, WorkItemArchived and what readAlong does.
func (uc WorkItemUsecase) Archive(ctx context.Context, actor Actor, workspaceID, id string, from time.Time) (ReachedWorkItem, error) {
	return uc.setArchived(ctx, actor, workspaceID, id, from, true)
}

// Unarchive brings the work item with id back, with the sub-items that were archived
// together with it. For one that is not archived nothing changes. It fails as Archive does.
func (uc WorkItemUsecase) Unarchive(ctx context.Context, actor Actor, workspaceID, id string, from time.Time) (ReachedWorkItem, error) {
	return uc.setArchived(ctx, actor, workspaceID, id, from, false)
}

func (uc WorkItemUsecase) setArchived(ctx context.Context, actor Actor, workspaceID, id string, from time.Time, archived bool) (_ ReachedWorkItem, err error) {
	id = strings.ToLower(id)
	event := AuditEvent{Action: AuditWorkItemUnarchive, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"item_id": id}}
	if archived {
		event.Action = AuditWorkItemArchive
	}
	defer func() { uc.auditRefusal(ctx, event, err) }()
	var saved ReachedWorkItem
	err = uc.Repo.WithWorkItemTransaction(ctx, func(w WorkItemWriter) error {
		workspace, err := lockBranch(ctx, w, actor, workspaceID, id)
		if err != nil {
			return err
		}
		before, err := readForChange(ctx, w, actor, workspace.ID, id)
		if err != nil {
			return err
		}
		if err := RequireActions(ctx, w, actor, workspace.ID, before.resource(), Action{Permission: ArchiveWorkItem}); err != nil {
			return err
		}
		if !sameRevision(from, before.UpdatedAt) {
			return WorkItemChanged
		}
		if err := requireActiveProjects(ctx, w, before.WorkItem); err != nil {
			return err
		}
		if archived {
			if err := requireUnarchived(before.WorkItem); err != nil {
				return err
			}
		} else if before.ArchivedAt == nil {
			saved = before
			return nil
		}
		along, err := readAlong(ctx, w, actor, workspace.ID, id, ArchiveWorkItem, func(i BranchItem) bool {
			if archived {
				return i.ArchivedAt == nil
			}
			return i.ArchivedAt != nil && i.ArchivedAt.Equal(*before.ArchivedAt)
		})
		if err != nil {
			return err
		}
		recorded, err := w.SetArchived(ctx, workspace.ID, append(along, id), archived, actor.UserID, time.Now().UTC())
		if err != nil {
			return err
		}
		if err := announceActivities(ctx, w, uc.Outbox, workspace.ID, recorded); err != nil {
			return err
		}
		saved, err = readForChange(ctx, w, actor, workspace.ID, id)
		return err
	})
	if err != nil {
		return ReachedWorkItem{}, err
	}
	return saved, nil
}

// branchLocker locks what a change of a work item with its sub-items needs.
type branchLocker interface {
	peopleLocker
	branchReader
}

// lockBranch is lockAround for a change of the work item with id that takes sub-items along.
// They can be in any list of the project, so it locks everybody whom the project mentions.
func lockBranch(ctx context.Context, w branchLocker, actor Actor, workspaceID, id string) (Workspace, error) {
	around := id
	found, err := w.WorkItems(ctx, workspaceID, []string{id})
	if err != nil {
		return Workspace{}, err
	}
	if len(found) > 0 {
		around = found[0].ProjectID
	}
	return lockAround(ctx, w, actor, workspaceID, around)
}

// readAlong returns the IDs of the work items below the one with id, at any depth, that
// takes chooses. It returns HiddenSubItems unless the actor may view each of these and holds
// permission there.
func readAlong(ctx context.Context, r branchReader, actor Actor, workspaceID, id, permission string, takes func(BranchItem) bool) ([]string, error) {
	below, err := r.Descendants(ctx, workspaceID, []string{id})
	if err != nil {
		return nil, err
	}
	items, err := r.BranchItems(ctx, workspaceID, below)
	if err != nil {
		return nil, err
	}
	state, err := r.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return nil, err
	}
	var along []string
	for _, i := range items {
		if !takes(i) {
			continue
		}
		if rights := state.DecideOn(actor.UserID, i.Resource); !rights.Allows(ViewWorkItem) || !rights.Allows(permission) {
			return nil, HiddenSubItems
		}
		along = append(along, i.ID)
	}
	return along, nil
}

// requireUnarchived returns WorkItemArchived when one of items is set aside.
func requireUnarchived(items ...WorkItem) error {
	if slices.ContainsFunc(items, func(i WorkItem) bool { return i.ArchivedAt != nil }) {
		return WorkItemArchived
	}
	return nil
}

// requireChangeable returns ProjectArchived when the project of one of items is archived, and
// otherwise what requireUnarchived does.
func requireChangeable(ctx context.Context, r ProjectReader, items ...WorkItem) error {
	if err := requireActiveProjects(ctx, r, items...); err != nil {
		return err
	}
	return requireUnarchived(items...)
}
