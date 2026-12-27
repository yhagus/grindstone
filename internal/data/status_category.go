package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type statusCategory struct {
	ID, WorkspaceID, Name, Color        string
	Position                            int
	IsStarted, IsCompleted, IsCancelled bool
	CreatedAt, UpdatedAt                time.Time
}

func (row statusCategory) entity() biz.StatusCategory {
	return biz.StatusCategory{ID: row.ID, WorkspaceID: row.WorkspaceID, Name: row.Name, Color: row.Color,
		IsStarted: row.IsStarted, IsCompleted: row.IsCompleted, IsCancelled: row.IsCancelled, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}

// categoryWriteError translates a duplicate name into the failure a client can act on.
func categoryWriteError(err error) error {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return biz.StatusCategoryNameTaken
	}
	return err
}

// StatusCategories implements biz.StatusCategoryRepo.
func (s *Store) StatusCategories(ctx context.Context, workspaceID string) ([]biz.StatusCategory, error) {
	var rows []statusCategory
	if err := s.db.WithContext(ctx).Where("workspace_id = ?", workspaceID).Order("position, id").Find(&rows).Error; err != nil {
		return nil, err
	}
	categories := make([]biz.StatusCategory, len(rows))
	for i, row := range rows {
		categories[i] = row.entity()
	}
	return categories, nil
}

// WithStatusCategoryTransaction runs fn in a transaction covering the categories
// of a workspace.
func (s *Store) WithStatusCategoryTransaction(ctx context.Context, fn func(biz.StatusCategoryWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

func (w workspaceWriter) StatusCategories(ctx context.Context, workspaceID string) ([]biz.StatusCategory, error) {
	return (&Store{w.tx}).StatusCategories(ctx, workspaceID)
}

func (w workspaceWriter) StatusCategory(ctx context.Context, workspaceID, id string) (biz.StatusCategory, error) {
	var row statusCategory
	err := w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", workspaceID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.StatusCategory{}, biz.NotFound
	}
	return row.entity(), err
}

func (w workspaceWriter) InsertStatusCategory(ctx context.Context, c biz.StatusCategory) error {
	tx := w.tx.WithContext(ctx)
	var position int
	err := tx.Model(&statusCategory{}).Where("workspace_id = ?", c.WorkspaceID).Select("COALESCE(MAX(position) + 1, 0)").Scan(&position).Error
	if err != nil {
		return err
	}
	return categoryWriteError(tx.Create(&statusCategory{ID: c.ID, WorkspaceID: c.WorkspaceID, Name: c.Name, Color: c.Color, Position: position,
		IsStarted: c.IsStarted, IsCompleted: c.IsCompleted, IsCancelled: c.IsCancelled}).Error)
}

func (w workspaceWriter) UpdateStatusCategory(ctx context.Context, c biz.StatusCategory) error {
	changes := map[string]any{"name": c.Name, "color": c.Color, "is_started": c.IsStarted, "is_completed": c.IsCompleted,
		"is_cancelled": c.IsCancelled, "updated_at": nextUpdate()}
	return categoryWriteError(w.tx.WithContext(ctx).Model(&statusCategory{}).Where("workspace_id = ? AND id = ?", c.WorkspaceID, c.ID).Updates(changes).Error)
}

func (w workspaceWriter) ArrangeStatusCategories(ctx context.Context, workspaceID string, ids []string) error {
	return w.tx.WithContext(ctx).Exec(`UPDATE status_categories SET position = place.number - 1
		FROM unnest(?::uuid[]) WITH ORDINALITY AS place (id, number)
		WHERE status_categories.workspace_id = ? AND status_categories.id = place.id`, anyOf(ids), workspaceID).Error
}

func (w workspaceWriter) DeleteStatusCategory(ctx context.Context, workspaceID, id string) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", workspaceID, id).Delete(&statusCategory{}).Error
}

func (w workspaceWriter) MarkCategoriesSeeded(ctx context.Context, workspaceID string) error {
	return w.tx.WithContext(ctx).Table("workspaces").Where("id = ?", workspaceID).Update("categories_seeded_at", time.Now().UTC()).Error
}
