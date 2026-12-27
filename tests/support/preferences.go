package support

import "testing"

// HoldPreferences locks the saved preferences of the user as HoldRow does.
func (s *State) HoldPreferences(t *testing.T, userID string) (release func()) {
	t.Helper()
	return s.hold(t, "SELECT 1 FROM user_preferences WHERE user_id = $1 FOR UPDATE", userID)
}

// HoldNavigation locks the saved navigation of the member as HoldRow does.
func (s *State) HoldNavigation(t *testing.T, workspaceID, userID string) (release func()) {
	t.Helper()
	return s.hold(t, "SELECT 1 FROM workspace_navigations WHERE workspace_id = $1 AND user_id = $2 FOR UPDATE", workspaceID, userID)
}
