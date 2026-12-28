package data

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type workItemTemplate struct {
	ID, WorkspaceID   string
	ProjectID         *string
	Name, Description string
	ItemValues        savedValuesDocument `gorm:"serializer:json"`
	UpdatedAt         time.Time
}

func (row workItemTemplate) entity() biz.WorkItemTemplate {
	return biz.WorkItemTemplate{ID: row.ID, WorkspaceID: row.WorkspaceID, ProjectID: valueOf(row.ProjectID), Name: row.Name, Description: row.Description,
		Values: row.ItemValues.entity(), UpdatedAt: row.UpdatedAt}
}

// storedSavedValues writes v for a map of changes, which does not go through the serializer
// of the column.
func storedSavedValues(v biz.SavedItemValues) (string, error) {
	written, err := json.Marshal(newSavedValuesDocument(v))
	return string(written), err
}

// WithWorkItemTemplateSnapshot implements biz.WorkItemTemplateRepo.
func (s *Store) WithWorkItemTemplateSnapshot(ctx context.Context, fn func(biz.WorkItemTemplateSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithWorkItemTemplateTransaction runs fn in a transaction covering the templates of a
// workspace.
func (s *Store) WithWorkItemTemplateTransaction(ctx context.Context, fn func(biz.WorkItemTemplateWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// WorkItemTemplate implements biz.WorkItemTemplateSnapshot.
func (s *Store) WorkItemTemplate(ctx context.Context, workspaceID, id string) (biz.WorkItemTemplate, error) {
	var row workItemTemplate
	err := s.db.WithContext(ctx).Where("workspace_id = ? AND id = ?", workspaceID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.WorkItemTemplate{}, biz.NotFound
	}
	return row.entity(), err
}

// WorkItemTemplates implements biz.WorkItemTemplateSnapshot.
func (s *Store) WorkItemTemplates(ctx context.Context, workspaceID string, projectIDs []string) ([]biz.WorkItemTemplate, error) {
	var rows []workItemTemplate
	err := s.db.WithContext(ctx).Where("workspace_id = ? AND (project_id IS NULL OR project_id = ANY(?::uuid[]))", workspaceID, anyOf(projectIDs)).
		Order("name, id").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	templates := make([]biz.WorkItemTemplate, len(rows))
	for i, row := range rows {
		templates[i] = row.entity()
	}
	return templates, nil
}

func (w workspaceWriter) WorkItemTemplate(ctx context.Context, workspaceID, id string) (biz.WorkItemTemplate, error) {
	return (&Store{db: w.tx}).WorkItemTemplate(ctx, workspaceID, id)
}

func (w workspaceWriter) WorkItemTemplates(ctx context.Context, workspaceID string, projectIDs []string) ([]biz.WorkItemTemplate, error) {
	return (&Store{db: w.tx}).WorkItemTemplates(ctx, workspaceID, projectIDs)
}

func (w workspaceWriter) WorkflowWithStatus(ctx context.Context, workspaceID, id string) (biz.Workflow, error) {
	var workflowIDs []string
	err := w.tx.WithContext(ctx).Table("workflow_statuses").Where("workspace_id = ? AND id = ?", workspaceID, id).Pluck("workflow_id", &workflowIDs).Error
	if err != nil {
		return biz.Workflow{}, err
	}
	if len(workflowIDs) == 0 {
		return biz.Workflow{}, biz.NotFound
	}
	return w.Workflow(ctx, workspaceID, workflowIDs[0])
}

func (w workspaceWriter) CountWorkItemTemplates(ctx context.Context, workspaceID, projectID string) (int, error) {
	var count int64
	err := w.tx.WithContext(ctx).Model(&workItemTemplate{}).Where("workspace_id = ? AND project_id IS NOT DISTINCT FROM ?::uuid", workspaceID, nullable(projectID)).Count(&count).Error
	return int(count), err
}

func (w workspaceWriter) InsertWorkItemTemplate(ctx context.Context, t biz.WorkItemTemplate) error {
	return w.tx.WithContext(ctx).Create(&workItemTemplate{ID: t.ID, WorkspaceID: t.WorkspaceID, ProjectID: nullable(t.ProjectID), Name: t.Name, Description: t.Description,
		ItemValues: newSavedValuesDocument(t.Values)}).Error
}

func (w workspaceWriter) UpdateWorkItemTemplate(ctx context.Context, t biz.WorkItemTemplate) error {
	values, err := storedSavedValues(t.Values)
	if err != nil {
		return err
	}
	changes := map[string]any{"name": t.Name, "description": t.Description, "item_values": values, "updated_at": nextUpdate()}
	return w.tx.WithContext(ctx).Model(&workItemTemplate{}).Where("workspace_id = ? AND id = ?", t.WorkspaceID, t.ID).UpdateColumns(changes).Error
}

func (w workspaceWriter) DeleteWorkItemTemplate(ctx context.Context, t biz.WorkItemTemplate) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", t.WorkspaceID, t.ID).Delete(&workItemTemplate{}).Error
}
