package biz

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// WorkItemForm is what somebody can choose for a new work item in a list.
type WorkItemForm struct {
	// Statuses are those in which work can start.
	Statuses []WorkflowStatus
	// Types are those that the project offers.
	Types []WorkItemChoice
	// Priorities are all of the workspace, the most urgent first.
	Priorities []WorkItemChoice
	Labels     []Label
	// Fields are the enabled custom fields, as far as the user may know.
	Fields []ConfiguredField
	// EditableFields are the keys of the fields that the user may fill in.
	EditableFields []string
	// StatusID, TypeID and PriorityID are what a work item gets without a choice, each empty
	// when there is nothing to choose.
	StatusID, TypeID, PriorityID string
}

// initialStatuses returns those in which work can start: those that count as not started
// or, in a workflow without one, its first. So nobody creates completed work around the
// transitions.
func (w Workflow) initialStatuses() []WorkflowStatus {
	var initial []WorkflowStatus
	for _, s := range w.Statuses {
		if s.Effect == EffectNotStarted {
			initial = append(initial, s)
		}
	}
	if len(initial) == 0 {
		return w.Statuses[:min(1, len(w.Statuses))]
	}
	return initial
}

// newItemPlace is a list in which the actor may create a work item.
type newItemPlace struct {
	itemPlace
	access   AccessState
	workflow Workflow
	settings WorkItemSettings
}

// rights returns what the actor may do with a work item that they are about to create.
func (p newItemPlace) rights(actor Actor) Decision {
	return p.access.DecideOn(actor.UserID, Resource{Kind: WorkItemResource, ScopeID: p.list.ScopeID(), CreatorID: actor.UserID})
}

// blank returns what a new work item has without any choice.
func (p newItemPlace) blank() WorkItem {
	i := WorkItem{WorkspaceID: p.list.WorkspaceID, ProjectID: p.list.ProjectID, ListID: p.list.ID, ScopeID: p.list.ScopeID()}
	if statuses := p.workflow.initialStatuses(); len(statuses) > 0 {
		i.Status = statuses[0]
	}
	if types := p.settings.offeredTypes(); len(types) > 0 {
		i.Type = NamedReference{types[0].ID, types[0].Name}
	}
	if n := len(p.settings.Priorities); n > 0 {
		lowest := p.settings.Priorities[n-1]
		i.Priority = NamedReference{lowest.ID, lowest.Name}
	}
	return i
}

// findNewItemPlace returns the list with id. It returns NotFound unless the actor reaches
// it, Forbidden without CreateWorkItem or, there, the right to edit one of the fields with
// keys, ProjectArchived, and ListWithoutWorkflow.
func findNewItemPlace(ctx context.Context, r itemPlaceReader, actor Actor, workspaceID, id string, keys ...string) (newItemPlace, error) {
	place, err := findItemPlace(ctx, r, workspaceID, id)
	if err != nil {
		return newItemPlace{}, err
	}
	p := newItemPlace{itemPlace: place}
	if p.access, err = r.ActorAccess(ctx, actor, workspaceID, p.list.ScopeID()); err != nil {
		return newItemPlace{}, err
	}
	at := p.access.Decide(actor.UserID, p.list.ScopeID())
	if !at.Reaches() {
		return newItemPlace{}, NotFound
	}
	if !at.Allows(CreateWorkItem) {
		return newItemPlace{}, Forbidden
	}
	if err := p.rights(actor).requireAll(WorkItemChange{Fields: keys}.Actions()); err != nil {
		return newItemPlace{}, err
	}
	if err := p.project.requireActive(); err != nil {
		return newItemPlace{}, err
	}
	workflowID, source := p.project.effectiveWorkflowID(p.list)
	if source == NoWorkflow {
		return newItemPlace{}, ListWithoutWorkflow
	}
	if p.workflow, err = r.Workflow(ctx, workspaceID, workflowID); err != nil {
		return newItemPlace{}, err
	}
	p.settings, err = readWorkItemSettings(ctx, r, p.project)
	return p, err
}

// Form returns what the actor can choose for a new work item in the list with id. It fails
// as Create does before that looks at the values.
func (uc WorkItemUsecase) Form(ctx context.Context, actor Actor, workspaceID, listID string) (form WorkItemForm, err error) {
	err = uc.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		p, err := findNewItemPlace(ctx, r, actor, workspace.ID, listID)
		if err != nil {
			return err
		}
		configuration, err := readFieldConfiguration(ctx, r, actor, p.fields())
		if err != nil {
			return err
		}
		blank, rights := p.blank(), p.rights(actor)
		form = WorkItemForm{Statuses: p.workflow.initialStatuses(), Types: p.settings.offeredTypes(), Priorities: p.settings.Priorities, Labels: p.settings.Labels,
			Fields:   slices.DeleteFunc(configuration.Fields, func(f ConfiguredField) bool { return !f.Enabled }),
			StatusID: blank.Status.ID, TypeID: blank.Type.ID, PriorityID: blank.Priority.ID}
		for _, key := range editableItemFields {
			if createdFreely(key) || rights.Permits(Action{Permission: EditWorkItemField, Target: key}) {
				form.EditableFields = append(form.EditableFields, key)
			}
		}
		return nil
	})
	if err != nil {
		return WorkItemForm{}, err
	}
	return form, nil
}

// createdFreely reports whether CreateWorkItem alone covers a value for the field.
func createdFreely(key string) bool { return key == titleField || key == TypeItemField }

// NewWorkItem describes a work item to create.
type NewWorkItem struct {
	ListID string
	// StatusID is nil for the first status in which work can start.
	StatusID *string
	// WorkItemValues hold a title. Without a type the work item gets the first one that the
	// project offers, and without a priority the least urgent one.
	WorkItemValues
}

// editedFields returns the keys of the fields for which n, which is canonical, needs a
// right besides CreateWorkItem. No priority is a choice too, because it replaces a default.
func (n NewWorkItem) editedFields() []string {
	var keys []string
	for _, f := range n.named(WorkItem{}) {
		if !createdFreely(f.key) && (f.differs || f.key == PriorityItemField) {
			keys = append(keys, f.key)
		}
	}
	return keys
}

// Create stores a work item in a list, in a status in which work can start, under the next
// key of the project. It needs CreateWorkItem at the list, which covers the title, the type
// and the status, and EditWorkItemField for any other value, with the actor as the creator.
// It returns NotFound for a list that the actor does not reach, ProjectArchived,
// ListWithoutWorkflow and, joined, InvalidInitialStatus, what WorkItemValues.valued does,
// and RefusedValues for the required custom fields that would stay without a value.
func (uc WorkItemUsecase) Create(ctx context.Context, actor Actor, workspaceID string, n NewWorkItem) (_ ReachedWorkItem, err error) {
	n.ListID, n.StatusID, n.WorkItemValues = strings.ToLower(n.ListID), lowered(n.StatusID), n.canonical()
	event := AuditEvent{Action: AuditWorkItemCreate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"list_id": n.ListID}}
	defer func() { uc.auditRefusal(ctx, event, err) }()
	id, err := uuid.NewV7()
	if err != nil {
		return ReachedWorkItem{}, err
	}
	var saved ReachedWorkItem
	err = uc.Repo.WithWorkItemTransaction(ctx, func(w WorkItemWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID, n.people()...)
		if err != nil {
			return err
		}
		p, err := findNewItemPlace(ctx, w, actor, workspace.ID, n.ListID, n.editedFields()...)
		if err != nil {
			return err
		}
		created, err := uc.compose(ctx, w, actor, p, n)
		if err != nil {
			return err
		}
		created.ID, created.CreatedBy.ID = id.String(), actor.UserID
		if err := w.InsertWorkItem(ctx, created); err != nil {
			return err
		}
		if err := uc.recordItemActivity(ctx, w, ItemCreated, created, actor, itemChanges(WorkItem{}, created)); err != nil {
			return err
		}
		stored, err := w.WorkItem(ctx, workspace.ID, created.ID)
		if err != nil {
			return err
		}
		saved = ReachedWorkItem{stored, p.access.DecideOn(actor.UserID, stored.resource())}
		return nil
	})
	if err != nil {
		return ReachedWorkItem{}, err
	}
	return saved, nil
}

// compose returns the work item that n describes at p, or everything that is wrong with n.
func (uc WorkItemUsecase) compose(ctx context.Context, w WorkItemWriter, actor Actor, p newItemPlace, n NewWorkItem) (WorkItem, error) {
	blank := p.blank()
	var refused error
	if n.StatusID != nil {
		blank.Status, _ = Workflow{Statuses: p.workflow.initialStatuses()}.status(*n.StatusID)
	}
	if blank.Status.ID == "" {
		refused = InvalidInitialStatus
	}
	if blank.Type.ID == "" && n.TypeID == nil {
		refused = errors.Join(refused, UnavailableType)
	}
	created, err := n.valued(ctx, w, p.itemPlace, p.settings, blank)
	missing, missingErr := missingFieldValues(ctx, w, p.fields(), p.rights(actor))
	if missingErr != nil {
		return WorkItem{}, missingErr
	}
	if len(missing) > 0 {
		refused = errors.Join(refused, missing)
	}
	return created, errors.Join(refused, err)
}

// missingFieldValues returns the custom fields at p that need a value and have no default.
// rights are those of whoever learns about it.
func missingFieldValues(ctx context.Context, r fieldActivationReader, p FieldPlace, rights Decision) (RefusedValues, error) {
	fields, err := r.CustomFields(ctx, p.WorkspaceID)
	if err != nil {
		return nil, err
	}
	configured, err := configuredFields(ctx, r, p, fieldsByID(fields))
	if err != nil {
		return nil, err
	}
	missing := RefusedValues{}
	for _, f := range configured {
		if !f.Enabled || !f.Required || f.Default != nil {
			continue
		}
		if rights.viewsItemField(f.Field.Key) {
			missing[f.Field.Key] = FieldValueRequired
		} else {
			missing[""] = FieldValueRequired
		}
	}
	return missing, nil
}
