package biz

import (
	"context"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// maxTemplates is how many a workspace can have for itself, and each of its projects.
const maxTemplates = 100

// WorkItemTemplate is what new work items can start with in every list of a project or of
// the workspace. It gives nobody a right.
type WorkItemTemplate struct {
	ID, WorkspaceID string
	// ProjectID is empty for a template of the whole workspace.
	ProjectID         string
	Name, Description string
	// Values were valid when they were saved. What they name can be gone.
	Values SavedItemValues
	// UpdatedAt is later after every change, so it tells two states apart.
	UpdatedAt time.Time
}

// scopeID returns the ID of the scope to which t belongs.
func (t WorkItemTemplate) scopeID() string {
	if t.ProjectID == "" {
		return t.WorkspaceID
	}
	return t.ProjectID
}

// managedBy reports whether the user may change t: with ConfigureWorkItems in the workspace,
// or with UpdateProject in its project if they reach that. s has to hold the scope of t.
func (s AccessState) managedBy(userID string, t WorkItemTemplate) bool {
	decision := s.Decide(userID, t.scopeID())
	if t.ProjectID == "" {
		return decision.Allows(ConfigureWorkItems)
	}
	return decision.Reaches() && decision.Allows(UpdateProject)
}

// readTemplate returns t without the values in fields that the user may not view on the
// resource.
func (s AccessState) readTemplate(userID string, on Resource, defined []CustomField, t WorkItemTemplate) WorkItemTemplate {
	t.Values = t.Values.keeping(s.savedValueViewer(userID, on, defined))
	return t
}

// templateReader reads templates. It does not ask whether anybody may see them.
type templateReader interface {
	// WorkItemTemplate returns the template with id of the workspace, or NotFound.
	WorkItemTemplate(ctx context.Context, workspaceID, id string) (WorkItemTemplate, error)
	// WorkItemTemplates returns the templates of the whole workspace and those of the
	// projects, by name.
	WorkItemTemplates(ctx context.Context, workspaceID string, projectIDs []string) ([]WorkItemTemplate, error)
}

// WorkItemTemplateSnapshot reads templates and what decides access to them at one moment.
type WorkItemTemplateSnapshot interface {
	memberWorkspaceReader
	navigationReader
	templateReader
	fieldPlaceReader
}

// WorkItemTemplateRepo stores templates.
type WorkItemTemplateRepo interface {
	WithWorkItemTemplateSnapshot(context.Context, func(WorkItemTemplateSnapshot) error) error
	WithWorkItemTemplateTransaction(context.Context, func(WorkItemTemplateWriter) error) error
}

// WorkItemTemplateWriter changes templates inside one transaction, with the workspace
// locked.
type WorkItemTemplateWriter interface {
	workspaceLocker
	templateReader
	itemValuesReader
	workItemSettingsReader
	customFieldReader
	// WorkflowWithStatus returns the workflow of the workspace that has the status with id,
	// or NotFound.
	WorkflowWithStatus(ctx context.Context, workspaceID, id string) (Workflow, error)
	// CountWorkItemTemplates returns how many the project has, or the workspace for itself when
	// projectID is empty.
	CountWorkItemTemplates(ctx context.Context, workspaceID, projectID string) (int, error)
	InsertWorkItemTemplate(ctx context.Context, t WorkItemTemplate) error
	// UpdateWorkItemTemplate stores the name, the description and the values of t.
	UpdateWorkItemTemplate(ctx context.Context, t WorkItemTemplate) error
	DeleteWorkItemTemplate(ctx context.Context, t WorkItemTemplate) error
}

// WorkItemTemplateUsecase shows templates to those who can use or manage them, and lets the
// latter change them, as AccessState.managedBy decides. A change returns NotFound for a project
// that the actor does not reach, Forbidden without the permission and ProjectArchived.
//
// A template names users only in its values, which are allowed to outlive them. So nothing
// about a template needs the lock of anybody but the actor.
type WorkItemTemplateUsecase struct {
	Repo  WorkItemTemplateRepo
	Audit *Auditor
}

// Templates returns, by name, the templates for a work item in the list with listID, or those
// that the actor manages when listID is empty, without the values that they may not view. For
// a list, whoever may create work items there gets those of the workspace and of its project,
// and anybody else only what they manage of these. It returns NotFound for a list that the
// actor does not reach, and Forbidden when they may do neither.
func (uc WorkItemTemplateUsecase) Templates(ctx context.Context, actor Actor, workspaceID, listID string) (templates []WorkItemTemplate, err error) {
	err = uc.Repo.WithWorkItemTemplateSnapshot(ctx, func(r WorkItemTemplateSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		state, err := r.ActorWorkspaceAccess(ctx, actor, workspace.ID)
		if err != nil {
			return err
		}
		defined, err := r.CustomFields(ctx, workspace.ID)
		if err != nil {
			return err
		}
		if listID != "" {
			templates, err = offeredTemplates(ctx, r, actor, state, listID, defined)
			return err
		}
		var projectIDs []string
		for id, scope := range state.Scopes {
			if scope.Kind == ProjectScope && state.managedBy(actor.UserID, WorkItemTemplate{WorkspaceID: workspace.ID, ProjectID: id}) {
				projectIDs = append(projectIDs, id)
			}
		}
		if templates, err = r.WorkItemTemplates(ctx, workspace.ID, projectIDs); err != nil {
			return err
		}
		templates = managedTemplates(actor, state, defined, templates)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return templates, nil
}

// managedTemplates returns those of templates that the actor manages, as they may read them.
func managedTemplates(actor Actor, state AccessState, defined []CustomField, templates []WorkItemTemplate) []WorkItemTemplate {
	var managed []WorkItemTemplate
	for _, t := range templates {
		if state.managedBy(actor.UserID, t) {
			managed = append(managed, state.readTemplate(actor.UserID, scopeResource(state.Scopes[t.scopeID()]), defined, t))
		}
	}
	return managed
}

// offeredTemplates is WorkItemTemplateUsecase.Templates for a list. state holds every scope
// of the workspace.
func offeredTemplates(ctx context.Context, r WorkItemTemplateSnapshot, actor Actor, state AccessState, listID string, defined []CustomField) ([]WorkItemTemplate, error) {
	list, err := r.Node(ctx, state.WorkspaceID, ListNode, listID)
	if err != nil {
		return nil, err
	}
	at := state.Decide(actor.UserID, list.ScopeID())
	if !at.Reaches() {
		return nil, NotFound
	}
	templates, err := r.WorkItemTemplates(ctx, state.WorkspaceID, []string{list.ProjectID})
	if err != nil {
		return nil, err
	}
	if !at.Allows(CreateWorkItem) {
		if !state.managedBy(actor.UserID, WorkItemTemplate{WorkspaceID: state.WorkspaceID}) &&
			!state.managedBy(actor.UserID, WorkItemTemplate{WorkspaceID: state.WorkspaceID, ProjectID: list.ProjectID}) {
			return nil, Forbidden
		}
		return managedTemplates(actor, state, defined, templates), nil
	}
	for i, t := range templates {
		templates[i] = state.readTemplate(actor.UserID, newItemResource(actor, list), defined, t)
	}
	return templates, nil
}

// WorkItemTemplatePatch holds the changes of a template. Nil leaves a field as it is.
type WorkItemTemplatePatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From              time.Time
	Name, Description *string
	// Values replace all former ones, except those that the actor may not view.
	Values *SavedItemValues
}

// details lists the changes that patch requests for the audit trail.
func (patch WorkItemTemplatePatch) details(templateID string) map[string]any {
	details := map[string]any{"template_id": templateID}
	if patch.Name != nil {
		details["name"] = *patch.Name
	}
	if patch.Description != nil {
		details["description_changed"] = true
	}
	if patch.Values != nil {
		details["values_changed"] = true
	}
	return details
}

// Create adds t, whose ID does not count. It returns ChoiceLimit and what templatePlace.fill
// does.
func (uc WorkItemTemplateUsecase) Create(ctx context.Context, actor Actor, workspaceID string, t WorkItemTemplate) (_ WorkItemTemplate, err error) {
	t.ProjectID = strings.ToLower(t.ProjectID)
	event := AuditEvent{Action: AuditTemplateCreate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"name": t.Name}}
	if t.ProjectID != "" {
		event.Details["project_id"] = t.ProjectID
	}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	id, err := uuid.NewV7()
	if err != nil {
		return WorkItemTemplate{}, err
	}
	t.ID = id.String()
	var saved WorkItemTemplate
	err = uc.Repo.WithWorkItemTemplateTransaction(ctx, func(w WorkItemTemplateWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		t.WorkspaceID = workspace.ID
		p, err := findTemplatePlace(ctx, w, actor, t)
		if err != nil {
			return err
		}
		if err := p.project.requireActive(); err != nil {
			return err
		}
		count, err := w.CountWorkItemTemplates(ctx, workspace.ID, t.ProjectID)
		if err != nil {
			return err
		}
		if count >= maxTemplates {
			return ChoiceLimit
		}
		values := t.Values
		t.Values = SavedItemValues{}
		if t, err = p.fill(ctx, w, actor, t, values); err != nil {
			return err
		}
		if err := w.InsertWorkItemTemplate(ctx, t); err != nil {
			return err
		}
		saved, err = p.reread(ctx, w, actor, t)
		return err
	})
	if err != nil {
		return WorkItemTemplate{}, err
	}
	event.Details["template_id"] = saved.ID
	return saved, nil
}

// Update applies patch to the template with id. It returns WorkItemTemplateChanged when the
// template is no longer as the patch started from, and what templatePlace.fill does.
func (uc WorkItemTemplateUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch WorkItemTemplatePatch) (_ WorkItemTemplate, err error) {
	id = strings.ToLower(id)
	event := AuditEvent{Action: AuditTemplateUpdate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: patch.details(id)}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved WorkItemTemplate
	err = uc.manage(ctx, actor, workspaceID, id, func(w WorkItemTemplateWriter, p templatePlace, t WorkItemTemplate) error {
		if !sameRevision(patch.From, t.UpdatedAt) {
			return WorkItemTemplateChanged
		}
		if err := p.project.requireActive(); err != nil {
			return err
		}
		replace(&t.Name, patch.Name)
		replace(&t.Description, patch.Description)
		if patch.Values != nil {
			if t, err = p.fill(ctx, w, actor, t, *patch.Values); err != nil {
				return err
			}
		}
		if err := w.UpdateWorkItemTemplate(ctx, t); err != nil {
			return err
		}
		saved, err = p.reread(ctx, w, actor, t)
		return err
	})
	if err != nil {
		return WorkItemTemplate{}, err
	}
	return saved, nil
}

// Delete removes the template with id.
func (uc WorkItemTemplateUsecase) Delete(ctx context.Context, actor Actor, workspaceID, id string) (err error) {
	id = strings.ToLower(id)
	event := AuditEvent{Action: AuditTemplateDelete, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"template_id": id}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.manage(ctx, actor, workspaceID, id, func(w WorkItemTemplateWriter, p templatePlace, t WorkItemTemplate) error {
		if err := p.project.requireActive(); err != nil {
			return err
		}
		event.Details["name"] = t.Name
		return w.DeleteWorkItemTemplate(ctx, t)
	})
}

// manage runs change on the template with id, with the workspace locked, if the actor may
// change it.
func (uc WorkItemTemplateUsecase) manage(ctx context.Context, actor Actor, workspaceID, id string, change func(w WorkItemTemplateWriter, p templatePlace, t WorkItemTemplate) error) error {
	return uc.Repo.WithWorkItemTemplateTransaction(ctx, func(w WorkItemTemplateWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		t, err := w.WorkItemTemplate(ctx, workspace.ID, id)
		if err != nil {
			return err
		}
		p, err := findTemplatePlace(ctx, w, actor, t)
		if err != nil {
			return err
		}
		return change(w, p, t)
	})
}

// templatePlace is the project or workspace of a template that the actor may change.
type templatePlace struct {
	// project is the zero value, which is active, for a template of the workspace.
	project Project
	fields  FieldPlace
	defined []CustomField
	access  AccessState
}

// findTemplatePlace returns the place of t. It returns NotFound for a project that the actor
// does not reach, and Forbidden unless they may change t.
func findTemplatePlace(ctx context.Context, w WorkItemTemplateWriter, actor Actor, t WorkItemTemplate) (templatePlace, error) {
	p := templatePlace{fields: FieldPlace{WorkspaceID: t.WorkspaceID, ProjectID: t.ProjectID, ScopeID: t.scopeID()}}
	var err error
	if t.ProjectID != "" {
		if p.project, err = w.Project(ctx, t.WorkspaceID, t.ProjectID); err != nil {
			return templatePlace{}, err
		}
	}
	if p.access, err = w.ActorAccess(ctx, actor, t.WorkspaceID, p.fields.ScopeID); err != nil {
		return templatePlace{}, err
	}
	if t.ProjectID != "" && !p.access.Decide(actor.UserID, t.ProjectID).Reaches() {
		return templatePlace{}, NotFound
	}
	if !p.access.managedBy(actor.UserID, t) {
		return templatePlace{}, Forbidden
	}
	p.defined, err = w.CustomFields(ctx, t.WorkspaceID)
	return p, err
}

// views returns whether the actor may view the field with a key at p.
func (p templatePlace) views(actor Actor) func(key string) bool {
	return p.access.savedValueViewer(actor.UserID, scopeResource(p.access.Scopes[p.fields.ScopeID]), p.defined)
}

// reread returns t as it is stored, as far as the actor may view it.
func (p templatePlace) reread(ctx context.Context, w WorkItemTemplateWriter, actor Actor, t WorkItemTemplate) (WorkItemTemplate, error) {
	stored, err := w.WorkItemTemplate(ctx, t.WorkspaceID, t.ID)
	stored.Values = stored.Values.keeping(p.views(actor))
	return stored, err
}

// fill returns t with values instead of those that the actor may view. What t has already
// may stay, also when it could not be chosen any more. fill returns UnstorableValues, and as
// RefusedTemplateValues everything else that is wrong with values: ParentInTemplate,
// InvalidInitialStatus and what WorkItemValues.valued does. An unknown custom field and one
// that the actor may not view are both refused as InvalidFieldValue.
func (p templatePlace) fill(ctx context.Context, w WorkItemTemplateWriter, actor Actor, t WorkItemTemplate, values SavedItemValues) (WorkItemTemplate, error) {
	views := p.views(actor)
	values = values.canonical()
	// Without the hidden values, or the limit would tell how long those are.
	if err := values.validate(); err != nil {
		return WorkItemTemplate{}, err
	}
	// To name a hidden value again is a change, or its acceptance would tell what it is.
	if err := p.requireValid(ctx, w, actor, values.changedFrom(t.Values.keeping(views)), views); err != nil {
		return WorkItemTemplate{}, err
	}
	hidden := t.Values.keeping(func(key string) bool {
		defined := slices.ContainsFunc(p.defined, func(f CustomField) bool { return f.Key == key })
		return !views(key) && (defined || isStandardFieldKey(key))
	})
	t.Values = values.completed(hidden)
	return t, nil
}

// changedFrom returns the fields of v that differ from those of former. Fields that are
// judged together stay together.
func (v SavedItemValues) changedFrom(former SavedItemValues) SavedItemValues {
	differs := func(key string) bool { return !reflect.DeepEqual(v.only(key), former.only(key)) }
	return v.keeping(func(key string) bool {
		switch key {
		case AssigneesField, PrimaryField:
			return differs(AssigneesField) || differs(PrimaryField)
		case StartDateField, DueDateField:
			return differs(StartDateField) || differs(DueDateField)
		default:
			return differs(key)
		}
	})
}

// requireValid returns what templatePlace.fill does about v.
func (p templatePlace) requireValid(ctx context.Context, w WorkItemTemplateWriter, actor Actor, v SavedItemValues, views func(key string) bool) error {
	settings, err := p.settings(ctx, w)
	if err != nil {
		return err
	}
	var refused error
	if v.ParentID != nil {
		refused = ParentInTemplate
	}
	if v.StatusID != nil {
		wf, err := w.WorkflowWithStatus(ctx, p.fields.WorkspaceID, *v.StatusID)
		if err != nil && !errors.Is(err, NotFound) {
			return err
		}
		if _, starts := (Workflow{Statuses: wf.initialStatuses()}).status(*v.StatusID); !starts {
			refused = errors.Join(refused, InvalidInitialStatus)
		}
	}
	var fields []ConfiguredField
	for _, f := range p.defined {
		// Not everybody who uses the template could view the same work items.
		if f.Type != WorkItemsField && views(f.Key) {
			fields = append(fields, ConfiguredField{Field: f, Enabled: true})
		}
	}
	custom := newItemFieldEditor(w, actor, fields)
	custom.views = views
	blank := WorkItem{WorkspaceID: p.fields.WorkspaceID, ProjectID: p.fields.ProjectID, ScopeID: p.fields.ScopeID}
	_, err = v.valued(ctx, custom, p.fields, settings, blank, slices.Sorted(maps.Keys(v.CustomFields)))
	if err != nil && !refusesValues(err) {
		return err
	}
	if refused = errors.Join(refused, err); refused != nil {
		return RefusedTemplateValues{refused}
	}
	return nil
}

// settings returns what work items can be at p. The workspace itself has no labels.
func (p templatePlace) settings(ctx context.Context, r workItemSettingsReader) (WorkItemSettings, error) {
	if p.fields.ProjectID != "" {
		return readWorkItemSettings(ctx, r, p.project)
	}
	var settings WorkItemSettings
	var err error
	if settings.Types, err = r.WorkItemChoices(ctx, TypeChoice, p.fields.WorkspaceID); err != nil {
		return WorkItemSettings{}, err
	}
	settings.Priorities, err = r.WorkItemChoices(ctx, PriorityChoice, p.fields.WorkspaceID)
	return settings, err
}

// RefusedTemplateValues is what is wrong with the values of a template or a RecurringWorkItem: a
// Failure, RefusedValues or several of them joined.
type RefusedTemplateValues struct{ Err error }

func (e RefusedTemplateValues) Error() string { return "saved values: " + e.Err.Error() }
func (e RefusedTemplateValues) Unwrap() error { return e.Err }
