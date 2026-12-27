package support

import "testing"

// DrawTransitions stores the first n edges between the statuses of a workflow, in the
// order of the statuses that they lead from and then of those that they lead to.
func (s *State) DrawTransitions(t *testing.T, workflowID string, n int) {
	t.Helper()
	s.exec(t, `INSERT INTO workflow_transitions(id, workspace_id, workflow_id, from_status_id, to_status_id)
		SELECT gen_random_uuid(), origin.workspace_id, origin.workflow_id, origin.id, destination.id
		FROM workflow_statuses AS origin
		JOIN workflow_statuses AS destination ON destination.workflow_id = origin.workflow_id AND destination.id <> origin.id
		WHERE origin.workflow_id = $1 ORDER BY origin.position, destination.position LIMIT $2`, workflowID, n)
}
