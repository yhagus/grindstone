package data

import (
	"context"
	"slices"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// timesheetExport is a row of timesheet_exports without its people. Dates are texts, as biz has
// them.
type timesheetExport struct {
	ID, WorkspaceID, UserID string
	Format                  biz.TimesheetFormat
	Language                biz.Language
	FromDate, ToDate        string
	TimeZone, FirstWeekday  string
	ProjectID, PersonID     *string
	State                   biz.TimesheetExportState
	Failure                 *string
	ObjectKey               *string
	SizeBytes               *int64
	CreatedAt               time.Time
	GeneratedAt             *time.Time
	ExpiresAt               time.Time
}

func (row timesheetExport) entity() biz.TimesheetExport {
	e := biz.TimesheetExport{ID: row.ID, WorkspaceID: row.WorkspaceID, UserID: row.UserID, Format: row.Format, Language: row.Language,
		TimesheetPeriod: biz.TimesheetPeriod{From: row.FromDate, To: row.ToDate, TimeZone: row.TimeZone, FirstWeekday: row.FirstWeekday,
			ProjectID: valueOf(row.ProjectID), PersonID: valueOf(row.PersonID)},
		State: row.State, Failure: biz.ExportFailure(valueOf(row.Failure)), ObjectKey: valueOf(row.ObjectKey),
		CreatedAt: row.CreatedAt, GeneratedAt: row.GeneratedAt, ExpiresAt: row.ExpiresAt}
	if row.SizeBytes != nil {
		e.Size = *row.SizeBytes
	}
	return e
}

// timesheetExportItem is a work item in a file, with what the file tells of it.
type timesheetExportItem struct {
	ExportID, ItemID, ProjectID string
	ShowsOthers, ShowsEstimate  bool
}

// findTimesheetExports returns the exports for which the condition holds, the newest first.
func findTimesheetExports(db *gorm.DB, condition string, args ...any) ([]biz.TimesheetExport, error) {
	var rows []timesheetExport
	err := db.Table("timesheet_exports").Where(condition, args...).
		Select(`id, workspace_id, user_id, format, language, to_char(from_date, 'YYYY-MM-DD') AS from_date, to_char(to_date, 'YYYY-MM-DD') AS to_date, time_zone, first_weekday,
			project_id, person_id, state, failure, object_key, size_bytes, created_at, generated_at, expires_at`).
		Order("id DESC").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	exports := make([]biz.TimesheetExport, len(rows))
	for i, row := range rows {
		exports[i] = row.entity()
	}
	return exports, nil
}

// TimesheetExports implements biz.TimesheetSnapshot.
func (s *Store) TimesheetExports(ctx context.Context, workspaceID, userID string, at time.Time) ([]biz.TimesheetExport, error) {
	return findTimesheetExports(s.db.WithContext(ctx), "workspace_id = ? AND user_id = ? AND expires_at > ?", workspaceID, userID, at)
}

// TimesheetExport implements biz.TimesheetSnapshot.
func (s *Store) TimesheetExport(ctx context.Context, id string) (biz.TimesheetExport, error) {
	found, err := findTimesheetExports(s.db.WithContext(ctx), "id = ?", id)
	if err == nil && len(found) == 0 {
		err = biz.NotFound
	}
	if err != nil {
		return biz.TimesheetExport{}, err
	}
	return found[0], nil
}

// ShowsOnlyVisible implements biz.TimesheetSnapshot.
func (s *Store) ShowsOnlyVisible(ctx context.Context, actor biz.Actor, e biz.TimesheetExport) (bool, error) {
	db := s.db.WithContext(ctx)
	var hidden int64
	err := db.Table("timesheet_export_items AS shown").Where("shown.export_id = ?", e.ID).
		Joins("LEFT JOIN (?) AS timed ON timed.id = shown.item_id", VisibleRecords(db, actor, e.WorkspaceID, timedItemAccess)).
		Joins("LEFT JOIN (?) AS estimated ON estimated.id = shown.item_id", VisibleRecords(db, actor, e.WorkspaceID, estimatedItemAccess)).
		Joins("LEFT JOIN work_items ON work_items.id = timed.id").
		Where(`work_items.project_id IS DISTINCT FROM shown.project_id OR shown.shows_others AND timed.views_others IS NULL
			OR shown.shows_estimate AND estimated.estimate IS NULL`).Count(&hidden).Error
	if err != nil || hidden > 0 {
		return false, err
	}
	var gone int64
	err = db.Raw(`SELECT count(*) FROM timesheet_exports CROSS JOIN unnest(people) AS person (id)
		WHERE timesheet_exports.id = ? AND NOT EXISTS (SELECT FROM users WHERE users.id = person.id)`, e.ID).Scan(&gone).Error
	return gone == 0, err
}

// WithTimesheetExportTransaction implements biz.TimesheetRepo.
func (s *Store) WithTimesheetExportTransaction(ctx context.Context, fn func(biz.TimesheetExportWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

func (w workspaceWriter) TimesheetExports(ctx context.Context, workspaceID, userID string, at time.Time) ([]biz.TimesheetExport, error) {
	return (&Store{db: w.tx}).TimesheetExports(ctx, workspaceID, userID, at)
}

func (w workspaceWriter) TimesheetExport(ctx context.Context, id string) (biz.TimesheetExport, error) {
	return (&Store{db: w.tx}).TimesheetExport(ctx, id)
}

func (w workspaceWriter) ShowsOnlyVisible(ctx context.Context, actor biz.Actor, e biz.TimesheetExport) (bool, error) {
	return (&Store{db: w.tx}).ShowsOnlyVisible(ctx, actor, e)
}

func (w workspaceWriter) InsertTimesheetExport(ctx context.Context, e biz.TimesheetExport) error {
	return w.tx.WithContext(ctx).Create(&timesheetExport{ID: e.ID, WorkspaceID: e.WorkspaceID, UserID: e.UserID, Format: e.Format, Language: e.Language,
		FromDate: e.From, ToDate: e.To, TimeZone: e.TimeZone, FirstWeekday: e.FirstWeekday, ProjectID: nullable(e.ProjectID), PersonID: nullable(e.PersonID),
		State: e.State, CreatedAt: e.CreatedAt, ExpiresAt: e.ExpiresAt}).Error
}

func (w workspaceWriter) KeepTimesheetExports(ctx context.Context, workspaceID, userID string, keep int) error {
	return w.tx.WithContext(ctx).Exec(`DELETE FROM timesheet_exports WHERE id IN (
		SELECT id FROM timesheet_exports WHERE workspace_id = ? AND user_id = ? ORDER BY id DESC OFFSET ?)`, workspaceID, userID, keep).Error
}

// CompleteTimesheetExport implements biz.TimesheetExportRepo.
func (s *Store) CompleteTimesheetExport(ctx context.Context, e biz.TimesheetExport, sheet biz.Timesheet) (completed bool, err error) {
	var people []string
	for _, row := range sheet.People {
		if row.Person.ID != "" {
			people = append(people, row.Person.ID)
		}
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		stored := tx.Exec(`UPDATE timesheet_exports SET state = ?, object_key = ?, size_bytes = ?, generated_at = ?, people = ?::uuid[] WHERE id = ? AND state = ?`,
			biz.ExportReady, e.ObjectKey, e.Size, e.GeneratedAt, anyOf(people), e.ID, biz.ExportPending)
		if stored.Error != nil || stored.RowsAffected == 0 {
			return stored.Error
		}
		completed = true
		items := make([]timesheetExportItem, len(sheet.Items))
		for i, item := range sheet.Items {
			items[i] = timesheetExportItem{ExportID: e.ID, ItemID: item.ID, ProjectID: item.Project.ID, ShowsOthers: item.Others, ShowsEstimate: item.Estimate != nil}
		}
		// A statement has a limit of parameters.
		for part := range slices.Chunk(items, 1000) {
			if err := tx.Create(&part).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return completed && err == nil, err
}

// FailTimesheetExport implements biz.TimesheetExportRepo.
func (s *Store) FailTimesheetExport(ctx context.Context, id string, reason biz.ExportFailure) (bool, error) {
	failed := s.db.WithContext(ctx).Exec("UPDATE timesheet_exports SET state = ?, failure = ? WHERE id = ? AND state = ?", biz.ExportFailed, reason, id, biz.ExportPending)
	return failed.RowsAffected == 1, failed.Error
}

// ExpiredTimesheetExports implements biz.FileCleanupRepo.
func (s *Store) ExpiredTimesheetExports(ctx context.Context, limit int) ([]biz.TimesheetExport, error) {
	return findTimesheetExports(s.db.WithContext(ctx).Limit(limit), "expires_at <= clock_timestamp()")
}

// DeleteTimesheetExport implements biz.FileCleanupRepo.
func (s *Store) DeleteTimesheetExport(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Where("id = ?", id).Delete(&timesheetExport{}).Error
}

// NamedExports implements biz.FileCleanupRepo.
func (s *Store) NamedExports(ctx context.Context, keys []string) ([]string, error) {
	var named []string
	err := s.db.WithContext(ctx).Table("timesheet_exports").Where("object_key IN ?", keys).Pluck("object_key", &named).Error
	return named, err
}
