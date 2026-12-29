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
	Priority NamedReference
	// EstimationScaleID is the present scale of the project, empty while it does not estimate.
	EstimationScaleID string
	// Estimate is a value of that scale, named by its label and empty for none. An estimate in
	// a former scale of the project is not here.
	Estimate    NamedReference
	Description string
	// Cycles are those that have the work item and are not closed, by their dates.
	Cycles []ItemCycle
	// Modules are those that have the work item, by name, also the archived ones.
	Modules []ItemModule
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
	return Resource{Kind: WorkItemResource, ID: i.ID, ScopeID: i.ScopeID, ListID: i.ListID, CreatorID: i.CreatedBy.ID, AssigneeIDs: referenceIDs(i.assigned())}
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
	StatusItemField   = "status"
	DescriptionField  = "description"
	TypeItemField     = "type"
	PriorityItemField = "priority"
	LabelsField       = "labels"
	// CyclesField needs EditWorkItemField for a change of the cycles that have the work item,
	// which is an operation of its own.
	CyclesField = "cycles"
	// ModulesField is for the modules what CyclesField is for the cycles.
	ModulesField        = "modules"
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
// item itself, in the order in which people see them. The cycles and modules have
// operations of their own. So has moving, which the key of the list allows.
var editableItemFields = []string{titleField, DescriptionField, TypeItemField, PriorityItemField, EstimateField, LabelsField, CyclesField, ModulesField, AssigneesField, PrimaryField, StartDateField, DueDateField, ReviewLinkItemField}

// WorkItemFilter chooses among the work items that somebody may view. Empty members
// choose all.
type WorkItemFilter struct {
	ProjectID, ListID string
	// FolderID chooses what is in the folder and in the folders below it.
	FolderID string
	// Query is a part of the title or a whole key, in any case.
	Query string
	// Archived chooses the work items that are set aside instead of all others.
	Archived bool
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
	var statuses, referred []string
	for _, i := range items {
		statuses, referred = append(statuses, i.Status.ID), append(referred, i.referredItems()...)
	}
	transitions, err := r.TransitionsFrom(ctx, workspaceID, statuses)
	if err != nil {
		return nil, err
	}
	hides, err := hiddenItems(ctx, r, actor, workspaceID, referred)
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
