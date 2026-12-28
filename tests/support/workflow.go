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

// RequireField stores a custom field as the only requirement of a transition, as former
// releases did for a field that nobody defined.
func (s *State) RequireField(t *testing.T, transitionID, key, name string) {
	t.Helper()
	s.exec(t, `UPDATE workflow_transitions SET requirements = jsonb_build_array(jsonb_build_object(
		'id', gen_random_uuid(), 'kind', 'custom_field', 'key', $2::text, 'name', $3::text)) WHERE id = $1`, transitionID, key, name)
}

// RequireRelationship stores a relationship as the only requirement of a transition, as
// former releases did before workspaces had kinds.
func (s *State) RequireRelationship(t *testing.T, transitionID, key string) {
	t.Helper()
	s.exec(t, `UPDATE workflow_transitions SET requirements = jsonb_build_array(jsonb_build_object(
		'id', gen_random_uuid(), 'kind', 'relationship', 'key', $2::text)) WHERE id = $1`, transitionID, key)
}
