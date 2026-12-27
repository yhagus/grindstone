package biz

import (
	"context"
	"strings"
	"time"
)

// WorkItemPatch holds the changes of a work item.
type WorkItemPatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From time.Time
	WorkItemValues
}

// editedFields returns the keys of the fields for which patch, which is canonical, needs a
// right. A field with its present value needs none, unless the actor may not view it: the
// answer would tell them the value.
func (patch WorkItemPatch) editedFields(i ReachedWorkItem) []string {
	var keys []string
	for _, f := range patch.named(i.WorkItem) {
		if f.differs || !i.Views(f.key) {
			keys = append(keys, f.key)
		}
	}
	return keys
}

// Update applies patch to the work item with id, all of it or nothing. Every field that
// changes needs EditWorkItemField for its key, judged on the state before the change. The
// history gets one entry, and an outbox event announces it. Update returns WorkItemChanged
// when the work item is no longer as the patch started from, ProjectArchived, and what
// WorkItemValues.valued does.
func (uc WorkItemUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch WorkItemPatch) (_ ReachedWorkItem, err error) {
	id, patch.WorkItemValues = strings.ToLower(id), patch.canonical()
	event := AuditEvent{Action: AuditWorkItemUpdate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"item_id": id}}
	defer func() { uc.auditRefusal(ctx, event, err) }()
	var saved ReachedWorkItem
	err = uc.Repo.WithWorkItemTransaction(ctx, func(w WorkItemWriter) error {
		workspace, err := lockAround(ctx, w, actor, workspaceID, id, patch.people()...)
		if err != nil {
			return err
		}
		stored, err := w.WorkItem(ctx, workspace.ID, id)
		if err != nil {
			return err
		}
		before, err := reachWorkItem(ctx, w, actor, stored)
		if err != nil {
			return err
		}
		edited := patch.editedFields(before)
		event.Details["fields"] = edited
		if err := before.rights.requireAll(WorkItemChange{Fields: edited}.Actions()); err != nil {
			return err
		}
		if !sameRevision(patch.From, before.UpdatedAt) {
			return WorkItemChanged
		}
		place, err := findItemPlace(ctx, w, workspace.ID, before.ListID)
		if err != nil {
			return err
		}
		if err := place.project.requireActive(); err != nil {
			return err
		}
		settings, err := readWorkItemSettings(ctx, w, place.project)
		if err != nil {
			return err
		}
		after, err := patch.valued(ctx, w, place, settings, before.WorkItem)
		if err != nil {
			return err
		}
		changes := itemChanges(before.WorkItem, after)
		if len(changes) == 0 {
			saved = before
			return nil
		}
		if err := w.UpdateWorkItem(ctx, after); err != nil {
			return err
		}
		if err := uc.recordItemActivity(ctx, w, ItemUpdated, after, actor, changes); err != nil {
			return err
		}
		if stored, err = w.WorkItem(ctx, workspace.ID, id); err != nil {
			return err
		}
		state, err := w.ActorAccess(ctx, actor, workspace.ID, stored.ScopeID)
		if err != nil {
			return err
		}
		// The change can take away what allowed it, such as an assignment.
		saved = ReachedWorkItem{stored, state.DecideOn(actor.UserID, stored.resource())}
		return nil
	})
	if err != nil {
		return ReachedWorkItem{}, err
	}
	return saved, nil
}
