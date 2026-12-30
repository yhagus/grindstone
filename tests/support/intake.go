package support

import (
	"testing"
	"time"
)

// BackdateIntakeRequest makes an intake request as old as age.
func (s *State) BackdateIntakeRequest(t *testing.T, id string, age time.Duration) {
	t.Helper()
	s.exec(t, "UPDATE intake_requests SET created_at = $1 WHERE id = $2", time.Now().UTC().Add(-age), id)
}

// EndIntakeSnoozeAt makes at, which is over, the end of the snooze of a request, as if nothing had run since.
func (s *State) EndIntakeSnoozeAt(t *testing.T, id, at string) {
	t.Helper()
	s.exec(t, "UPDATE intake_requests SET snoozed_until = $2 WHERE id = $1 AND status = 'snoozed'", id, at)
}

// BackdateAnonymousRequests makes the requests that came through a form without an account as old as age.
func (s *State) BackdateAnonymousRequests(t *testing.T, formID string, age time.Duration) {
	t.Helper()
	s.exec(t, "UPDATE intake_requests SET created_at = $1 WHERE form_id = $2 AND is_anonymous", time.Now().UTC().Add(-age), formID)
}
