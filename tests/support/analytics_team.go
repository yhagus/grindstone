package support

import "testing"

// DateSubmission places the first round of an approval request at a known time.
func (s *State) DateSubmission(t *testing.T, requestID, at string) {
	t.Helper()
	s.exec(t, "UPDATE approval_submissions SET submitted_at=$2 WHERE request_id=$1 AND number=1", requestID, at)
}

// DateDecision dates the single decision made by this reviewer on the request.
func (s *State) DateDecision(t *testing.T, requestID, reviewerID, at string) {
	t.Helper()
	s.exec(t, "UPDATE approval_decisions SET decided_at=$3 WHERE request_id=$1 AND reviewer_id=$2", requestID, reviewerID, at)
}
