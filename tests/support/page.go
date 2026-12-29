package support

import (
	"testing"
	"time"
)

// PageUpdates counts the updates of the page that no snapshot holds yet.
func (s *State) PageUpdates(t *testing.T, pageID string) int {
	t.Helper()
	return s.count(t, "SELECT count(*) FROM page_updates WHERE page_id = $1", pageID)
}

// PageDocuments counts the rows of what is on the page.
func (s *State) PageDocuments(t *testing.T, pageID string) int {
	t.Helper()
	return s.count(t, `SELECT (SELECT count(*) FROM page_documents WHERE page_id = $1) + (SELECT count(*) FROM page_updates WHERE page_id = $1)
		+ (SELECT count(*) FROM page_clients WHERE page_id = $1) + (SELECT count(*) FROM page_texts WHERE page_id = $1)`, pageID)
}

// PageVersions counts the versions of the page.
func (s *State) PageVersions(t *testing.T, pageID string) int {
	t.Helper()
	return s.count(t, "SELECT count(*) FROM page_versions WHERE page_id = $1", pageID)
}

// BackdatePageVersion makes the retention of a version that is not the latest begin that long ago.
func (s *State) BackdatePageVersion(t *testing.T, id string, age time.Duration) {
	t.Helper()
	s.exec(t, "UPDATE page_versions SET superseded_at = $1 WHERE id = $2 AND superseded_at IS NOT NULL", time.Now().UTC().Add(-age), id)
}

// PageReplacements counts the changes of the page after which late edits can be recovered.
func (s *State) PageReplacements(t *testing.T, pageID string) int {
	t.Helper()
	return s.count(t, "SELECT count(*) FROM page_replacements WHERE page_id = $1", pageID)
}

// BackdatePageReplacements makes them that old.
func (s *State) BackdatePageReplacements(t *testing.T, pageID string, age time.Duration) {
	t.Helper()
	s.exec(t, "UPDATE page_replacements SET replaced_at = $1 WHERE page_id = $2", time.Now().UTC().Add(-age), pageID)
}

func (s *State) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var count int
	if err := s.db.QueryRowContext(t.Context(), query, args...).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

// AddPageFiles gives the page n complete files of one byte that the user added. The storage has nothing of them.
func (s *State) AddPageFiles(t *testing.T, pageID, userID string, n int) {
	t.Helper()
	s.exec(t, `WITH added AS (
			INSERT INTO stored_files(id, workspace_id, size_bytes, content_type, created_at, expires_at, completed_at, object_key)
			SELECT gen_random_uuid(), workspace_id, 1, 'text/plain', now(), now(), now(), 'prepared/' || gen_random_uuid() FROM pages, generate_series(1, $3) WHERE pages.id = $1
			RETURNING id, workspace_id)
		INSERT INTO page_attachments(id, workspace_id, page_id, file_id, name, created_by, created_at)
		SELECT gen_random_uuid(), workspace_id, $1, id, 'prepared.txt', $2, now() FROM added`, pageID, userID, n)
}

// RepeatThread adds n copies of a thread about a passage, without its replies.
func (s *State) RepeatThread(t *testing.T, commentID string, n int) {
	t.Helper()
	s.exec(t, `WITH added AS (
			INSERT INTO work_item_comments(id, workspace_id, page_id, author_id, body, created_at, updated_at)
			SELECT gen_random_uuid(), workspace_id, page_id, author_id, body, created_at, updated_at FROM work_item_comments, generate_series(1, $2) WHERE id = $1
			RETURNING id)
		INSERT INTO page_passages(id, workspace_id, page_id, comment_id, quote, anchors, text, text_before, text_after, known_by_sides)
		SELECT added.id, workspace_id, page_id, added.id, quote, anchors, text, text_before, text_after, known_by_sides FROM page_passages, added WHERE page_passages.id = $1`, commentID, n)
}

// PassagesAfter counts the passages of the page that stood after the text when the upkeep last found them.
func (s *State) PassagesAfter(t *testing.T, pageID, text string) int {
	t.Helper()
	return s.count(t, "SELECT count(*) FROM page_passages WHERE page_id = $1 AND text_before = $2", pageID, text)
}

// PassagesKnownBy counts the passages of the page that need as many sides of what stood around them to be found again.
func (s *State) PassagesKnownBy(t *testing.T, pageID string, sides int) int {
	t.Helper()
	return s.count(t, "SELECT count(*) FROM page_passages WHERE page_id = $1 AND known_by_sides = $2", pageID, sides)
}

// BreakPassage makes what leads to the passage unreadable until restore is called.
func (s *State) BreakPassage(t *testing.T, id string) (restore func()) {
	t.Helper()
	var anchors string
	if err := s.db.QueryRowContext(t.Context(), "SELECT anchors FROM page_passages WHERE id = $1", id).Scan(&anchors); err != nil {
		t.Fatal(err)
	}
	s.exec(t, `UPDATE page_passages SET anchors = '"broken"' WHERE id = $1`, id)
	return func() {
		t.Helper()
		s.exec(t, "UPDATE page_passages SET anchors = $2 WHERE id = $1", id, anchors)
	}
}
