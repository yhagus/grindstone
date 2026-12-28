package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
)

// NamedReference is something that a work item refers to, with its present name.
type NamedReference struct{ ID, Name string }

// WorkItem is a unit of work in one list. IDs are written as PostgreSQL returns them.
type WorkItem struct {
	ID, WorkspaceID, ProjectID, ListID string
	// ScopeID is the scope that contains the list and decides who may do what.
	ScopeID string
	// Key is the current one. Former ones lead to the work item too.
	Key   string
	Title string
	// Status is one of the effective workflow of the list.
	Status WorkflowStatus
	Type   NamedReference
	// Priority is empty for none.
	Priority    NamedReference
	Description string
	// Labels and Assignees are ordered by name.
	Labels    []NamedReference
	Assignees []Assignee
	// StartDate and DueDate are written as YYYY-MM-DD, empty for none.
	StartDate, DueDate string
	// ReviewLink is an http or https URL, empty for none.
	ReviewLink string
	// CustomFields are the values in custom fields, in any order. They are missing in a list
	// of work items.
	CustomFields []ItemFieldValue
	// Parent is one of the same project, whatever list has it.
	Parent ParentReference
	// CreatedBy is empty once the user is deleted.
	CreatedBy NamedReference
	// ArchivedAt is nil unless the work item is set aside.
	ArchivedAt *time.Time
	CreatedAt  time.Time
	// UpdatedAt is later after every change, so it tells two states apart.
	UpdatedAt time.Time
}

// Assignee is a member who is assigned to a work item. At most one is the primary one.
type Assignee struct {
	NamedReference
	Primary bool
}

// resource returns what decides access to i as it is now.
func (i WorkItem) resource() Resource {
	return Resource{Kind: WorkItemResource, ID: i.ID, ScopeID: i.ScopeID, CreatorID: i.CreatedBy.ID, AssigneeIDs: referenceIDs(i.assigned())}
}

// reference names i as it is called now.
func (i WorkItem) reference() ItemReference {
	return ItemReference{ID: i.ID, Key: i.Key, Title: i.Title}
}

func (i WorkItem) assigned() []NamedReference {
	assigned := make([]NamedReference, len(i.Assignees))
	for n, a := range i.Assignees {
		assigned[n] = a.NamedReference
	}
	return assigned
}

// primary returns the primary assignee, empty for none.
func (i WorkItem) primary() NamedReference {
	for _, a := range i.Assignees {
		if a.Primary {
			return a.NamedReference
		}
	}
	return NamedReference{}
}

func referenceIDs(references []NamedReference) []string {
	ids := make([]string, len(references))
	for i, r := range references {
		ids[i] = r.ID
	}
	return ids
}

// The keys under which a work item shows something, in grants, requirements and histories.
const (
	// titleField names what everybody sees who may view the work item, so only
	// EditWorkItemField is about it.
	titleField = "title"
	// StatusItemField is no field that anybody can be allowed to edit: its transitions are.
	StatusItemField     = "status"
	DescriptionField    = "description"
	TypeItemField       = "type"
	PriorityItemField   = "priority"
	LabelsField         = "labels"
	AssigneesField      = "assignees"
	PrimaryField        = "primary_assignee"
	StartDateField      = "start_date"
	DueDateField        = "due_date"
	ReviewLinkItemField = "review_link"
	// ListField is a field for EditWorkItemField alone, which allows a move with it.
	ListField = "list"
	// ProjectField and KeyField change with a move to another project. No grant is about them.
	ProjectField = "project"
	KeyField     = "key"
	// ParentField and SubItemsField are the hierarchy. No grant is about them either: whoever
	// views the work item may know that there is a parent or a sub-item.
	ParentField   = "parent"
	SubItemsField = "sub_items"
)

// editableItemFields are the keys that EditWorkItemField can name for a change of the work
// item itself, in the order in which people see them. Moving, which the key of the list
// allows, is another operation.
var editableItemFields = []string{titleField, DescriptionField, TypeItemField, PriorityItemField, LabelsField, AssigneesField, PrimaryField, StartDateField, DueDateField, ReviewLinkItemField}

// counterparts names for each field that is judged together with another one the key of that:
// a due date is not before the start date, and the primary assignee is among the assignees.
var counterparts = map[string]string{StartDateField: DueDateField, DueDateField: StartDateField, AssigneesField: PrimaryField, PrimaryField: AssigneesField}

// ReachedWorkItem is a work item with what the user who asked may do with it.
type ReachedWorkItem struct {
	WorkItem
	rights Decision
	// fields are the custom fields that the work item has: those that count in its list,
	// enabled or not. They are missing in a list of work items.
	fields []ConfiguredField
	// transitions are those of the workflow that lead from the present status.
	transitions []Transition
	// hides reports whether the user may not view the work item with an ID, which has to be
	// one to which this one refers. In a list of work items that is only the parent.
	hides func(id string) bool
}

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

// EditableFields returns the keys of the fields that the user may edit, in their order.
// ListField among them allows a move, for which the destination decides as well. A
// custom field that they may not view is not among them, because its key would disclose it.
func (i ReachedWorkItem) EditableFields() []string {
	editable := []string{}
	for _, key := range editableItemFields {
		if i.rights.Permits(Action{Permission: EditWorkItemField, Target: key}) && i.viewsCounterpart(key) {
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

// viewsItemField is ReachedWorkItem.Views for the decision on a work item.
func (d Decision) viewsItemField(key string) bool {
	return slices.Contains(shownItemFields, key) || d.Permits(Action{Permission: ViewWorkItemField, Target: key})
}

// WorkItemFilter chooses among the work items that somebody may view. Empty members
// choose all.
type WorkItemFilter struct {
	ProjectID, ListID string
	// Query is a part of the title or a whole key, in any case.
	Query string
	// Archived chooses the work items that are set aside instead of all others.
	Archived bool
}

// workItemReader reads one work item. One in the Trash does not exist for it. It does not
// ask whether the caller may see it.
type workItemReader interface {
	// WorkItem returns the work item with id of the workspace, or NotFound.
	WorkItem(ctx context.Context, workspaceID, id string) (WorkItem, error)
}

// transitionsReader reads where work items can go.
type transitionsReader interface {
	// TransitionsFrom returns the transitions of the workspace that lead from one of the
	// statuses, without their requirements, in the order of the statuses that they lead to.
	TransitionsFrom(ctx context.Context, workspaceID string, statusIDs []string) ([]Transition, error)
}

// itemDetailReader reads what a user may do with a work item.
type itemDetailReader interface {
	fieldActivationReader
	itemReferenceReader
	transitionsReader
}

// itemPlaceReader reads the lists of work items and what work items there can be.
type itemPlaceReader interface {
	fieldPlaceReader
	workflowReader
	workItemSettingsReader
}

// WorkItemSnapshot reads work items and what decides access to them at one moment.
type WorkItemSnapshot interface {
	memberWorkspaceReader
	workspaceAccessReader
	navigationReader
	itemPlaceReader
	itemValuesReader
	itemDetailReader
	workItemReader
	relationshipReader
	hierarchyReader
	movedItemReader
	startReader
	// WorkItemAt returns the work item with a current or former key, whose identifier is
	// written in capitals, or NotFound.
	WorkItemAt(ctx context.Context, workspaceID, identifier string, number int) (WorkItem, error)
	// VisibleWorkItems returns limit of the work items that match and that the actor may
	// view after offset, the newest first, and how many there are.
	VisibleWorkItems(ctx context.Context, actor Actor, workspaceID string, matching WorkItemFilter, offset, limit int) ([]WorkItem, int, error)
	// StaffMembers returns the members of the workspace with an enabled Staff identity
	// whose name or address contains query in any case, by name.
	StaffMembers(ctx context.Context, workspaceID, query string) ([]Member, error)
	activityReader
}

// WorkItemRepo stores work items with their keys and their history.
type WorkItemRepo interface {
	WithWorkItemSnapshot(context.Context, func(WorkItemSnapshot) error) error
	WithWorkItemTransaction(context.Context, func(WorkItemWriter) error) error
}

// WorkItemWriter changes work items inside one transaction. Call its methods with the
// workspace locked.
type WorkItemWriter interface {
	peopleLocker
	itemPlaceReader
	itemValuesReader
	itemDetailReader
	workItemReader
	relationshipWriter
	hierarchyWriter
	branchReader
	itemArchiver
	workItemMover
	navigationReader
	draftEnder
	// InsertWorkItem stores i under the next key of its project, which nobody had before.
	// It ignores the key of i and its custom fields.
	InsertWorkItem(ctx context.Context, i WorkItem) error
	// UpdateWorkItem stores the status of i and what EditWorkItemField can change, except
	// custom fields, and makes UpdatedAt later. Call it with the users locked whom
	// PeopleAround returns, and those newly assigned.
	UpdateWorkItem(ctx context.Context, i WorkItem) error
	// SaveFieldValues makes the values of each work item, all of the workspace, its only ones
	// in the custom fields that it names. Lock the users to whom they refer first, as for
	// UpdateWorkItem.
	SaveFieldValues(ctx context.Context, workspaceID string, changes ...ChangedValues) error
	activityWriter
	OutboxWriter
}

// WorkItemUsecase creates, finds and changes work items. It returns NotFound to anyone who
// is not a member and for a work item that the actor may not view, like one that does not
// exist. Where they may view it without the right that they need, it returns Forbidden.
//
// The history of a work item tells its ordinary changes. The audit trail records only the
// refused ones.
type WorkItemUsecase struct {
	Repo   WorkItemRepo
	Outbox *Outbox
	Audit  *Auditor
}

// auditRefusal records the event when err refuses the actor.
func (uc WorkItemUsecase) auditRefusal(ctx context.Context, event AuditEvent, err error) {
	if errors.Is(err, Forbidden) {
		uc.Audit.Result(ctx, event, err)
	}
}

// WorkItem returns the work item with id.
func (uc WorkItemUsecase) WorkItem(ctx context.Context, actor Actor, workspaceID, id string) (ReachedWorkItem, error) {
	return uc.find(ctx, actor, workspaceID, func(r WorkItemSnapshot, workspaceID string) (WorkItem, error) {
		return r.WorkItem(ctx, workspaceID, id)
	})
}

// WorkItemAt returns the work item with a current or former key, in any case. Its Key is
// the current one.
func (uc WorkItemUsecase) WorkItemAt(ctx context.Context, actor Actor, workspaceID, key string) (ReachedWorkItem, error) {
	return uc.find(ctx, actor, workspaceID, func(r WorkItemSnapshot, workspaceID string) (WorkItem, error) {
		identifier, number, valid := parseItemKey(key)
		if !valid {
			return WorkItem{}, NotFound
		}
		return r.WorkItemAt(ctx, workspaceID, identifier, number)
	})
}

func (uc WorkItemUsecase) find(ctx context.Context, actor Actor, workspaceID string, take func(r WorkItemSnapshot, workspaceID string) (WorkItem, error)) (found ReachedWorkItem, err error) {
	err = uc.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		i, err := take(r, workspace.ID)
		if err != nil {
			return err
		}
		reached, err := reachWorkItem(ctx, r, actor, i)
		if err != nil {
			return err
		}
		found, err = reached.detailed(ctx, r, actor)
		return err
	})
	if err != nil {
		return ReachedWorkItem{}, err
	}
	return found, nil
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
	referred := named(i.Parent.ID)
	for _, v := range i.CustomFields {
		for _, item := range v.Items {
			referred = append(referred, item.ID)
		}
	}
	if i.hides, err = hiddenItems(ctx, r, actor, i.WorkspaceID, referred); err != nil {
		return ReachedWorkItem{}, err
	}
	i.transitions, err = r.TransitionsFrom(ctx, i.WorkspaceID, []string{i.Status.ID})
	return i, err
}

// WorkItems returns limit of the work items that match and that the actor may view after
// offset, the newest first, and how many there are.
func (uc WorkItemUsecase) WorkItems(ctx context.Context, actor Actor, workspaceID string, matching WorkItemFilter, offset, limit int) (page []ReachedWorkItem, total int, err error) {
	err = uc.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		items, count, err := r.VisibleWorkItems(ctx, actor, workspace.ID, matching, offset, limit)
		if err != nil {
			return err
		}
		total = count
		page, err = listWorkItems(ctx, r, actor, workspace.ID, items)
		return err
	})
	if err != nil {
		return nil, 0, err
	}
	return page, total, nil
}

// itemListReader reads what a list of work items tells besides the work items.
type itemListReader interface {
	navigationReader
	transitionsReader
	itemReferenceReader
}

// listWorkItems returns items with what a list of them tells the actor.
func listWorkItems(ctx context.Context, r itemListReader, actor Actor, workspaceID string, items []WorkItem) ([]ReachedWorkItem, error) {
	state, err := r.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return nil, err
	}
	var statuses, parents []string
	for _, i := range items {
		statuses, parents = append(statuses, i.Status.ID), append(parents, named(i.Parent.ID)...)
	}
	transitions, err := r.TransitionsFrom(ctx, workspaceID, statuses)
	if err != nil {
		return nil, err
	}
	hides, err := hiddenItems(ctx, r, actor, workspaceID, parents)
	if err != nil {
		return nil, err
	}
	listed := make([]ReachedWorkItem, len(items))
	for n, i := range items {
		listed[n] = ReachedWorkItem{WorkItem: i, rights: state.DecideOn(actor.UserID, i.resource()), hides: hides}
		for _, t := range transitions {
			if t.FromStatusID == i.Status.ID {
				listed[n].transitions = append(listed[n].transitions, t)
			}
		}
	}
	return listed, nil
}

// itemNumberDigits is how long the number of a key can be, so that it fits an integer.
const itemNumberDigits = 9

// parseItemKey splits a key such as atl-142 into its identifier in capitals and its number.
func parseItemKey(key string) (identifier string, number int, valid bool) {
	at := strings.LastIndexByte(key, '-')
	if at < 1 {
		return "", 0, false
	}
	digits := key[at+1:]
	if digits == "" || len(digits) > itemNumberDigits || digits[0] == '0' {
		return "", 0, false
	}
	for _, d := range []byte(digits) {
		if d < '0' || d > '9' {
			return "", 0, false
		}
		number = number*10 + int(d-'0')
	}
	return strings.ToUpper(key[:at]), number, true
}

// AssignableMembers returns limit of the members who could be assigned to a work item in
// the list after offset, by name, and how many there are: those with an enabled Staff
// identity who could view it then. query is a part of their name or address in any case.
// The actor has to reach the list.
func (uc WorkItemUsecase) AssignableMembers(ctx context.Context, actor Actor, workspaceID, listID, query string, offset, limit int) (page []Member, total int, err error) {
	err = uc.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		place, _, err := FieldOfList.find(ctx, r, workspace.ID, listID)
		if err != nil {
			return err
		}
		if _, err := requireReached(ctx, r, actor, workspace.ID, place.ScopeID); err != nil {
			return err
		}
		state, err := r.WorkspaceAccess(ctx, workspace.ID)
		if err != nil {
			return err
		}
		members, err := r.StaffMembers(ctx, workspace.ID, query)
		if err != nil {
			return err
		}
		members = slices.DeleteFunc(members, func(m Member) bool { return !state.assignable(m.UserID, place.ScopeID) })
		total = len(members)
		start := min(offset, total)
		page = members[start:min(start+limit, total)]
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return page, total, nil
}
