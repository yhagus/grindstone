package support

import (
	"testing"
	"time"
)

// BackdateReservation ends the reservation of an attachment as if that had happened age ago.
func (s *State) BackdateReservation(t *testing.T, attachmentID string, age time.Duration) {
	t.Helper()
	s.exec(t, `UPDATE stored_files SET expires_at = $1 FROM work_item_attachments AS attachment
		WHERE attachment.file_id = stored_files.id AND attachment.id = $2`, time.Now().UTC().Add(-age), attachmentID)
}

// FileOf returns the ID of the file of an attachment.
func (s *State) FileOf(t *testing.T, attachmentID string) string {
	t.Helper()
	var id string
	if err := s.db.QueryRowContext(t.Context(), "SELECT file_id FROM work_item_attachments WHERE id = $1", attachmentID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// ShareFile attaches a file that is there to a work item under name, for which there is no
// operation yet.
func (s *State) ShareFile(t *testing.T, fileID, itemID, name string) {
	t.Helper()
	s.exec(t, `INSERT INTO work_item_attachments(id, workspace_id, item_id, file_id, name, created_at)
		SELECT gen_random_uuid(), workspace_id, $2, id, $3, now() FROM stored_files WHERE id = $1`, fileID, itemID, name)
}

// ObjectKey returns the name of the bytes of an attachment that is complete.
func (s *State) ObjectKey(t *testing.T, attachmentID string) string {
	t.Helper()
	var key string
	err := s.db.QueryRowContext(t.Context(), `SELECT object_key FROM stored_files JOIN work_item_attachments AS attachment ON attachment.file_id = stored_files.id
		WHERE attachment.id = $1`, attachmentID).Scan(&key)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// StoredFiles describes the files that the workspace has a record of, the smallest first, each
// as its bytes and pending or complete.
func (s *State) StoredFiles(t *testing.T, workspaceID string) []string {
	t.Helper()
	rows, err := s.db.QueryContext(t.Context(), `SELECT size_bytes || CASE WHEN completed_at IS NULL THEN ' pending' ELSE ' complete' END
		FROM stored_files WHERE workspace_id = $1 ORDER BY size_bytes, id`, workspaceID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	files := []string{}
	for rows.Next() {
		var file string
		if err := rows.Scan(&file); err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return files
}

// PageObjectKey is ObjectKey for an attachment of a page.
func (s *State) PageObjectKey(t *testing.T, attachmentID string) string {
	t.Helper()
	var key string
	err := s.db.QueryRowContext(t.Context(), `SELECT object_key FROM stored_files JOIN page_attachments AS attachment ON attachment.file_id = stored_files.id
		WHERE attachment.id = $1`, attachmentID).Scan(&key)
	if err != nil {
		t.Fatal(err)
	}
	return key
}
