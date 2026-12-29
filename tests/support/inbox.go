package support

import (
	"testing"
	"time"
)

// WakeNotifications ends the time for which the notifications of the user are set aside, as if
// it had passed.
func (s *State) WakeNotifications(t *testing.T, userID string) {
	t.Helper()
	s.exec(t, "UPDATE notifications SET snoozed_until = now() WHERE user_id = $1 AND snoozed_until > now()", userID)
}

// AgeNotifications makes the notifications of the user older. By a day it is as if they had come
// before the hour of the latest digest, whichever that is.
func (s *State) AgeNotifications(t *testing.T, userID string, by time.Duration) {
	t.Helper()
	s.exec(t, "UPDATE notifications SET created_at = created_at - make_interval(secs => $2) WHERE user_id = $1", userID, by.Seconds())
}

// AgeDigests makes the latest digest of the user a day older, as if the next one were due.
func (s *State) AgeDigests(t *testing.T, userID string) {
	t.Helper()
	s.exec(t, "UPDATE notification_settings SET digested_on = digested_on - 1, digested_until = digested_until - interval '1 day' WHERE user_id = $1", userID)
}

// PushSubscriptions counts the browsers of the user that receive messages.
func (s *State) PushSubscriptions(t *testing.T, userID string) int {
	t.Helper()
	var n int
	err := s.db.QueryRowContext(t.Context(), "SELECT count(*) FROM push_subscriptions JOIN sessions ON sessions.id = session_id WHERE user_id = $1", userID).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}
