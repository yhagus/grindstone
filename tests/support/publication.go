package support

import "testing"

// CurrentPublication returns the ID of the publication of the page that nobody withdrew.
func (s *State) CurrentPublication(t *testing.T, pageID string) string {
	t.Helper()
	var id string
	if err := s.db.QueryRowContext(t.Context(), "SELECT id FROM publications WHERE page_id = $1 AND withdrawn_at IS NULL", pageID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// ForgetFormFields makes the publications of forms as they were before they recorded what a question takes from its
// custom field.
func (s *State) ForgetFormFields(t *testing.T) {
	t.Helper()
	s.exec(t, `UPDATE publications SET form_shape = jsonb_set(form_shape, '{questions}', (
		SELECT jsonb_agg(CASE WHEN question->>'field' IS NULL THEN question ELSE question - 'asked' || '{"type": null, "config": null}' END ORDER BY place)
		FROM jsonb_array_elements(form_shape->'questions') WITH ORDINALITY AS asked(question, place)))
		WHERE jsonb_typeof(form_shape->'questions') = 'array'`)
}

// RepeatWithdrawnPublication adds n older copies of the last withdrawn publication of a page.
func (s *State) RepeatWithdrawnPublication(t *testing.T, pageID string, n int) {
	t.Helper()
	s.exec(t, `INSERT INTO publications (id, workspace_id, page_id, published_at, withdrawn_at)
		SELECT gen_random_uuid(), workspace_id, page_id, published_at - make_interval(hours => copy), withdrawn_at - make_interval(hours => copy)
		FROM (SELECT * FROM publications WHERE page_id = $1 AND withdrawn_at IS NOT NULL ORDER BY published_at DESC LIMIT 1) AS last, generate_series(1, $2::int) AS copy`, pageID, n)
}
