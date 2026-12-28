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
	itemSetWriter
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
		c, err := findCycle(ctx, r, viewer, id)
		if err != nil {
			return err
		}
		page, total, err = viewer.page(ctx, r, c.ID, offset, limit)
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
	defer func() { auditRefusal(ctx, uc.Audit, event, err) }()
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
			if err := recordItemSets(ctx, w, uc.Outbox, actor, added); err != nil {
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
	defer func() { auditRefusal(ctx, uc.Audit, event, err) }()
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
		return recordItemSets(ctx, w, uc.Outbox, actor, items)
	})
	if errors.Is(err, UnknownSetItem) {
		return NotFound
	}
	return err
}

// changeItems runs change with the cycle with id, which the actor has to find, and the work
// items with ids, with the workspace locked. It fails as itemSetViewer.choose does, with
// CycleClosed for the cycle.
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
		c, err := findCycle(ctx, w, viewer, id)
		if err != nil {
			return err
		}
		items, err := viewer.choose(ctx, w, ids, c.requireOpen)
		if err != nil {
			return err
		}
		return change(w, c, items)
	})
}

// requireNoneActive returns ActiveElsewhere when another active cycle than c has one of the
// work items with ids.
func requireNoneActive(ctx context.Context, w CycleWriter, actor Actor, c Cycle, ids []string) error {
	elsewhere, err := w.ActiveElsewhere(ctx, c, ids)
	if err != nil || len(elsewhere) == 0 {
		return err
	}
	items, err := readItems(ctx, w, actor, c.WorkspaceID, elsewhere)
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
