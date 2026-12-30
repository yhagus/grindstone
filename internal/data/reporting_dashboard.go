package data

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type reportingDashboard struct {
	ID, WorkspaceID, OwnerID, Name, Scope string
	ProjectID                             *string
	Revision                              int32
	Widgets                               []biz.ReportWidget `gorm:"serializer:json"`
}

func (row reportingDashboard) entity() biz.ReportingDashboard {
	return biz.ReportingDashboard{ID: row.ID, WorkspaceID: row.WorkspaceID, OwnerID: row.OwnerID, Name: row.Name, Scope: row.Scope, ProjectID: valueOf(row.ProjectID), Revision: row.Revision, Widgets: row.Widgets}
}

func (s *Store) ReportingDashboards(ctx context.Context, workspaceID, userID string) ([]biz.ReportingDashboard, error) {
	var rows []reportingDashboard
	err := s.db.WithContext(ctx).Omit("widgets").Where("workspace_id = ? AND (scope <> 'personal' OR owner_id = ?)", workspaceID, userID).Order("id").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	dashboards := make([]biz.ReportingDashboard, len(rows))
	for i, row := range rows {
		dashboards[i] = row.entity()
	}
	return dashboards, nil
}

func (s *Store) ReportingDashboard(ctx context.Context, workspaceID, id string) (biz.ReportingDashboard, error) {
	var row reportingDashboard
	err := s.db.WithContext(ctx).Where("workspace_id = ? AND id = ?", workspaceID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.ReportingDashboard{}, biz.NotFound
	}
	return row.entity(), err
}

func (s *Store) LockDashboardWorkspace(ctx context.Context, workspaceID string) error {
	_, err := lockWorkspace(s.db.WithContext(ctx), workspaceID)
	return err
}

func (s *Store) WriteDashboard(ctx context.Context, d biz.ReportingDashboard) error {
	row := reportingDashboard{ID: d.ID, WorkspaceID: d.WorkspaceID, OwnerID: d.OwnerID, Name: d.Name, Scope: d.Scope, ProjectID: nullable(d.ProjectID), Revision: d.Revision, Widgets: d.Widgets}
	db := s.db.WithContext(ctx)
	if d.Revision == 1 {
		return db.Create(&row).Error
	}
	if err := db.Where("workspace_id = ? AND id = ?", d.WorkspaceID, d.ID).Select("name", "scope", "project_id", "widgets", "revision").Updates(&row).Error; err != nil {
		return err
	}
	// Widgets live in the layout JSON, so a foreign key alone cannot remove
	// schedules for a deleted widget. Preserve them on moves and resizes.
	unused := db.Where("workspace_id = ? AND dashboard_id = ?", d.WorkspaceID, d.ID)
	if len(d.Widgets) > 0 {
		kept := make([]string, len(d.Widgets))
		for i, widget := range d.Widgets {
			kept[i] = widget.ID
		}
		unused = unused.Where("widget_id NOT IN ?", kept)
	}
	return unused.Delete(&reportSchedule{}).Error
}

func (s *Store) DeleteDashboard(ctx context.Context, workspaceID, id string) error {
	return s.db.WithContext(ctx).Where("workspace_id = ? AND id = ?", workspaceID, id).Delete(&reportingDashboard{}).Error
}
