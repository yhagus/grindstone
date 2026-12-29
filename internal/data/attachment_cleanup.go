package data

import (
	"context"
	"errors"
	"maps"
	"slices"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

// unusedFiles keeps the files whose bytes nobody needs: pending ones that expired by
// expiredBefore, and complete ones that nothing in attachmentTables has.
func unusedFiles(db *gorm.DB, expiredBefore time.Time) *gorm.DB {
	ownerless := ""
	for _, kind := range slices.Sorted(maps.Keys(attachmentTables)) {
		table := attachmentTables[kind]
		ownerless += ` AND NOT EXISTS (SELECT 1 FROM ` + table.name + ` AS attachment
			WHERE attachment.workspace_id = stored_files.workspace_id AND attachment.file_id = stored_files.id)`
	}
	return db.Model(&storedFile{}).Where(`(stored_files.completed_at IS NULL AND stored_files.expires_at <= ?
		OR stored_files.completed_at IS NOT NULL`+ownerless+`)`, expiredBefore)
}

// UnusedFiles implements biz.UnusedFileReader.
func (s *Store) UnusedFiles(ctx context.Context, expiredBefore time.Time, after string, limit int) ([]string, error) {
	query := unusedFiles(s.db.WithContext(ctx), expiredBefore)
	if after != "" {
		query = query.Where("stored_files.id > ?", after)
	}
	var ids []string
	err := query.Order("stored_files.id").Limit(limit).Pluck("stored_files.id", &ids).Error
	return ids, err
}

// ReclaimFile implements biz.FileCleanupRepo.
func (s *Store) ReclaimFile(ctx context.Context, id string, expiredBefore time.Time, remove func(biz.StoredFile) error) (bool, error) {
	reclaimed := false
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// A new owner locks the file too. Only a statement after the lock sees one that came
		// just before.
		var locked storedFile
		err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).Select("id").Where("id = ?", id).Take(&locked).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		var file storedFile
		err = unusedFiles(tx, expiredBefore).Where("stored_files.id = ?", id).Take(&file).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := remove(file.entity()); err != nil {
			return err
		}
		reclaimed = true
		return tx.Where("id = ?", id).Delete(&storedFile{}).Error
	})
	return reclaimed && err == nil, err
}

// PendingFiles implements biz.FileCleanupRepo.
func (s *Store) PendingFiles(ctx context.Context, ids []string) ([]string, error) {
	var pending []string
	err := s.db.WithContext(ctx).Model(&storedFile{}).Where("id = ANY(?::uuid[]) AND completed_at IS NULL", anyOf(ids)).Pluck("id", &pending).Error
	return pending, err
}

// NamedObjects implements biz.FileCleanupRepo.
func (s *Store) NamedObjects(ctx context.Context, keys []string) ([]string, error) {
	var named []string
	err := s.db.WithContext(ctx).Model(&storedFile{}).Where("object_key IN ?", keys).Pluck("object_key", &named).Error
	return named, err
}
