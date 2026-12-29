package data

import (
	"context"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// ApproachingDueDates implements biz.NotificationScheduleRepo.
func (s *Store) ApproachingDueDates(ctx context.Context, from, to string, after *biz.ApproachingDueDate, limit int) ([]biz.ApproachingDueDate, error) {
	if after == nil {
		after = &biz.ApproachingDueDate{}
	}
	var found []biz.ApproachingDueDate
	err := s.db.WithContext(ctx).Raw(`SELECT item.workspace_id, item.id AS item_id, assignee.user_id, to_char(item.due_date, 'YYYY-MM-DD') AS due_date,
			COALESCE(NULLIF(preferences.time_zone, ''), NULLIF(settings.device_time_zone, ''), projects.time_zone) AS time_zone, event.key AS event_key
		FROM work_items AS item
		CROSS JOIN LATERAL (SELECT 'due:' || item.id || ':' || to_char(item.due_date, 'YYYY-MM-DD') AS key) AS event
		JOIN projects ON projects.id = item.project_id AND projects.archived_at IS NULL
		JOIN workflow_statuses ON workflow_statuses.id = item.status_id
		JOIN status_categories ON status_categories.id = workflow_statuses.category_id AND NOT status_categories.is_completed AND NOT status_categories.is_cancelled
		JOIN work_item_assignees AS assignee ON assignee.item_id = item.id
		JOIN user_identities AS identity ON identity.user_id = assignee.user_id AND identity.identity_type = @staff AND identity.enabled
		LEFT JOIN user_preferences AS preferences ON preferences.user_id = assignee.user_id
		LEFT JOIN notification_settings AS settings ON settings.workspace_id = item.workspace_id AND settings.user_id = assignee.user_id
		LEFT JOIN notification_choices AS everywhere ON everywhere.workspace_id = item.workspace_id AND everywhere.user_id = assignee.user_id
			AND everywhere.project_id IS NULL AND everywhere.event = @event
		LEFT JOIN notification_choices AS here ON here.workspace_id = item.workspace_id AND here.user_id = assignee.user_id
			AND here.project_id = item.project_id AND here.event = @event
		WHERE item.due_date BETWEEN @from ::date AND @to ::date AND item.archived_at IS NULL AND item.deletion_id IS NULL
			AND COALESCE(here.inbox, everywhere.inbox, true)
			AND (@item = '' OR (item.id, assignee.user_id) > (NULLIF(@item, '')::uuid, NULLIF(@user, '')::uuid))
			AND NOT EXISTS (SELECT FROM notifications WHERE user_id = assignee.user_id AND event_key = event.key)
		ORDER BY item.id, assignee.user_id LIMIT @limit`, map[string]any{"staff": biz.StaffIdentity, "event": biz.DueDateEvents, "from": from, "to": to,
		"item": after.ItemID, "user": after.UserID, "limit": limit}).Scan(&found).Error
	return found, err
}

// waitingDigest is a biz.WaitingDigest with the settings as the database has them.
type waitingDigest struct {
	Settings locatedSettings `gorm:"embedded"`
	Oldest   time.Time
	LastDay  string
	Since    time.Time
}

// WaitingDigests implements biz.NotificationScheduleRepo.
func (s *Store) WaitingDigests(ctx context.Context, after *biz.WaitingDigest, limit int) ([]biz.WaitingDigest, error) {
	if after == nil {
		after = &biz.WaitingDigest{}
	}
	var rows []waitingDigest
	err := s.db.WithContext(ctx).Raw(`SELECT settings.workspace_id, settings.user_id, waiting.oldest, `+settingsColumns+`,
			COALESCE(to_char(settings.digested_on, 'YYYY-MM-DD'), '') AS last_day, COALESCE(settings.digested_until, to_timestamp(0)) AS since
		FROM notification_settings AS settings
		LEFT JOIN user_preferences AS preferences ON preferences.user_id = settings.user_id
		CROSS JOIN LATERAL (
			SELECT min(created_at) AS oldest FROM notifications
			WHERE workspace_id = settings.workspace_id AND user_id = settings.user_id AND email = 'daily' AND read_at IS NULL AND archived_at IS NULL
				AND created_at > COALESCE(settings.digested_until, to_timestamp(0))
		) AS waiting
		WHERE waiting.oldest IS NOT NULL
			AND (@workspace = '' OR (settings.workspace_id, settings.user_id) > (NULLIF(@workspace, '')::uuid, NULLIF(@user, '')::uuid))
		ORDER BY settings.workspace_id, settings.user_id LIMIT @limit`, map[string]any{"hour": biz.DefaultNotificationSettings().DigestHour,
		"workspace": after.WorkspaceID, "user": after.UserID, "limit": limit}).Scan(&rows).Error
	found := make([]biz.WaitingDigest, len(rows))
	for i, row := range rows {
		found[i] = biz.WaitingDigest{WorkspaceID: row.Settings.Stored.WorkspaceID, UserID: row.Settings.Stored.UserID, Settings: row.Settings.entity(), Oldest: row.Oldest, LastDay: row.LastDay, Since: row.Since}
	}
	return found, err
}

// RecordDigest implements biz.NotificationScheduleRepo.
func (s *Store) RecordDigest(ctx context.Context, workspaceID, userID, day string, until time.Time, event biz.OutboxRecord) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Of two workers the second waits here and then finds the day taken.
		taken := tx.Exec(`UPDATE notification_settings SET digested_on = ?::date, digested_until = ?
			WHERE workspace_id = ? AND user_id = ? AND (digested_on IS NULL OR digested_on < ?::date)`, day, until, workspaceID, userID, day)
		if taken.Error != nil || taken.RowsAffected == 0 {
			return taken.Error
		}
		return outboxWriter{tx}.InsertOutboxEvents(ctx, []biz.OutboxRecord{event})
	})
}
