package support

import "testing"

// WakeNotifications ends the time for which the notifications of the user are set aside, as if
// it had passed.
func (s *State) WakeNotifications(t *testing.T, userID string) {
	t.Helper()
	s.exec(t, "UPDATE notifications SET snoozed_until = now() WHERE user_id = $1 AND snoozed_until > now()", userID)
}
