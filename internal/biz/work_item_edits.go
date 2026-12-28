package biz

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// EditedItem names a work item to change, as the actor saw it.
type EditedItem struct {
	ID string
	// From is its UpdatedAt, and ExpectedStatusID its status, which only another one needs.
	From             time.Time
	ExpectedStatusID string
}

// WorkItemEdits asks for the same changes of several work items.
type WorkItemEdits struct {
	// Items name each work item once.
	Items []EditedItem
	// Changes are for every one of Items, which tell From and ExpectedStatusID.
	Changes WorkItemPatch
}

// canonical returns m with its IDs as PostgreSQL writes them.
func (m WorkItemEdits) canonical() WorkItemEdits {
	m.Items = slices.Clone(m.Items)
	for n, i := range m.Items {
		m.Items[n].ID, m.Items[n].ExpectedStatusID = strings.ToLower(i.ID), strings.ToLower(i.ExpectedStatusID)
	}
	c := &m.Changes
	c.WorkItemValues, c.StatusID = c.canonical(), lowered(c.StatusID)
	c.Labels, c.Assignees = c.Labels.canonical(), c.Assignees.canonical()
	return m
}

func (m WorkItemEdits) itemIDs() []string {
	ids := make([]string, len(m.Items))
	for n, i := range m.Items {
		ids[n] = i.ID
	}
	return ids
}

// requireComplete returns RefusedChanges for what requireBounded refuses, and a RefusedEntry
// with MissingExpectedStatus for the first work item without a status that it needs.
func (m WorkItemEdits) requireComplete() error {
	if err := requireBounded(m.Changes.CustomFields); err != nil {
		return RefusedChanges{err}
	}
	for n, i := range m.Items {
		if m.Changes.StatusID != nil && i.ExpectedStatusID == "" {
			return RefusedEntry{EditedItemEntry, n, MissingExpectedStatus}
		}
	}
	return nil
}

// ReferenceChange adds labels or people to those of a work item and takes others away.
type ReferenceChange struct{ Add, Remove []string }

func (c ReferenceChange) canonical() ReferenceChange {
	return ReferenceChange{canonicalIDs(c.Add), canonicalIDs(c.Remove)}
}

func (c ReferenceChange) isEmpty() bool { return len(c.Add) == 0 && len(c.Remove) == 0 }

// of returns present after c, as canonicalIDs does.
func (c ReferenceChange) of(present []string) []string {
	return canonicalIDs(append(without(present, c.Remove), c.Add...))
}

// without returns a copy of ids that lacks those in removed.
func without(ids, removed []string) []string {
	return slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return slices.Contains(removed, id) })
}

// resolved returns patch, which is canonical, with the labels and assignees that i gets from
// its ReferenceChanges.
func (patch WorkItemPatch) resolved(i WorkItem) WorkItemPatch {
	if !patch.Labels.isEmpty() {
		patch.LabelIDs = new(patch.Labels.of(referenceIDs(i.Labels)))
	}
	if !patch.Assignees.isEmpty() {
		next := patch.Assignees.of(referenceIDs(i.assigned()))
		patch.AssigneeIDs, patch.keptAssigneeIDs = &next, without(next, patch.Assignees.Add)
	}
	return patch
}

// RefusedChanges is what is wrong with WorkItemEdits.Changes for any work item.
type RefusedChanges struct{ Err error }

func (e RefusedChanges) Error() string { return "changes: " + e.Err.Error() }
func (e RefusedChanges) Unwrap() error { return e.Err }

// RefusedEdits is WorkItemEditsRefused with every work item that stops the change, in the
// order of WorkItemEdits.Items.
type RefusedEdits []RefusedEntry

func (e RefusedEdits) Error() string {
	refused := make([]string, len(e))
	for n, entry := range e {
		refused[n] = entry.Error()
	}
	return fmt.Sprintf("%s: %s", WorkItemEditsRefused, strings.Join(refused, "; "))
}
func (e RefusedEdits) Unwrap() error { return WorkItemEditsRefused }

// forbid reports whether the actor lacks a right for one of the work items.
func (e RefusedEdits) forbid() bool {
	return slices.ContainsFunc(e, func(entry RefusedEntry) bool { return errors.Is(entry, Forbidden) })
}

// refusesEdit reports whether err, a result of planEdit, is about the work item and what the
// actor asked. Any other error is one of the operation.
func refusesEdit(err error) bool {
	_, failed := errors.AsType[Failure](err)
	_, invalid := errors.AsType[RefusedValues](err)
	return failed || invalid
}

// UpdateSeveral makes the changes of m to each of its work items, or to none, and returns
// them in their order with the number of those that are different now. Each is judged as
// Update does, on the state before all of the changes, except that a sub-item counts with the
// status that it gets here once its own change is accepted and the actor may view it and its
// parent. For any other one the answer would tell that it is a sub-item. The history of each gets its own entry. UpdateSeveral returns
// what requireComplete does, and RefusedEdits when it cannot change one of them. A work item
// that the actor may neither view nor change is NotFound in it, like one that does not exist.
func (uc WorkItemUsecase) UpdateSeveral(ctx context.Context, actor Actor, workspaceID string, m WorkItemEdits) (saved []ReachedWorkItem, changed int, err error) {
	m = m.canonical()
	if err := m.requireComplete(); err != nil {
		return nil, 0, err
	}
	event := AuditEvent{Action: AuditWorkItemUpdate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"item_ids": m.itemIDs()}}
	defer func() {
		refusal := err
		if refused, several := errors.AsType[RefusedEdits](err); several && refused.forbid() {
			refusal = Forbidden
		}
		uc.auditRefusal(ctx, event, refusal)
	}()
	err = uc.Repo.WithWorkItemTransaction(ctx, func(w WorkItemWriter) error {
		people, err := peopleAroundItems(ctx, w, workspaceID, m.itemIDs())
		if err != nil {
			return err
		}
		workspace, err := LockForChange(ctx, w, actor, workspaceID, slices.Concat(people, m.Changes.people(), m.Changes.Assignees.Add)...)
		if err != nil {
			return err
		}
		before, err := newItemBatch(ctx, w, actor, workspace.ID, m.itemIDs())
		if err != nil {
			return err
		}
		edits, err := uc.planEdits(ctx, before, actor, workspace.ID, m, event.Details)
		if err != nil {
			return err
		}
		if err := uc.saveEdits(ctx, w, actor, workspace.ID, edits...); err != nil {
			return err
		}
		// The changes can take away what allowed them, such as an assignment.
		after, err := newItemBatch(ctx, w, actor, workspace.ID, m.itemIDs())
		if err != nil {
			return err
		}
		for _, e := range edits {
			if len(e.changes) > 0 {
				changed++
			}
			i, err := readForChange(ctx, after, actor, workspace.ID, e.after.ID)
			if err != nil {
				return err
			}
			saved = append(saved, i)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return saved, changed, nil
}

// bottomUp returns the positions of m.Items in an order in which each work item comes after
// its sub-items among them.
func (m WorkItemEdits) bottomUp(b *itemBatch) []int {
	depths, positions := make([]int, len(m.Items)), make([]int, len(m.Items))
	for n, i := range m.Items {
		positions[n] = n
		// What is between two of them and not among them does not matter: only direct sub-items
		// count.
		for above := b.items[i.ID].Parent.ID; depths[n] < len(m.Items); depths[n]++ {
			parent, among := b.items[above]
			if !among {
				break
			}
			above = parent.Parent.ID
		}
	}
	slices.SortStableFunc(positions, func(a, b int) int { return depths[b] - depths[a] })
	return positions
}

// judgedEdit is what planEdit says about one of several work items, and what the actor tried.
type judgedEdit struct {
	itemEdit
	err   error
	tried map[string]any
}

// planEdits judges the changes of m for each of its work items, which b has, and stores
// nothing. It returns RefusedEdits with all that cannot change. attempt gets what the actor
// tried without a right, for the audit trail.
func (uc WorkItemUsecase) planEdits(ctx context.Context, b *itemBatch, actor Actor, workspaceID string, m WorkItemEdits, attempt map[string]any) ([]itemEdit, error) {
	judged := make([]judgedEdit, len(m.Items))
	patch := m.Changes
	for _, n := range m.bottomUp(b) {
		i, tried := m.Items[n], map[string]any{}
		patch.From, patch.ExpectedStatusID = i.From, i.ExpectedStatusID
		e, err := uc.planEdit(ctx, b, actor, workspaceID, i.ID, patch, tried)
		if err != nil && !refusesEdit(err) {
			return nil, err
		}
		judged[n] = judgedEdit{e, err, tried}
		if err == nil && e.viewable && patch.StatusID != nil {
			patch.along = append(patch.along, i.ID)
		}
	}
	var refused RefusedEdits
	var edits []itemEdit
	forbidden, fields := []string{}, []string{}
	for n, j := range judged {
		if j.err == nil {
			edits = append(edits, j.itemEdit)
			continue
		}
		refused = append(refused, RefusedEntry{EditedItemEntry, n, j.err})
		if errors.Is(j.err, Forbidden) {
			named, _ := j.tried["fields"].([]string)
			forbidden, fields = append(forbidden, m.Items[n].ID), append(fields, named...)
		}
	}
	if len(refused) == 0 {
		return edits, nil
	}
	if len(forbidden) > 0 {
		slices.Sort(fields)
		attempt["item_ids"], attempt["fields"] = forbidden, slices.Compact(fields)
		if m.Changes.StatusID != nil {
			attempt["to_status_id"] = *m.Changes.StatusID
		}
	}
	return nil, refused
}
