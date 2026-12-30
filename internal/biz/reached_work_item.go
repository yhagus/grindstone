package biz

import (
	"context"
	"slices"
)

// counterparts names for each field that is judged together with another one the key of that:
// a due date is not before the start date, and the primary assignee is among the assignees.
// The cycles need a view of their own, because the answer to another one tells whether the
// work item has an active one. So do the modules: a refused removal tells whether one has it.
var counterparts = map[string]string{CyclesField: CyclesField, ModulesField: ModulesField, StartDateField: DueDateField, DueDateField: StartDateField, AssigneesField: PrimaryField, PrimaryField: AssigneesField}

// ReachedWorkItem is a work item with what the user who asked may do with it.
type ReachedWorkItem struct {
	WorkItem
	rights Decision
	// fields are the custom fields that the work item has: those that count in its list,
	// enabled or not. In a list of work items they are missing, except those that a
	// WorkItemQuery names.
	fields []ConfiguredField
	// transitions are those of the workflow that lead from the present status.
	transitions []Transition
	// hides reports whether the user may not view the work item with an ID, which has to be
	// one to which this one refers.
	hides func(id string) bool
	// described are the references of the description that lead somewhere. In a list of work
	// items they are missing, like the description.
	described resolvedReferences
	// isFollowing is missing in a list of work items too.
	isFollowing bool
	// source is the comment from which the work item was created, if there is one that the user
	// may know. It is missing in a list of work items too.
	source *SourceComment
	// schedule is the schedule that created the work item, if one did. It is missing in a list of
	// work items too.
	schedule *SourceSchedule
	// passage is the text of a page from which it was created, like source.
	passage *SourcePassage
	// request is the intake request that became the work item, like source.
	request IntakeRequestReference
}

// DescribedPeople returns those whom the description mentions and who may view the work item
// now, by name. They belong to the description, so leave them out with it.
func (i ReachedWorkItem) DescribedPeople() []NamedReference { return i.described.mentions }

// DescribedFiles returns the files of the work item to which the description refers, as
// DescribedPeople does the people.
func (i ReachedWorkItem) DescribedFiles() []NamedReference { return i.described.attachments }

// Following reports whether the user follows the work item, except in a list of them.
func (i ReachedWorkItem) Following() bool { return i.isFollowing }

// Source returns the comment from which the work item was created, except in a list of work items.
// It is nil without one, and while the user may not view the work item or page with the comment.
func (i ReachedWorkItem) Source() *SourceComment { return i.source }

// Schedule returns the schedule that created the work item, nil without one and in a list of work
// items.
func (i ReachedWorkItem) Schedule() *SourceSchedule { return i.schedule }

// SourcePassage returns the text of a page from which the work item was created, except in a list of
// work items. It is nil without one, and while the user may not view the page.
func (i ReachedWorkItem) SourcePassage() *SourcePassage { return i.passage }

// SourceRequest returns the intake request that became the work item, except in a list of work items. It is
// empty without one, and while the user may not read the request.
func (i ReachedWorkItem) SourceRequest() IntakeRequestReference { return i.request }

// Viewable reports whether the user may view the work item at all. Otherwise tell them
// nothing about it but its ID and UpdatedAt, after a change that they could make.
func (i ReachedWorkItem) Viewable() bool { return i.rights.Allows(ViewWorkItem) }

// Views reports whether the user may view the field with key. Whoever may view the work
// item sees its title, key, status, place, creator and dates without asking. Leave out any
// other field of which Views says no, without a trace.
func (i ReachedWorkItem) Views(key string) bool { return i.Viewable() && i.rights.viewsItemField(key) }

// viewsCounterpart reports whether the user may view the field together with which the one
// with key is judged, if there is one. Otherwise the answer to a change would tell them what
// the work item has there.
func (i ReachedWorkItem) viewsCounterpart(key string) bool {
	other, paired := counterparts[key]
	return !paired || i.Views(other)
}

// edits reports whether the user may edit the standard field with key.
func (i ReachedWorkItem) edits(key string) bool {
	return i.rights.Permits(Action{Permission: EditWorkItemField, Target: key}) && i.viewsCounterpart(key)
}

// VisibleParent returns the parent, nil for none. Of one that the user may not view it only
// tells that it is there.
func (i ReachedWorkItem) VisibleParent() (parent *ItemReference, hidden bool) {
	switch {
	case i.Parent.ID == "" || i.Parent.Trashed:
		return nil, false
	case i.hides(i.Parent.ID):
		return nil, true
	default:
		return &i.Parent.ItemReference, false
	}
}

// VisibleValues returns the value of each custom field that the user may view, by key: of
// those that the list enables, nil for none, and of every other one with a value. A work
// item that the user may not view is left out of the value that refers to it.
func (i ReachedWorkItem) VisibleValues() map[string]FieldValue {
	values := map[string]FieldValue{}
	for _, c := range i.visibleFields() {
		v, _ := i.seen(i.hides).customValue(c.Key)
		values[c.Key] = v.Value
	}
	return values
}

// visibleFields returns the custom fields that the list enables and those with a value, as
// far as the user may view them.
func (i ReachedWorkItem) visibleFields() []CustomField {
	var visible []CustomField
	for _, c := range i.fields {
		if c.Enabled && i.Views(c.Field.Key) {
			visible = append(visible, c.Field)
		}
	}
	for _, v := range i.CustomFields {
		if c, _ := fieldKeyed(i.fields, v.Field.Key); !c.Enabled && i.Views(v.Field.Key) {
			visible = append(visible, v.Field)
		}
	}
	return visible
}

// GrantedTransitions returns the transitions from the present status for which the user
// holds a grant. The work item can still lack what one requires.
func (i ReachedWorkItem) GrantedTransitions() []Transition {
	var granted []Transition
	for _, t := range i.transitions {
		if i.rights.Permits(Action{Permission: TransitionWorkItem, Target: t.Target()}) {
			granted = append(granted, t)
		}
	}
	return granted
}

// Estimates reports whether the user may view the estimate, which a work item has only while
// its project estimates.
func (i ReachedWorkItem) Estimates() bool {
	return i.EstimationScaleID != "" && i.Views(EstimateField)
}

// EditableFields returns the keys of the fields that the user may edit, in their order.
// ListField among them allows a move, for which the destination decides as well. A
// custom field that they may not view is not among them, because its key would disclose it.
func (i ReachedWorkItem) EditableFields() []string {
	editable := []string{}
	for _, key := range editableItemFields {
		if key == EstimateField && i.EstimationScaleID == "" {
			continue
		}
		if i.edits(key) {
			editable = append(editable, key)
		}
	}
	if i.rights.Permits(Action{Permission: EditWorkItemField, Target: ListField}) {
		editable = append(editable, ListField)
	}
	for _, f := range i.visibleFields() {
		if i.rights.Permits(Action{Permission: EditWorkItemField, Target: f.Key}) {
			editable = append(editable, f.Key)
		}
	}
	return editable
}

// shownItemFields are the keys in a history that need no grant of ViewWorkItemField.
var shownItemFields = []string{titleField, StatusItemField, ParentField, SubItemsField, ListField, ProjectField, KeyField}

// ShownItemField reports whether whoever may view a work item may view the field in its history
// without a grant of ViewWorkItemField.
func ShownItemField(key string) bool { return slices.Contains(shownItemFields, key) }

// viewsItemField is ReachedWorkItem.Views for the decision on a work item.
func (d Decision) viewsItemField(key string) bool {
	return ShownItemField(key) || d.Permits(Action{Permission: ViewWorkItemField, Target: key})
}

// reachWorkItem returns i with the rights of the actor, or NotFound unless they may view
// it.
func reachWorkItem(ctx context.Context, r accessReader, actor Actor, i WorkItem) (ReachedWorkItem, error) {
	state, err := r.ActorAccess(ctx, actor, i.WorkspaceID, i.ScopeID)
	if err != nil {
		return ReachedWorkItem{}, err
	}
	rights := state.DecideOn(actor.UserID, i.resource())
	if !rights.Allows(ViewWorkItem) {
		return ReachedWorkItem{}, NotFound
	}
	return ReachedWorkItem{WorkItem: i, rights: rights}, nil
}

// detailed returns i, whose rights are those of the actor, with everything else that a
// ReachedWorkItem tells.
func (i ReachedWorkItem) detailed(ctx context.Context, r itemDetailReader, actor Actor) (ReachedWorkItem, error) {
	fields, err := r.CustomFields(ctx, i.WorkspaceID)
	if err != nil {
		return ReachedWorkItem{}, err
	}
	if i.fields, err = placedFields(ctx, r, i.place(), fields); err != nil {
		return ReachedWorkItem{}, err
	}
	if i.hides, err = hiddenItems(ctx, r, actor, i.WorkspaceID, i.referredItems()); err != nil {
		return ReachedWorkItem{}, err
	}
	if i.Views(DescriptionField) {
		if i.described, err = referencesIn(i.Description).resolve(ctx, r, i.WorkItem); err != nil {
			return ReachedWorkItem{}, err
		}
	}
	if i.isFollowing, err = r.IsFollowing(ctx, i.subject(), actor.UserID); err != nil {
		return ReachedWorkItem{}, err
	}
	if i.source, err = i.sourceComment(ctx, r, actor); err != nil {
		return ReachedWorkItem{}, err
	}
	if i.schedule, err = i.sourceSchedule(ctx, r, actor); err != nil {
		return ReachedWorkItem{}, err
	}
	if i.passage, err = i.sourcePassage(ctx, r, actor); err != nil {
		return ReachedWorkItem{}, err
	}
	if i.request, err = i.sourceRequest(ctx, r, actor); err != nil {
		return ReachedWorkItem{}, err
	}
	i.transitions, err = r.TransitionsFrom(ctx, i.WorkspaceID, []string{i.Status.ID})
	return i, err
}
