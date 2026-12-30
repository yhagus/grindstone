package support

import "testing"

// DateCycle places an existing cycle, its commitments and initial statuses on the supplied day.
func (s *State) DateCycle(t *testing.T, cycleID, day string) {
	t.Helper()
	s.exec(t, "UPDATE cycles SET started_at=$2 WHERE id=$1", cycleID, day)
	s.exec(t, "UPDATE cycle_memberships SET added_at=$2 WHERE cycle_id=$1", cycleID, day)
	s.exec(t, `UPDATE work_item_activities SET at=$2 WHERE kind='created' AND item_id IN (SELECT item_id FROM cycle_memberships WHERE cycle_id=$1)`, cycleID, day)
}

// DateMembership places a late arrival or departure on the supplied day.
func (s *State) DateMembership(t *testing.T, cycleID, itemID, day string) {
	t.Helper()
	s.exec(t, `UPDATE cycle_memberships SET added_at=CASE WHEN removed_at IS NULL THEN $3 ELSE added_at END,
        removed_at=CASE WHEN removed_at IS NOT NULL THEN $3 END WHERE cycle_id=$1 AND item_id=$2`, cycleID, itemID, day)
}

// DateTransition dates the move into a status that the fixture visits once.
func (s *State) DateTransition(t *testing.T, itemID, statusID, at string) {
	t.Helper()
	s.exec(t, `UPDATE work_item_activities SET at=$3 WHERE item_id=$1 AND kind='transitioned' AND
        EXISTS(SELECT FROM jsonb_array_elements(changes) AS change WHERE change ->> 'field'='status' AND change #>> '{after,id}'=$2)`, itemID, statusID, at)
}

// DateClosure places the closure after all events of a historical fixture.
func (s *State) DateClosure(t *testing.T, cycleID, at string) {
	t.Helper()
	s.exec(t, "UPDATE cycle_snapshots SET closed_at=$2 WHERE cycle_id=$1", cycleID, at)
}
