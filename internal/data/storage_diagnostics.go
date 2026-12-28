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
		return occupying(tx.Model(&storedFile{}), "stored_files", at).
			Joins("JOIN workspaces ON workspaces.id = stored_files.workspace_id").
			Select("workspaces.id, workspaces.name, SUM(stored_files.size_bytes)::bigint AS used_bytes").
			Group("workspaces.id").Order("used_bytes DESC, workspaces.id").Limit(largest).Scan(&usage.Largest).Error
	})
	return usage, err
}
