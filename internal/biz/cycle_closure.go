package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
)

// CycleSnapshot is what the closure of a cycle recorded besides the facts about its work
// items. Nothing changes the facts later.
type CycleSnapshot struct {
	ClosedAt time.Time
	// Measure is how the estimates added up then, nil when the project did not estimate.
	Measure *EstimateMeasure
	// TransferredTo is the cycle that took the unfinished work, empty for none.
	TransferredTo NamedReference
}

// CycleClosure is what the closure of a cycle and the transfer of its unfinished work came to.
type CycleClosure struct {
	ReachedCycle
	// Transfer is nil while nobody transferred the work.
	Transfer *CycleTransfer
}

// CycleTransfer counts the work items of a closed cycle that were unfinished at its closure.
type CycleTransfer struct {
	// Transferred are those that the destination has since the transfer, and Hidden the ones
	// among them that the actor may not view.
	Transferred, Hidden int
	// Skipped are those that stayed behind.
	Skipped int
}

// cycleClosureWriter closes cycles and carries their work forward.
type cycleClosureWriter interface {
	estimationScaleReader
	// CloseCycle closes the active cycle and stores its snapshot, whose estimates add up as m
	// tells. It records every work item that the cycle had since its start, except those in the
	// Trash.
	CloseCycle(ctx context.Context, c Cycle, m *EstimateMeasure, at time.Time) error
	// UnfinishedResults returns the IDs of the work items that the closed cycle had at its
	// closure and that were neither completed nor cancelled then.
	UnfinishedResults(ctx context.Context, c Cycle) ([]string, error)
	// RecordTransfer stores that the closed cycle gave the work items with ids to the other one.
	RecordTransfer(ctx context.Context, from, to Cycle, ids []string) error
	// CountTransfer returns what the transfer of the closed cycle came to for the actor.
	CountTransfer(ctx context.Context, actor Actor, c Cycle) (CycleTransfer, error)
}

// Close closes the active cycle with id and records its results. With a destinationID it
// transfers the unfinished work too, as Transfer does. For a cycle that is closed already it
// only does what is left of the transfer, and otherwise changes nothing. It returns
// CycleNotActive for a planned cycle.
func (uc CycleUsecase) Close(ctx context.Context, actor Actor, workspaceID, projectID, id, destinationID string) (CycleClosure, error) {
	event := cycleEvent(AuditCycleClose, workspaceID, projectID, id)
	return uc.conclude(ctx, actor, event, workspaceID, projectID, id, destinationID, func(w CycleWriter, p Project, c Cycle) (closed bool, err error) {
		switch c.State {
		case CycleEnded:
			return false, nil
		case CycleActive:
		default:
			return false, CycleNotActive
		}
		scale, err := projectScale(ctx, w, p)
		if err != nil {
			return false, err
		}
		return true, w.CloseCycle(ctx, c, scale.measure(), time.Now().UTC())
	})
}

// Transfer puts the unfinished work of the closed cycle with id into the one with
// destinationID and leaves the closed cycle as it is. That happens once: a repetition changes
// nothing, and another destination returns CycleAlreadyTransferred. The actor needs no right
// for the work items. It returns CycleNotClosed, and InvalidCycleDestination.
func (uc CycleUsecase) Transfer(ctx context.Context, actor Actor, workspaceID, projectID, id, destinationID string) (CycleClosure, error) {
	event := cycleEvent(AuditCycleTransfer, workspaceID, projectID, id)
	return uc.conclude(ctx, actor, event, workspaceID, projectID, id, destinationID, func(_ CycleWriter, _ Project, c Cycle) (closed bool, err error) {
		if c.State != CycleEnded {
			return false, CycleNotClosed
		}
		return false, nil
	})
}

// conclude runs end with the cycle with id, which has to be closed afterwards, and then
// transfers its work unless destinationID is empty. end reports whether it closed the cycle.
// The audit trail gets the event unless nothing changed.
func (uc CycleUsecase) conclude(ctx context.Context, actor Actor, event AuditEvent, workspaceID, projectID, id, destinationID string, end func(w CycleWriter, p Project, c Cycle) (closed bool, err error)) (_ CycleClosure, err error) {
	destinationID = strings.ToLower(destinationID)
	if destinationID != "" {
		event.Details["destination_id"] = destinationID
	}
	changed := false
	defer func() {
		if changed || err != nil {
			uc.Audit.Result(ctx, event, err)
		}
	}()
	var saved CycleClosure
	err = uc.manage(ctx, actor, workspaceID, projectID, ManageCycles, nil, func(w CycleWriter, p Project) error {
		c, err := w.Cycle(ctx, p.WorkspaceID, p.ID, id)
		if err != nil {
			return err
		}
		if changed, err = end(w, p, c); err != nil {
			return err
		}
		if changed {
			if c, err = w.Cycle(ctx, p.WorkspaceID, p.ID, c.ID); err != nil {
				return err
			}
		}
		if destinationID != "" && c.Snapshot.TransferredTo.ID != destinationID {
			if err := uc.transfer(ctx, w, actor, c, destinationID); err != nil {
				return err
			}
			changed = true
		}
		saved, err = readClosure(ctx, w, actor, c)
		return err
	})
	if err != nil {
		return CycleClosure{}, err
	}
	return saved, nil
}

// transfer puts the unfinished work of the closed cycle from into another one and tells the
// histories of the work items.
func (uc CycleUsecase) transfer(ctx context.Context, w CycleWriter, actor Actor, from Cycle, destinationID string) error {
	if from.Snapshot.TransferredTo.ID != "" {
		return CycleAlreadyTransferred
	}
	to, err := w.Cycle(ctx, from.WorkspaceID, from.ProjectID, destinationID)
	if errors.Is(err, NotFound) {
		return InvalidCycleDestination
	}
	if err != nil {
		return err
	}
	// Dates in this form have the order of their texts.
	if to.State == CycleEnded || to.StartDate <= from.StartDate {
		return InvalidCycleDestination
	}
	items, err := transferable(ctx, w, from, to)
	if err != nil {
		return err
	}
	members, err := w.CycleMembers(ctx, to)
	if err != nil {
		return err
	}
	var added []WorkItem
	for _, i := range items {
		if !slices.Contains(members, i.ID) {
			// The work item does not show a closed cycle, but its history tells where it comes from.
			i.Cycles = append([]ItemCycle{{NamedReference{from.ID, from.Name}, from.State}}, i.Cycles...)
			added = append(added, i)
		}
	}
	if len(added) > 0 {
		if err := w.AddCycleItems(ctx, to, workItemIDs(added), actor.UserID, time.Now().UTC()); err != nil {
			return err
		}
		if err := recordItemSets(ctx, w, uc.Outbox, actor, added); err != nil {
			return err
		}
	}
	return w.RecordTransfer(ctx, from, to, workItemIDs(items))
}

// transferable returns the work items that were unfinished at the closure of from and that to
// can take now: those that are still unfinished, in the project, neither archived nor in the
// Trash, and in no other active cycle.
func transferable(ctx context.Context, w CycleWriter, from, to Cycle) ([]WorkItem, error) {
	ids, err := w.UnfinishedResults(ctx, from)
	if err != nil {
		return nil, err
	}
	items, err := w.WorkItems(ctx, from.WorkspaceID, ids)
	if err != nil {
		return nil, err
	}
	elsewhere, err := w.ActiveElsewhere(ctx, to, ids)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(items, func(i WorkItem) bool {
		finished := i.Status.Effect == EffectCompleted || i.Status.Effect == EffectCancelled
		return finished || i.ProjectID != from.ProjectID || i.ArchivedAt != nil || slices.Contains(elsewhere, i.ID)
	}), nil
}

// readClosure returns the closed cycle and its transfer as the actor finds them.
func readClosure(ctx context.Context, w CycleWriter, actor Actor, c Cycle) (CycleClosure, error) {
	reached, err := readCycle(ctx, w, actor, c.WorkspaceID, c.ProjectID, c.ID)
	if err != nil || reached.Snapshot.TransferredTo.ID == "" {
		return CycleClosure{ReachedCycle: reached}, err
	}
	transfer, err := w.CountTransfer(ctx, actor, c)
	return CycleClosure{ReachedCycle: reached, Transfer: &transfer}, err
}
