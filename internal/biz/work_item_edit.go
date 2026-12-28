package biz

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

// WorkItemPatch holds the changes of a work item.
type WorkItemPatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From time.Time
	WorkItemValues
	// StatusID is another status, or nil. ExpectedStatusID is the one that the actor saw.
	StatusID         *string
	ExpectedStatusID string
	// Confirmed accepts unfinished sub-items.
	Confirmed bool
}

// editedFields returns the keys of the fields for which patch, which is canonical, needs a
// right: standard ones, and custom ones, of which the workspace defines defined. A field with
// its present value needs none, unless the actor may not view it: the answer would tell them
// the value.
func (patch WorkItemPatch) editedFields(ctx context.Context, i ReachedWorkItem, defined []CustomField) (standard, custom []string, err error) {
	needing := func(named []namedField) []string {
		var keys []string
		for _, f := range named {
			if f.differs || !i.Views(f.key) {
				keys = append(keys, f.key)
			}
		}
		return keys
	}
	named, err := patch.customNamed(ctx, defined, i.seen(i.hides))
	return needing(patch.standardNamed(i.WorkItem)), needing(named), err
}

// movesFrom reports whether patch, which is canonical, asks for a transition of a work item
// in the status with statusID. The present status is no change, unless the actor saw
// another one.
func (patch WorkItemPatch) movesFrom(statusID string) bool {
	return patch.StatusID != nil && (*patch.StatusID != statusID || patch.ExpectedStatusID != statusID)
}

// requireRights returns nil when the actor may make the whole change of i, which needs a
// right to edit each of the fields, a view of their counterparts and, when moves is set, the
// transition. Without the right for every part it returns Forbidden, or NotFound when they may not even view i and hold
// none. It returns StatusChanged when i left the status that they saw.
func (patch WorkItemPatch) requireRights(i ReachedWorkItem, fields []string, moves bool) error {
	change := WorkItemChange{Fields: fields}
	if moves {
		change.FromStatus, change.ToStatus = patch.ExpectedStatusID, *patch.StatusID
	}
	if !i.Viewable() && !slices.ContainsFunc(change.Actions(), i.rights.Permits) {
		return NotFound
	}
	needed := WorkItemChange{Fields: fields}.Actions()
	if !i.Viewable() {
		// A conflict, or the lack of one, would tell the status to somebody who may not move
		// the work item from it.
		if patch.StatusID != nil && *patch.StatusID == patch.ExpectedStatusID {
			return Forbidden
		}
		needed = change.Actions()
	}
	if err := i.rights.requireAll(needed); err != nil {
		return err
	}
	if slices.ContainsFunc(fields, func(key string) bool { return !i.viewsCounterpart(key) }) {
		return Forbidden
	}
	if moves && patch.ExpectedStatusID != i.Status.ID {
		return StatusChanged
	}
	return i.rights.requireAll(change.Actions())
}

// Update applies patch to the work item with id, all of it or nothing. Every field that
// changes needs EditWorkItemField for its key and a view of its counterpart, and another status
// its transition, judged on the state before the change. Whoever holds the rights needs none to view the work item,
// see ReachedWorkItem.Viewable. The history gets one entry, and an outbox event announces
// it. Update returns, in this order, what requireBounded and requireRights do, WorkItemChanged when the work
// item is no longer as the patch started from, ProjectArchived, WorkItemArchived, what
// WorkItemValues.valued does, and what RequireTransition does about the values after the change.
func (uc WorkItemUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch WorkItemPatch) (_ ReachedWorkItem, err error) {
	id, patch.WorkItemValues = strings.ToLower(id), patch.canonical()
	patch.StatusID, patch.ExpectedStatusID = lowered(patch.StatusID), strings.ToLower(patch.ExpectedStatusID)
	if patch.StatusID != nil && patch.ExpectedStatusID == "" {
		return ReachedWorkItem{}, MissingExpectedStatus
	}
	if err := requireBounded(patch.CustomFields); err != nil {
		return ReachedWorkItem{}, err
	}
	event := AuditEvent{Action: AuditWorkItemUpdate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"item_id": id}}
	defer func() { uc.auditRefusal(ctx, event, err) }()
	var saved ReachedWorkItem
	err = uc.Repo.WithWorkItemTransaction(ctx, func(w WorkItemWriter) error {
		workspace, err := lockAround(ctx, w, actor, workspaceID, id, patch.people()...)
		if err != nil {
			return err
		}
		before, err := readForChange(ctx, w, actor, workspace.ID, id)
		if err != nil {
			return err
		}
		defined, err := w.CustomFields(ctx, workspace.ID)
		if err != nil {
			return err
		}
		standard, custom, err := patch.editedFields(ctx, before, defined)
		if err != nil {
			return err
		}
		edited, moves := append(append([]string{}, standard...), custom...), patch.movesFrom(before.Status.ID)
		event.Details["fields"] = edited
		if moves {
			event.Details["from_status_id"], event.Details["to_status_id"] = patch.ExpectedStatusID, *patch.StatusID
		}
		if err := patch.requireRights(before, edited, moves); err != nil {
			return err
		}
		if !sameRevision(patch.From, before.UpdatedAt) {
			return WorkItemChanged
		}
		after, err := uc.edited(ctx, w, actor, patch, before, custom)
		if err != nil {
			return err
		}
		kind := ItemUpdated
		if moves {
			kind = ItemTransitioned
			relationships, err := w.Relationships(ctx, workspace.ID, before.ID)
			if err != nil {
				return err
			}
			subItems, err := w.SubItems(ctx, workspace.ID, before.ID)
			if err != nil {
				return err
			}
			after.Status, err = RequireTransition(ctx, w, actor, workspace.ID, SubmittedTransition{Resource: before.resource(), ListID: before.ListID,
				StatusID: before.Status.ID, ExpectedStatusID: patch.ExpectedStatusID, ToStatusID: *patch.StatusID, Item: after.transitionItem(relationships, subItems), Confirmed: patch.Confirmed})
			if err != nil {
				return err
			}
		}
		changes := itemChanges(before.WorkItem, after)
		if len(changes) == 0 {
			saved = before
			return nil
		}
		if err := w.UpdateWorkItem(ctx, after); err != nil {
			return err
		}
		if err := w.SaveFieldValues(ctx, workspace.ID, ChangedValues{after, custom}); err != nil {
			return err
		}
		if err := uc.recordItemActivity(ctx, w, kind, after, actor, changes); err != nil {
			return err
		}
		// The change can take away what allowed it, such as an assignment.
		saved, err = readForChange(ctx, w, actor, workspace.ID, id)
		return err
	})
	if err != nil {
		return ReachedWorkItem{}, err
	}
	return saved, nil
}

// readForChange returns the work item with id and what the actor may do with it, also when
// they may not view it.
func readForChange(ctx context.Context, w WorkItemWriter, actor Actor, workspaceID, id string) (ReachedWorkItem, error) {
	stored, err := w.WorkItem(ctx, workspaceID, id)
	if err != nil {
		return ReachedWorkItem{}, err
	}
	state, err := w.ActorAccess(ctx, actor, workspaceID, stored.ScopeID)
	if err != nil {
		return ReachedWorkItem{}, err
	}
	return ReachedWorkItem{WorkItem: stored, rights: state.DecideOn(actor.UserID, stored.resource())}.detailed(ctx, w, actor)
}

// edited returns before with the values of patch, those in the custom fields with keys
// included. It returns ProjectArchived, WorkItemArchived and what WorkItemValues.valued does.
func (uc WorkItemUsecase) edited(ctx context.Context, w WorkItemWriter, actor Actor, patch WorkItemPatch, before ReachedWorkItem, keys []string) (WorkItem, error) {
	place, err := findItemPlace(ctx, w, before.WorkspaceID, before.ListID)
	if err != nil {
		return WorkItem{}, err
	}
	if err := place.project.requireActive(); err != nil {
		return WorkItem{}, err
	}
	if err := requireUnarchived(before.WorkItem); err != nil {
		return WorkItem{}, err
	}
	settings, err := readWorkItemSettings(ctx, w, place.project)
	if err != nil {
		return WorkItem{}, err
	}
	custom := newItemFieldEditor(w, actor, before.fields)
	custom.views, custom.hides = before.Views, before.hides
	return patch.valued(ctx, custom, place.fields(), settings, before.WorkItem, keys)
}

// transitionItem returns what counts of i when it takes a transition. relationships and
// subItems are all of i, whoever may view the other work items.
func (i WorkItem) transitionItem(relationships []Relationship, subItems []SubItem) TransitionItem {
	item := TransitionItem{Fields: map[string]string{}, CustomFields: map[string]string{}, Relationships: readKeys(relationships, i.ID), ReviewLink: i.ReviewLink, SubItems: subItems}
	for _, f := range itemFieldValues {
		if value := f.value(i); value != nil {
			item.Fields[f.key] = fmt.Sprint(value)
		}
	}
	for _, v := range i.CustomFields {
		item.CustomFields[v.Field.Key] = fmt.Sprint(v.Value)
	}
	return item
}
