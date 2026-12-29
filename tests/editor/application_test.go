package editor_test

import "testing"

// testApplicationContent has the application itself write on a page that Ada edits, as templates and restored
// versions will. Only a build for tests has an operation that does so.
func testApplicationContent(t *testing.T, in installation) {
	a := startAPI(t, build(t, "resourcefixture"))
	w := newWorkspace(t, a.base, "application")
	p := w.newPage(t, "Written")
	write := func(t *testing.T, blocks string) {
		t.Helper()
		w.bo.Call(t, "PUT", "fixture/"+p.path+"/content", map[string]any{"content": document(t, blocks)}, 200, nil)
	}
	line := func(text string) string {
		return `{"type":"paragraph","content":[{"type":"text","text":"` + text + `"}]}`
	}
	write(t, line("first")+","+line("second")+","+line("third"))

	adaNetwork := newNetwork(t, a)
	ada := p.opened(t, w.ada, opening{through: adaNetwork})
	ada.awaitText(t, "first\nsecond\nthird")
	ada.save(t, 0, "end", " by Ada")
	p.requireStored(t, 2, "first by Ada\nsecond\nthird")

	// Ada has typed something that has not reached the API when it writes.
	adaNetwork.holdEdits()
	ada.typeAt(t, 2, "end", " unsaved")
	write(t, line("first by Ada")+`,{"type":"heading","attrs":{"level":2},"content":[{"type":"text","marks":[{"type":"bold"}],"text":"new"}]},`+line("third"))
	if got := ada.awaitText(t, "first by Ada\nnew\nthird unsaved"); !got.HasUnsavedEdits {
		t.Error("the content of the application makes the tab take its own edit for saved")
	}
	p.requireStored(t, 3, "first by Ada\nnew\nthird")
	adaNetwork.release(t)
	ada.awaitSaved(t)

	want := document(t, line("first by Ada")+`,{"type":"heading","attrs":{"level":2},"content":[{"type":"text","marks":[{"type":"bold"}],"text":"new"}]},`+line("third unsaved"))
	requireSame(t, "Ada's editor", ada.look(t).Content, want)
	requireSame(t, "the API", p.read(t).Content, want)
	// Both go on in what the other wrote.
	ada.save(t, 1, "end", " title")
	write(t, line("first by Ada")+`,{"type":"heading","attrs":{"level":2},"content":[{"type":"text","marks":[{"type":"bold"}],"text":"new title"}]},`+line("third unsaved")+","+line("fourth"))
	ada.awaitText(t, "first by Ada\nnew title\nthird unsaved\nfourth")
	p.requireStored(t, 6, "first by Ada\nnew title\nthird unsaved\nfourth")
}
