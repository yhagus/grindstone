package editor_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

// tab is a process that has one page open at a time, as a tab of a browser has. See client.mjs.
type tab struct{ script *support.Script }

func newTab(t *testing.T) tab {
	t.Helper()
	return tab{support.StartScript(t, "The page editor tests", "tests/editor/client.mjs")}
}

// view is what the user sees, and what the page session tells the application.
type view struct {
	Connection, End, Access, Refusal string
	IsLoaded, HasUnsavedEdits        bool
	// Interruptions counts how often a connection ended, and SessionChecks how often the session
	// asked whether the user is still signed in.
	Interruptions, SessionChecks int
	// IsShown is whether there is an editor. IsOutdated is whether the page has something that the
	// editor does not know.
	IsShown, IsEditable, IsOutdated bool
	Text                            string
	Content                         any
	// HeldText is what the tab still has of the page, in the notation of Yjs.
	HeldText string
}

func (b tab) do(t *testing.T, command map[string]any, value any) {
	t.Helper()
	b.script.Do(t, command, &struct{ Value any }{value})
}

// opening says how a tab opens a page. The zero value connects to the API directly.
type opening struct {
	// through is a network between the tab and the API.
	through *network
	// renewAfter is how long after its arrival the tab replaces an access token. Zero waits until the API
	// refuses it.
	renewAfter time.Duration
}

// open opens the page as somebody, without waiting for it.
func (b tab) open(t *testing.T, p page, who person, how opening) {
	t.Helper()
	base := who.Base
	if how.through != nil {
		base = how.through.base
	}
	command := map[string]any{"command": "open", "address": "ws" + strings.TrimPrefix(base, "http") + "/api/v1/" + p.path + "/live",
		"api": who.Base, "accessToken": who.Token, "refreshToken": who.refreshToken}
	if how.renewAfter > 0 {
		command["renewAfterMs"] = how.renewAfter.Milliseconds()
	}
	b.do(t, command, new(any))
}

// opened starts a tab with the page open, once it shows it.
func (p page) opened(t *testing.T, who person, how opening) tab {
	t.Helper()
	b := newTab(t)
	b.open(t, p, who, how)
	b.await(t, "the page", func(v view) bool { return v.IsShown })
	return b
}

func (b tab) close(t *testing.T) {
	t.Helper()
	b.do(t, map[string]any{"command": "close"}, new(any))
}

func (b tab) look(t *testing.T) view {
	t.Helper()
	var v view
	b.do(t, map[string]any{"command": "look"}, &v)
	return v
}

// insert makes these blocks, written in JSON, the content of the page.
func (b tab) insert(t *testing.T, blocks string) {
	t.Helper()
	b.do(t, map[string]any{"command": "insert", "blocks": json.RawMessage("[" + blocks + "]")}, new(any))
}

// typeAt types at the start or the end of a block at the top. A line break is the Enter key.
func (b tab) typeAt(t *testing.T, block int, side, text string) {
	t.Helper()
	b.do(t, map[string]any{"command": "type", "block": block, "side": side, "text": text}, new(any))
}

// await waits until the tab shows what done looks for.
func (b tab) await(t *testing.T, what string, done func(view) bool) view {
	t.Helper()
	var last view
	isDone := false
	defer func() {
		if !isDone {
			t.Logf("while waiting for %s the tab had %s", what, written(t, last))
		}
	}()
	support.Poll(t, patience, what, func() bool {
		last = b.look(t)
		isDone = done(last)
		return isDone
	})
	return last
}

func (b tab) awaitText(t *testing.T, want string) view {
	t.Helper()
	return b.await(t, "the text "+want, func(v view) bool { return v.Text == want })
}

// awaitSaved waits until the API acknowledged everything that was typed.
func (b tab) awaitSaved(t *testing.T) {
	t.Helper()
	b.await(t, "the word that the edits are saved", func(v view) bool {
		return v.Connection == "open" && !v.HasUnsavedEdits && v.Refusal == ""
	})
}

// save types and waits until that is saved.
func (b tab) save(t *testing.T, block int, side, text string) {
	t.Helper()
	b.typeAt(t, block, side, text)
	b.awaitSaved(t)
}
