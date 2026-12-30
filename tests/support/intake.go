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
