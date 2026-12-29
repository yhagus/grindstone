package support

import (
	"testing"
	"time"
)

// PassTime makes everything that a time entry measured so far older, as if the time had gone by
// since. A running timer has counted it then.
func (s *State) PassTime(t *testing.T, entryID string, by time.Duration) {
	t.Helper()
	s.exec(t, `UPDATE time_entry_intervals SET started_at = started_at - make_interval(secs => $2), ended_at = ended_at - make_interval(secs => $2)
		WHERE entry_id = $1`, entryID, by.Seconds())
}
