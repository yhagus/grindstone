package data

import (
	"cmp"
	"context"
	"encoding/json"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type fieldActivation struct {
	ID, WorkspaceID, FieldID, ProjectID string
	ListID                              *string
	IsEnabled, IsRequired               bool
	DefaultValue                        *string
	Position                            int
}

// decodeValue returns the value that a nullable jsonb column holds.
func decodeValue(document *string) (biz.FieldValue, error) {
	if document == nil {
		return nil, nil
	}
	var value biz.FieldValue
	err := json.Unmarshal([]byte(*document), &value)
	return value, err
}

// encodeValue is the reverse of decodeValue.
func encodeValue(value biz.FieldValue) (*string, error) {
	if value == nil {
		return nil, nil
	}
	document, err := json.Marshal(value)
	return new(string(document)), err
}

// ofPlace selects the entries of the project itself, or of the list alone.
func ofPlace(db *gorm.DB, workspaceID, projectID, listID string) *gorm.DB {
	db = db.Where("workspace_id = ? AND project_id = ?", workspaceID, projectID)
	if listID == "" {
		return db.Where("list_id IS NULL")
	}
	return db.Where("list_id = ?", listID)
}

// WithFieldActivationSnapshot implements biz.FieldActivationRepo.
func (s *Store) WithFieldActivationSnapshot(ctx context.Context, fn func(biz.FieldActivationSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithFieldActivationTransaction runs fn in a transaction covering the custom fields of
// a project or list.
func (s *Store) WithFieldActivationTransaction(ctx context.Context, fn func(biz.FieldActivationWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// FieldActivations implements biz.FieldActivationSnapshot.
func (s *Store) FieldActivations(ctx context.Context, workspaceID, projectID, listID string) ([]biz.FieldActivation, error) {
	var rows []fieldActivation
	if err := ofPlace(s.db.WithContext(ctx), workspaceID, projectID, listID).Order("position").Find(&rows).Error; err != nil {
		return nil, err
	}
	entries := make([]biz.FieldActivation, len(rows))
	for i, row := range rows {
		var err error
		if entries[i], err = row.entity(); err != nil {
			return nil, err
		}
	}
	return entries, nil
}

func (row fieldActivation) entity() (biz.FieldActivation, error) {
	value, err := decodeValue(row.DefaultValue)
	return biz.FieldActivation{ID: row.ID, FieldID: row.FieldID, Enabled: row.IsEnabled, Required: row.IsRequired, Default: value}, err
}

// FieldActivationsAt implements biz.WorkItemSnapshot and biz.IntakeFormReader.
func (s *Store) FieldActivationsAt(ctx context.Context, workspaceID string, placeIDs, fieldIDs []string) (map[string][]biz.FieldActivation, error) {
	var rows []fieldActivation
	err := s.db.WithContext(ctx).Where("workspace_id = ? AND field_id = ANY(?::uuid[]) AND COALESCE(list_id, project_id) = ANY(?::uuid[])", workspaceID, anyOf(fieldIDs), anyOf(placeIDs)).
		Order("position").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	entries := map[string][]biz.FieldActivation{}
	for _, row := range rows {
		entry, err := row.entity()
		if err != nil {
			return nil, err
		}
		place := cmp.Or(valueOf(row.ListID), row.ProjectID)
		entries[place] = append(entries[place], entry)
	}
	return entries, nil
}

func (w workspaceWriter) FieldActivationsAt(ctx context.Context, workspaceID string, placeIDs, fieldIDs []string) (map[string][]biz.FieldActivation, error) {
	return (&Store{db: w.tx}).FieldActivationsAt(ctx, workspaceID, placeIDs, fieldIDs)
}

func (w workspaceWriter) FieldActivations(ctx context.Context, workspaceID, projectID, listID string) ([]biz.FieldActivation, error) {
	return (&Store{db: w.tx}).FieldActivations(ctx, workspaceID, projectID, listID)
}

func (w workspaceWriter) ReplaceFieldActivations(ctx context.Context, p biz.FieldPlace, entries []biz.FieldActivation) error {
	tx := w.tx.WithContext(ctx)
	if err := ofPlace(tx, p.WorkspaceID, p.ProjectID, p.ListID).Delete(&fieldActivation{}).Error; err != nil {
		return err
	}
	if len(entries) == 0 {
		return nil
	}
	var listID *string
	if p.ListID != "" {
		listID = &p.ListID
	}
	rows := make([]fieldActivation, len(entries))
	for i, e := range entries {
		value, err := encodeValue(e.Default)
		if err != nil {
			return err
		}
		rows[i] = fieldActivation{ID: e.ID, WorkspaceID: p.WorkspaceID, FieldID: e.FieldID, ProjectID: p.ProjectID, ListID: listID,
			IsEnabled: e.Enabled, IsRequired: e.Required, DefaultValue: value, Position: i}
	}
	return tx.Create(&rows).Error
}

func (w workspaceWriter) FieldDefaults(ctx context.Context, f biz.CustomField) ([]biz.FieldValue, error) {
	var documents []*string
	err := w.tx.WithContext(ctx).Model(&fieldActivation{}).Where("workspace_id = ? AND field_id = ? AND default_value IS NOT NULL", f.WorkspaceID, f.ID).
		Pluck("default_value", &documents).Error
	if err != nil {
		return nil, err
	}
	values := make([]biz.FieldValue, len(documents))
	for i, document := range documents {
		if values[i], err = decodeValue(document); err != nil {
			return nil, err
		}
	}
	return values, nil
}

func (w workspaceWriter) IsFieldEnabled(ctx context.Context, f biz.CustomField) (bool, error) {
	var enabled bool
	err := w.tx.WithContext(ctx).Raw("SELECT EXISTS (SELECT FROM field_activations WHERE workspace_id = ? AND field_id = ? AND is_enabled)", f.WorkspaceID, f.ID).Scan(&enabled).Error
	return enabled, err
}
