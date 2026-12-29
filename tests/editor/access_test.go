package editor_test

import (
	"strings"
	"testing"
	"time"
)

// testAccess changes what somebody may do while they have the page open.
func testAccess(t *testing.T, in installation) {
	a := startAPI(t, in.server)
	w := newWorkspace(t, a.base, "access")

	t.Run("a reader", func(t *testing.T) {
		p := w.newPage(t, "Read")
		ada, cy := p.opened(t, w.ada, opening{}), p.opened(t, w.cy, opening{})
		ada.save(t, 0, "start", "open")
		if got := cy.awaitText(t, "open"); got.Access != "view" || got.IsEditable {
			t.Errorf("the reader has the access %q, editable %v, want view alone", got.Access, got.IsEditable)
		}
		// The keys do nothing, and neither does an edit that gets around the editor.
		cy.typeAt(t, 0, "end", " to all")
		if got := cy.look(t); got.Text != "open" || got.HasUnsavedEdits {
			t.Errorf("a reader who types has %q, unsaved %v", got.Text, got.HasUnsavedEdits)
		}
		cy.insert(t, `{"type":"paragraph","content":[{"type":"text","text":"forced"}]}`)
		ada.save(t, 0, "end", " still")
		p.requireStored(t, 2, "open still")
		ada.awaitText(t, "open still")
	})

	t.Run("the right to edit", func(t *testing.T) {
		p := w.newPage(t, "Right")
		boNetwork := newNetwork(t, a)
		ada, bo := p.opened(t, w.ada, opening{}), p.opened(t, w.bo, opening{through: boNetwork})
		ada.save(t, 0, "start", "text")
		bo.awaitText(t, "text")

		// Bo types before the news arrives that the right is gone, so the API refuses the edit.
		boNetwork.holdAnswers()
		w.changeRole(t, "Member", "Guest")
		bo.typeAt(t, 0, "start", "Later ")
		boNetwork.awaitStatus(t)
		boNetwork.release(t)
		lost := bo.await(t, "the loss of the right", func(v view) bool { return v.Access == "view" && v.Refusal == "READ_ONLY" })
		if lost.IsEditable || !lost.HasUnsavedEdits || lost.Text != "Later text" {
			t.Errorf("without the right the editor has %q, editable %v, unsaved %v", lost.Text, lost.IsEditable, lost.HasUnsavedEdits)
		}
		ada.save(t, 0, "end", " goes on")
		bo.awaitText(t, "Later text goes on")
		p.requireStored(t, 2, "text goes on")

		w.changeRole(t, "Guest", "Member")
		bo.awaitSaved(t)
		gained := bo.look(t)
		if gained.Access != "edit" || !gained.IsEditable || gained.Interruptions != 0 {
			t.Errorf("with the right back the tab has the access %q, editable %v, after %d interruptions", gained.Access, gained.IsEditable, gained.Interruptions)
		}
		ada.awaitText(t, "Later text goes on")
		bo.save(t, 0, "end", " together")
		p.requireStored(t, 4, "Later text goes on together")
	})

	t.Run("the end of the access", func(t *testing.T) {
		p := w.newPage(t, "Private")
		ada, bo := p.opened(t, w.ada, opening{}), p.opened(t, w.bo, opening{})
		ada.save(t, 0, "start", "secret")
		bo.awaitText(t, "secret")
		var current struct{ UpdatedAt string }
		w.ada.Call(t, "GET", p.path, nil, 200, &current)
		w.ada.Call(t, "PUT", p.path+"/sharing", map[string]any{"updatedAt": current.UpdatedAt, "visibility": "private", "people": []any{}}, 200, nil)
		ended := bo.await(t, "the end", func(v view) bool { return v.Connection == "ended" })
		if ended.End != "unavailable" || ended.IsShown || strings.Contains(ended.HeldText, "secret") {
			t.Errorf("after the end %q the tab shows an editor %v and holds %q", ended.End, ended.IsShown, ended.HeldText)
		}
		ada.save(t, 0, "end", " plan")
		p.requireStored(t, 2, "secret plan")
	})
}

// testSessions follows a tab through the lifetime of its access tokens and its session.
func testSessions(t *testing.T, in installation) {
	// Everything but the tabs uses an API whose tokens outlast the test.
	w := newWorkspace(t, startAPI(t, in.server).base, "sessions")
	// A token starts with the sign-in and the clock of a tab once it opens, which takes seconds on a busy machine.
	a := startAPI(t, in.server, "ACCESS_TOKEN_TTL=6s")

	t.Run("a renewed token", func(t *testing.T) {
		p := w.newPage(t, "Renewed")
		bo := p.opened(t, w.bo.signIn(t, a.base), opening{renewAfter: 2 * time.Second})
		// More than two lifetimes of a token.
		time.Sleep(13 * time.Second)
		bo.save(t, 0, "start", "goes on")
		if got := bo.look(t); got.Interruptions != 0 || got.SessionChecks != 0 {
			t.Errorf("the connection ended %d times, and the tab checked its session %d times", got.Interruptions, got.SessionChecks)
		}
		p.requireStored(t, 1, "goes on")
	})

	t.Run("an expired token", func(t *testing.T) {
		p := w.newPage(t, "Expired")
		bo := p.opened(t, w.bo.signIn(t, a.base), opening{})
		bo.save(t, 0, "start", "before")
		bo.await(t, "the end of the token", func(v view) bool { return v.Interruptions == 1 })
		bo.typeAt(t, 0, "end", " and after")
		bo.awaitSaved(t)
		if got := bo.look(t); got.Text != "before and after" || got.SessionChecks != 0 {
			t.Errorf("with a new token the tab has %q and checked its session %d times", got.Text, got.SessionChecks)
		}
		p.requireStored(t, 2, "before and after")
	})

	t.Run("an ended session", func(t *testing.T) {
		p := w.newPage(t, "Signed out")
		bo := p.opened(t, w.bo.signIn(t, a.base), opening{renewAfter: 2 * time.Second})
		bo.save(t, 0, "start", "stays")
		// From another device, which ends all sessions of Bo.
		w.bo.signIn(t, a.base).Call(t, "DELETE", "auth/sessions", nil, 204, nil)
		ended := bo.await(t, "the end of the session", func(v view) bool { return v.SessionChecks == 1 })
		if ended.IsShown || ended.Access != "unknown" {
			t.Errorf("after the session the tab shows an editor %v with the access %q", ended.IsShown, ended.Access)
		}
		// It tries again, and stays out.
		again := bo.await(t, "another attempt", func(v view) bool { return v.Interruptions >= 2 })
		if again.IsShown {
			t.Error("the tab shows the page again without a session")
		}
		p.requireStored(t, 1, "stays")
	})
}
