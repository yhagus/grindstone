package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
)

// ItemCycle is a cycle as a work item in it shows it.
type ItemCycle struct {
	NamedReference
	State CycleState
}

func (i WorkItem) cycleNames() []NamedReference {
	names := make([]NamedReference, len(i.Cycles))
	for n, c := range i.Cycles {
		names[n] = c.NamedReference
	}
	return names
}

// cycleItemWriter changes which work items cycles have.
type cycleItemWriter interface {
	activityRecorder
	// WorkItems and TouchWorkItems are as relationshipWriter describes them.
	WorkItems(ctx context.Context, workspaceID string, ids []string) ([]WorkItem, error)
	TouchWorkItems(ctx context.Context, workspaceID string, ids ...string) error
	// CycleMembers returns the IDs of the work items that the cycle has, also of those in the
	// Trash.
	CycleMembers(ctx context.Context, c Cycle) ([]string, error)
	// ActiveElsewhere returns those of ids whose work item another active cycle than c has,
	// also in the Trash.
	ActiveElsewhere(ctx context.Context, c Cycle, ids []string) ([]string, error)
	// AddCycleItems gives the cycle the work items with ids, none of which it has.
	AddCycleItems(ctx context.Context, c Cycle, ids []string, actorID string, at time.Time) error
	// RemoveCycleItem takes the work item, which the cycle has, out of it. The record of its
	// time in the cycle stays.
	RemoveCycleItem(ctx context.Context, c Cycle, itemID, actorID string, at time.Time) error
}

// Items returns limit of the work items of the cycle with id after offset, the newest
// first, and how many there are. It leaves out the archived ones and those of which the actor
// may not view the cycles.
func (uc CycleUsecase) Items(ctx context.Context, actor Actor, workspaceID, projectID, id string, offset, limit int) (page []ReachedWorkItem, total int, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r CycleReader, workspaceID string) error {
		viewer, err := reachCycles(ctx, r, actor, workspaceID, projectID)
		if err != nil {
			return err
		}
		c, err := viewer.cycle(ctx, r, id)
		if err != nil {
			return err
		}
		items, count, err := r.VisibleCycleItems(ctx, actor, c, offset, limit)
		if err != nil {
			return err
		}
		total = count
		page, err = listWorkItems(ctx, r, actor, workspaceID, items)
		return err
	})
	if err != nil {
		return nil, 0, err
	}
	return page, total, nil
}

// AddItems adds the work items with ids to the cycle with id, all of them or none. One that
// the cycle has already stays there. It returns ActiveElsewhere when the cycle is active and
// another active one has a work item, and otherwise fails as changeItems does.
func (uc CycleUsecase) AddItems(ctx context.Context, actor Actor, workspaceID, projectID, id string, ids []string) (_ ReachedCycle, err error) {
	ids = canonicalIDs(ids)
	event := cycleEvent(AuditCycleAddItems, workspaceID, projectID, id)
	event.Details["item_ids"] = ids
	defer func() { uc.auditRefusal(ctx, event, err) }()
	var saved ReachedCycle
	err = uc.changeItems(ctx, actor, workspaceID, projectID, id, ids, func(w CycleWriter, c Cycle, items []WorkItem) error {
		members, err := w.CycleMembers(ctx, c)
		if err != nil {
			return err
		}
		added := slices.DeleteFunc(items, func(i WorkItem) bool { return slices.Contains(members, i.ID) })
		if c.State == CycleActive {
			if err := requireNoneActive(ctx, w, actor, c, workItemIDs(added)); err != nil {
				return err
			}
		}
		if len(added) > 0 {
			if err := w.AddCycleItems(ctx, c, workItemIDs(added), actor.UserID, time.Now().UTC()); err != nil {
				return err
			}
			if err := uc.recordCycles(ctx, w, actor, added); err != nil {
				return err
			}
		}
		saved, err = readCycle(ctx, w, actor, c.WorkspaceID, c.ProjectID, c.ID)
		return err
	})
	if err != nil {
		return ReachedCycle{}, err
	}
	return saved, nil
}

// RemoveItem takes the work item with itemID out of the cycle with id. It returns NotFound
// unless the cycle has the work item and the actor may view it, and otherwise fails as
// changeItems does.
func (uc CycleUsecase) RemoveItem(ctx context.Context, actor Actor, workspaceID, projectID, id, itemID string) (err error) {
	itemID = strings.ToLower(itemID)
	event := cycleEvent(AuditCycleRemoveItem, workspaceID, projectID, id)
	event.Details["item_id"] = itemID
	defer func() { uc.auditRefusal(ctx, event, err) }()
	err = uc.changeItems(ctx, actor, workspaceID, projectID, id, []string{itemID}, func(w CycleWriter, c Cycle, items []WorkItem) error {
		members, err := w.CycleMembers(ctx, c)
		if err != nil {
			return err
		}
		if !slices.Contains(members, itemID) {
			return NotFound
		}
		if err := w.RemoveCycleItem(ctx, c, itemID, actor.UserID, time.Now().UTC()); err != nil {
			return err
		}
		return uc.recordCycles(ctx, w, actor, items)
	})
	if errors.Is(err, UnknownCycleItem) {
		return NotFound
	}
	return err
}

// auditRefusal records the event when err refuses the actor. The histories of the work items
// tell the changes.
func (uc CycleUsecase) auditRefusal(ctx context.Context, event AuditEvent, err error) {
	if errors.Is(err, Forbidden) {
		uc.Audit.Result(ctx, event, err)
	}
}

// changeItems runs change with the cycle with id, which the actor has to find, and the work
// items with ids in the order of their creation, with the workspace locked. It returns, in
// this order, UnknownCycleItem unless each is one of the project that the actor may view,
// Forbidden unless they may edit its cycles, ProjectArchived, CycleClosed and
// WorkItemArchived. It needs no right in the whole project.
func (uc CycleUsecase) changeItems(ctx context.Context, actor Actor, workspaceID, projectID, id string, ids []string, change func(w CycleWriter, c Cycle, items []WorkItem) error) error {
	return uc.Repo.WithCycleTransaction(ctx, func(w CycleWriter) error {
		workspace, err := lockAround(ctx, w, actor, workspaceID, projectID)
		if err != nil {
			return err
		}
		viewer, err := reachCycles(ctx, w, actor, workspace.ID, projectID)
		if err != nil {
			return err
		}
		c, err := viewer.cycle(ctx, w, id)
		if err != nil {
			return err
		}
		reached, err := readForCycle(ctx, w, actor, workspace.ID, ids)
		if err != nil {
			return err
		}
		items := make([]WorkItem, len(reached))
		var refused error
		for n, i := range reached {
			if i.ProjectID != c.ProjectID || !i.Viewable() {
				return UnknownCycleItem
			}
			if !i.edits(CyclesField) {
				refused = Forbidden
			}
			items[n] = i.WorkItem
		}
		if len(items) < len(ids) {
			return UnknownCycleItem
		}
		if refused != nil {
			return refused
		}
		if err := viewer.project.requireActive(); err != nil {
			return err
		}
		if err := c.requireOpen(); err != nil {
			return err
		}
		if err := requireUnarchived(items...); err != nil {
			return err
		}
		return change(w, c, items)
	})
}

// readForCycle returns the work items with ids that are not in the Trash, in the order of
// their creation, with the rights of the actor.
func readForCycle(ctx context.Context, w CycleWriter, actor Actor, workspaceID string, ids []string) ([]ReachedWorkItem, error) {
	state, err := w.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return nil, err
	}
	items, err := w.WorkItems(ctx, workspaceID, ids)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(items, func(a, b WorkItem) int { return strings.Compare(a.ID, b.ID) })
	reached := make([]ReachedWorkItem, len(items))
	for n, i := range items {
		reached[n] = ReachedWorkItem{WorkItem: i, rights: state.DecideOn(actor.UserID, i.resource())}
	}
	return reached, nil
}

// requireNoneActive returns ActiveElsewhere when another active cycle than c has one of the
// work items with ids.
func requireNoneActive(ctx context.Context, w CycleWriter, actor Actor, c Cycle, ids []string) error {
	elsewhere, err := w.ActiveElsewhere(ctx, c, ids)
	if err != nil || len(elsewhere) == 0 {
		return err
	}
	items, err := readForCycle(ctx, w, actor, c.WorkspaceID, elsewhere)
	if err != nil {
		return err
	}
	var visible []ItemReference
	for _, i := range items {
		// The refusal tells that the work item has an active cycle.
		if i.Views(CyclesField) {
			visible = append(visible, i.reference())
		}
	}
	return ActiveElsewhere{KnownItems{Visible: visible[:min(len(visible), maxNamedItems)], Total: len(visible), Hidden: len(elsewhere) - len(visible)}}
}

// recordCycles makes UpdatedAt of the work items later, whose cycles are no longer as in
// before, and tells their histories.
func (uc CycleUsecase) recordCycles(ctx context.Context, w CycleWriter, actor Actor, before []WorkItem) error {
	workspaceID, ids := before[0].WorkspaceID, workItemIDs(before)
	if err := w.TouchWorkItems(ctx, workspaceID, ids...); err != nil {
		return err
	}
	after, err := w.WorkItems(ctx, workspaceID, ids)
	if err != nil {
		return err
	}
	activities := make([]WorkItemActivity, len(after))
	for n, i := range after {
		was := before[slices.Index(ids, i.ID)]
		if activities[n], err = newItemActivity(ItemUpdated, i, actor, itemChanges(was, i)); err != nil {
			return err
		}
	}
	return recordActivities(ctx, w, uc.Outbox, workspaceID, activities)
}
