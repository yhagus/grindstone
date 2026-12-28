package biz

import (
	"context"
	"slices"
)

// Presentation says how a work item opens.
type Presentation string

const (
	PanelPresentation Presentation = "panel"
	ModalPresentation Presentation = "modal"
	PagePresentation  Presentation = "page"
)

// WorkItemDisplay is how a member likes to see the work items of one workspace.
type WorkItemDisplay struct {
	Presentation Presentation
	// PropertyOrder holds keys as standardQueryFields and custom fields have them. A stored
	// one can name a property that is gone.
	PropertyOrder []string
	// CollapsedSections are names that belong to the web application.
	CollapsedSections []string
}

// DefaultWorkItemDisplay returns the display of a member who never saved any.
func DefaultWorkItemDisplay() WorkItemDisplay {
	return WorkItemDisplay{Presentation: PanelPresentation, PropertyOrder: []string{}, CollapsedSections: []string{}}
}

// readableProperties are the keys of the properties that nobody edits as a field, or only
// by another operation. Together with editableItemFields they are the standard ones.
var readableProperties = []string{StatusItemField, ListField, ProjectField, "created_by", "created_at", "updated_at"}

// knowing returns d without the keys that name no standard property and none of fields.
func (d WorkItemDisplay) knowing(fields []CustomField) WorkItemDisplay {
	d.PropertyOrder = slices.DeleteFunc(slices.Clone(d.PropertyOrder), func(key string) bool {
		return !slices.ContainsFunc(standardQueryFields, func(f QueryField) bool { return f.Key == key }) &&
			!slices.ContainsFunc(fields, func(f CustomField) bool { return f.Key == key })
	})
	return d
}

// WorkItemDisplayReader reads displays and the properties that they can name.
type WorkItemDisplayReader interface {
	customFieldReader
	// WorkItemDisplay returns what the member saved, DefaultWorkItemDisplay when that is
	// nothing.
	WorkItemDisplay(ctx context.Context, workspaceID, userID string) (WorkItemDisplay, error)
}

// WorkItemDisplayRepo stores the displays of members until their membership ends.
type WorkItemDisplayRepo interface {
	memberWorkspaceReader
	WorkItemDisplayReader
	WithWorkItemDisplayTransaction(context.Context, func(WorkItemDisplayWriter) error) error
}

// WorkItemDisplayWriter changes the display of a member inside one transaction.
type WorkItemDisplayWriter interface {
	workspaceLocker
	customFieldReader
	// SaveWorkItemDisplay replaces the display of the member. Call it after LockForChange,
	// which keeps the membership.
	SaveWorkItemDisplay(ctx context.Context, workspaceID, userID string, d WorkItemDisplay) error
}

// WorkItemDisplayUsecase shows and changes how a member likes to see work items. Its
// operations return NotFound to anyone who is not a member. A display is personal and
// affects nobody else, so the audit trail does not record it.
type WorkItemDisplayUsecase struct {
	Repo WorkItemDisplayRepo
}

// Display returns the display of the actor, without the keys that name no property now.
func (uc WorkItemDisplayUsecase) Display(ctx context.Context, actor Actor, workspaceID string) (WorkItemDisplay, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return WorkItemDisplay{}, err
	}
	d, err := uc.Repo.WorkItemDisplay(ctx, workspace.ID, actor.UserID)
	if err != nil {
		return WorkItemDisplay{}, err
	}
	fields, err := uc.Repo.CustomFields(ctx, workspace.ID)
	return d.knowing(fields), err
}

// Replace saves d for the actor and returns it as Display does.
func (uc WorkItemDisplayUsecase) Replace(ctx context.Context, actor Actor, workspaceID string, d WorkItemDisplay) (WorkItemDisplay, error) {
	var fields []CustomField
	err := uc.Repo.WithWorkItemDisplayTransaction(ctx, func(w WorkItemDisplayWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		if err := w.SaveWorkItemDisplay(ctx, workspace.ID, actor.UserID, d); err != nil {
			return err
		}
		fields, err = w.CustomFields(ctx, workspace.ID)
		return err
	})
	if err != nil {
		return WorkItemDisplay{}, err
	}
	return d.knowing(fields), nil
}
