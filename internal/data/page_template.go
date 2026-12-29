package data

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type pageTemplate struct {
	ID, WorkspaceID   string
	ProjectID         *string
	Name, Description string
	UpdatedAt         time.Time
}

func (row pageTemplate) entity() biz.PageTemplate {
	return biz.PageTemplate{ID: row.ID, WorkspaceID: row.WorkspaceID, ProjectID: valueOf(row.ProjectID), Name: row.Name, Description: row.Description, UpdatedAt: row.UpdatedAt}
}

// WithPageTemplateSnapshot implements biz.PageTemplateRepo.
func (s *Store) WithPageTemplateSnapshot(ctx context.Context, fn func(biz.PageTemplateSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithPageTemplateTransaction runs fn in a transaction covering the page templates of a workspace.
func (s *Store) WithPageTemplateTransaction(ctx context.Context, fn func(biz.PageTemplateWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// PageTemplate implements biz.PageTemplateSnapshot.
func (s *Store) PageTemplate(ctx context.Context, workspaceID, id string) (biz.PageTemplate, error) {
	var row pageTemplate
	err := s.db.WithContext(ctx).Where("workspace_id = ? AND id = ?", workspaceID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.PageTemplate{}, biz.NotFound
	}
	return row.entity(), err
}

// PageTemplates implements biz.PageTemplateSnapshot.
func (s *Store) PageTemplates(ctx context.Context, workspaceID string, projectIDs []string) ([]biz.PageTemplate, error) {
	var rows []pageTemplate
	err := s.db.WithContext(ctx).Where("workspace_id = ? AND (project_id IS NULL OR project_id = ANY(?::uuid[]))", workspaceID, anyOf(projectIDs)).
		Order("name, id").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	templates := make([]biz.PageTemplate, len(rows))
	for i, row := range rows {
		templates[i] = row.entity()
	}
	return templates, nil
}

// PageTemplateContent implements biz.PageTemplateSnapshot.
func (s *Store) PageTemplateContent(ctx context.Context, id string) (biz.PageNode, error) {
	var stored string
	if err := s.db.WithContext(ctx).Raw("SELECT content FROM page_templates WHERE id = ?", id).Scan(&stored).Error; err != nil {
		return biz.PageNode{}, err
	}
	var content biz.PageNode
	err := json.Unmarshal([]byte(stored), &content)
	return content, err
}

func (w workspaceWriter) PageTemplate(ctx context.Context, workspaceID, id string) (biz.PageTemplate, error) {
	return (&Store{db: w.tx}).PageTemplate(ctx, workspaceID, id)
}

func (w workspaceWriter) PageTemplates(ctx context.Context, workspaceID string, projectIDs []string) ([]biz.PageTemplate, error) {
	return (&Store{db: w.tx}).PageTemplates(ctx, workspaceID, projectIDs)
}

func (w workspaceWriter) PageTemplateContent(ctx context.Context, id string) (biz.PageNode, error) {
	return (&Store{db: w.tx}).PageTemplateContent(ctx, id)
}

// CountPageTemplates implements biz.PageTemplateWriter.
func (w workspaceWriter) CountPageTemplates(ctx context.Context, workspaceID, projectID string) (int, error) {
	var count int64
	err := w.tx.WithContext(ctx).Model(&pageTemplate{}).Where("workspace_id = ? AND project_id IS NOT DISTINCT FROM ?::uuid", workspaceID, nullable(projectID)).Count(&count).Error
	return int(count), err
}

// InsertPageTemplate implements biz.PageTemplateWriter.
func (w workspaceWriter) InsertPageTemplate(ctx context.Context, t biz.PageTemplate, content biz.PageNode) error {
	written, err := json.Marshal(content)
	if err != nil {
		return err
	}
	return w.tx.WithContext(ctx).Table("page_templates").Create(map[string]any{"id": t.ID, "workspace_id": t.WorkspaceID, "project_id": nullable(t.ProjectID),
		"name": t.Name, "description": t.Description, "content": string(written)}).Error
}

// UpdatePageTemplate implements biz.PageTemplateWriter.
func (w workspaceWriter) UpdatePageTemplate(ctx context.Context, t biz.PageTemplate, content *biz.PageNode) error {
	changes := map[string]any{"name": t.Name, "description": t.Description, "updated_at": nextUpdate()}
	if content != nil {
		written, err := json.Marshal(content)
		if err != nil {
			return err
		}
		changes["content"] = string(written)
	}
	return w.tx.WithContext(ctx).Table("page_templates").Where("workspace_id = ? AND id = ?", t.WorkspaceID, t.ID).UpdateColumns(changes).Error
}

// DeletePageTemplate implements biz.PageTemplateWriter.
func (w workspaceWriter) DeletePageTemplate(ctx context.Context, t biz.PageTemplate) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", t.WorkspaceID, t.ID).Delete(&pageTemplate{}).Error
}
