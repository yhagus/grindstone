package biz

import (
	"context"
	"slices"
	"strings"
)

// FieldActivationUsecase shows which custom fields the work items of a project or list
// have to everybody who reaches it, and lets those who hold UpdateProject or UpdateList
// there choose. It returns NotFound for a place that the actor does not reach,
// Forbidden without the permission and ProjectArchived for a change in a project that
// is set aside.
//
// The actor learns only about the fields that they may view there, see knownFields.
type FieldActivationUsecase struct {
	Repo  FieldActivationRepo
	Audit *Auditor
}

// Fields returns what counts in the project or list with id.
func (uc FieldActivationUsecase) Fields(ctx context.Context, actor Actor, workspaceID string, of FieldSource, id string) (found FieldConfiguration, err error) {
	err = uc.Repo.WithFieldActivationSnapshot(ctx, func(r FieldActivationSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		place, _, err := of.find(ctx, r, workspace.ID, id)
		if err != nil {
			return err
		}
		if _, err := requireReached(ctx, r, actor, workspace.ID, place.ScopeID); err != nil {
			return err
		}
		found, err = readFieldConfiguration(ctx, r, actor, place)
		return err
	})
	if err != nil {
		return FieldConfiguration{}, err
	}
	return found, nil
}

// Replace makes entries, which name each field once, the only ones that the project or
// list with id decides itself. Those of fields that the actor may not know stay. It
// returns FieldConfigurationChanged when revision is no longer that of the
// configuration, and a RefusedEntry with UnknownCustomField or InvalidFieldValue for the
// first one that names an unknown field or a default that does not fit.
func (uc FieldActivationUsecase) Replace(ctx context.Context, actor Actor, workspaceID string, of FieldSource, id, revision string, entries []FieldActivation) (_ FieldConfiguration, err error) {
	id = strings.ToLower(id)
	action, permission := AuditProjectFieldsUpdate, UpdateProject
	if of == FieldOfList {
		action, permission = AuditListFieldsUpdate, UpdateList
	}
	entries = slices.Clone(entries)
	described := make([]map[string]any, len(entries))
	for i := range entries {
		e := &entries[i]
		e.FieldID = strings.ToLower(e.FieldID)
		described[i] = map[string]any{"field_id": e.FieldID, "is_enabled": e.Enabled, "is_required": e.Required, "has_default": e.Default != nil}
	}
	event := AuditEvent{Action: action, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{string(of) + "_id": id, "fields": described}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved FieldConfiguration
	err = uc.Repo.WithFieldActivationTransaction(ctx, func(w FieldActivationWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		place, project, err := of.find(ctx, w, workspace.ID, id)
		if err != nil {
			return err
		}
		if _, err := requireReached(ctx, w, actor, workspace.ID, place.ScopeID, permission); err != nil {
			return err
		}
		event.Details["project_id"] = place.ProjectID
		if err := project.requireActive(); err != nil {
			return err
		}
		before, err := readActivations(ctx, w, place)
		if err != nil {
			return err
		}
		current, err := before.revision()
		if err != nil {
			return err
		}
		if revision != current {
			return FieldConfigurationChanged
		}
		replaced, err := replacedActivations(ctx, w, actor, place, before.own(place), entries)
		if err != nil {
			return err
		}
		if err := w.ReplaceFieldActivations(ctx, place, replaced); err != nil {
			return err
		}
		saved, err = readFieldConfiguration(ctx, w, actor, place)
		return err
	})
	if err != nil {
		return FieldConfiguration{}, err
	}
	return saved, nil
}

// replacedActivations returns entries in the form to store, together with those of
// before that the actor may not know, which keep their place in the order.
func replacedActivations(ctx context.Context, w FieldActivationWriter, actor Actor, place FieldPlace, before, entries []FieldActivation) ([]FieldActivation, error) {
	known, err := knownFields(ctx, w, actor, place)
	if err != nil {
		return nil, err
	}
	references := fieldReferences{users: assignableUsers(w, place)}
	replaced := make([]FieldActivation, len(entries))
	for i, e := range entries {
		f, found := known[e.FieldID]
		if !found {
			return nil, RefusedEntry{ActivationEntry, i, UnknownCustomField}
		}
		if e.Default, err = f.value(ctx, e.Default, references); err != nil {
			return nil, RefusedEntry{ActivationEntry, i, err}
		}
		if replaced[i], err = newFieldActivation(e); err != nil {
			return nil, err
		}
	}
	for i, e := range before {
		if _, found := known[e.FieldID]; !found {
			replaced = slices.Insert(replaced, min(i, len(replaced)), e)
		}
	}
	return replaced, nil
}

// find returns the project or list with id and its project. It does not ask whether
// anybody may see them.
func (of FieldSource) find(ctx context.Context, r fieldPlaceReader, workspaceID, id string) (FieldPlace, Project, error) {
	place := FieldPlace{WorkspaceID: workspaceID, ProjectID: id, ScopeID: id}
	if of == FieldOfList {
		list, err := r.Node(ctx, workspaceID, ListNode, id)
		if err != nil {
			return FieldPlace{}, Project{}, err
		}
		place = FieldPlace{WorkspaceID: workspaceID, ProjectID: list.ProjectID, ListID: list.ID, ScopeID: list.ScopeID()}
	}
	p, err := r.Project(ctx, workspaceID, place.ProjectID)
	if err != nil {
		return FieldPlace{}, Project{}, err
	}
	if of == FieldOfProject {
		// As PostgreSQL writes it. The path can have it in capitals.
		place.ProjectID, place.ScopeID = p.ID, p.ID
	}
	return place, p, nil
}
