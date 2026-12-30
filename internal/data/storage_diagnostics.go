package data

import (
	"context"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// fileTotal adds up the files that query selects from stored_files.
func fileTotal(query *gorm.DB) (biz.FileTotal, error) {
	var total biz.FileTotal
	err := query.Select("COUNT(*) AS files, COALESCE(SUM(stored_files.size_bytes), 0)::bigint AS bytes").Scan(&total).Error
	return total, err
}

// StorageUsage implements biz.StorageUsageReader. It reads one snapshot, so the numbers belong
// together.
func (s *Store) StorageUsage(ctx context.Context, at, expiredBefore time.Time, largest int) (biz.StorageUsage, error) {
	var usage biz.StorageUsage
	err := s.WithAccessSnapshot(ctx, func(tx *gorm.DB, _ *Store) error {
		var err error
		if usage.Complete, err = fileTotal(tx.Model(&storedFile{}).Where("completed_at IS NOT NULL")); err != nil {
			return err
		}
		if usage.Pending, err = fileTotal(tx.Model(&storedFile{}).Where("completed_at IS NULL AND expires_at > ?", at)); err != nil {
			return err
		}
		if usage.Reclaimable, err = fileTotal(unusedFiles(tx, expiredBefore)); err != nil {
			return err
		}
		if usage.Failed, err = fileTotal(tx.Model(&storedFile{}).Where("transfer_failed")); err != nil {
			return err
		}
		if usage.Abandoned, err = fileTotal(tx.Model(&storedFile{}).Where("completed_at IS NULL AND NOT transfer_failed AND expires_at <= ?", at)); err != nil {
			return err
		}
		if err = tx.Raw(`SELECT (SELECT count(*) FROM file_exports WHERE expires_at <= ?) +
			(SELECT count(*) FROM timesheet_exports WHERE expires_at <= ?)`, at, at).Scan(&usage.ExpiredExports).Error; err != nil {
			return err
		}
		if err = projectUsage(tx, at, &usage.Projects); err != nil {
			return err
		}
		return occupying(tx.Model(&storedFile{}), "stored_files", at).
			Joins("JOIN workspaces ON workspaces.id = stored_files.workspace_id").
			Select("workspaces.id, workspaces.name, SUM(stored_files.size_bytes)::bigint AS used_bytes").
			Group("workspaces.id").Order("used_bytes DESC, workspaces.id").Limit(largest).Scan(&usage.Largest).Error
	})
	return usage, err
}

// UNION counts shared files once per project. The workspace quota also covers
// workspace templates and files awaiting reclamation, which have no project.
func projectUsage(tx *gorm.DB, at time.Time, projects *[]biz.ProjectUsage) error {
	return tx.Raw(`
		WITH owners AS (
			SELECT a.file_id, w.project_id FROM work_item_attachments a JOIN work_items w ON w.id = a.item_id
			UNION SELECT a.file_id, p.project_id FROM page_attachments a JOIN pages p ON p.id = a.page_id
			UNION SELECT a.file_id, t.project_id FROM page_template_attachments a JOIN page_templates t ON t.id = a.template_id
			UNION SELECT a.file_id, r.project_id FROM intake_request_attachments a JOIN intake_requests r ON r.id = a.request_id
		)
		SELECT w.id AS workspace_id, w.name AS workspace_name, p.identifier, SUM(f.size_bytes)::bigint AS used_bytes
		FROM owners o JOIN stored_files f ON f.id = o.file_id
		JOIN workspaces w ON w.id = f.workspace_id
		JOIN project_identifiers p ON p.project_id = o.project_id AND p.is_current AND p.workspace_id = w.id
		WHERE f.completed_at IS NOT NULL OR f.expires_at > ?
		GROUP BY w.id, p.identifier ORDER BY used_bytes DESC, w.id, p.identifier`, at).Scan(projects).Error
}
