package support

import "testing"

// MakeOccurrenceDue moves the next date of a schedule that is not paused into the past, as if the
// time until then had gone by.
func (s *State) MakeOccurrenceDue(t *testing.T, scheduleID string) {
	t.Helper()
	s.exec(t, "UPDATE recurring_work_items SET next_occurrence_at = now() - interval '1 minute' WHERE id = $1 AND next_occurrence_at IS NOT NULL", scheduleID)
}

// MakeOccurrenceDueAt makes at, which is over, the next date of a schedule that is not paused, as
// if nothing had run since. With a date that the schedule had already, its delivery repeats.
func (s *State) MakeOccurrenceDueAt(t *testing.T, scheduleID, at string) {
	t.Helper()
	s.exec(t, "UPDATE recurring_work_items SET next_occurrence_at = $2 WHERE id = $1 AND NOT paused", scheduleID, at)
}

// MakeOccurrenceLast makes at, which is over, the only date of a schedule, and lets it pass. The API
// refuses a schedule without a date to come.
func (s *State) MakeOccurrenceLast(t *testing.T, scheduleID, at string) {
	t.Helper()
	s.exec(t, "UPDATE recurring_work_items SET start_date = $2::timestamptz::date, end_date = $2::timestamptz::date, next_occurrence_at = $2 WHERE id = $1", scheduleID, at)
}
