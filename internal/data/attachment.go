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

// attachmentTable holds the attachments of one kind of owner.
type attachmentTable struct{ name, owner string }

// attachmentTables holds every table that says what has a file. unusedFiles keeps the files in them, so
// a new kind of owner needs an entry here before it gets its first file, and one in tableEffects.
var attachmentTables = map[biz.AttachmentOwnerKind]attachmentTable{
	biz.ItemAttachment:     {"work_item_attachments", "item_id"},
	biz.PageAttachment:     {"page_attachments", "page_id"},
	biz.IntakeAttachment:   {"intake_request_attachments", "request_id"},
	biz.TemplateAttachment: {"page_template_attachments", "template_id"},
}

// currentAttachment is an attachment with its file and the name of its creator.
type currentAttachment struct {
	ID, Name               string
	CreatedBy, CreatorName *string
	File                   storedFile `gorm:"embedded;embeddedPrefix:stored_"`
}

func (row currentAttachment) entity(owner biz.AttachmentOwner) biz.Attachment {
	return biz.Attachment{ID: row.ID, Owner: owner, Name: row.Name, File: row.File.entity(),
		CreatedBy: biz.NamedReference{ID: valueOf(row.CreatedBy), Name: valueOf(row.CreatorName)}}
}

// attachmentsOf selects the attachments of the owner as "attachment" with their files as "file".
func attachmentsOf(db *gorm.DB, workspaceID string, owner biz.AttachmentOwner) *gorm.DB {
	table := attachmentTables[owner.Kind]
	return db.Table(table.name+" AS attachment").
		Select(`attachment.id, attachment.name, attachment.created_by, users.name AS creator_name, file.id AS stored_id, file.workspace_id AS stored_workspace_id, file.size_bytes AS stored_size_bytes,
			file.content_type AS stored_content_type, file.created_at AS stored_created_at, file.expires_at AS stored_expires_at,
			file.completed_at AS stored_completed_at, file.object_key AS stored_object_key`).
		Joins("JOIN stored_files AS file ON file.id = attachment.file_id").
		Joins("LEFT JOIN users ON users.id = attachment.created_by").
		Where("attachment.workspace_id = ? AND attachment."+table.owner+" = ?", workspaceID, owner.ID)
}

// occupying keeps the files that take room at the moment at. table names stored_files.
func occupying(db *gorm.DB, table string, at time.Time) *gorm.DB {
	return db.Where("("+table+".completed_at IS NOT NULL OR "+table+".expires_at > ?)", at)
}

// WithAttachmentSnapshot implements biz.AttachmentRepo.
func (s *Store) WithAttachmentSnapshot(ctx context.Context, fn func(biz.AttachmentSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithAttachmentTransaction runs fn in a transaction covering the files of a workspace.
func (s *Store) WithAttachmentTransaction(ctx context.Context, fn func(biz.AttachmentWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// Attachments implements biz.AttachmentSnapshot.
func (s *Store) Attachments(ctx context.Context, workspaceID string, owner biz.AttachmentOwner) ([]biz.Attachment, error) {
	var rows []currentAttachment
	err := attachmentsOf(s.db.WithContext(ctx), workspaceID, owner).Where("file.completed_at IS NOT NULL").
		Order("file.completed_at DESC, attachment.id DESC").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	attachments := make([]biz.Attachment, len(rows))
	for i, row := range rows {
		attachments[i] = row.entity(owner)
	}
	return attachments, nil
}

// Attachment implements biz.AttachmentSnapshot.
func (s *Store) Attachment(ctx context.Context, workspaceID string, owner biz.AttachmentOwner, id string) (biz.Attachment, error) {
	var row currentAttachment
	err := attachmentsOf(s.db.WithContext(ctx), workspaceID, owner).Where("attachment.id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.Attachment{}, biz.NotFound
	}
	return row.entity(owner), err
}

// UsedStorage implements biz.AttachmentSnapshot.
func (s *Store) UsedStorage(ctx context.Context, workspaceID string, at time.Time) (int64, error) {
	var used int64
	err := occupying(s.db.WithContext(ctx).Model(&storedFile{}), "stored_files", at).Where("workspace_id = ?", workspaceID).
		Select("COALESCE(SUM(size_bytes), 0)::bigint").Scan(&used).Error
	return used, err
}

// AnonymousStorage implements biz.AttachmentSnapshot.
func (s *Store) AnonymousStorage(ctx context.Context, workspaceID, formID string, at time.Time) (used, waiting int64, err error) {
	var row struct{ Used, Waiting int64 }
	err = occupying(s.db.WithContext(ctx).Table("intake_requests AS request"), "file", at).
		Joins("JOIN intake_request_attachments AS attachment ON attachment.request_id = request.id").
		Joins("JOIN stored_files AS file ON file.id = attachment.file_id").
		Where("request.workspace_id = ? AND request.is_anonymous", workspaceID).
		Select("COALESCE(SUM(file.size_bytes), 0)::bigint AS used, COALESCE(SUM(file.size_bytes) FILTER (WHERE request.form_id = ? AND request.submitted_at IS NULL), 0)::bigint AS waiting", formID).
		Scan(&row).Error
	return row.Used, row.Waiting, err
}

func (w workspaceWriter) AnonymousStorage(ctx context.Context, workspaceID, formID string, at time.Time) (used, waiting int64, err error) {
	return (&Store{db: w.tx}).AnonymousStorage(ctx, workspaceID, formID, at)
}

func (w workspaceWriter) Attachments(ctx context.Context, workspaceID string, owner biz.AttachmentOwner) ([]biz.Attachment, error) {
	return (&Store{db: w.tx}).Attachments(ctx, workspaceID, owner)
}

func (w workspaceWriter) Attachment(ctx context.Context, workspaceID string, owner biz.AttachmentOwner, id string) (biz.Attachment, error) {
	return (&Store{db: w.tx}).Attachment(ctx, workspaceID, owner, id)
}

func (w workspaceWriter) UsedStorage(ctx context.Context, workspaceID string, at time.Time) (int64, error) {
	return (&Store{db: w.tx}).UsedStorage(ctx, workspaceID, at)
}

func (w workspaceWriter) CountAttachments(ctx context.Context, workspaceID string, owner biz.AttachmentOwner, at time.Time) (map[string]int, error) {
	var rows []struct {
		CreatedBy *string
		Files     int
	}
	err := occupying(attachmentsOf(w.tx.WithContext(ctx), workspaceID, owner), "file", at).
		Select("attachment.created_by, count(*) AS files").Group("attachment.created_by").Scan(&rows).Error
	added := make(map[string]int, len(rows))
	for _, row := range rows {
		added[valueOf(row.CreatedBy)] = row.Files
	}
	return added, err
}

func (w workspaceWriter) InsertAttachment(ctx context.Context, a biz.Attachment) error {
	tx, f := w.tx.WithContext(ctx), a.File
	file := storedFile{ID: f.ID, WorkspaceID: f.WorkspaceID, SizeBytes: f.Content.Size, ContentType: f.Content.Type, CreatedAt: f.CreatedAt, ExpiresAt: f.ExpiresAt,
		CompletedAt: f.CompletedAt, ObjectKey: nullable(f.ObjectKey)}
	if err := tx.Create(&file).Error; err != nil {
		return err
	}
	return attachFile(tx, a, f.CreatedAt)
}

// attachFile gives the stored file of a to its owner.
func attachFile(tx *gorm.DB, a biz.Attachment, at time.Time) error {
	table := attachmentTables[a.Owner.Kind]
	return tx.Table(table.name).Create(map[string]any{"id": a.ID, "workspace_id": a.File.WorkspaceID, table.owner: a.Owner.ID, "file_id": a.File.ID,
		"name": a.Name, "created_by": nullable(a.CreatedBy.ID), "created_at": at}).Error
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
	// The file appears in the work items and pages that have it. An intake request has it before
	// anybody but its author sees the request.
	having := func(kind biz.AttachmentOwnerKind) (ids []string, err error) {
		table := attachmentTables[kind]
		err = tx.Table(table.name).Where("workspace_id = ? AND file_id = ?", f.WorkspaceID, f.ID).Pluck(table.owner, &ids).Error
		return ids, err
	}
	items, err := having(biz.ItemAttachment)
	if err != nil {
		return err
	}
	pages, err := having(biz.PageAttachment)
	if err != nil {
		return err
	}
	recordOf(tx).noteItems(items...)
	recordOf(tx).notePages(pages...)
	return nil
}

func (w workspaceWriter) ExpireFile(ctx context.Context, workspaceID, id string, at time.Time, failed bool) error {
	return w.tx.WithContext(ctx).Model(&storedFile{}).Where("workspace_id = ? AND id = ? AND completed_at IS NULL AND expires_at > ?", workspaceID, id, at).
		Updates(map[string]any{"expires_at": at, "transfer_failed": failed}).Error
}

// ShareFiles implements the sharing of files between pages and templates. The foreign key keeps the
// cleanup from taking a file meanwhile.
func (w workspaceWriter) ShareFiles(ctx context.Context, attachments []biz.Attachment) error {
	now := time.Now().UTC()
	for _, a := range attachments {
		if err := attachFile(w.tx.WithContext(ctx), a, now); err != nil {
			return err
		}
	}
	return nil
}

// KeepAttachments implements biz.PageTemplateWriter.
func (w workspaceWriter) KeepAttachments(ctx context.Context, workspaceID string, owner biz.AttachmentOwner, ids []string) error {
	table := attachmentTables[owner.Kind]
	return w.tx.WithContext(ctx).Exec("DELETE FROM "+table.name+" WHERE workspace_id = ? AND "+table.owner+" = ? AND id <> ALL(?::uuid[])", workspaceID, owner.ID, anyOf(ids)).Error
}
