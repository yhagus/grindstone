package data

import (
	"context"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type reminder struct {
	ID, WorkspaceID, UserID string
	Note                    string
	LocalTime               time.Time
	TimeZone                string
	DueAt                   time.Time
	Source                  *string
	ItemID, PageID          *string
	CommentID               *string
	CreatedAt               time.Time
	DeliveredAt             *time.Time
}

func newReminder(r biz.Reminder) (reminder, error) {
	local, err := time.Parse(biz.LocalTimeLayout, r.LocalTime)
	return reminder{ID: r.ID, WorkspaceID: r.WorkspaceID, UserID: r.UserID, Note: r.Note, LocalTime: local, TimeZone: r.TimeZone, DueAt: r.DueAt,
		Source: nullable(string(r.SourceKind)), ItemID: nullable(r.ItemID), PageID: nullable(r.PageID), CommentID: nullable(r.CommentID), CreatedAt: r.CreatedAt}, err
}

func (row reminder) entity() biz.Reminder {
	return biz.Reminder{ID: row.ID, WorkspaceID: row.WorkspaceID, UserID: row.UserID, Note: row.Note, LocalTime: row.LocalTime.Format(biz.LocalTimeLayout), TimeZone: row.TimeZone,
		DueAt: row.DueAt, SourceKind: biz.ReminderSourceKind(valueOf(row.Source)), Subject: biz.Subject{ItemID: valueOf(row.ItemID), PageID: valueOf(row.PageID)}, CommentID: valueOf(row.CommentID),
		CreatedAt: row.CreatedAt, DeliveredAt: row.DeliveredAt}
}

func findReminders(query *gorm.DB) ([]biz.Reminder, error) {
	var rows []reminder
	if err := query.Find(&rows).Error; err != nil {
		return nil, err
	}
	found := make([]biz.Reminder, len(rows))
	for i, row := range rows {
		found[i] = row.entity()
	}
	return found, nil
}

// remindersAfter orders pending reminders by their moment, those after the position unless it is
// nil.
func remindersAfter(query *gorm.DB, after *biz.ReminderPosition, limit int) *gorm.DB {
	if after != nil {
		query = query.Where("(due_at, id) > (?::timestamptz, ?::uuid)", after.At, after.ID)
	}
	return query.Where("delivered_at IS NULL").Order("due_at, id").Limit(limit)
}

// Reminders implements biz.InboxSnapshot.
func (s *Store) Reminders(ctx context.Context, workspaceID, userID string, ids []string) ([]biz.Reminder, error) {
	return findReminders(s.db.WithContext(ctx).Where("workspace_id = ? AND user_id = ? AND id = ANY(?::uuid[])", workspaceID, userID, anyOf(ids)))
}

// PendingReminders implements biz.InboxSnapshot.
func (s *Store) PendingReminders(ctx context.Context, workspaceID, userID string, after *biz.ReminderPosition, limit int) ([]biz.Reminder, error) {
	return findReminders(remindersAfter(s.db.WithContext(ctx).Where("workspace_id = ? AND user_id = ?", workspaceID, userID), after, limit))
}

// ReminderComments implements biz.InboxSnapshot.
func (s *Store) ReminderComments(ctx context.Context, workspaceID string, ids []string) ([]biz.ReminderComment, error) {
	var found []biz.ReminderComment
	err := s.db.WithContext(ctx).Table("work_item_comments").Select("id, COALESCE(root_id, id) AS thread_id, body").
		Where("workspace_id = ? AND id = ANY(?::uuid[]) AND deleted_at IS NULL", workspaceID, anyOf(ids)).Scan(&found).Error
	return found, err
}

// DueReminders implements biz.DueReminderRepo.
func (s *Store) DueReminders(ctx context.Context, after *biz.ReminderPosition, limit int) ([]biz.Reminder, error) {
	return findReminders(remindersAfter(s.db.WithContext(ctx).Where(`due_at <= clock_timestamp()
		AND EXISTS (SELECT FROM user_identities WHERE user_identities.user_id = reminders.user_id AND identity_type = ? AND enabled)`, biz.StaffIdentity), after, limit))
}

// WithReminderTransaction implements biz.ReminderRepo and biz.DueReminderRepo.
func (s *Store) WithReminderTransaction(ctx context.Context, fn func(biz.ReminderWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

func (w workspaceWriter) Notifications() biz.NotificationRepo { return &Store{db: w.tx} }

func (w workspaceWriter) Reminder(ctx context.Context, workspaceID, userID, id string) (biz.Reminder, error) {
	found, err := (&Store{db: w.tx}).Reminders(ctx, workspaceID, userID, []string{id})
	if err == nil && len(found) == 0 {
		err = biz.NotFound
	}
	if err != nil {
		return biz.Reminder{}, err
	}
	return found[0], nil
}

// ownReminder selects r and tells the connections of its owner, and nobody else, to read again.
func (w workspaceWriter) ownReminder(ctx context.Context, r biz.Reminder) *gorm.DB {
	tx := w.tx.WithContext(ctx)
	recordOf(tx).noteInboxes(r.UserID)
	return tx.Model(&reminder{}).Where("workspace_id = ? AND user_id = ? AND id = ?", r.WorkspaceID, r.UserID, r.ID)
}

func (w workspaceWriter) InsertReminder(ctx context.Context, r biz.Reminder) error {
	row, err := newReminder(r)
	if err != nil {
		return err
	}
	tx := w.tx.WithContext(ctx)
	recordOf(tx).noteInboxes(r.UserID)
	return tx.Create(&row).Error
}

func (w workspaceWriter) UpdateReminder(ctx context.Context, r biz.Reminder) error {
	row, err := newReminder(r)
	if err != nil {
		return err
	}
	return w.ownReminder(ctx, r).UpdateColumns(map[string]any{"note": row.Note, "local_time": row.LocalTime, "time_zone": row.TimeZone, "due_at": row.DueAt,
		"source": row.Source, "item_id": row.ItemID, "page_id": row.PageID, "comment_id": row.CommentID}).Error
}

func (w workspaceWriter) DeleteReminder(ctx context.Context, r biz.Reminder) error {
	return w.ownReminder(ctx, r).Delete(&reminder{}).Error
}

func (w workspaceWriter) IsDue(ctx context.Context, r biz.Reminder) (bool, error) {
	var due bool
	err := w.tx.WithContext(ctx).Raw("SELECT due_at <= clock_timestamp() FROM reminders WHERE id = ?", r.ID).Scan(&due).Error
	return due, err
}

func (w workspaceWriter) MarkDelivered(ctx context.Context, r biz.Reminder) error {
	return w.ownReminder(ctx, r).UpdateColumns(map[string]any{"delivered_at": gorm.Expr("clock_timestamp()")}).Error
}
