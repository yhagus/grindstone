package data

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type fileExport struct {
	ID, Kind, UserID, Format, Definition string
	WorkspaceID, Failure, ObjectKey      *string
	SizeBytes                            *int64
	State                                biz.TimesheetExportState
	CreatedAt, ExpiresAt                 time.Time
	GeneratedAt                          *time.Time
}

func (row fileExport) entity() biz.FileExport {
	e := biz.FileExport{ExportScope: biz.ExportScope{Kind: row.Kind, UserID: row.UserID, WorkspaceID: valueOf(row.WorkspaceID)}, ID: row.ID, Format: row.Format, State: row.State, CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt, GeneratedAt: row.GeneratedAt, Failure: biz.ExportFailure(valueOf(row.Failure)), ObjectKey: valueOf(row.ObjectKey)}
	if row.SizeBytes != nil {
		e.Size = *row.SizeBytes
	}
	return e
}

type fileExportWriter struct {
	*Store
	outboxWriter
}

func (s *Store) WithFileExportTransaction(ctx context.Context, userID string, fn func(biz.FileExportWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockUser(tx, userID); err != nil {
			return err
		}
		return fn(fileExportWriter{&Store{db: tx}, outboxWriter{tx}})
	})
}

func (s *Store) WithFileExportSnapshot(ctx context.Context, fn func(biz.FileExportSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

const exportHistory = "user_id = ? AND kind = ? AND workspace_id IS NOT DISTINCT FROM ?"

func (s *Store) FileExports(ctx context.Context, scope biz.ExportScope, now time.Time) ([]biz.FileExport, error) {
	var rows []fileExport
	db := s.db.WithContext(ctx)
	if scope.Kind != biz.ReportFiles {
		db = db.Omit("definition")
	}
	err := db.Where(exportHistory, scope.UserID, scope.Kind, nullable(scope.WorkspaceID)).Where("expires_at > ?", now).Order("id DESC").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]biz.FileExport, len(rows))
	for i, row := range rows {
		out[i] = row.entity()
		if scope.Kind == biz.ReportFiles {
			if err := json.Unmarshal([]byte(row.Definition), &out[i].Definition); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

func (s *Store) FileExport(ctx context.Context, id string) (biz.FileExport, error) {
	var row fileExport
	err := s.db.WithContext(ctx).Where("id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.FileExport{}, biz.NotFound
	}
	if err != nil {
		return biz.FileExport{}, err
	}
	e := row.entity()
	err = json.Unmarshal([]byte(row.Definition), &e.Definition)
	return e, err
}

func (s *Store) ExportContents(ctx context.Context, e biz.FileExport) (biz.ExportManifest, error) {
	var row struct{ Manifest string }
	if err := s.db.WithContext(ctx).Table("file_export_contents").Where("export_id = ?", e.ID).Take(&row).Error; err != nil {
		return biz.ExportManifest{}, err
	}
	var contents biz.ExportManifest
	var target any = &contents.Items
	if e.Kind == biz.ReportFiles {
		target = &contents.ReportDigest
	}
	err := json.Unmarshal([]byte(row.Manifest), target)
	return contents, err
}

func (w fileExportWriter) InsertFileExport(ctx context.Context, e biz.FileExport, keep int) error {
	definition, err := json.Marshal(e.Definition)
	if err != nil {
		return err
	}
	db := w.db.WithContext(ctx)
	if err := db.Create(&fileExport{ID: e.ID, Kind: e.Kind, UserID: e.UserID, WorkspaceID: nullable(e.WorkspaceID), Format: e.Format, Definition: string(definition), State: e.State, CreatedAt: e.CreatedAt, ExpiresAt: e.ExpiresAt}).Error; err != nil {
		return err
	}
	return db.Exec("DELETE FROM file_exports WHERE id IN (SELECT id FROM file_exports WHERE "+exportHistory+" ORDER BY id DESC OFFSET ?)", e.UserID, e.Kind, nullable(e.WorkspaceID), keep).Error
}

func (s *Store) CompleteFileExport(ctx context.Context, e biz.FileExport, contents biz.ExportManifest) (bool, error) {
	// Existing work item manifests are JSON arrays. A report stores only the
	// fingerprint of its visible result, never a second copy of the data.
	var evidence any = contents.Items
	if e.Kind == biz.ReportFiles {
		evidence = contents.ReportDigest
	}
	manifest, err := json.Marshal(evidence)
	if err != nil {
		return false, err
	}
	var completed bool
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		stored := tx.Exec(`UPDATE file_exports SET state = 'ready', object_key = ?, size_bytes = ?, generated_at = ?
			WHERE id = ? AND state = 'pending' AND expires_at > clock_timestamp()`, e.ObjectKey, e.Size, e.GeneratedAt, e.ID)
		if stored.Error != nil || stored.RowsAffected == 0 {
			return stored.Error
		}
		completed = true
		return tx.Exec("INSERT INTO file_export_contents (export_id,manifest) VALUES (?,?)", e.ID, string(manifest)).Error
	})
	return completed && err == nil, err
}

// Only the worker that settled the pending request can pause its schedule.
// A lost permission must not fill the owner's history with daily failures.
func (s *Store) FailFileExport(ctx context.Context, e biz.FileExport, failure biz.ExportFailure) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		failed := tx.Exec("UPDATE file_exports SET state='failed',failure=? WHERE id=? AND state='pending'", failure, e.ID)
		if failed.Error != nil || failed.RowsAffected == 0 || failure != biz.ExportAccessLost || e.Definition.ScheduleID == "" {
			return failed.Error
		}
		return tx.Exec("UPDATE report_schedules SET next_at = NULL WHERE workspace_id = ? AND user_id = ? AND id = ?", e.WorkspaceID, e.UserID, e.Definition.ScheduleID).Error
	})
}

// ExpiredExports includes pending and failed exports that have no object.
func (s *Store) ExpiredExports(ctx context.Context, limit int) ([]biz.ExpiredExport, error) {
	var expired []biz.ExpiredExport
	err := s.db.WithContext(ctx).Raw(`
		SELECT id, coalesce(object_key, '') AS object_key, false AS timesheet FROM file_exports WHERE expires_at <= now()
		UNION ALL
		SELECT id, coalesce(object_key, '') AS object_key, true AS timesheet FROM timesheet_exports WHERE expires_at <= now()
		LIMIT ?`, limit).Scan(&expired).Error
	return expired, err
}

func (s *Store) DeleteExpiredExport(ctx context.Context, e biz.ExpiredExport) error {
	db := s.db.WithContext(ctx).Where("id = ?", e.ID)
	if e.Timesheet {
		return db.Delete(&timesheetExport{}).Error
	}
	return db.Delete(&fileExport{}).Error
}

// NamedExports protects committed files from the sweep of interrupted uploads.
func (s *Store) NamedExports(ctx context.Context, keys []string) ([]string, error) {
	var named []string
	err := s.db.WithContext(ctx).Raw(`SELECT object_key FROM file_exports WHERE object_key IN ?
		UNION ALL SELECT object_key FROM timesheet_exports WHERE object_key IN ?`, keys, keys).Scan(&named).Error
	return named, err
}
