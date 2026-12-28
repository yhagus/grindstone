package data

import (
	"context"

	"grindstone/internal/biz"
)

// SubItems implements biz.WorkItemSnapshot.
func (s *Store) SubItems(ctx context.Context, workspaceID, itemID string) ([]biz.SubItem, error) {
	var rows []struct {
		ID, Title, StatusID string
		Category            statusCategory `gorm:"embedded;embeddedPrefix:category_"`
	}
	// IDs are UUIDv7, so they sort in the order of creation.
	err := s.db.WithContext(ctx).Table("work_items").
		Select(`work_items.id, work_items.title, work_items.status_id, status_categories.is_started AS category_is_started,
			status_categories.is_completed AS category_is_completed, status_categories.is_cancelled AS category_is_cancelled`).
		Joins("JOIN workflow_statuses ON workflow_statuses.id = work_items.status_id").
		Joins("JOIN status_categories ON status_categories.id = workflow_statuses.category_id").
		Where("work_items.workspace_id = ? AND work_items.parent_id = ? AND work_items.deletion_id IS NULL", workspaceID, itemID).
		Order("work_items.id").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	children := make([]biz.SubItem, len(rows))
	for i, row := range rows {
		children[i] = biz.SubItem{ID: row.ID, Title: row.Title, StatusID: row.StatusID, Effect: row.Category.entity().Effect()}
	}
	return children, nil
}

// Ancestors implements biz.WorkItemSnapshot.
func (s *Store) Ancestors(ctx context.Context, workspaceID, itemID string) ([]string, error) {
	var ids []string
	err := s.db.WithContext(ctx).Raw(`WITH RECURSIVE above AS (
			SELECT parent_id FROM work_items WHERE workspace_id = @workspace AND id = @item
			UNION
			SELECT work_items.parent_id FROM work_items JOIN above ON work_items.id = above.parent_id
			WHERE work_items.workspace_id = @workspace
		)
		SELECT parent_id FROM above WHERE parent_id IS NOT NULL`, map[string]any{"workspace": workspaceID, "item": itemID}).Scan(&ids).Error
	return ids, err
}

// Descendants implements biz.WorkItemSnapshot.
func (s *Store) Descendants(ctx context.Context, workspaceID string, ids []string) ([]string, error) {
	var below []string
	err := s.db.WithContext(ctx).Raw(`WITH RECURSIVE below AS (
			SELECT id, project_id FROM work_items WHERE workspace_id = @workspace AND parent_id = ANY(CAST(@ids AS uuid[])) AND deletion_id IS NULL
			UNION
			SELECT child.id, child.project_id FROM work_items AS child JOIN below ON child.parent_id = below.id AND child.project_id = below.project_id
			WHERE child.workspace_id = @workspace AND child.deletion_id IS NULL
		)
		SELECT id FROM below`, map[string]any{"workspace": workspaceID, "ids": anyOf(ids)}).Scan(&below).Error
	return below, err
}

func (w workspaceWriter) Descendants(ctx context.Context, workspaceID string, ids []string) ([]string, error) {
	return (&Store{db: w.tx}).Descendants(ctx, workspaceID, ids)
}

func (w workspaceWriter) SubItems(ctx context.Context, workspaceID, itemID string) ([]biz.SubItem, error) {
	return (&Store{db: w.tx}).SubItems(ctx, workspaceID, itemID)
}

func (w workspaceWriter) Ancestors(ctx context.Context, workspaceID, itemID string) ([]string, error) {
	return (&Store{db: w.tx}).Ancestors(ctx, workspaceID, itemID)
}

func (w workspaceWriter) SetParent(ctx context.Context, workspaceID, itemID, parentID string) error {
	recordOf(w.tx).noteItems(itemID)
	return w.tx.WithContext(ctx).Model(&workItem{}).Where("workspace_id = ? AND id = ?", workspaceID, itemID).UpdateColumn("parent_id", nullable(parentID)).Error
}
