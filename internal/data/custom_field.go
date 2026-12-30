package data

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type customField struct {
	ID, WorkspaceID, Key, Name, Description string
	Type                                    biz.FieldType
	Config                                  fieldConfigDocument `gorm:"serializer:json"`
	CreatedAt, UpdatedAt                    time.Time
}

func (row customField) entity() biz.CustomField {
	return biz.CustomField{ID: row.ID, WorkspaceID: row.WorkspaceID, Key: row.Key, Name: row.Name, Description: row.Description, Type: row.Type,
		Config: row.Config.entity(), CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}

// fieldConfigDocument is the configuration of a custom field as the database stores it.
type fieldConfigDocument struct {
	Options  []fieldOptionDocument `json:"options,omitempty"`
	Currency string                `json:"currency,omitempty"`
	Decimals *int                  `json:"decimals,omitempty"`
	Min      string                `json:"min,omitempty"`
	Max      string                `json:"max,omitempty"`
}

type fieldOptionDocument struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// entity is the reverse of newFieldConfigDocument.
func (d fieldConfigDocument) entity() biz.FieldConfig {
	c := biz.FieldConfig{Currency: d.Currency, Decimals: d.Decimals, Min: d.Min, Max: d.Max}
	for _, o := range d.Options {
		c.Options = append(c.Options, biz.FieldOption(o))
	}
	return c
}

func newFieldConfigDocument(c biz.FieldConfig) fieldConfigDocument {
	document := fieldConfigDocument{Currency: c.Currency, Decimals: c.Decimals, Min: c.Min, Max: c.Max}
	for _, o := range c.Options {
		document.Options = append(document.Options, fieldOptionDocument(o))
	}
	return document
}

// CustomFields implements biz.CustomFieldRepo.
func (s *Store) CustomFields(ctx context.Context, workspaceID string) ([]biz.CustomField, error) {
	var rows []customField
	if err := s.db.WithContext(ctx).Where("workspace_id = ?", workspaceID).Order("name, id").Find(&rows).Error; err != nil {
		return nil, err
	}
	fields := make([]biz.CustomField, len(rows))
	for i, row := range rows {
		fields[i] = row.entity()
	}
	return fields, nil
}

// CustomField implements biz.CustomFieldRepo.
func (s *Store) CustomField(ctx context.Context, workspaceID, id string) (biz.CustomField, error) {
	var row customField
	err := s.db.WithContext(ctx).Where("workspace_id = ? AND id = ?", workspaceID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.CustomField{}, biz.NotFound
	}
	return row.entity(), err
}

// WithCustomFieldTransaction runs fn in a transaction covering the custom fields of a
// workspace.
func (s *Store) WithCustomFieldTransaction(ctx context.Context, fn func(biz.CustomFieldWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

func (w workspaceWriter) CustomFields(ctx context.Context, workspaceID string) ([]biz.CustomField, error) {
	return (&Store{db: w.tx}).CustomFields(ctx, workspaceID)
}

func (w workspaceWriter) CustomField(ctx context.Context, workspaceID, id string) (biz.CustomField, error) {
	return (&Store{db: w.tx}).CustomField(ctx, workspaceID, id)
}

func (w workspaceWriter) InsertCustomField(ctx context.Context, f biz.CustomField) error {
	row := customField{ID: f.ID, WorkspaceID: f.WorkspaceID, Key: f.Key, Name: f.Name, Description: f.Description, Type: f.Type, Config: newFieldConfigDocument(f.Config)}
	tx := w.tx.WithContext(ctx)
	err := tx.Create(&row).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return biz.CustomFieldKeyTaken
	}
	if err != nil {
		return err
	}
	return tx.Exec("UPDATE work_item_templates SET item_values = item_values #- CAST(@path AS text[]) WHERE workspace_id = @workspace AND item_values #> CAST(@path AS text[]) IS NOT NULL",
		map[string]any{"workspace": f.WorkspaceID, "path": anyOf([]string{"fields", "customFields", f.Key})}).Error
}

func (w workspaceWriter) UpdateCustomField(ctx context.Context, f biz.CustomField) error {
	// A map does not go through the serializer of the column.
	config, err := json.Marshal(newFieldConfigDocument(f.Config))
	if err != nil {
		return err
	}
	changes := map[string]any{"name": f.Name, "description": f.Description, "config": string(config), "updated_at": nextUpdate()}
	return w.tx.WithContext(ctx).Model(&customField{}).Where("workspace_id = ? AND id = ?", f.WorkspaceID, f.ID).UpdateColumns(changes).Error
}

func (w workspaceWriter) DeleteCustomField(ctx context.Context, f biz.CustomField) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", f.WorkspaceID, f.ID).Delete(&customField{}).Error
}

func (w workspaceWriter) RevokeField(ctx context.Context, f biz.CustomField) ([]biz.RoleGrant, error) {
	tx := w.tx.WithContext(ctx)
	if err := revokeAutomationField(tx, f.WorkspaceID, f.Key); err != nil {
		return nil, err
	}
	return revokeTargets(tx, f.WorkspaceID, []string{biz.ViewWorkItemField, biz.EditWorkItemField}, []string{f.Key})
}

func (w workspaceWriter) IsFieldRequired(ctx context.Context, f biz.CustomField) (bool, error) {
	required, err := w.isRequired(ctx, f.WorkspaceID, map[string]any{"kind": biz.RequiredCustomField, "key": f.Key})
	if err != nil || required {
		return required, err
	}
	return w.isRequired(ctx, f.WorkspaceID, map[string]any{"kind": biz.RequiredApproval, "approval": map[string]any{"materialFields": []any{map[string]any{"kind": biz.RequiredCustomField, "key": f.Key}}}})
}
