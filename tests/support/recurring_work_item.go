package support

import "testing"

// MakeOccurrenceDue moves the next date of a schedule that is not paused into the past, as if the
// time until then had gone by.
func (s *State) MakeOccurrenceDue(t *testing.T, scheduleID string) {
	t.Helper()
	s.exec(t, "UPDATE recurring_work_items SET next_occurrence_at = now() - interval '1 minute' WHERE id = $1 AND next_occurrence_at IS NOT NULL", scheduleID)
}
