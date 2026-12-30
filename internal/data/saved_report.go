package data

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type savedReport struct {
	ID, WorkspaceID, OwnerID, Name, Presentation string
	Definition                                   biz.AnalyticsQuery `gorm:"serializer:json"`
}

func (v savedReport) entity() biz.SavedReport {
	return biz.SavedReport{ID: v.ID, WorkspaceID: v.WorkspaceID, OwnerID: v.OwnerID, Name: v.Name, Presentation: v.Presentation, Query: v.Definition}
}

func (s *Store) WithReportTransaction(ctx context.Context, ownerID string, fn func(biz.ReportWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockUser(tx, ownerID); err != nil {
			return err
		}
		return fn(&Store{db: tx})
	})
}

const personalReport = "workspace_id = ? AND owner_id = ? AND id = ?"

func (s *Store) SavedReport(ctx context.Context, workspaceID, ownerID, id string) (biz.SavedReport, error) {
	var row savedReport
	err := s.db.WithContext(ctx).Where(personalReport, workspaceID, ownerID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.SavedReport{}, biz.NotFound
	}
	return row.entity(), err
}

func (s *Store) SavedReports(ctx context.Context, workspaceID, ownerID string) ([]biz.SavedReport, error) {
	var rows []savedReport
	err := s.db.WithContext(ctx).Omit("definition").Where("workspace_id = ? AND owner_id = ?", workspaceID, ownerID).Order("id").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	reports := make([]biz.SavedReport, len(rows))
	for i, row := range rows {
		reports[i] = row.entity()
	}
	return reports, nil
}

func (s *Store) InsertReport(ctx context.Context, report biz.SavedReport) error {
	return s.db.WithContext(ctx).Create(&savedReport{ID: report.ID, WorkspaceID: report.WorkspaceID, OwnerID: report.OwnerID, Name: report.Name, Presentation: report.Presentation, Definition: report.Query}).Error
}

func (s *Store) DeleteReport(ctx context.Context, workspaceID, ownerID, id string) error {
	deleted := s.db.WithContext(ctx).Where(personalReport, workspaceID, ownerID, id).Delete(&savedReport{})
	if deleted.Error == nil && deleted.RowsAffected == 0 {
		return biz.NotFound
	}
	return deleted.Error
}
