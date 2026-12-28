package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
)

// ParentReference is the parent of a work item, empty for none.
type ParentReference struct {
	ItemReference
	// Trashed is set while the parent is in the Trash. The work item shows no parent then,
	// and has this one again when it is restored.
	Trashed bool
}

// The keys under which a work item shows its hierarchy, in its history too. No grant is
// about them: whoever views the work item may know that there is a parent or a sub-item.
const (
	ParentField   = "parent"
	SubItemsField = "sub_items"
)

// SubItem is a direct sub-item, stored or, in a TransitionItem, imagined.
type SubItem struct {
	// ID is empty for one that nobody stored.
	ID              string
	Title, StatusID string
	// Effect is that of the category of its status, in whatever workflow that is.
	Effect CategoryEffect
}

// finished reports whether the sub-item is completed or cancelled.
func (s SubItem) finished() bool { return s.Effect == EffectCompleted || s.Effect == EffectCancelled }

// hierarchyReader reads how work items are nested.
type hierarchyReader interface {
	// SubItems returns the direct ones of the work item in the order of their creation, the
	// archived ones too. One in the Trash is not among them. It does not ask whether the
	// caller may see them.
	SubItems(ctx context.Context, workspaceID, itemID string) ([]SubItem, error)
	// Ancestors returns the IDs of the work items above the one with itemID, also of those in
	// the Trash, which can return.
	Ancestors(ctx context.Context, workspaceID, itemID string) ([]string, error)
	// Descendants returns the IDs of the work items below those with ids at any depth, the
	// archived ones too. It leaves out one in the Trash with everything below it.
	Descendants(ctx context.Context, workspaceID string, ids []string) ([]string, error)
}

// hierarchyWriter changes how work items are nested.
type hierarchyWriter interface {
	hierarchyReader
	// SetParent makes the work item with parentID, one of the same project, the parent of the
	// one with itemID. An empty parentID ends the present one.
	SetParent(ctx context.Context, workspaceID, itemID, parentID string) error
}

// SubItemPage is a part of the direct sub-items that a user may view.
type SubItemPage struct {
	Items []ReachedWorkItem
	// Total is how many they may view, and Hidden how many more there are.
	Total, Hidden int
	// Finished is how many of Total are completed or cancelled. Nothing tells how many of the
	// hidden ones are.
	Finished int
}

// SubItems returns limit of the direct sub-items of the work item with id after offset, in
// the order of their creation. Of those that the actor may not view it only tells the
// number.
func (uc WorkItemUsecase) SubItems(ctx context.Context, actor Actor, workspaceID, id string, offset, limit int) (page SubItemPage, err error) {
	err = uc.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		parent, err := r.WorkItem(ctx, workspace.ID, id)
		if err != nil {
			return err
		}
		if _, err := reachWorkItem(ctx, r, actor, parent); err != nil {
			return err
		}
		children, err := r.SubItems(ctx, workspace.ID, parent.ID)
		if err != nil {
			return err
		}
		all := make([]string, len(children))
		for i, c := range children {
			all[i] = c.ID
		}
		hides, err := hiddenItems(ctx, r, actor, workspace.ID, all)
		if err != nil {
			return err
		}
		for _, c := range children {
			if c.finished() && !hides(c.ID) {
				page.Finished++
			}
		}
		visible := slices.DeleteFunc(slices.Clone(all), hides)
		page.Total, page.Hidden = len(visible), len(all)-len(visible)
		start := min(offset, page.Total)
		shown := visible[start:min(start+limit, page.Total)]
		items, err := r.WorkItems(ctx, workspace.ID, shown)
		if err != nil {
			return err
		}
		slices.SortFunc(items, func(a, b WorkItem) int { return slices.Index(shown, a.ID) - slices.Index(shown, b.ID) })
		page.Items, err = listWorkItems(ctx, r, actor, workspace.ID, items)
		return err
	})
	if err != nil {
		return SubItemPage{}, err
	}
	return page, nil
}

// findParent returns the work item with id as a parent for one in the project. It returns
// UnavailableParent for one that the actor may not view or that is not in the project, and
// Forbidden unless they may edit its sub-items.
func findParent(ctx context.Context, r parentReader, actor Actor, workspaceID, projectID, id string) (WorkItem, error) {
	i, err := r.WorkItem(ctx, workspaceID, id)
	if errors.Is(err, NotFound) {
		return WorkItem{}, UnavailableParent
	}
	if err != nil {
		return WorkItem{}, err
	}
	reached, err := reachWorkItem(ctx, r, actor, i)
	if errors.Is(err, NotFound) || err == nil && i.ProjectID != projectID {
		return WorkItem{}, UnavailableParent
	}
	if err != nil {
		return WorkItem{}, err
	}
	return i, reached.rights.requireAll(WorkItemChange{SubItems: true}.Actions())
}

// parentReader reads a work item and what the actor may do with it.
type parentReader interface {
	accessReader
	workItemReader
}

// ChangeParent nests the work item with id, as the actor last saw it at from, below the one
// with parentID, or below none when that is empty. Its own sub-items come along. The actor
// needs EditSubItems on the work item, its present and its next parent, but none for the
// present parent again. A present parent in the Trash needs no right, because nobody can hold
// one there. The history of all of them gets an entry.
//
// Whoever holds the rights needs none to view the work item, see ReachedWorkItem.Viewable.
// ChangeParent returns, in this order, NotFound and Forbidden, WorkItemChanged,
// ProjectArchived, WorkItemArchived for one of the three, UnavailableParent as findParent
// does, and ParentCycle.
func (uc WorkItemUsecase) ChangeParent(ctx context.Context, actor Actor, workspaceID, id string, from time.Time, parentID string) (_ ReachedWorkItem, err error) {
	id, parentID = strings.ToLower(id), strings.ToLower(parentID)
	event := AuditEvent{Action: AuditWorkItemChangeParent, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"item_id": id, "parent_id": parentID}}
	defer func() { uc.auditRefusal(ctx, event, err) }()
	var saved ReachedWorkItem
	err = uc.Repo.WithWorkItemTransaction(ctx, func(w WorkItemWriter) error {
		// With those around the work item, nobody is left who could have a part in two of the
		// three without being locked.
		var around []string
		if parentID != "" {
			if around, err = w.PeopleAround(ctx, workspaceID, parentID); err != nil {
				return err
			}
		}
		workspace, err := lockAround(ctx, w, actor, workspaceID, id, around...)
		if err != nil {
			return err
		}
		before, err := readForChange(ctx, w, actor, workspace.ID, id)
		if err != nil {
			return err
		}
		if !before.Viewable() && !before.rights.Allows(EditSubItems) {
			return NotFound
		}
		former := before.Parent
		// Of a hidden parent the actor may not learn that they named it.
		unchanged := before.Viewable() && parentID == former.ID && (parentID == "" || !before.hides(parentID))
		var leaving, next WorkItem
		var unavailable error
		if !unchanged {
			if leaving, err = requireSubItemRights(ctx, w, actor, before); err != nil {
				return err
			}
			if parentID != "" {
				next, err = findParent(ctx, w, actor, workspace.ID, before.ProjectID, parentID)
				if errors.Is(err, UnavailableParent) {
					unavailable = err
				} else if err != nil {
					return err
				}
			}
		}
		if !sameRevision(from, before.UpdatedAt) {
			return WorkItemChanged
		}
		if err := requireActiveProjects(ctx, w, before.WorkItem); err != nil {
			return err
		}
		if err := requireUnarchived(before.WorkItem, leaving, next); err != nil {
			return err
		}
		if unavailable != nil {
			return unavailable
		}
		if unchanged {
			saved = before
			return nil
		}
		if err := requireNoCycle(ctx, w, workspace.ID, id, parentID); err != nil {
			return err
		}
		if err := w.SetParent(ctx, workspace.ID, id, parentID); err != nil {
			return err
		}
		if err := uc.recordParentChange(ctx, w, actor, before.WorkItem, next); err != nil {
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

// requireSubItemRights returns the present parent of i, empty for none and for one in the
// Trash. It returns Forbidden unless the actor may edit the sub-items of i and of the parent.
func requireSubItemRights(ctx context.Context, w WorkItemWriter, actor Actor, i ReachedWorkItem) (WorkItem, error) {
	needed := WorkItemChange{SubItems: true}.Actions()
	if err := i.rights.requireAll(needed); err != nil {
		return WorkItem{}, err
	}
	if i.Parent.ID == "" || i.Parent.Trashed {
		return WorkItem{}, nil
	}
	parent, err := w.WorkItem(ctx, i.WorkspaceID, i.Parent.ID)
	if err != nil {
		return WorkItem{}, err
	}
	state, err := w.ActorAccess(ctx, actor, i.WorkspaceID, parent.ScopeID)
	if err != nil {
		return WorkItem{}, err
	}
	return parent, state.DecideOn(actor.UserID, parent.resource()).requireAll(needed)
}

// requireNoCycle returns ParentCycle when the work item with parentID, which can be empty, is
// the one with id or below it.
func requireNoCycle(ctx context.Context, r hierarchyReader, workspaceID, id, parentID string) error {
	if parentID == "" {
		return nil
	}
	above, err := r.Ancestors(ctx, workspaceID, parentID)
	if err != nil {
		return err
	}
	if parentID == id || slices.Contains(above, id) {
		return ParentCycle
	}
	return nil
}

// recordParentChange gives i, as it was, its former parent and next, each unless it is
// empty, a later UpdatedAt and an entry in their history.
func (uc WorkItemUsecase) recordParentChange(ctx context.Context, w WorkItemWriter, actor Actor, i, next WorkItem) error {
	former := WorkItem{ID: i.Parent.ID, WorkspaceID: i.WorkspaceID}
	after := i
	after.Parent = ParentReference{ItemReference: next.reference()}
	if err := w.TouchWorkItems(ctx, i.WorkspaceID, named(i.ID, former.ID, next.ID)...); err != nil {
		return err
	}
	if err := uc.recordItemActivity(ctx, w, ItemParentChanged, i, actor, itemChanges(i, after)); err != nil {
		return err
	}
	if former.ID != "" {
		if err := uc.recordSubItem(ctx, w, actor, former, FieldChange{Field: SubItemsField, Before: i.reference()}); err != nil {
			return err
		}
	}
	if next.ID == "" {
		return nil
	}
	return uc.recordSubItem(ctx, w, actor, next, FieldChange{Field: SubItemsField, After: i.reference()})
}

// recordSubItem tells the history of parent that it lost or got a sub-item.
func (uc WorkItemUsecase) recordSubItem(ctx context.Context, w WorkItemWriter, actor Actor, parent WorkItem, c FieldChange) error {
	return uc.recordItemActivity(ctx, w, ItemParentChanged, parent, actor, []FieldChange{c})
}
