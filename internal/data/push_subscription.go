package data

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type pushSubscription struct {
	SessionID string `gorm:"primaryKey"`
	Endpoint  string
	P256dh    []byte
	Auth      []byte
}

// SavePushSubscription implements biz.PushSubscriptionRepo.
func (s *Store) SavePushSubscription(ctx context.Context, sessionID string, subscription biz.PushSubscription) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// The lock keeps a sign-out waiting, which then ends the subscription as well.
		ids, err := lockSessions(tx, "id = ?", sessionID)
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			return biz.Unauthenticated
		}
		if err := tx.Where("endpoint = ? AND session_id <> ?", subscription.Endpoint, sessionID).Delete(&pushSubscription{}).Error; err != nil {
			return err
		}
		return tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "session_id"}}, UpdateAll: true}).
			Create(&pushSubscription{SessionID: sessionID, Endpoint: subscription.Endpoint, P256dh: subscription.PublicKey, Auth: subscription.Secret}).Error
	})
}

// DeletePushSubscription implements biz.PushSubscriptionRepo.
func (s *Store) DeletePushSubscription(ctx context.Context, sessionID string) error {
	return s.db.WithContext(ctx).Where("session_id = ?", sessionID).Delete(&pushSubscription{}).Error
}

// EndPushSubscription implements biz.DeliveryRepo.
func (s *Store) EndPushSubscription(ctx context.Context, sessionID, endpoint string) error {
	return s.db.WithContext(ctx).Where("session_id = ? AND endpoint = ?", sessionID, endpoint).Delete(&pushSubscription{}).Error
}

// PurgePushSubscriptions implements biz.NotificationScheduleRepo. A revoked session takes its
// subscription along at once.
func (s *Store) PurgePushSubscriptions(ctx context.Context) error {
	return s.db.WithContext(ctx).Exec(`DELETE FROM push_subscriptions USING sessions
		WHERE sessions.id = session_id AND (revoked_at IS NOT NULL OR expires_at <= CURRENT_TIMESTAMP(6))`).Error
}

// subscribedSessions selects the live sessions of users with a push subscription.
func subscribedSessions(db *gorm.DB) *gorm.DB {
	return db.Table("push_subscriptions").Joins("JOIN sessions ON sessions.id = push_subscriptions.session_id").Where(canGoOn)
}

// PushSessions implements biz.NotificationReader.
func (s *Store) PushSessions(ctx context.Context, userIDs []string) (map[string][]string, error) {
	var rows []session
	err := subscribedSessions(s.db.WithContext(ctx)).Select("sessions.id, sessions.user_id").Where("sessions.user_id = ANY(?::uuid[])", anyOf(userIDs)).
		Order("sessions.id").Scan(&rows).Error
	sessions := map[string][]string{}
	for _, row := range rows {
		sessions[row.UserID] = append(sessions[row.UserID], row.ID)
	}
	return sessions, err
}

// PushSubscription implements biz.DeliverySnapshot.
func (s *Store) PushSubscription(ctx context.Context, sessionID, userID string) (biz.PushSubscription, error) {
	var row pushSubscription
	err := subscribedSessions(s.db.WithContext(ctx)).Select("push_subscriptions.*").Where("sessions.id = ? AND sessions.user_id = ?", sessionID, userID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.PushSubscription{}, biz.NotFound
	}
	return biz.PushSubscription{Endpoint: row.Endpoint, PublicKey: row.P256dh, Secret: row.Auth}, err
}

// WithDeliverySnapshot implements biz.DeliveryRepo.
func (s *Store) WithDeliverySnapshot(ctx context.Context, fn func(biz.DeliverySnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}
