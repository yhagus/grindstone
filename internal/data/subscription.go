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
	return tx.Exec(`INSERT INTO work_item_subscriptions(workspace_id, item_id, user_id, is_following)
		SELECT workspace_id, ?, user_id, true FROM workspace_memberships
		WHERE workspace_id = ? AND user_id = ANY(?::uuid[]) ORDER BY user_id FOR KEY SHARE
		ON CONFLICT DO NOTHING`, itemID, workspaceID, anyOf(userIDs)).Error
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
	return w.tx.WithContext(ctx).Exec(`INSERT INTO work_item_subscriptions(workspace_id, item_id, user_id, is_following) VALUES (?, ?, ?, ?)
		ON CONFLICT (item_id, user_id) DO UPDATE SET is_following = excluded.is_following`, i.WorkspaceID, i.ID, userID, following).Error
}
