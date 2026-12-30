package support

import "testing"

// DateItemCreation puts the item and its initial status at the same instant.
func (s *State) DateItemCreation(t *testing.T, itemID, at string) {
	t.Helper()
	s.exec(t, "UPDATE work_items SET created_at=$2 WHERE id=$1", itemID, at)
	s.exec(t, "UPDATE work_item_activities SET at=$2 WHERE item_id=$1 AND kind='created'", itemID, at)
}
