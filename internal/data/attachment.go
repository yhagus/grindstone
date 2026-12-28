package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type storedFile struct {
	ID, WorkspaceID      string
	SizeBytes            int64
	ContentType          string
	CreatedAt, ExpiresAt time.Time
	CompletedAt          *time.Time
	ObjectKey            *string
}

func (row storedFile) entity() biz.StoredFile {
	return biz.StoredFile{ID: row.ID, WorkspaceID: row.WorkspaceID, Content: biz.FileContent{Type: row.ContentType, Size: row.SizeBytes},
		CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt, CompletedAt: row.CompletedAt, ObjectKey: valueOf(row.ObjectKey)}
}

type workItemAttachment struct {
	ID, WorkspaceID, ItemID, FileID, Name string
	CreatedBy                             *string
	CreatedAt                             time.Time
}

// currentAttachment is an attachment with its file and the name of its creator.
type currentAttachment struct {
	Attachment  workItemAttachment `gorm:"embedded"`
	File        storedFile         `gorm:"embedded;embeddedPrefix:stored_"`
	CreatorName *string
}

func (row currentAttachment) entity() biz.Attachment {
	return biz.Attachment{ID: row.Attachment.ID, ItemID: row.Attachment.ItemID, Name: row.Attachment.Name, File: row.File.entity(),
		CreatedBy: biz.NamedReference{ID: valueOf(row.Attachment.CreatedBy), Name: valueOf(row.CreatorName)}}
}

// attachmentsOf selects the attachments of a work item as "attachment" with their files as "file".
func attachmentsOf(db *gorm.DB, workspaceID, itemID string) *gorm.DB {
	return db.Table("work_item_attachments AS attachment").
		Select(`attachment.id, attachment.workspace_id, attachment.item_id, attachment.name, attachment.created_by, attachment.created_at,
			attachment.file_id, users.name AS creator_name, file.id AS stored_id, file.workspace_id AS stored_workspace_id, file.size_bytes AS stored_size_bytes,
			file.content_type AS stored_content_type, file.created_at AS stored_created_at, file.expires_at AS stored_expires_at,
			file.completed_at AS stored_completed_at, file.object_key AS stored_object_key`).
		Joins("JOIN stored_files AS file ON file.id = attachment.file_id").
		Joins("LEFT JOIN users ON users.id = attachment.created_by").
		Where("attachment.workspace_id = ? AND attachment.item_id = ?", workspaceID, itemID)
}

// occupying keeps the files that take room at the moment at. table names stored_files.
func occupying(db *gorm.DB, table string, at time.Time) *gorm.DB {
	return db.Where("("+table+".completed_at IS NOT NULL OR "+table+".expires_at > ?)", at)
}

// Attachments implements biz.WorkItemSnapshot.
func (s *Store) Attachments(ctx context.Context, workspaceID, itemID string) ([]biz.Attachment, error) {
	var rows []currentAttachment
	err := attachmentsOf(s.db.WithContext(ctx), workspaceID, itemID).Where("file.completed_at IS NOT NULL").
		Order("file.completed_at DESC, attachment.id DESC").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	attachments := make([]biz.Attachment, len(rows))
	for i, row := range rows {
		attachments[i] = row.entity()
	}
	return attachments, nil
}

// Attachment implements biz.WorkItemSnapshot.
func (s *Store) Attachment(ctx context.Context, workspaceID, itemID, id string) (biz.Attachment, error) {
	var row currentAttachment
	err := attachmentsOf(s.db.WithContext(ctx), workspaceID, itemID).Where("attachment.id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.Attachment{}, biz.NotFound
	}
	return row.entity(), err
}

// UsedStorage implements biz.WorkItemSnapshot.
func (s *Store) UsedStorage(ctx context.Context, workspaceID string, at time.Time) (int64, error) {
	var used int64
	err := occupying(s.db.WithContext(ctx).Model(&storedFile{}), "stored_files", at).Where("workspace_id = ?", workspaceID).
		Select("COALESCE(SUM(size_bytes), 0)::bigint").Scan(&used).Error
	return used, err
}

func (w workspaceWriter) Attachments(ctx context.Context, workspaceID, itemID string) ([]biz.Attachment, error) {
	return (&Store{db: w.tx}).Attachments(ctx, workspaceID, itemID)
}

func (w workspaceWriter) Attachment(ctx context.Context, workspaceID, itemID, id string) (biz.Attachment, error) {
	return (&Store{db: w.tx}).Attachment(ctx, workspaceID, itemID, id)
}

func (w workspaceWriter) UsedStorage(ctx context.Context, workspaceID string, at time.Time) (int64, error) {
	return (&Store{db: w.tx}).UsedStorage(ctx, workspaceID, at)
}

func (w workspaceWriter) CountAttachments(ctx context.Context, workspaceID, itemID string, at time.Time) (int, error) {
	var count int64
	err := occupying(attachmentsOf(w.tx.WithContext(ctx), workspaceID, itemID), "file", at).Count(&count).Error
	return int(count), err
}

func (w workspaceWriter) InsertAttachment(ctx context.Context, a biz.Attachment) error {
	tx, f := w.tx.WithContext(ctx), a.File
	file := storedFile{ID: f.ID, WorkspaceID: f.WorkspaceID, SizeBytes: f.Content.Size, ContentType: f.Content.Type, CreatedAt: f.CreatedAt, ExpiresAt: f.ExpiresAt,
		CompletedAt: f.CompletedAt, ObjectKey: nullable(f.ObjectKey)}
	if err := tx.Create(&file).Error; err != nil {
		return err
	}
	return tx.Create(&workItemAttachment{ID: a.ID, WorkspaceID: f.WorkspaceID, ItemID: a.ItemID, FileID: f.ID, Name: a.Name,
		CreatedBy: nullable(a.CreatedBy.ID), CreatedAt: f.CreatedAt}).Error
}

func (w workspaceWriter) CompleteFile(ctx context.Context, f biz.StoredFile) error {
	tx := w.tx.WithContext(ctx)
	stored := tx.Model(&storedFile{}).Where("workspace_id = ? AND id = ? AND completed_at IS NULL", f.WorkspaceID, f.ID).
		Updates(map[string]any{"completed_at": f.CompletedAt, "object_key": f.ObjectKey})
	if stored.Error != nil {
		return stored.Error
	}
	if stored.RowsAffected == 0 {
		return biz.NotFound
	}
	// The file appears in the work items that have it.
	var items []string
	if err := tx.Model(&workItemAttachment{}).Where("workspace_id = ? AND file_id = ?", f.WorkspaceID, f.ID).Pluck("item_id", &items).Error; err != nil {
		return err
	}
	recordOf(tx).noteItems(items...)
	return nil
}

func (w workspaceWriter) ExpireFile(ctx context.Context, workspaceID, id string, at time.Time) error {
	return w.tx.WithContext(ctx).Model(&storedFile{}).Where("workspace_id = ? AND id = ? AND completed_at IS NULL AND expires_at > ?", workspaceID, id, at).
		Update("expires_at", at).Error
}
