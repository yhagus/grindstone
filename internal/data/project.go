package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type project struct {
	ID, WorkspaceID, Name, Description, Icon, TimeZone string
	LeadID, DefaultAssigneeID, WorkflowID, CreatedBy   *string
	EstimationScaleID                                  *string
	AllowsParallelCycles, TimeTracking                 bool
	Features                                           []featureDocument `gorm:"serializer:json"`
	ArchivedAt                                         *time.Time
	CreatedAt, UpdatedAt                               time.Time
}

// featureDocument is the setting of a feature as the database stores it.
type featureDocument struct {
	Key     string `json:"key"`
	Enabled bool   `json:"enabled"`
}

func featureDocuments(settings []biz.FeatureSetting) []featureDocument {
	documents := make([]featureDocument, len(settings))
	for i, s := range settings {
		documents[i] = featureDocument(s)
	}
	return documents
}

type projectIdentifier struct {
	WorkspaceID, Identifier, ProjectID string
	IsCurrent                          bool
}

// currentProject is a project with its current identifier and its scope.
type currentProject struct {
	Project    project `gorm:"embedded"`
	Identifier string
	Restricted bool
}

func (current currentProject) entity() biz.Project {
	row := current.Project
	p := biz.Project{ID: row.ID, WorkspaceID: row.WorkspaceID, Name: row.Name, Description: row.Description, Identifier: current.Identifier,
		Icon: row.Icon, Private: current.Restricted, LeadID: valueOf(row.LeadID), DefaultAssigneeID: valueOf(row.DefaultAssigneeID),
		TimeZone: row.TimeZone, WorkflowID: valueOf(row.WorkflowID), EstimationScaleID: valueOf(row.EstimationScaleID), AllowsParallelCycles: row.AllowsParallelCycles, TimeTracking: row.TimeTracking, CreatedBy: valueOf(row.CreatedBy), ArchivedAt: row.ArchivedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
	for _, f := range row.Features {
		p.FeatureSettings = append(p.FeatureSettings, biz.FeatureSetting(f))
	}
	return p
}

// valueOf returns the ID that a nullable column holds, empty for NULL.
func valueOf(id *string) string {
	if id == nil {
		return ""
	}
	return *id
}

// nullable returns NULL for an empty ID.
func nullable(id string) *string {
	if id == "" {
		return nil
	}
	return &id
}

// currentProjects selects the projects of the workspace as currentProject holds
// them, except those in the Trash. Everything that reads projects starts here.
func currentProjects(db *gorm.DB, workspaceID string) *gorm.DB {
	return db.Table("projects").Select("projects.*, project_identifiers.identifier, access_scopes.restricted").
		Joins("JOIN project_identifiers ON project_identifiers.project_id = projects.id AND project_identifiers.is_current").
		Joins("JOIN access_scopes ON access_scopes.id = projects.id").
		Where("projects.workspace_id = ? AND projects.deletion_id IS NULL", workspaceID)
}

// takeProject returns the project that query finds, or biz.NotFound.
func takeProject(query *gorm.DB) (biz.Project, error) {
	var row currentProject
	err := query.Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.Project{}, biz.NotFound
	}
	return row.entity(), err
}

// WithProjectSnapshot implements biz.ProjectRepo.
func (s *Store) WithProjectSnapshot(ctx context.Context, fn func(biz.ProjectSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithProjectTransaction runs fn in a transaction covering the projects of a
// workspace, their trees and the access to them.
func (s *Store) WithProjectTransaction(ctx context.Context, fn func(biz.ProjectWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// Project implements biz.ProjectReader.
func (s *Store) Project(ctx context.Context, workspaceID, id string) (biz.Project, error) {
	return takeProject(currentProjects(s.db.WithContext(ctx), workspaceID).Where("projects.id = ?", id))
}

// ProjectAt implements biz.ProjectSnapshot.
func (s *Store) ProjectAt(ctx context.Context, workspaceID, identifier string) (biz.Project, error) {
	return takeProject(currentProjects(s.db.WithContext(ctx), workspaceID).
		Where("projects.id = (SELECT project_id FROM project_identifiers WHERE workspace_id = ? AND identifier = ?)", workspaceID, identifier))
}

// Projects implements biz.ProjectSnapshot.
func (s *Store) Projects(ctx context.Context, workspaceID string, ids []string, archived bool, offset, limit int) ([]biz.Project, int64, error) {
	matching := currentProjects(s.db.WithContext(ctx), workspaceID).
		Where("projects.id IN ? AND (projects.archived_at IS NOT NULL) = ?", ids, archived).Session(&gorm.Session{})
	var count int64
	if err := matching.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	var rows []currentProject
	if err := matching.Order("projects.name, projects.id").Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	projects := make([]biz.Project, len(rows))
	for i, row := range rows {
		projects[i] = row.entity()
	}
	return projects, count, nil
}

// AllProjects implements biz.TreeSnapshot.
func (s *Store) AllProjects(ctx context.Context, workspaceID string) ([]biz.Project, error) {
	var rows []currentProject
	if err := currentProjects(s.db.WithContext(ctx), workspaceID).Order("projects.name, projects.id").Find(&rows).Error; err != nil {
		return nil, err
	}
	projects := make([]biz.Project, len(rows))
	for i, row := range rows {
		projects[i] = row.entity()
	}
	return projects, nil
}

func (w workspaceWriter) Project(ctx context.Context, workspaceID, id string) (biz.Project, error) {
	return (&Store{db: w.tx}).Project(ctx, workspaceID, id)
}

func (w workspaceWriter) InsertScope(ctx context.Context, workspaceID string, s biz.Scope) error {
	return w.tx.WithContext(ctx).Create(&accessScope{ID: s.ID, WorkspaceID: workspaceID, Kind: s.Kind, ParentID: nullable(s.ParentID), Restricted: s.Restricted}).Error
}

func (w workspaceWriter) InsertProject(ctx context.Context, p biz.Project) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: p.WorkspaceID, EventGroup: "project", ResourceID: p.ID, Action: "created", ProjectID: p.ID})
	tx := w.tx.WithContext(ctx)
	row := project{ID: p.ID, WorkspaceID: p.WorkspaceID, Name: p.Name, Description: p.Description, Icon: p.Icon, TimeZone: p.TimeZone,
		LeadID: nullable(p.LeadID), DefaultAssigneeID: nullable(p.DefaultAssigneeID), WorkflowID: nullable(p.WorkflowID), CreatedBy: nullable(p.CreatedBy),
		Features: featureDocuments(p.FeatureSettings)}
	if err := tx.Create(&row).Error; err != nil {
		return err
	}
	return insertIdentifier(tx, p)
}

func (w workspaceWriter) UpdateProject(ctx context.Context, p biz.Project) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: p.WorkspaceID, EventGroup: "project", ResourceID: p.ID, Action: "updated", ProjectID: p.ID})
	tx := w.tx.WithContext(ctx)
	if err := moveToIdentifier(tx, p); err != nil {
		return err
	}
	row := project{Name: p.Name, Description: p.Description, Icon: p.Icon, TimeZone: p.TimeZone,
		LeadID: nullable(p.LeadID), DefaultAssigneeID: nullable(p.DefaultAssigneeID), WorkflowID: nullable(p.WorkflowID),
		Features: featureDocuments(p.FeatureSettings), TimeTracking: p.TimeTracking, ArchivedAt: p.ArchivedAt}
	stored := tx.Model(&project{}).Where("workspace_id = ? AND id = ?", p.WorkspaceID, p.ID)
	if err := stored.Session(&gorm.Session{}).
		Select("name", "description", "icon", "time_zone", "lead_id", "default_assignee_id", "workflow_id", "features", "time_tracking", "archived_at").UpdateColumns(&row).Error; err != nil {
		return err
	}
	if !p.TimeTracking || p.ArchivedAt != nil {
		if err := pauseTimers(tx, "entry.item_id IN (SELECT id FROM work_items WHERE project_id = @project)", map[string]any{"project": p.ID}); err != nil {
			return err
		}
	}
	return stored.Session(&gorm.Session{}).UpdateColumn("updated_at", nextUpdate()).Error
}

// moveToIdentifier makes the identifier of p its current one and keeps the former
// one as an alias. The workspace is locked, so nobody else takes it meanwhile.
func moveToIdentifier(tx *gorm.DB, p biz.Project) error {
	var known projectIdentifier
	found := tx.Where("workspace_id = ? AND identifier = ?", p.WorkspaceID, p.Identifier).Limit(1).Find(&known)
	if found.Error != nil {
		return found.Error
	}
	if found.RowsAffected == 1 && known.ProjectID != p.ID {
		return biz.ProjectIdentifierTaken
	}
	if known.IsCurrent {
		return nil
	}
	if err := tx.Model(&projectIdentifier{}).Where("project_id = ? AND is_current", p.ID).Update("is_current", false).Error; err != nil {
		return err
	}
	if found.RowsAffected == 1 {
		return tx.Model(&projectIdentifier{}).Where("workspace_id = ? AND identifier = ?", p.WorkspaceID, p.Identifier).Update("is_current", true).Error
	}
	return insertIdentifier(tx, p)
}

func insertIdentifier(tx *gorm.DB, p biz.Project) error {
	err := tx.Create(&projectIdentifier{WorkspaceID: p.WorkspaceID, Identifier: p.Identifier, ProjectID: p.ID, IsCurrent: true}).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return biz.ProjectIdentifierTaken
	}
	return err
}

func (w workspaceWriter) SetRestricted(ctx context.Context, workspaceID, scopeID string, restricted bool) error {
	return w.tx.WithContext(ctx).Model(&accessScope{}).Where("workspace_id = ? AND id = ?", workspaceID, scopeID).Update("restricted", restricted).Error
}
