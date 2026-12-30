package data

import (
	"context"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type reportSchedule struct {
	ID, WorkspaceID, UserID, Format, Frequency, TimeOfDay, TimeZone string
	ReportID, DashboardID, WidgetID, Weekday                        *string
	NextAt                                                          *time.Time
}

const ownedSchedules = "workspace_id = ? AND user_id = ?"

func (s *Store) ReportSchedules(ctx context.Context, scope biz.ExportScope) ([]biz.ReportSchedule, error) {
	return readReportSchedules(s.db.WithContext(ctx).Where(ownedSchedules, scope.WorkspaceID, scope.UserID).Order("id DESC"))
}

func (s *Store) DueReportSchedules(ctx context.Context, limit int) ([]biz.ReportSchedule, error) {
	return readReportSchedules(s.db.WithContext(ctx).Where("next_at <= now()").Order("next_at, id").Limit(limit))
}

func readReportSchedules(db *gorm.DB) ([]biz.ReportSchedule, error) {
	var rows []reportSchedule
	if err := db.Find(&rows).Error; err != nil {
		return nil, err
	}
	schedules := make([]biz.ReportSchedule, len(rows))
	for i, r := range rows {
		schedules[i] = biz.ReportSchedule{
			ExportScope:  biz.ExportScope{WorkspaceID: r.WorkspaceID, UserID: r.UserID, Kind: biz.ReportFiles},
			ReportSource: biz.ReportSource{ReportID: valueOf(r.ReportID), DashboardID: valueOf(r.DashboardID), WidgetID: valueOf(r.WidgetID)},
			ID:           r.ID, Format: r.Format, Frequency: r.Frequency, Weekday: valueOf(r.Weekday), TimeOfDay: r.TimeOfDay, TimeZone: r.TimeZone, NextAt: r.NextAt,
		}
	}
	return schedules, nil
}

func (w fileExportWriter) InsertReportSchedule(ctx context.Context, s biz.ReportSchedule) error {
	return w.db.WithContext(ctx).Create(&reportSchedule{
		ID: s.ID, WorkspaceID: s.WorkspaceID, UserID: s.UserID, Format: s.Format,
		ReportID: nullable(s.ReportID), DashboardID: nullable(s.DashboardID), WidgetID: nullable(s.WidgetID),
		Frequency: s.Frequency, Weekday: nullable(s.Weekday), TimeOfDay: s.TimeOfDay, TimeZone: s.TimeZone, NextAt: s.NextAt,
	}).Error
}

func (w fileExportWriter) SetNextReport(ctx context.Context, s biz.ReportSchedule) error {
	updated := w.db.WithContext(ctx).Model(&reportSchedule{}).Where(ownedSchedules+" AND id = ?", s.WorkspaceID, s.UserID, s.ID).Update("next_at", s.NextAt)
	if updated.Error == nil && updated.RowsAffected == 0 {
		return biz.NotFound
	}
	return updated.Error
}

func (w fileExportWriter) DeleteReportSchedule(ctx context.Context, scope biz.ExportScope, id string) error {
	deleted := w.db.WithContext(ctx).Where(ownedSchedules+" AND id = ?", scope.WorkspaceID, scope.UserID, id).Delete(&reportSchedule{})
	if deleted.Error == nil && deleted.RowsAffected == 0 {
		return biz.NotFound
	}
	return deleted.Error
}
