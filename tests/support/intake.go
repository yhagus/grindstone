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

// RepeatArchivedForm adds n copies of an archived form, without its questions, that were archived before it.
func (s *State) RepeatArchivedForm(t *testing.T, id string, n int) {
	t.Helper()
	s.exec(t, `INSERT INTO intake_forms (id, workspace_id, project_id, list_id, name, archived_at)
		SELECT gen_random_uuid(), workspace_id, project_id, list_id, 'Copy ' || lpad(copy::text, 4, '0'), archived_at - make_interval(hours => copy)
		FROM intake_forms, generate_series(1, $2::int) AS copy WHERE id = $1`, id, n)
}

// RepeatIntakeEvents adds n older copies of the first entry in the history of a request.
func (s *State) RepeatIntakeEvents(t *testing.T, requestID string, n int) {
	t.Helper()
	s.exec(t, `INSERT INTO intake_request_events (id, workspace_id, request_id, kind, status_before, status_after, message, created_at)
		SELECT gen_random_uuid(), workspace_id, request_id, kind, status_before, status_after, 'Older', created_at - make_interval(hours => copy)
		FROM (SELECT * FROM intake_request_events WHERE request_id = $1 ORDER BY created_at LIMIT 1) AS first, generate_series(1, $2::int) AS copy`, requestID, n)
}
