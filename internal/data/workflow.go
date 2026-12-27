package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type workflow struct {
	ID, WorkspaceID, Name, Description string
	CreatedBy                          *string
	CreatedAt, UpdatedAt               time.Time
}

func (row workflow) entity() biz.Workflow {
	return biz.Workflow{ID: row.ID, WorkspaceID: row.WorkspaceID, Name: row.Name, Description: row.Description,
		CreatedBy: valueOf(row.CreatedBy), CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}

type workflowStatus struct {
	ID, WorkspaceID, WorkflowID, CategoryID, Name, Color string
	Position                                             int
}

// WithWorkflowSnapshot implements biz.WorkflowRepo.
func (s *Store) WithWorkflowSnapshot(ctx context.Context, fn func(biz.WorkflowSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithWorkflowTransaction runs fn in a transaction covering the workflows of a
// workspace.
func (s *Store) WithWorkflowTransaction(ctx context.Context, fn func(biz.WorkflowWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// Workflow implements the reading of one workflow in biz.WorkflowSnapshot and
// biz.TreeSnapshot.
func (s *Store) Workflow(ctx context.Context, workspaceID, id string) (biz.Workflow, error) {
	found, err := findWorkflows(s.db.WithContext(ctx).Where("workspace_id = ? AND id = ?", workspaceID, id))
	if err != nil {
		return biz.Workflow{}, err
	}
	if len(found) == 0 {
		return biz.Workflow{}, biz.NotFound
	}
	return found[0], nil
}

// Workflows implements biz.WorkflowSnapshot.
func (s *Store) Workflows(ctx context.Context, workspaceID string, offset, limit int) ([]biz.Workflow, int64, error) {
	matching := s.db.WithContext(ctx).Model(&workflow{}).Where("workspace_id = ?", workspaceID).Session(&gorm.Session{})
	var count int64
	if err := matching.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	found, err := findWorkflows(matching.Order("name, id").Limit(limit).Offset(offset))
	return found, count, err
}

// findWorkflows returns the workflows that query finds, with their statuses.
func findWorkflows(query *gorm.DB) ([]biz.Workflow, error) {
	var rows []workflow
	if err := query.Find(&rows).Error; err != nil || len(rows) == 0 {
		return nil, err
	}
	workflows, ids, index := make([]biz.Workflow, len(rows)), make([]string, len(rows)), make(map[string]int, len(rows))
	for i, row := range rows {
		workflows[i], ids[i], index[row.ID] = row.entity(), row.ID, i
	}
	var statuses []struct {
		Status   workflowStatus `gorm:"embedded"`
		Category statusCategory `gorm:"embedded;embeddedPrefix:category_"`
	}
	err := query.Session(&gorm.Session{NewDB: true}).Table("workflow_statuses").
		Select(`workflow_statuses.*, status_categories.is_started AS category_is_started,
			status_categories.is_completed AS category_is_completed, status_categories.is_cancelled AS category_is_cancelled`).
		Joins("JOIN status_categories ON status_categories.id = workflow_statuses.category_id").
		Where("workflow_statuses.workflow_id IN ?", ids).Order("workflow_statuses.position, workflow_statuses.id").Find(&statuses).Error
	if err != nil {
		return nil, err
	}
	for _, row := range statuses {
		s := row.Status
		found := &workflows[index[s.WorkflowID]]
		found.Statuses = append(found.Statuses, biz.WorkflowStatus{ID: s.ID, Name: s.Name, Color: s.Color, CategoryID: s.CategoryID,
			Effect: row.Category.entity().Effect()})
	}
	return workflows, nil
}

func (w workspaceWriter) Workflow(ctx context.Context, workspaceID, id string) (biz.Workflow, error) {
	return (&Store{w.tx}).Workflow(ctx, workspaceID, id)
}

func (w workspaceWriter) InsertWorkflow(ctx context.Context, wf biz.Workflow) error {
	tx := w.tx.WithContext(ctx)
	row := workflow{ID: wf.ID, WorkspaceID: wf.WorkspaceID, Name: wf.Name, Description: wf.Description, CreatedBy: nullable(wf.CreatedBy)}
	if err := nameWriteError(tx.Create(&row).Error, biz.WorkflowNameTaken); err != nil {
		return err
	}
	return saveStatuses(tx, wf)
}

func (w workspaceWriter) UpdateWorkflow(ctx context.Context, wf biz.Workflow) error {
	tx := w.tx.WithContext(ctx)
	changes := map[string]any{"name": wf.Name, "description": wf.Description, "updated_at": nextUpdate()}
	err := tx.Model(&workflow{}).Where("workspace_id = ? AND id = ?", wf.WorkspaceID, wf.ID).Updates(changes).Error
	if err := nameWriteError(err, biz.WorkflowNameTaken); err != nil {
		return err
	}
	return saveStatuses(tx, wf)
}

// saveStatuses stores the statuses of wf in their order, whether they exist or not.
func saveStatuses(tx *gorm.DB, wf biz.Workflow) error {
	if len(wf.Statuses) == 0 {
		return nil
	}
	rows := make([]workflowStatus, len(wf.Statuses))
	for i, s := range wf.Statuses {
		rows[i] = workflowStatus{ID: s.ID, WorkspaceID: wf.WorkspaceID, WorkflowID: wf.ID, CategoryID: s.CategoryID, Name: s.Name, Color: s.Color, Position: i}
	}
	err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"category_id", "name", "color", "position"})}).Create(&rows).Error
	return nameWriteError(err, biz.StatusNameTaken)
}

// nameWriteError returns taken for a duplicate name, and any other err as it is.
func nameWriteError(err error, taken biz.Failure) error {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return taken
	}
	return err
}

func (w workspaceWriter) WorkflowInUse(ctx context.Context, workspaceID, id string) (bool, error) {
	var used bool
	err := w.tx.WithContext(ctx).Raw(`SELECT EXISTS (SELECT 1 FROM projects WHERE workspace_id = @workspace AND workflow_id = @id)
		OR EXISTS (SELECT 1 FROM project_nodes WHERE workspace_id = @workspace AND workflow_id = @id)`,
		map[string]any{"workspace": workspaceID, "id": id}).Scan(&used).Error
	return used, err
}

func (w workspaceWriter) DeleteWorkflow(ctx context.Context, workspaceID, id string) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", workspaceID, id).Delete(&workflow{}).Error
}

func (w workspaceWriter) StatusCategoryInUse(ctx context.Context, workspaceID, id string) (bool, error) {
	var used bool
	err := w.tx.WithContext(ctx).Raw("SELECT EXISTS (SELECT 1 FROM workflow_statuses WHERE workspace_id = ? AND category_id = ?)", workspaceID, id).Scan(&used).Error
	return used, err
}
