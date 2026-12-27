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

// The keys of the fields of a work item, beside those that transition_requirement.go
// names. Status is no field that anybody can be allowed to edit: its transitions are.
const (
	StatusItemField     = "status"
	DescriptionField    = "description"
	TypeItemField       = "type"
	PriorityItemField   = "priority"
	LabelsField         = "labels"
	AssigneesField      = "assignees"
	PrimaryField        = "primary_assignee"
	StartDateField      = "start_date"
	DueDateField        = "due_date"
	ReviewLinkItemField = reviewLinkField
)

// editableItemFields are the keys that EditWorkItemField can name for a change of the work
// item itself, in the order in which people see them. Moving, which the key of the list
// allows, is another operation.
var editableItemFields = []string{titleField, DescriptionField, TypeItemField, PriorityItemField, LabelsField, AssigneesField, PrimaryField, StartDateField, DueDateField, ReviewLinkItemField}

// ReachedWorkItem is a work item with what the user who asked may do with it.
type ReachedWorkItem struct {
	WorkItem
	rights Decision
}

// Views reports whether the user may view the field with key. Whoever may view the work
// item sees its title, key, status, place, creator and dates without asking. Leave out any
// other field of which Views says no, without a trace.
func (i ReachedWorkItem) Views(key string) bool { return i.rights.viewsItemField(key) }

// EditableFields returns the keys of the fields that the user may edit, in their order.
func (i ReachedWorkItem) EditableFields() []string {
	editable := []string{}
	for _, key := range editableItemFields {
		if i.rights.Permits(Action{Permission: EditWorkItemField, Target: key}) {
			editable = append(editable, key)
		}
	}
	return editable
}

// viewsItemField is ReachedWorkItem.Views for the decision on a work item.
func (d Decision) viewsItemField(key string) bool {
	return key == titleField || key == StatusItemField || d.Permits(Action{Permission: ViewWorkItemField, Target: key})
}

// WorkItemFilter chooses among the work items that somebody may view. Empty members
// choose all.
type WorkItemFilter struct {
	ProjectID, ListID string
	// Query is a part of the title or a whole key, in any case.
	Query string
}

// workItemReader reads one work item. One in the Trash does not exist for it. It does not
// ask whether the caller may see it.
type workItemReader interface {
	// WorkItem returns the work item with id of the workspace, or NotFound.
	WorkItem(ctx context.Context, workspaceID, id string) (WorkItem, error)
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
	workItemReader
	// WorkItemAt returns the work item with a current or former key, whose identifier is
	// written in capitals, or NotFound.
	WorkItemAt(ctx context.Context, workspaceID, identifier string, number int) (WorkItem, error)
	// VisibleWorkItems returns limit of the work items that match and that the actor may
	// view after offset, the newest first, and how many there are. It leaves out the
	// archived ones.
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
	workItemReader
	// MemberNames returns those of the users with ids who are members of the workspace,
	// by name.
	MemberNames(ctx context.Context, workspaceID string, ids []string) ([]NamedReference, error)
	// InsertWorkItem stores i under the next key of its project, which nobody had before.
	// It ignores the key of i.
	InsertWorkItem(ctx context.Context, i WorkItem) error
	// UpdateWorkItem stores what EditWorkItemField can change and makes UpdatedAt later.
	// Call it with the users locked whom PeopleAround returns, and those newly assigned.
	UpdateWorkItem(ctx context.Context, i WorkItem) error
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
		found, err = reachWorkItem(ctx, r, actor, i)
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
	return ReachedWorkItem{i, rights}, nil
}

// WorkItems returns limit of the work items that match and that the actor may view after
// offset, the newest first, and how many there are.
func (uc WorkItemUsecase) WorkItems(ctx context.Context, actor Actor, workspaceID string, matching WorkItemFilter, offset, limit int) (page []ReachedWorkItem, total int, err error) {
	err = uc.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		state, err := r.ActorWorkspaceAccess(ctx, actor, workspace.ID)
		if err != nil {
			return err
		}
		items, count, err := r.VisibleWorkItems(ctx, actor, workspace.ID, matching, offset, limit)
		if err != nil {
			return err
		}
		total = count
		for _, i := range items {
			page = append(page, ReachedWorkItem{i, state.DecideOn(actor.UserID, i.resource())})
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return page, total, nil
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
