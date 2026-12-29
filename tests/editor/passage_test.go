package editor_test

import (
	"fmt"
	"testing"

	"grindstone/tests/support"
)

// passage is the text of a page to which a thread or a work item refers, as the API tells it.
type passage struct {
	ID, Quote string
	Place     *struct {
		From, To int
		Text     string
		anchor
	}
}

// anchor is a pair of positions in the Yjs document, in Base64, as the API takes and gives it.
type anchor struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// String describes the passage as its quote and its place.
func (p passage) String() string {
	if p.Place == nil {
		return fmt.Sprintf("%q gone", p.Quote)
	}
	return fmt.Sprintf("%q at %d-%d %q", p.Quote, p.Place.From, p.Place.To, p.Place.Text)
}

// span is a text in an editor, between two positions of its document. Quote is that text as the application
// shows it.
type span struct {
	From, To int
	Quote    string
}

func (s *span) String() string {
	if s == nil {
		return "nothing"
	}
	return fmt.Sprintf("%d-%d %q", s.From, s.To, s.Quote)
}

// selection is what the application takes of the text that somebody selected.
type selection struct {
	span
	Anchor *anchor
}

// selectText selects what is between two positions.
func (b tab) selectText(t *testing.T, from, to int) selection {
	t.Helper()
	var s *selection
	b.do(t, map[string]any{"command": "select", "from": from, "to": to}, &s)
	if s == nil || s.Anchor == nil {
		t.Fatalf("the application takes %+v from the selection %d-%d, want a text with an anchor", s, from, to)
	}
	return *s
}

// replace types text in place of what is between two positions. An empty text deletes that.
func (b tab) replace(t *testing.T, from, to int, text string) {
	t.Helper()
	b.do(t, map[string]any{"command": "replace", "from": from, "to": to, "text": text}, new(any))
}

// requireLocated compares where the place that the API gave leads in the editor with a line such as `9-15 "Monday"`.
func (b tab) requireLocated(t *testing.T, who string, p passage, want string) {
	t.Helper()
	if p.Place == nil {
		t.Fatalf("the API has no place for %s, want %s", p, want)
	}
	var found *span
	b.do(t, map[string]any{"command": "locate", "place": p.Place.anchor}, &found)
	if found.String() != want {
		t.Errorf("the place leads %s to %s, want %s", who, found, want)
	}
}

// mark shows the passage in the text from now on.
func (b tab) mark(t *testing.T, p passage) {
	t.Helper()
	b.do(t, map[string]any{"command": "mark", "place": p.Place.anchor}, new(any))
}

// requireMarked compares what is marked in the text now, without asking the API again.
func (b tab) requireMarked(t *testing.T, who, want string) {
	t.Helper()
	var marked *span
	b.do(t, map[string]any{"command": "readMark"}, &marked)
	if marked.String() != want {
		t.Errorf("%s has the mark on %s, want %s", who, marked, want)
	}
}

// discuss starts a thread about the selected text.
func (p page) discuss(t *testing.T, who person, s selection) passage {
	t.Helper()
	var created struct{ ID string }
	who.Call(t, "POST", p.path+"/comments", map[string]any{"body": "Why?", "passage": s.Anchor}, 201, &created)
	return p.discussed(t, created.ID)
}

// discussed reads the passage of a thread.
func (p page) discussed(t *testing.T, threadID string) passage {
	t.Helper()
	var thread struct{ Passage *passage }
	p.ada.Call(t, "GET", p.path+"/comments/"+threadID+"/thread", nil, 200, &thread)
	if thread.Passage == nil {
		t.Fatal("the thread is about the whole page")
	}
	return *thread.Passage
}

// requirePassage compares the passage of a thread, as String writes it, and returns it.
func (p page) requirePassage(t *testing.T, threadID, want string) passage {
	t.Helper()
	got := p.discussed(t, threadID)
	if got.String() != want {
		t.Errorf("the thread is about %s, want %s", got, want)
	}
	return got
}

// awaitUpkeep waits until the API has joined all edits of the page.
func (p page) awaitUpkeep(t *testing.T, in installation) {
	t.Helper()
	support.Poll(t, patience, "the upkeep of the page", func() bool { return in.state.PageUpdates(t, p.id()) == 0 })
}

func textLine(text string) string {
	return `{"type":"paragraph","content":[{"type":"text","text":"` + text + `"}]}`
}

// testPassages discusses texts that somebody selected in the editor. The first character of a page is between the
// positions 1 and 2, and a character beyond the BMP takes two.
func testPassages(t *testing.T, in installation) {
	settings := []string{"PAGE_COMPACT_AFTER=1", "PAGE_UPKEEP_INTERVAL=1s"}
	a := startAPI(t, in.server, settings...)
	w := newWorkspace(t, a.base, "passages")
	t.Run("selections", func(t *testing.T) { testSelections(t, w) })
	t.Run("an unsaved text", func(t *testing.T) { testUnsavedSelection(t, a, w) })
	t.Run("edits of two people", func(t *testing.T) { testFollowedEdits(t, a, w) })
	t.Run("a split paragraph", func(t *testing.T) { testSplitPassage(t, in, w) })
	t.Run("a restored version", func(t *testing.T) { testRestoredPassage(t, w) })
	t.Run("a reader who may comment", func(t *testing.T) { testReaderPassage(t, w) })
	t.Run("a work item", func(t *testing.T) { testPassageOfWorkItem(t, w) })
	// It stops the API, so it comes last.
	t.Run("a compaction and a restart", func(t *testing.T) {
		testLastingPassage(t, in, w, func() {
			a.stop()
			a = startAPIAt(t, a.addr, in.server, settings...)
		})
	})
}

// discussion is a thread about "Monday" on a page with three paragraphs, which Ada and Bo have open with the text
// marked.
type discussion struct {
	page
	thread  string
	ada, bo tab
}

const schedule = "Intro\nShip on Monday morning\nEnd"

// newSchedule makes the page of a discussion, where "Monday" is at 16-22.
func (w workspace) newSchedule(t *testing.T, title string, how opening) (page, tab) {
	t.Helper()
	p := w.newPage(t, title)
	ada := p.opened(t, w.ada, how)
	ada.insert(t, textLine("Intro")+","+textLine("Ship on Monday morning")+","+textLine("End"))
	ada.awaitSaved(t)
	return p, ada
}

// newDiscussion has Ada start the thread. The networks are those of Ada and Bo.
func (w workspace) newDiscussion(t *testing.T, title string, ofAda, ofBo *network) discussion {
	t.Helper()
	p, ada := w.newSchedule(t, title, opening{through: ofAda})
	bo := p.opened(t, w.bo, opening{through: ofBo})
	about := p.discuss(t, w.ada, ada.selectText(t, 16, 22))
	ada.mark(t, about)
	bo.mark(t, about)
	d := discussion{page: p, thread: about.ID, ada: ada, bo: bo}
	d.require(t, schedule, `"Monday" at 16-22 "Monday"`, `16-22 "Monday"`)
	return d
}

// awaitText waits until everybody has the text.
func (d discussion) awaitText(t *testing.T, text string) {
	t.Helper()
	for _, b := range []tab{d.ada, d.bo} {
		b.awaitText(t, text)
		b.awaitSaved(t)
	}
}

// require waits until everybody has the text. Then it compares what the API answers, where that leads in both
// editors, and what they have marked all along.
func (d discussion) require(t *testing.T, text, passage, located string) {
	t.Helper()
	d.awaitText(t, text)
	d.requireFound(t, passage, located)
	d.ada.requireMarked(t, "Ada", located)
	d.bo.requireMarked(t, "Bo", located)
}

// requireFound compares what the API answers, and where that leads in both editors.
func (d discussion) requireFound(t *testing.T, passage, located string) passage {
	t.Helper()
	found := d.requirePassage(t, d.thread, passage)
	d.ada.requireLocated(t, "Ada", found, located)
	d.bo.requireLocated(t, "Bo", found, located)
	return found
}

func testSelections(t *testing.T, w workspace) {
	p := w.newPage(t, "Selections")
	ada := p.opened(t, w.ada, opening{})
	ada.insert(t, textLine("Ship on Monday")+`,
		{"type":"paragraph","content":[{"type":"text","text":"run "},{"type":"text","marks":[{"type":"bold"}],"text":"fast "},{"type":"text","marks":[{"type":"italic"}],"text":"and"},{"type":"text","text":" far"}]},
		{"type":"paragraph","content":[{"type":"text","text":"hi "},{"type":"mention","attrs":{"id":"`+w.bo.id+`","mentionSuggestionChar":"@"}},{"type":"text","text":" 🚀 go"}]},
		{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","content":[`+textLine("One")+`]},{"type":"tableCell","content":[`+textLine("Two")+`]}]}]},
		{"type":"bulletList","content":[{"type":"listItem","content":[`+textLine("Outer")+`,{"type":"bulletList","content":[{"type":"listItem","content":[`+textLine("Inner")+`]}]}]}]},
		`+textLine("The end"))
	ada.awaitSaved(t)
	bo, cy := p.opened(t, w.bo, opening{}), p.opened(t, w.cy, opening{})

	for _, c := range []struct {
		name     string
		from, to int
		// passage is what the API answers, and located what the application finds in an editor.
		passage, located string
	}{
		{"inside a paragraph", 6, 8, `"on" at 6-8 "on"`, `6-8 "on"`},
		{"at the start of the page", 1, 5, `"Ship" at 1-5 "Ship"`, `1-5 "Ship"`},
		{"at the end of the page", 91, 94, `"end" at 91-94 "end"`, `91-94 "end"`},
		{"across marks", 18, 31, `"un fast and f" at 18-31 "un fast and f"`, `18-31 "un fast and f"`},
		{"across blocks", 9, 20, `"Monday\nrun" at 9-20 "Monday\nrun"`, `9-20 "Monday run"`},
		{"around a mention", 36, 42, `"i @… 🚀" at 36-42 "i @… 🚀"`, `36-42 "i … 🚀"`},
		{"from a mention", 38, 40, `"@… " at 38-40 "@… "`, `38-40 "…"`},
		{"up to a mention", 35, 39, `"hi @…" at 35-39 "hi @…"`, `35-39 "hi …"`},
		{"beyond the BMP", 40, 42, `"🚀" at 40-42 "🚀"`, `40-42 "🚀"`},
		{"after a character beyond the BMP", 43, 45, `"go" at 43-45 "go"`, `43-45 "go"`},
		{"in a table cell", 50, 53, `"One" at 50-53 "One"`, `50-53 "One"`},
		{"across table cells", 51, 59, `"ne\nTw" at 51-59 "ne\nTw"`, `51-59 "ne Tw"`},
		{"in a list", 77, 81, `"nner" at 77-81 "nner"`, `77-81 "nner"`},
		{"across list items", 69, 79, `"ter\nInn" at 69-79 "ter\nInn"`, `69-79 "ter Inn"`},
		{"everything", 0, 95, `"Ship on Monday\nrun fast and far\nhi @… 🚀 go\nOne\nTwo\nOuter\nInner\nThe end" at 1-94 "Ship on Monday\nrun fast and far\nhi @… 🚀 go\nOne\nTwo\nOuter\nInner\nThe end"`,
			`1-94 "Ship on Monday run fast and far hi … 🚀 go One Two Outer Inner The end"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			selected := ada.selectText(t, c.from, c.to)
			if selected.String() != c.located {
				t.Errorf("the application takes %s, want %s", &selected.span, c.located)
			}
			about := p.discuss(t, w.ada, selected)
			if about.String() != c.passage {
				t.Errorf("the thread is about %s, want %s", about, c.passage)
			}
			bo.requireLocated(t, "Bo", about, c.located)

			// Cy may comment and not edit.
			selected = cy.selectText(t, c.from, c.to)
			about = p.discuss(t, w.cy, selected)
			if about.String() != c.passage {
				t.Errorf("the thread of the reader is about %s, want %s", about, c.passage)
			}
			cy.requireLocated(t, "the reader", about, c.located)
		})
	}
	if got := p.read(t).Revision; got != 1 {
		t.Errorf("the threads made revision %d of the page, want 1", got)
	}
}

// testUnsavedSelection asks for a thread about a text that the API does not have yet.
func testUnsavedSelection(t *testing.T, a api, w workspace) {
	network := newNetwork(t, a)
	p, ada := w.newSchedule(t, "Unsaved", opening{through: network})
	network.holdEdits()
	ada.replace(t, 16, 16, "New ")
	selected := ada.selectText(t, 16, 19)
	var refused struct{ ErrorCode string }
	w.ada.Call(t, "POST", p.path+"/comments", map[string]any{"body": "Why?", "passage": selected.Anchor}, 400, &refused)
	if refused.ErrorCode != "VALIDATION_FAILED" {
		t.Errorf("the API refuses with %s, want VALIDATION_FAILED", refused.ErrorCode)
	}
	network.release(t)
	ada.awaitSaved(t)
	if got := p.discuss(t, w.ada, selected).String(); got != `"New" at 16-19 "New"` {
		t.Errorf("once it is saved, the thread is about %s", got)
	}
}

func testFollowedEdits(t *testing.T, a api, w workspace) {
	adaNetwork, boNetwork := newNetwork(t, a), newNetwork(t, a)
	d := w.newDiscussion(t, "Followed", adaNetwork, boNetwork)
	d.ada.replace(t, 8, 8, "We ")
	d.require(t, "Intro\nWe Ship on Monday morning\nEnd", `"Monday" at 19-25 "Monday"`, `19-25 "Monday"`)
	d.bo.replace(t, 22, 22, "MM")
	d.require(t, "Intro\nWe Ship on MonMMday morning\nEnd", `"Monday" at 19-27 "MonMMday"`, `19-27 "MonMMday"`)
	// What stands right beside the passage is no part of it.
	d.bo.replace(t, 19, 19, "a ")
	d.require(t, "Intro\nWe Ship on a MonMMday morning\nEnd", `"Monday" at 21-29 "MonMMday"`, `21-29 "MonMMday"`)
	d.ada.replace(t, 29, 29, "!")
	d.require(t, "Intro\nWe Ship on a MonMMday! morning\nEnd", `"Monday" at 21-29 "MonMMday"`, `21-29 "MonMMday"`)

	// Ada deletes the start of the passage, and Bo writes in the rest before that arrives.
	adaNetwork.holdEdits()
	boNetwork.holdEdits()
	d.ada.replace(t, 21, 26, "")
	d.bo.replace(t, 27, 27, "X")
	d.ada.requireMarked(t, "Ada, before the exchange,", `21-24 "day"`)
	d.bo.requireMarked(t, "Bo, before the exchange,", `21-30 "MonMMdXay"`)
	adaNetwork.release(t)
	boNetwork.release(t)
	d.require(t, "Intro\nWe Ship on a dXay! morning\nEnd", `"Monday" at 21-25 "dXay"`, `21-25 "dXay"`)
}

// testSplitPassage uses the Enter key, after which the editor writes a part of the paragraph anew.
func testSplitPassage(t *testing.T, in installation, w workspace) {
	d := w.newDiscussion(t, "Split", nil, nil)
	d.bo.replace(t, 16, 16, "\n")
	d.awaitText(t, "Intro\nShip on \nMonday morning\nEnd")
	d.bo.requireMarked(t, "Bo, who split the paragraph,", `18-24 "Monday"`)
	found := d.requireFound(t, `"Monday" at 18-24 "Monday"`, `18-24 "Monday"`)
	// The application asks for the place again when the text of others takes a mark away.
	d.ada.mark(t, found)
	d.ada.requireMarked(t, "Ada", `18-24 "Monday"`)

	d.awaitUpkeep(t, in)
	d.ada.replace(t, 24, 24, "\n")
	d.require(t, "Intro\nShip on \nMonday\n morning\nEnd", `"Monday" at 18-24 "Monday"`, `18-24 "Monday"`)
	d.bo.replace(t, 8, 8, "We ")
	d.require(t, "Intro\nWe Ship on \nMonday\n morning\nEnd", `"Monday" at 21-27 "Monday"`, `21-27 "Monday"`)
}

// testRestoredPassage deletes the text, and brings it back with an earlier version.
func testRestoredPassage(t *testing.T, w workspace) {
	d := w.newDiscussion(t, "Restored", nil, nil)
	var version struct{ ID string }
	w.ada.Call(t, "POST", d.path+"/versions", map[string]string{"name": "With Monday"}, 201, &version)

	d.bo.replace(t, 16, 22, "")
	d.awaitText(t, "Intro\nShip on  morning\nEnd")
	d.requirePassage(t, d.thread, `"Monday" gone`)
	d.ada.requireMarked(t, "Ada, without the text,", "nothing")
	d.bo.requireMarked(t, "Bo, without the text,", "nothing")

	w.ada.Call(t, "POST", d.path+"/versions/"+version.ID+"/restore", map[string]any{}, 200, nil)
	d.awaitText(t, schedule)
	found := d.requireFound(t, `"Monday" at 16-22 "Monday"`, `16-22 "Monday"`)
	d.ada.mark(t, found)
	d.bo.mark(t, found)
	d.bo.replace(t, 8, 8, "We ")
	d.require(t, "Intro\nWe Ship on Monday morning\nEnd", `"Monday" at 19-25 "Monday"`, `19-25 "Monday"`)
}

// testReaderPassage has Cy, who may comment and not edit, select a text while Ada writes.
func testReaderPassage(t *testing.T, w workspace) {
	p, ada := w.newSchedule(t, "Commented", opening{})
	cy := p.opened(t, w.cy, opening{})
	if got := cy.awaitText(t, schedule); got.IsEditable || got.Access != "view" {
		t.Fatalf("Cy has the access %q, editable %v, want view alone", got.Access, got.IsEditable)
	}
	selected := cy.selectText(t, 16, 22)
	// Ada writes right beside the selection before Cy sends the comment.
	ada.replace(t, 16, 16, "a ")
	ada.replace(t, 24, 24, "!")
	ada.awaitSaved(t)
	about := p.discuss(t, w.cy, selected)
	if about.String() != `"Monday" at 18-24 "Monday"` {
		t.Errorf("the thread of Cy is about %s", about)
	}
	cy.awaitText(t, "Intro\nShip on a Monday! morning\nEnd")
	cy.mark(t, about)
	ada.replace(t, 21, 21, "MM")
	cy.awaitText(t, "Intro\nShip on a MonMMday! morning\nEnd")
	cy.requireMarked(t, "Cy", `18-26 "MonMMday"`)
	ada.awaitSaved(t)
	cy.requireLocated(t, "Cy", p.requirePassage(t, about.ID, `"Monday" at 18-26 "MonMMday"`), `18-26 "MonMMday"`)

	ada.replace(t, 18, 26, "")
	cy.awaitText(t, "Intro\nShip on a ! morning\nEnd")
	ada.awaitSaved(t)
	cy.requireMarked(t, "Cy, without the text,", "nothing")
	p.requirePassage(t, about.ID, `"Monday" gone`)
}

// newList creates a list with a workflow, which its work items need.
func (w workspace) newList(t *testing.T) string {
	t.Helper()
	var categories []struct{ ID string }
	w.ada.Call(t, "GET", w.path+"/status-categories", nil, 200, &categories)
	var workflow struct{ ID string }
	w.ada.Call(t, "POST", w.path+"/workflows", map[string]any{"name": "Simple",
		"statuses": []map[string]string{{"name": "Open", "color": "#3e63dd", "categoryId": categories[0].ID}}}, 201, &workflow)
	var list struct{ ID, UpdatedAt string }
	w.ada.Call(t, "POST", w.path+"/projects/"+w.projectID+"/lists", map[string]string{"name": "Tasks"}, 201, &list)
	w.ada.Call(t, "PATCH", w.path+"/lists/"+list.ID, map[string]string{"updatedAt": list.UpdatedAt, "workflowId": workflow.ID}, 200, nil)
	return list.ID
}

// testPassageOfWorkItem creates a work item from a selection, and goes from there back to the text.
func testPassageOfWorkItem(t *testing.T, w workspace) {
	p, ada := w.newSchedule(t, "Planned", opening{})
	listID := w.newList(t)
	bo := p.opened(t, w.bo, opening{})
	var created struct{ ID string }
	w.bo.Call(t, "POST", p.path+"/work-items", map[string]any{"conversionKey": "0b9c3f3e-1111-4222-8333-444455556671", "listId": listID,
		"title": "Ship it", "passage": bo.selectText(t, 16, 22).Anchor}, 201, &created)
	bo.replace(t, 8, 8, "We ")
	bo.awaitSaved(t)
	ada.awaitText(t, "Intro\nWe Ship on Monday morning\nEnd")

	var item struct {
		Title      string
		SourcePage struct {
			ID, Title string
			Passage   passage
		}
	}
	w.ada.Call(t, "GET", w.path+"/work-items/"+created.ID, nil, 200, &item)
	if source := item.SourcePage; item.Title != "Ship it" || source.ID != p.id() || source.Title != "Planned" || source.Passage.Quote != "Monday" {
		t.Fatalf("the work item is %+v, want one from Monday on the page", item)
	}
	var source passage
	w.ada.Call(t, "GET", p.path+"/passages/"+item.SourcePage.Passage.ID, nil, 200, &source)
	if source.String() != `"Monday" at 19-25 "Monday"` {
		t.Errorf("the work item leads to %s", source)
	}
	ada.requireLocated(t, "Ada", source, `19-25 "Monday"`)
}

// testLastingPassage has the API join the edits of the page, which drops deleted text, and start again.
func testLastingPassage(t *testing.T, in installation, w workspace, restart func()) {
	d := w.newDiscussion(t, "Lasting", nil, nil)
	// The character at the end of the passage goes, to which its anchor sticks.
	d.bo.replace(t, 21, 22, "")
	const shorter = "Intro\nShip on Monda morning\nEnd"
	d.require(t, shorter, `"Monday" at 16-21 "Monda"`, `16-21 "Monda"`)
	d.awaitUpkeep(t, in)
	d.require(t, shorter, `"Monday" at 16-21 "Monda"`, `16-21 "Monda"`)
	restart()
	d.require(t, shorter, `"Monday" at 16-21 "Monda"`, `16-21 "Monda"`)
	// An editor that knows only the joined edits finds it as well.
	later := d.opened(t, w.cy, opening{})
	later.requireLocated(t, "Cy", d.discussed(t, d.thread), `16-21 "Monda"`)
	d.ada.replace(t, 8, 8, "We ")
	d.require(t, "Intro\nWe Ship on Monda morning\nEnd", `"Monday" at 19-24 "Monda"`, `19-24 "Monda"`)
	d.bo.replace(t, 24, 24, "!")
	d.require(t, "Intro\nWe Ship on Monda! morning\nEnd", `"Monday" at 19-24 "Monda"`, `19-24 "Monda"`)
}
