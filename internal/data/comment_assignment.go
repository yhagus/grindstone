package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type commentAssignment struct {
	CommentID      string `gorm:"primaryKey"`
	WorkspaceID    string
	ItemID, PageID *string
	AssigneeID     string
	AssignedBy     *string
	AssignedAt     time.Time
	CompletedAt    *time.Time
}

type commentConversion struct {
	CommentID, ConversionKey string
	WorkspaceID              string
	ItemID, PageID           *string
	ConvertedItemID          *string
	CreatedAt                time.Time
}

// ConvertedItems implements biz.WorkItemSnapshot.
func (s *Store) ConvertedItems(ctx context.Context, commentIDs []string) ([]biz.ConvertedItem, error) {
	var found []biz.ConvertedItem
	err := s.db.WithContext(ctx).Table("comment_conversions").Select("comment_id, converted_item_id AS item_id").
		Where("comment_id = ANY(?::uuid[]) AND converted_item_id IS NOT NULL", anyOf(commentIDs)).Order("created_at, converted_item_id").Scan(&found).Error
	return found, err
}

// CommentSource implements biz.WorkItemSnapshot.
func (s *Store) CommentSource(ctx context.Context, workspaceID, id string) (*biz.SourceComment, error) {
	var row struct {
		ID, ThreadID   string
		ItemID, PageID *string
	}
	err := s.db.WithContext(ctx).Table("comment_conversions AS conversion").Select("comment.id, COALESCE(comment.root_id, comment.id) AS thread_id, comment.item_id, comment.page_id").
		Joins("JOIN work_item_comments AS comment ON comment.id = conversion.comment_id").
		Where("conversion.workspace_id = ? AND conversion.converted_item_id = ?", workspaceID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &biz.SourceComment{ID: row.ID, ThreadID: row.ThreadID, Item: biz.ItemReference{ID: valueOf(row.ItemID)}, Page: biz.NamedReference{ID: valueOf(row.PageID)}}, nil
}

func (w workspaceWriter) ConvertedItems(ctx context.Context, commentIDs []string) ([]biz.ConvertedItem, error) {
	return (&Store{db: w.tx}).ConvertedItems(ctx, commentIDs)
}

func (w workspaceWriter) CommentSource(ctx context.Context, workspaceID, id string) (*biz.SourceComment, error) {
	return (&Store{db: w.tx}).CommentSource(ctx, workspaceID, id)
}

func (w workspaceWriter) SaveCommentAssignment(ctx context.Context, c biz.Comment, a biz.CommentAssignment) error {
	tx := w.tx.WithContext(ctx)
	recordOf(tx).noteDiscussion(c.Subject)
	row := commentAssignment{CommentID: c.ID, WorkspaceID: c.WorkspaceID, ItemID: nullable(c.ItemID), PageID: nullable(c.PageID), AssigneeID: a.Assignee.ID, AssignedBy: nullable(a.AssignedBy.ID), AssignedAt: a.AssignedAt, CompletedAt: a.CompletedAt}
	if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "comment_id"}}, UpdateAll: true}).Create(&row).Error; err != nil {
		return err
	}
	return follow(tx, c.WorkspaceID, c.Subject, a.Assignee.ID)
}

func (w workspaceWriter) CompleteCommentAssignment(ctx context.Context, c biz.Comment, at *time.Time) error {
	tx := w.tx.WithContext(ctx)
	recordOf(tx).noteDiscussion(c.Subject)
	return tx.Model(&commentAssignment{}).Where("comment_id = ?", c.ID).UpdateColumn("completed_at", at).Error
}

func (w workspaceWriter) DeleteCommentAssignment(ctx context.Context, c biz.Comment) error {
	tx := w.tx.WithContext(ctx)
	recordOf(tx).noteDiscussion(c.Subject)
	return tx.Where("comment_id = ?", c.ID).Delete(&commentAssignment{}).Error
}

func (w workspaceWriter) Conversion(ctx context.Context, c biz.Comment, key string) (string, error) {
	var row commentConversion
	err := w.tx.WithContext(ctx).Where("comment_id = ? AND conversion_key = ?", c.ID, key).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", biz.NotFound
	}
	return valueOf(row.ConvertedItemID), err
}

func (w workspaceWriter) InsertConversion(ctx context.Context, c biz.Comment, key, itemID string) error {
	tx := w.tx.WithContext(ctx)
	recordOf(tx).noteDiscussion(c.Subject)
	return tx.Create(&commentConversion{CommentID: c.ID, ConversionKey: key, WorkspaceID: c.WorkspaceID, ItemID: nullable(c.ItemID), PageID: nullable(c.PageID), ConvertedItemID: &itemID, CreatedAt: time.Now().UTC()}).Error
}
