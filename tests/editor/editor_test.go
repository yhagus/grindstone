// Package editor_test opens pages with the editor of the web application and the built API, to show that the
// two fit together: client.mjs loads the page session and the extensions of web/app/utils into Node.js, with
// jsdom in place of a browser. So nothing here tells how a page looks or how a browser delivers keys. It fails,
// never skips, when a tool of web/ is missing.
package editor_test

import "testing"

func TestEditor(t *testing.T) {
	t.Chdir("../..")
	in := install(t)
	t.Run("content", func(t *testing.T) { testContent(t, in) })
	t.Run("writing together", func(t *testing.T) { testWritingTogether(t, in) })
	t.Run("interruptions", func(t *testing.T) { testInterruptions(t, in) })
	t.Run("access", func(t *testing.T) { testAccess(t, in) })
	t.Run("sessions", func(t *testing.T) { testSessions(t, in) })
	t.Run("written by the application", func(t *testing.T) { testApplicationContent(t, in) })
	t.Run("passages", func(t *testing.T) { testPassages(t, in) })
}
