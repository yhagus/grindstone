package data

import (
	"context"
	"maps"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

func (w workspaceWriter) BranchItems(ctx context.Context, workspaceID string, ids []string) ([]biz.BranchItem, error) {
	rows, err := findPlacedWorkItems(w.tx.WithContext(ctx), "work_items.workspace_id = ? AND work_items.id = ANY(?::uuid[]) AND work_items.deletion_id IS NULL", workspaceID, anyOf(ids))
	if err != nil {
		return nil, err
	}
	items := make([]biz.BranchItem, len(rows))
	for i, row := range rows {
		items[i] = biz.BranchItem{Resource: row.resource(), ArchivedAt: row.ArchivedAt}
	}
	return items, nil
}

func (w workspaceWriter) SetArchived(ctx context.Context, workspaceID string, ids []string, archived bool, actorID string, at time.Time) ([]biz.RecordedActivity, error) {
	kind, change := biz.ItemUnarchived, "archived_at = NULL"
	if archived {
		kind, change = biz.ItemArchived, "archived_at = CAST(@at AS timestamptz)"
	}
	return markWorkItems(w.tx.WithContext(ctx), kind, change, "id = ANY(CAST(@ids AS uuid[]))", map[string]any{"ids": anyOf(ids)}, workspaceID, actorID, at)
}

// markWorkItems makes the change, written as SQL, to the work items for which the condition
// holds. Each gets a later updated_at and an entry of the kind, which has no changes, in the
// same statement.
func markWorkItems(tx *gorm.DB, kind biz.ActivityKind, change, condition string, args map[string]any, workspaceID, actorID string, at time.Time) ([]biz.RecordedActivity, error) {
	maps.Copy(args, map[string]any{"workspace": workspaceID, "kind": kind, "actor": nullable(actorID), "at": at})
	var recorded []biz.RecordedActivity
	err := tx.Raw(`WITH marked AS (
			UPDATE work_items SET `+change+`, updated_at = GREATEST(CAST(@at AS timestamptz), updated_at + interval '1 microsecond')
			WHERE workspace_id = @workspace AND `+condition+`
			RETURNING id
		)
		INSERT INTO work_item_activities(id, workspace_id, item_id, kind, actor_id, at, fields, changes)
		SELECT gen_random_uuid(), CAST(@workspace AS uuid), id, @kind, CAST(@actor AS uuid), CAST(@at AS timestamptz), '{}', '[]' FROM marked
		RETURNING id, item_id`, args).Scan(&recorded).Error
	return recorded, err
}
