package biz

import (
	"cmp"
	"context"
	"errors"
	"maps"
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
	// Scale is what the project estimates with, nil while it does not.
	Scale *EstimationScale
	// Fields are the enabled custom fields, as far as the user may know.
	Fields []ConfiguredField
	// EditableFields are the keys of the fields that the user may fill in.
	EditableFields []string
	// StatusID, TypeID and PriorityID are what a work item gets without a choice, each empty
	// when there is nothing to choose.
	StatusID, TypeID, PriorityID string
	// Assignee is who gets it without a choice. It is empty for nobody and for a user who may
	// not view the assignees.
	Assignee NamedReference
	// Start is what the draft or template offers with which the form starts, nil without one.
	Start *StartedValues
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
	// defined are the custom fields of the workspace, and configured what counts in the list,
	// with the defaults that are valid.
	defined    []CustomField
	configured []ConfiguredField
	// assignee is the default one of the project, or empty without one who could view a
	// work item here.
	assignee NamedReference
	// parent is the work item below which the new one goes, empty for none and for one that is
	// not available.
	parent WorkItem
}

// resource returns what decides access to a work item that the actor is about to create.
func (p newItemPlace) resource(actor Actor) Resource {
	return newItemResource(actor, p.list)
}

// newItemResource is newItemPlace.resource for any list.
func newItemResource(actor Actor, list Node) Resource {
	return Resource{Kind: WorkItemResource, ScopeID: list.ScopeID(), ListID: list.ID, CreatorID: actor.UserID}
}

// rights returns what the actor may do with a work item that they are about to create.
func (p newItemPlace) rights(actor Actor) Decision {
	return p.access.DecideOn(actor.UserID, p.resource(actor))
}

// blank returns what a new work item has without any choice.
func (p newItemPlace) blank() WorkItem {
	i := WorkItem{WorkspaceID: p.list.WorkspaceID, ProjectID: p.list.ProjectID, ListID: p.list.ID, ScopeID: p.list.ScopeID(), EstimationScaleID: p.project.EstimationScaleID}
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
	if p.assignee.ID != "" {
		i.Assignees = []Assignee{{NamedReference: p.assignee}}
	}
	return i
}

// findDefaultAssignee returns the default assignee of the project if they could be assigned
// at p, and otherwise nobody.
func findDefaultAssignee(ctx context.Context, r itemValuesReader, p itemPlace) (NamedReference, error) {
	ids := named(p.project.DefaultAssigneeID)
	if len(ids) == 0 {
		return NamedReference{}, nil
	}
	fits, err := assignableUsers(r, p.fields())(ctx, ids)
	if err != nil || !fits {
		return NamedReference{}, err
	}
	members, err := r.MemberNames(ctx, p.list.WorkspaceID, ids)
	if err != nil || len(members) == 0 {
		return NamedReference{}, err
	}
	return members[0], nil
}

// newItemReader reads the lists in which somebody can create work items.
type newItemReader interface {
	itemPlaceReader
	itemValuesReader
	parentReader
}

// findNewItemPlace returns the list with id. It returns NotFound unless the actor reaches
// it, Forbidden without CreateWorkItem or, there, the right to edit one of the fields that n
// needs or the sub-items of its parent, ProjectArchived, WorkItemArchived for the parent, and
// ListWithoutWorkflow.
func findNewItemPlace(ctx context.Context, r newItemReader, actor Actor, workspaceID, id string, n NewWorkItem) (newItemPlace, error) {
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
	if p.defined, err = r.CustomFields(ctx, workspaceID); err != nil {
		return newItemPlace{}, err
	}
	if p.configured, err = configuredFields(ctx, r, p.fields(), fieldsByID(p.defined)); err != nil {
		return newItemPlace{}, err
	}
	if p.assignee, err = findDefaultAssignee(ctx, r, p.itemPlace); err != nil {
		return newItemPlace{}, err
	}
	edited, err := n.editedFields(ctx, p, p.rights(actor))
	if err != nil {
		return newItemPlace{}, err
	}
	if err := p.rights(actor).requireAll(WorkItemChange{Fields: edited}.Actions()); err != nil {
		return newItemPlace{}, err
	}
	if n.ParentID != "" {
		p.parent, err = findParent(ctx, r, actor, workspaceID, p.project.ID, n.ParentID)
		if err != nil && !errors.Is(err, UnavailableParent) {
			return newItemPlace{}, err
		}
	}
	if err := p.project.requireActive(); err != nil {
		return newItemPlace{}, err
	}
	if err := requireUnarchived(p.parent); err != nil {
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

// Form returns what the actor can choose for a new work item in the list with id, and what
// start offers them there. It fails as Create does before that looks at the values, and
// then as FormStart.find does.
func (uc WorkItemUsecase) Form(ctx context.Context, actor Actor, workspaceID, listID string, start FormStart) (form WorkItemForm, err error) {
	err = uc.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		p, err := findNewItemPlace(ctx, r, actor, workspace.ID, listID, NewWorkItem{})
		if err != nil {
			return err
		}
		blank, rights := p.blank(), p.rights(actor)
		views := p.access.fieldViewer(actor.UserID, p.resource(actor), ManageFields)
		form = WorkItemForm{Statuses: p.workflow.initialStatuses(), Types: p.settings.offeredTypes(), Priorities: p.settings.Priorities, Labels: p.settings.Labels, Scale: p.settings.Scale,
			Fields:   slices.DeleteFunc(slices.Clone(p.configured), func(f ConfiguredField) bool { return !f.Enabled || !views(f.Field.Key) }),
			StatusID: blank.Status.ID, TypeID: blank.Type.ID, PriorityID: blank.Priority.ID}
		if rights.viewsItemField(AssigneesField) {
			form.Assignee = p.assignee
		}
		for _, key := range editableItemFields {
			// A work item gets its cycles and modules later.
			if key == CyclesField || key == ModulesField || key == EstimateField && form.Scale == nil {
				continue
			}
			if createdFreely(key) || rights.Permits(Action{Permission: EditWorkItemField, Target: key}) {
				form.EditableFields = append(form.EditableFields, key)
			}
		}
		for _, f := range form.Fields {
			if rights.Permits(Action{Permission: EditWorkItemField, Target: f.Field.Key}) {
				form.EditableFields = append(form.EditableFields, f.Field.Key)
			}
		}
		if start == (FormStart{}) {
			return nil
		}
		from, shows, err := start.find(ctx, r, actor, p)
		if err != nil {
			return err
		}
		started, err := startValues(ctx, r, actor, p, from, shows)
		form.Start = &started
		return err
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
	// ParentID is a work item of the same project, in any list, or empty for none.
	ParentID string
	// DraftID is a draft of the actor that ends with the creation, or empty. The work item
	// gets nothing from it.
	DraftID string
	// WorkItemValues hold a title. Without a type the work item gets the first one that the
	// project offers, without a priority the least urgent one, without assignees the default
	// one of the project, and without a value in a custom field its default.
	WorkItemValues
	// losesReferences makes words of the references in the description that lead nowhere,
	// instead of refusing them.
	losesReferences bool
	// created is what the history calls the creation, or empty for ItemCreated.
	created ActivityKind
}

// editedFields returns the keys of the fields for which n, which is canonical, needs a
// right at p besides CreateWorkItem. No priority is a choice too, because it replaces a
// default, and so are nobody and no value in a custom field when there is a default. A custom field that the
// actor, who has rights, may not view needs one in any case: the answer would tell them
// about it.
func (n NewWorkItem) editedFields(ctx context.Context, p newItemPlace, rights Decision) ([]string, error) {
	var keys []string
	for _, f := range n.standardNamed(WorkItem{}) {
		replaces := f.key == PriorityItemField || f.key == AssigneesField && p.assignee.ID != ""
		if !createdFreely(f.key) && (f.differs || replaces) {
			keys = append(keys, f.key)
		}
	}
	custom, err := n.customNamed(ctx, p.defined, WorkItem{})
	if err != nil {
		return nil, err
	}
	for _, f := range custom {
		c, _ := fieldKeyed(p.configured, f.key)
		if f.differs || c.Default != nil || !rights.viewsItemField(f.key) {
			keys = append(keys, f.key)
		}
	}
	return keys, nil
}

// Create stores a work item in a list, in a status in which work can start, under the next
// key of the project. It needs CreateWorkItem at the list, which covers the title, the type
// and the status, EditSubItems on the parent, which gets an entry in its history too, and
// EditWorkItemField for any other value, with the actor as the creator.
// It returns NotFound for a list that the actor does not reach, ProjectArchived, WorkItemArchived for the parent,
// ListWithoutWorkflow, WorkItemDraftUsed and, joined, InvalidInitialStatus, UnavailableParent, what WorkItemValues.valued does,
// and RefusedValues for the required custom fields that would stay without a value. Before all
// of these comes what requireBounded returns.
func (uc WorkItemUsecase) Create(ctx context.Context, actor Actor, workspaceID string, n NewWorkItem) (saved ReachedWorkItem, err error) {
	n = n.canonicalized()
	event := AuditEvent{Action: AuditWorkItemCreate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"list_id": n.ListID}}
	defer func() { uc.auditRefusal(ctx, event, err) }()
	if err := requireBounded(n.CustomFields); err != nil {
		return ReachedWorkItem{}, err
	}
	err = uc.Repo.WithWorkItemTransaction(ctx, func(w WorkItemWriter) error {
		// The defaults of the project and the list can name users too.
		workspace, err := lockAround(ctx, w, actor, workspaceID, n.ListID, n.people()...)
		if err != nil {
			return err
		}
		created, err := uc.create(ctx, w, actor, workspace.ID, n)
		if err != nil {
			return err
		}
		saved, err = created.detailed(ctx, w, actor)
		return err
	})
	if err != nil {
		return ReachedWorkItem{}, err
	}
	return saved, nil
}

// canonicalized returns n with its IDs as PostgreSQL writes them.
func (n NewWorkItem) canonicalized() NewWorkItem {
	n.ListID, n.ParentID = strings.ToLower(n.ListID), strings.ToLower(n.ParentID)
	n.StatusID, n.WorkItemValues = lowered(n.StatusID), n.canonical()
	return n
}

// create is Create inside a transaction. Call it with n canonicalized and bounded, after lockAround
// for its list and its people. The result has the rights of the actor and no details.
func (uc WorkItemUsecase) create(ctx context.Context, w WorkItemWriter, actor Actor, workspaceID string, n NewWorkItem) (ReachedWorkItem, error) {
	p, err := findNewItemPlace(ctx, w, actor, workspaceID, n.ListID, n)
	if err != nil {
		return ReachedWorkItem{}, err
	}
	draft, err := submittedDraft(ctx, w, actor, workspaceID, n.DraftID)
	if err != nil {
		return ReachedWorkItem{}, err
	}
	created, err := p.compose(ctx, w, actor, n)
	if err != nil {
		return ReachedWorkItem{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return ReachedWorkItem{}, err
	}
	created.ID = id.String()
	if err := w.InsertWorkItem(ctx, created); err != nil {
		return ReachedWorkItem{}, err
	}
	if err := w.SaveFieldValues(ctx, workspaceID, ChangedValues{created, created.customKeys()}); err != nil {
		return ReachedWorkItem{}, err
	}
	if draft.ID != "" {
		if err := w.DeleteWorkItemDraft(ctx, draft); err != nil {
			return ReachedWorkItem{}, err
		}
	}
	if err := uc.recordItemActivity(ctx, w, cmp.Or(n.created, ItemCreated), created, actor, itemChanges(WorkItem{}, created)); err != nil {
		return ReachedWorkItem{}, err
	}
	stored, err := w.WorkItem(ctx, workspaceID, created.ID)
	if err != nil {
		return ReachedWorkItem{}, err
	}
	if p.parent.ID != "" {
		if err := w.TouchWorkItems(ctx, workspaceID, p.parent.ID); err != nil {
			return ReachedWorkItem{}, err
		}
		if err := uc.recordSubItem(ctx, w, actor, p.parent, FieldChange{Field: SubItemsField, After: stored.reference()}); err != nil {
			return ReachedWorkItem{}, err
		}
	}
	return ReachedWorkItem{WorkItem: stored, rights: p.access.DecideOn(actor.UserID, stored.resource())}, nil
}

// compose returns the work item that n describes at p, or everything that is wrong with n.
func (p newItemPlace) compose(ctx context.Context, r itemValuesReader, actor Actor, n NewWorkItem) (WorkItem, error) {
	blank := p.blank()
	blank.CreatedBy.ID = actor.UserID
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
	blank.Parent.ItemReference = p.parent.reference()
	if n.ParentID != p.parent.ID {
		refused = errors.Join(refused, UnavailableParent)
	}
	custom := newItemFieldEditor(r, actor, p.configured)
	custom.views, custom.isNew, custom.isWritten, custom.losesReferences = p.rights(actor).viewsItemField, true, true, n.losesReferences
	for _, c := range p.configured {
		if c.Enabled && c.Default != nil {
			value, err := custom.valued(ctx, blank, c.Field, ItemFieldValue{}, c.Default)
			if err != nil {
				return WorkItem{}, err
			}
			blank = blank.withCustomValue(value)
		}
	}
	created, err := n.valued(ctx, custom, p.fields(), p.settings, blank, slices.Sorted(maps.Keys(n.CustomFields)))
	return created, errors.Join(refused, err)
}
