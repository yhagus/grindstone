package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// CustomFieldUsecase shows the custom fields of a workspace to its members and lets
// those who hold ManageFields there define them. To anyone who is not a member, its
// operations return NotFound, and to a member without the permission Forbidden.
type CustomFieldUsecase struct {
	Repo  CustomFieldRepo
	Audit *Auditor
}

// Fields returns all custom fields of the workspace by name.
func (uc CustomFieldUsecase) Fields(ctx context.Context, actor Actor, workspaceID string) ([]CustomField, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return nil, err
	}
	return uc.Repo.CustomFields(ctx, workspace.ID)
}

// Field returns the custom field with id.
func (uc CustomFieldUsecase) Field(ctx context.Context, actor Actor, workspaceID, id string) (CustomField, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return CustomField{}, err
	}
	return uc.Repo.CustomField(ctx, workspace.ID, id)
}

// Create defines f, whose key and type are for good. It returns StandardFieldKey,
// what FieldType.configured does, CustomFieldKeyTaken and ChoiceLimit.
func (uc CustomFieldUsecase) Create(ctx context.Context, actor Actor, workspaceID string, f CustomField) (_ CustomField, err error) {
	event := AuditEvent{Action: AuditCustomFieldCreate, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"key": f.Key, "name": f.Name, "type": f.Type}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	id, err := uuid.NewV7()
	if err != nil {
		return CustomField{}, err
	}
	f.ID = id.String()
	var saved CustomField
	err = uc.manage(ctx, actor, workspaceID, func(w CustomFieldWriter, workspaceID string) error {
		if isStandardFieldKey(f.Key) {
			return StandardFieldKey
		}
		if f.Config, err = f.Type.configured(f.Config, FieldConfig{}); err != nil {
			return err
		}
		current, err := w.CustomFields(ctx, workspaceID)
		if err != nil {
			return err
		}
		if len(current) >= maxCustomFields {
			return ChoiceLimit
		}
		f.WorkspaceID = workspaceID
		if err := w.InsertCustomField(ctx, f); err != nil {
			return err
		}
		saved, err = w.CustomField(ctx, workspaceID, f.ID)
		return err
	})
	if err != nil {
		return CustomField{}, err
	}
	event.Details["field_id"] = saved.ID
	return saved, nil
}

// CustomFieldPatch holds the changes of a custom field. Nil leaves a part as it is.
type CustomFieldPatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From              time.Time
	Name, Description *string
	// Config replaces the whole configuration.
	Config *FieldConfig
}

// details lists the changes that patch requests for the audit trail.
func (patch CustomFieldPatch) details() map[string]any {
	details := map[string]any{}
	if patch.Name != nil {
		details["name"] = *patch.Name
	}
	if patch.Description != nil {
		details["description_changed"] = true
	}
	if patch.Config != nil {
		details["config_changed"] = true
	}
	return details
}

// Update applies patch to the field with id. It returns CustomFieldChanged when the
// field is no longer as the patch started from, what FieldType.configured does, and
// CustomFieldInUse as requireFitting describes.
func (uc CustomFieldUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch CustomFieldPatch) (_ CustomField, err error) {
	id = strings.ToLower(id)
	details := patch.details()
	details["field_id"] = id
	event := AuditEvent{Action: AuditCustomFieldUpdate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved CustomField
	err = uc.manage(ctx, actor, workspaceID, func(w CustomFieldWriter, workspaceID string) error {
		f, err := w.CustomField(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		if !sameRevision(patch.From, f.UpdatedAt) {
			return CustomFieldChanged
		}
		replace(&f.Name, patch.Name)
		replace(&f.Description, patch.Description)
		if patch.Config != nil {
			former := f.Config
			if f.Config, err = f.Type.configured(*patch.Config, former); err != nil {
				return err
			}
			if err := requireFitting(ctx, w, former, f); err != nil {
				return err
			}
		}
		if err := w.UpdateCustomField(ctx, f); err != nil {
			return err
		}
		saved, err = w.CustomField(ctx, workspaceID, id)
		return err
	})
	if err != nil {
		return CustomField{}, err
	}
	return saved, nil
}

// requireFitting returns CustomFieldInUse when something stored does not fit the
// configuration that f is about to have instead of former. An amount means another one in
// another currency, so it never fits that. It is the one place that decides whether a
// field can change like that.
func requireFitting(ctx context.Context, w CustomFieldWriter, former FieldConfig, f CustomField) error {
	if !f.Type.hasOptions() && !f.Type.isNumeric() {
		return nil
	}
	defaults, err := w.FieldDefaults(ctx, f)
	if err != nil {
		return err
	}
	used, err := w.UsedFieldValues(ctx, f)
	if err != nil {
		return err
	}
	values := slices.Concat(defaults, used)
	if len(values) > 0 && f.Config.Currency != former.Currency {
		return CustomFieldInUse
	}
	for _, stored := range values {
		// These types refer to nobody.
		if _, err := f.value(ctx, stored, fieldReferences{}); errors.Is(err, InvalidFieldValue) {
			return CustomFieldInUse
		} else if err != nil {
			return err
		}
	}
	return nil
}

// Delete removes the field with id and the grants for its key in every role, unless
// requireUnusedField refuses it. Taking away needs no right over the roles.
func (uc CustomFieldUsecase) Delete(ctx context.Context, actor Actor, workspaceID, id string) (err error) {
	id = strings.ToLower(id)
	event := AuditEvent{Action: AuditCustomFieldDelete, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"field_id": id}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.manage(ctx, actor, workspaceID, func(w CustomFieldWriter, workspaceID string) error {
		f, err := w.CustomField(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		event.Details["key"] = f.Key
		if err := requireUnusedField(ctx, w, f); err != nil {
			return err
		}
		revoked, err := w.RevokeField(ctx, f)
		if err != nil {
			return err
		}
		if len(revoked) > 0 {
			event.Details["grants"] = fieldGrantDetails(revoked)
		}
		return w.DeleteCustomField(ctx, f)
	})
}

// fieldGrantDetails is roleGrantDetails for grants of more than one permission.
func fieldGrantDetails(grants []RoleGrant) []map[string]string {
	details := roleGrantDetails(grants)
	for i, g := range grants {
		details[i]["permission"] = g.Grant.Permission
	}
	return details
}

// requireUnusedField returns CustomFieldInUse while a project or list enables f, a work item
// has a value in it, a transition requires it or an intake form asks for it. It is the one place that decides whether
// something still needs a field.
func requireUnusedField(ctx context.Context, w CustomFieldWriter, f CustomField) error {
	enabled, err := w.IsFieldEnabled(ctx, f)
	if err != nil {
		return err
	}
	filled, err := w.IsFieldFilled(ctx, f)
	if err != nil {
		return err
	}
	required, err := w.IsFieldRequired(ctx, f)
	if err != nil {
		return err
	}
	asked, err := w.IsFieldAsked(ctx, f)
	if err != nil {
		return err
	}
	if enabled || filled || required || asked {
		return CustomFieldInUse
	}
	return nil
}

// manage runs change with the workspace locked, if the actor may define fields.
func (uc CustomFieldUsecase) manage(ctx context.Context, actor Actor, workspaceID string, change func(w CustomFieldWriter, workspaceID string) error) error {
	return uc.Repo.WithCustomFieldTransaction(ctx, func(w CustomFieldWriter) error {
		workspace, err := lockWorkspaceFor(ctx, w, actor, workspaceID, ManageFields)
		if err != nil {
			return err
		}
		return change(w, workspace.ID)
	})
}

// isStandardFieldKey reports whether a work item shows something under the key already, a
// field that grants name or anything else.
func isStandardFieldKey(key string) bool {
	return slices.Contains(editableItemFields, key) || slices.Contains(readableProperties, key) ||
		slices.Contains([]string{KeyField, ParentField, SubItemsField, "relationships", "archived_at"}, key)
}
