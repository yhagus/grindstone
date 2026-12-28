package data

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type workItemDisplay struct {
	WorkspaceID       string `gorm:"primaryKey"`
	UserID            string `gorm:"primaryKey"`
	Presentation      biz.Presentation
	PropertyOrder     []string `gorm:"serializer:json"`
	CollapsedSections []string `gorm:"serializer:json"`
}

// WorkItemDisplay implements biz.WorkItemDisplayRepo.
func (s *Store) WorkItemDisplay(ctx context.Context, workspaceID, userID string) (biz.WorkItemDisplay, error) {
	var rows []workItemDisplay
	err := s.db.WithContext(ctx).Where("workspace_id = ? AND user_id = ?", workspaceID, userID).Find(&rows).Error
	if err != nil || len(rows) == 0 {
		return biz.DefaultWorkItemDisplay(), err
	}
	return biz.WorkItemDisplay{Presentation: rows[0].Presentation, PropertyOrder: rows[0].PropertyOrder, CollapsedSections: rows[0].CollapsedSections}, nil
}

// WithWorkItemDisplayTransaction runs fn in a transaction covering the display of a member.
func (s *Store) WithWorkItemDisplayTransaction(ctx context.Context, fn func(biz.WorkItemDisplayWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

func (w workspaceWriter) SaveWorkItemDisplay(ctx context.Context, workspaceID, userID string, d biz.WorkItemDisplay) error {
	row := workItemDisplay{WorkspaceID: workspaceID, UserID: userID, Presentation: d.Presentation, PropertyOrder: d.PropertyOrder, CollapsedSections: d.CollapsedSections}
	return w.tx.WithContext(ctx).Clauses(clause.OnConflict{UpdateAll: true}).Create(&row).Error
}
