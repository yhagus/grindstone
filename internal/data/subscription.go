package data

import (
	"context"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// subscriptions returns the table with those who follow the subject, and its column for that.
func subscriptions(on biz.Subject) (table, column string) {
	if on.PageID != "" {
		return "page_subscriptions", "page_id"
	}
	return "work_item_subscriptions", "item_id"
}

// follow makes the members among the users follow the subject, except those who stopped. The
// rows of the memberships stay locked, so none of them ends meanwhile.
func follow(tx *gorm.DB, workspaceID string, on biz.Subject, userIDs ...string) error {
	if len(userIDs) == 0 {
		return nil
	}
	var following []string
	table, column := subscriptions(on)
	err := tx.Raw(`INSERT INTO `+table+`(workspace_id, `+column+`, user_id, is_following)
		SELECT workspace_id, ?, user_id, true FROM workspace_memberships
		WHERE workspace_id = ? AND user_id = ANY(?::uuid[]) ORDER BY user_id FOR KEY SHARE
		ON CONFLICT DO NOTHING RETURNING user_id`, on.SubjectID(), workspaceID, anyOf(userIDs)).Scan(&following).Error
	recordOf(tx).noteSubscriptions(on, following...)
	return err
}

// IsFollowing implements biz.WorkItemSnapshot.
func (s *Store) IsFollowing(ctx context.Context, on biz.Subject, userID string) (bool, error) {
	var following bool
	table, column := subscriptions(on)
	err := s.db.WithContext(ctx).Raw("SELECT EXISTS (SELECT FROM "+table+" WHERE "+column+" = ? AND user_id = ? AND is_following)", on.SubjectID(), userID).Scan(&following).Error
	return following, err
}

func (w workspaceWriter) IsFollowing(ctx context.Context, on biz.Subject, userID string) (bool, error) {
	return (&Store{db: w.tx}).IsFollowing(ctx, on, userID)
}

func (w workspaceWriter) SetFollowing(ctx context.Context, workspaceID string, on biz.Subject, userID string, following bool) error {
	tx := w.tx.WithContext(ctx)
	var changed []string
	table, column := subscriptions(on)
	err := tx.Raw(`INSERT INTO `+table+` AS present(workspace_id, `+column+`, user_id, is_following) VALUES (?, ?, ?, ?)
		ON CONFLICT (`+column+`, user_id) DO UPDATE SET is_following = excluded.is_following
			WHERE present.is_following <> excluded.is_following
		RETURNING user_id`, workspaceID, on.SubjectID(), userID, following).Scan(&changed).Error
	recordOf(tx).noteSubscriptions(on, changed...)
	return err
}
