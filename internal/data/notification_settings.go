package data

import (
	"context"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type notificationSettings struct {
	WorkspaceID           string `gorm:"primaryKey"`
	UserID                string `gorm:"primaryKey"`
	QuietFrom, QuietUntil *int
	DigestHour            int
	DeviceTimeZone        string
	DeviceLanguage        biz.Language
}

type notificationChoice struct {
	WorkspaceID, UserID string
	ProjectID           *string
	Event               biz.NotificationEvent
	Inbox               bool
	Email, Push         biz.DeliveryPace
}

func (c notificationChoice) delivery() biz.EventDelivery {
	return biz.EventDelivery{Inbox: c.Inbox, Email: c.Email, Push: c.Push}
}

// locatedSettings are the stored settings of somebody with their preferences.
type locatedSettings struct {
	Stored   notificationSettings `gorm:"embedded"`
	TimeZone string
	Language biz.Language
}

func (row locatedSettings) entity() biz.NotificationSettings {
	s := biz.DefaultNotificationSettings()
	s.DigestHour = row.Stored.DigestHour
	s.Preferred = biz.Locale{TimeZone: row.TimeZone, Language: row.Language}
	s.Device = biz.Locale{TimeZone: row.Stored.DeviceTimeZone, Language: row.Stored.DeviceLanguage}
	if from, until := row.Stored.QuietFrom, row.Stored.QuietUntil; from != nil && until != nil {
		s.Quiet = &biz.QuietHours{From: *from, Until: *until}
	}
	return s
}

// settingsColumns selects locatedSettings from the tables settings and preferences, either of
// which can lack a row.
const settingsColumns = `settings.quiet_from, settings.quiet_until, COALESCE(settings.digest_hour, @hour) AS digest_hour,
	COALESCE(settings.device_time_zone, '') AS device_time_zone, COALESCE(settings.device_language, '') AS device_language,
	COALESCE(preferences.time_zone, '') AS time_zone, COALESCE(preferences.language, '') AS language`

// NotificationSettings implements biz.NotificationReader and others.
func (s *Store) NotificationSettings(ctx context.Context, workspaceID string, userIDs []string) (map[string]biz.NotificationSettings, error) {
	db := s.db.WithContext(ctx)
	args := map[string]any{"workspace": workspaceID, "users": anyOf(userIDs), "hour": biz.DefaultNotificationSettings().DigestHour}
	var rows []locatedSettings
	err := db.Raw(`SELECT users.id AS user_id, `+settingsColumns+` FROM users
		LEFT JOIN notification_settings AS settings ON settings.workspace_id = @workspace AND settings.user_id = users.id
		LEFT JOIN user_preferences AS preferences ON preferences.user_id = users.id
		WHERE users.id = ANY(@users ::uuid[])`, args).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	found := make(map[string]biz.NotificationSettings, len(rows))
	for _, row := range rows {
		found[row.Stored.UserID] = row.entity()
	}
	var choices []notificationChoice
	if err := db.Where("workspace_id = ? AND user_id = ANY(?::uuid[])", workspaceID, anyOf(userIDs)).Find(&choices).Error; err != nil {
		return nil, err
	}
	for _, c := range choices {
		settings, known := found[c.UserID]
		switch {
		case !known:
		case c.ProjectID == nil:
			settings.Events[c.Event] = c.delivery()
		case settings.Projects[*c.ProjectID] == nil:
			settings.Projects[*c.ProjectID] = biz.EventChoices{c.Event: c.delivery()}
		default:
			settings.Projects[*c.ProjectID][c.Event] = c.delivery()
		}
	}
	return found, nil
}

// WithNotificationSettingsSnapshot implements biz.NotificationSettingsRepo.
func (s *Store) WithNotificationSettingsSnapshot(ctx context.Context, fn func(biz.NotificationSettingsSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// ChangeNotificationSettings implements biz.NotificationSettingsRepo.
func (s *Store) ChangeNotificationSettings(ctx context.Context, workspaceID, userID string, change func(*biz.NotificationSettings)) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Notifications wait too, so each arrives under the former settings or under the new ones.
		members, err := lockInboxes(tx, workspaceID, userID)
		if err != nil {
			return err
		}
		if len(members) == 0 {
			return biz.NotFound
		}
		all, err := (&Store{db: tx}).NotificationSettings(ctx, workspaceID, []string{userID})
		if err != nil {
			return err
		}
		settings := all[userID]
		change(&settings)
		row := notificationSettings{WorkspaceID: workspaceID, UserID: userID, DigestHour: settings.DigestHour,
			DeviceTimeZone: settings.Device.TimeZone, DeviceLanguage: settings.Device.Language}
		if q := settings.Quiet; q != nil {
			row.QuietFrom, row.QuietUntil = &q.From, &q.Until
		}
		if err := tx.Save(&row).Error; err != nil {
			return err
		}
		if err := tx.Where("workspace_id = ? AND user_id = ?", workspaceID, userID).Delete(&notificationChoice{}).Error; err != nil {
			return err
		}
		var choices []notificationChoice
		add := func(projectID *string, events biz.EventChoices) {
			for event, d := range events {
				choices = append(choices, notificationChoice{WorkspaceID: workspaceID, UserID: userID, ProjectID: projectID, Event: event, Inbox: d.Inbox, Email: d.Email, Push: d.Push})
			}
		}
		add(nil, settings.Events)
		for projectID, events := range settings.Projects {
			add(&projectID, events)
		}
		if len(choices) == 0 {
			return nil
		}
		// A statement has a limit of parameters.
		return tx.CreateInBatches(&choices, 1000).Error
	})
	if goneMeanwhile(err) {
		return biz.NotFound
	}
	return err
}
