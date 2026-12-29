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
	// Labels and Assignees leave alone what they do not name, where LabelIDs and AssigneeIDs
	// name the only ones.
	Labels, Assignees ReferenceChange
	// StatusID is another status, or nil. ExpectedStatusID is the one that the actor saw.
	StatusID         *string
	ExpectedStatusID string
	// Confirmed accepts unfinished sub-items.
	Confirmed bool
	// along are the IDs of the work items that get StatusID in the same transaction, as far as
	// the actor may know about them.
	along []string
	// keptAssigneeIDs are those of AssigneeIDs who are assigned already and whom Assignees does
	// not name.
	keptAssigneeIDs []string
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
		if err := uc.edit(ctx, w, actor, workspace.ID, id, patch, event.Details); err != nil {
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

// edit is Update for a patch that is canonical, with everybody locked whom the change concerns.
// attempt is as planEdit takes it.
func (uc WorkItemUsecase) edit(ctx context.Context, w WorkItemWriter, actor Actor, workspaceID, id string, patch WorkItemPatch, attempt map[string]any) error {
	e, err := uc.planEdit(ctx, w, actor, workspaceID, id, patch, attempt)
	if err != nil {
		return err
	}
	return uc.saveEdits(ctx, w, actor, workspaceID, e)
}

// itemEdit is a permitted change of a work item before it is stored.
type itemEdit struct {
	after WorkItem
	kind  ActivityKind
	// custom are the keys of the custom fields that the actor changes.
	custom []string
	// changes are empty when after is the present state.
	changes []FieldChange
	// approval is the request whose approval the transition uses up, or nil.
	approval *ApprovalRequest
	// viewable is set when the actor may view the work item before the change.
	viewable bool
}

// planEdit judges patch, which is canonical, for the work item with id and stores nothing.
// attempt gets what the actor tried, for the audit trail. planEdit returns from
// requireRights on what Update does.
func (uc WorkItemUsecase) planEdit(ctx context.Context, w WorkItemWriter, actor Actor, workspaceID, id string, patch WorkItemPatch, attempt map[string]any) (itemEdit, error) {
	before, err := readForChange(ctx, w, actor, workspaceID, id)
	if err != nil {
		return itemEdit{}, err
	}
	patch = patch.resolved(before.WorkItem)
	defined, err := w.CustomFields(ctx, workspaceID)
	if err != nil {
		return itemEdit{}, err
	}
	standard, custom, err := patch.editedFields(ctx, before, defined)
	if err != nil {
		return itemEdit{}, err
	}
	edited, moves := append(append([]string{}, standard...), custom...), patch.movesFrom(before.Status.ID)
	attempt["fields"] = edited
	if moves {
		attempt["from_status_id"], attempt["to_status_id"] = patch.ExpectedStatusID, *patch.StatusID
	}
	if err := patch.requireRights(before, edited, moves); err != nil {
		return itemEdit{}, err
	}
	if !sameRevision(patch.From, before.UpdatedAt) {
		return itemEdit{}, WorkItemChanged
	}
	after, err := uc.edited(ctx, w, actor, patch, before, custom)
	if err != nil {
		return itemEdit{}, err
	}
	kind, approval := ItemUpdated, (*ApprovalRequest)(nil)
	if moves {
		kind = ItemTransitioned
		relationships, err := w.Relationships(ctx, workspaceID, before.ID)
		if err != nil {
			return itemEdit{}, err
		}
		subItems, err := w.SubItems(ctx, workspaceID, before.ID)
		if err != nil {
			return itemEdit{}, err
		}
		along := patch.along
		if !before.Viewable() {
			// The number of unfinished sub-items would tell which of them belong to it.
			along = nil
		}
		permitted, err := RequireTransition(ctx, w, actor, workspaceID, SubmittedTransition{Resource: before.resource(), After: after, ListID: before.ListID,
			StatusID: before.Status.ID, ExpectedStatusID: patch.ExpectedStatusID, ToStatusID: *patch.StatusID, Item: after.transitionItem(relationships, subItems), Along: along, Confirmed: patch.Confirmed})
		if err != nil {
			return itemEdit{}, err
		}
		after.Status, approval = permitted.To, permitted.Approval
	}
	return itemEdit{after: after, kind: kind, custom: custom, changes: itemChanges(before.WorkItem, after), approval: approval, viewable: before.Viewable()}, nil
}

// saveEdits stores edits of the workspace that change something. The history of each work
// item gets one entry, and an outbox event announces it.
func (uc WorkItemUsecase) saveEdits(ctx context.Context, w WorkItemWriter, actor Actor, workspaceID string, edits ...itemEdit) error {
	var values []ChangedValues
	var activities []WorkItemActivity
	for _, e := range edits {
		if len(e.changes) == 0 {
			continue
		}
		if err := w.UpdateWorkItem(ctx, e.after, actor.person()); err != nil {
			return err
		}
		a, err := newItemActivity(e.kind, e.after, actor, e.changes)
		if err != nil {
			return err
		}
		if e.approval != nil {
			if err := w.UseApproval(ctx, *e.approval, a.At); err != nil {
				return err
			}
		}
		values, activities = append(values, ChangedValues{e.after, e.custom}), append(activities, a)
	}
	if len(activities) == 0 {
		return nil
	}
	if err := w.SaveFieldValues(ctx, workspaceID, values...); err != nil {
		return err
	}
	return uc.recordActivities(ctx, w, workspaceID, actor, activities)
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
	custom.views, custom.hides, custom.keptAssigneeIDs, custom.isWritten = before.Views, before.hides, patch.keptAssigneeIDs, true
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
