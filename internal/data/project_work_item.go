package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type projectWorkItemType struct {
	WorkspaceID, ProjectID, TypeID string
}

type projectLabel struct {
	ID, WorkspaceID, ProjectID, Name, Color string
	CreatedAt, UpdatedAt                    time.Time
}

// WithWorkItemSettingsSnapshot implements biz.WorkItemSettingsRepo.
func (s *Store) WithWorkItemSettingsSnapshot(ctx context.Context, fn func(biz.WorkItemSettingsSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithWorkItemSettingsTransaction runs fn in a transaction covering what the work items
// of a project can be.
func (s *Store) WithWorkItemSettingsTransaction(ctx context.Context, fn func(biz.WorkItemSettingsWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// TypeSelection implements biz.WorkItemSettingsSnapshot.
func (s *Store) TypeSelection(ctx context.Context, workspaceID, projectID string) (biz.TypeSelection, error) {
	db := s.db.WithContext(ctx)
	var selection biz.TypeSelection
	err := db.Table("projects").Where("workspace_id = ? AND id = ?", workspaceID, projectID).Select("restricts_types").Scan(&selection.Restricted).Error
	if err != nil {
		return biz.TypeSelection{}, err
	}
	err = db.Model(&projectWorkItemType{}).Where("workspace_id = ? AND project_id = ?", workspaceID, projectID).Order("type_id").Pluck("type_id", &selection.TypeIDs).Error
	return selection, err
}

// Labels implements biz.WorkItemSettingsSnapshot.
func (s *Store) Labels(ctx context.Context, workspaceID, projectID string) ([]biz.Label, error) {
	var rows []projectLabel
	if err := s.db.WithContext(ctx).Where("workspace_id = ? AND project_id = ?", workspaceID, projectID).Order("name, id").Find(&rows).Error; err != nil {
		return nil, err
	}
	labels := make([]biz.Label, len(rows))
	for i, row := range rows {
		labels[i] = biz.Label(row)
	}
	return labels, nil
}

func (w workspaceWriter) TypeSelection(ctx context.Context, workspaceID, projectID string) (biz.TypeSelection, error) {
	return (&Store{db: w.tx}).TypeSelection(ctx, workspaceID, projectID)
}

func (w workspaceWriter) Labels(ctx context.Context, workspaceID, projectID string) ([]biz.Label, error) {
	return (&Store{db: w.tx}).Labels(ctx, workspaceID, projectID)
}

func (w workspaceWriter) SelectTypes(ctx context.Context, workspaceID, projectID string, s biz.TypeSelection) error {
	tx := w.tx.WithContext(ctx)
	err := tx.Model(&project{}).Where("workspace_id = ? AND id = ?", workspaceID, projectID).
		UpdateColumns(map[string]any{"restricts_types": s.Restricted, "updated_at": nextUpdate()}).Error
	if err != nil {
		return err
	}
	if err := tx.Where("workspace_id = ? AND project_id = ?", workspaceID, projectID).Delete(&projectWorkItemType{}).Error; err != nil {
		return err
	}
	if len(s.TypeIDs) == 0 {
		return nil
	}
	rows := make([]projectWorkItemType, len(s.TypeIDs))
	for i, id := range s.TypeIDs {
		rows[i] = projectWorkItemType{WorkspaceID: workspaceID, ProjectID: projectID, TypeID: id}
	}
	return tx.Create(&rows).Error
}

func (w workspaceWriter) Label(ctx context.Context, workspaceID, projectID, id string) (biz.Label, error) {
	var row projectLabel
	err := w.tx.WithContext(ctx).Where("workspace_id = ? AND project_id = ? AND id = ?", workspaceID, projectID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.Label{}, biz.NotFound
	}
	return biz.Label(row), err
}

func (w workspaceWriter) InsertLabel(ctx context.Context, l biz.Label) error {
	row := projectLabel{ID: l.ID, WorkspaceID: l.WorkspaceID, ProjectID: l.ProjectID, Name: l.Name, Color: l.Color}
	return nameWriteError(w.tx.WithContext(ctx).Create(&row).Error, biz.LabelNameTaken)
}

func (w workspaceWriter) UpdateLabel(ctx context.Context, l biz.Label) error {
	changes := map[string]any{"name": l.Name, "color": l.Color, "updated_at": nextUpdate()}
	return nameWriteError(w.tx.WithContext(ctx).Model(&projectLabel{}).Where("workspace_id = ? AND project_id = ? AND id = ?", l.WorkspaceID, l.ProjectID, l.ID).
		Updates(changes).Error, biz.LabelNameTaken)
}

func (w workspaceWriter) DeleteLabel(ctx context.Context, l biz.Label) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND project_id = ? AND id = ?", l.WorkspaceID, l.ProjectID, l.ID).Delete(&projectLabel{}).Error
}
