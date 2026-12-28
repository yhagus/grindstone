package support

import "testing"

// MakeReminderDue moves the moment of a reminder that did not arrive yet into the past, as if the
// time until then had gone by.
func (s *State) MakeReminderDue(t *testing.T, id string) {
	t.Helper()
	s.exec(t, "UPDATE reminders SET due_at = now() - interval '1 minute' WHERE id = $1 AND delivered_at IS NULL", id)
}
