package data

import (
	"context"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// follow makes the members among the users follow the work item, except those who stopped. The
// rows of the memberships stay locked, so none of them ends meanwhile.
func follow(tx *gorm.DB, workspaceID, itemID string, userIDs ...string) error {
	if len(userIDs) == 0 {
		return nil
	}
	var following []string
	err := tx.Raw(`INSERT INTO work_item_subscriptions(workspace_id, item_id, user_id, is_following)
		SELECT workspace_id, ?, user_id, true FROM workspace_memberships
		WHERE workspace_id = ? AND user_id = ANY(?::uuid[]) ORDER BY user_id FOR KEY SHARE
		ON CONFLICT DO NOTHING RETURNING user_id`, itemID, workspaceID, anyOf(userIDs)).Scan(&following).Error
	recordOf(tx).noteSubscriptions(itemID, following...)
	return err
}

// IsFollowing implements biz.WorkItemSnapshot.
func (s *Store) IsFollowing(ctx context.Context, itemID, userID string) (bool, error) {
	var following bool
	err := s.db.WithContext(ctx).Raw("SELECT EXISTS (SELECT FROM work_item_subscriptions WHERE item_id = ? AND user_id = ? AND is_following)", itemID, userID).Scan(&following).Error
	return following, err
}

func (w workspaceWriter) IsFollowing(ctx context.Context, itemID, userID string) (bool, error) {
	return (&Store{db: w.tx}).IsFollowing(ctx, itemID, userID)
}

func (w workspaceWriter) SetFollowing(ctx context.Context, i biz.WorkItem, userID string, following bool) error {
	tx := w.tx.WithContext(ctx)
	var changed []string
	err := tx.Raw(`INSERT INTO work_item_subscriptions(workspace_id, item_id, user_id, is_following) VALUES (?, ?, ?, ?)
		ON CONFLICT (item_id, user_id) DO UPDATE SET is_following = excluded.is_following
			WHERE work_item_subscriptions.is_following <> excluded.is_following
		RETURNING user_id`, i.WorkspaceID, i.ID, userID, following).Scan(&changed).Error
	recordOf(tx).noteSubscriptions(i.ID, changed...)
	return err
}
