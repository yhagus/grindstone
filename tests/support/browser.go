package support

import "testing"

// Browser is a Chromium page that a script of the suite drives.
type Browser struct{ *Script }

// StartBrowser is StartScript for a script that drives Chromium.
func StartBrowser(t *testing.T, suite, script string) *Browser {
	t.Helper()
	return &Browser{startScript(t, suite, script, "chromium")}
}
