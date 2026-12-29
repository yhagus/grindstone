package editor_test

import "testing"

// testWritingTogether has Ada and Bo write on the same page, each through a network of their own.
func testWritingTogether(t *testing.T, in installation) {
	a := startAPI(t, in.server)
	w := newWorkspace(t, a.base, "together")

	t.Run("at the same time", func(t *testing.T) {
		p := w.newPage(t, "Same time")
		adaNetwork, boNetwork := newNetwork(t, a), newNetwork(t, a)
		ada, bo := p.opened(t, w.ada, opening{through: adaNetwork}), p.opened(t, w.bo, opening{through: boNetwork})
		p.requireStored(t, 0, "")
		// Markdown and the Enter key make a heading and a paragraph.
		ada.save(t, 0, "start", "# Plan\nship today")
		p.requireStored(t, 1, "Plan\nship today")
		bo.awaitText(t, "Plan\nship today")

		// Neither gets the edit of the other before both have made theirs, in the same paragraph.
		adaNetwork.holdEdits()
		boNetwork.holdEdits()
		ada.typeAt(t, 1, "start", "We ")
		bo.typeAt(t, 1, "end", " or tomorrow\nBo agrees")
		if got := ada.look(t); got.Text != "Plan\nWe ship today" || !got.HasUnsavedEdits {
			t.Errorf("Ada has %q, unsaved %v, before the exchange", got.Text, got.HasUnsavedEdits)
		}
		if got := bo.look(t); got.Text != "Plan\nship today or tomorrow\nBo agrees" || !got.HasUnsavedEdits {
			t.Errorf("Bo has %q, unsaved %v, before the exchange", got.Text, got.HasUnsavedEdits)
		}
		adaNetwork.release(t)
		boNetwork.release(t)

		const merged = "Plan\nWe ship today or tomorrow\nBo agrees"
		want := document(t, `{"type":"heading","attrs":{"level":1},"content":[{"type":"text","text":"Plan"}]},
			{"type":"paragraph","content":[{"type":"text","text":"We ship today or tomorrow"}]},
			{"type":"paragraph","content":[{"type":"text","text":"Bo agrees"}]}`)
		requireSame(t, "Ada's editor", ada.awaitText(t, merged).Content, want)
		requireSame(t, "Bo's editor", bo.awaitText(t, merged).Content, want)
		ada.awaitSaved(t)
		bo.awaitSaved(t)
		requireSame(t, "the API", p.read(t).Content, want)
		p.requireStored(t, 3, merged)
	})

	t.Run("a repeated edit", func(t *testing.T) {
		p := w.newPage(t, "Repeated")
		adaNetwork := newNetwork(t, a)
		ada, bo := p.opened(t, w.ada, opening{through: adaNetwork}), p.opened(t, w.bo, opening{})
		ada.save(t, 0, "start", "one")
		ada.save(t, 0, "end", " two")
		p.requireStored(t, 2, "one two")
		adaNetwork.repeatEdit(t)
		adaNetwork.repeatEdit(t)
		// The API answers in turn, so it has handled the repeated ones once this is saved.
		ada.save(t, 0, "end", " three")
		p.requireStored(t, 3, "one two three")
		bo.awaitText(t, "one two three")
		ada.awaitText(t, "one two three")
	})
}

// testInterruptions takes the API away from an editor in which somebody goes on writing.
func testInterruptions(t *testing.T, in installation) {
	a := startAPI(t, in.server)
	w := newWorkspace(t, a.base, "interrupted")

	t.Run("without a network", func(t *testing.T) {
		p := w.newPage(t, "Offline")
		boNetwork := newNetwork(t, a)
		ada, bo := p.opened(t, w.ada, opening{}), p.opened(t, w.bo, opening{through: boNetwork})
		ada.save(t, 0, "start", "base")
		bo.awaitText(t, "base")

		boNetwork.cut()
		bo.await(t, "the interruption", func(v view) bool { return v.Connection == "interrupted" })
		bo.typeAt(t, 0, "start", "offline ")
		ada.save(t, 0, "end", " online")
		if got := bo.look(t); got.Text != "offline base" || !got.IsEditable || !got.HasUnsavedEdits {
			t.Errorf("without a network the editor has %q, editable %v, unsaved %v", got.Text, got.IsEditable, got.HasUnsavedEdits)
		}
		p.requireStored(t, 2, "base online")

		boNetwork.restore()
		bo.awaitText(t, "offline base online")
		bo.awaitSaved(t)
		ada.awaitText(t, "offline base online")
		p.requireStored(t, 3, "offline base online")
	})

	t.Run("a lost answer", func(t *testing.T) {
		p := w.newPage(t, "Lost answer")
		adaNetwork := newNetwork(t, a)
		ada := p.opened(t, w.ada, opening{through: adaNetwork})
		ada.save(t, 0, "start", "kept")
		adaNetwork.holdAnswers()
		ada.typeAt(t, 0, "end", " once")
		adaNetwork.awaitStatus(t)
		p.requireStored(t, 2, "kept once")
		if !ada.look(t).HasUnsavedEdits {
			t.Error("the editor takes the edit for saved without an answer")
		}
		adaNetwork.cut()
		ada.await(t, "the interruption", func(v view) bool { return v.Connection == "interrupted" })
		adaNetwork.restore()
		ada.awaitSaved(t)
		ada.awaitText(t, "kept once")
		p.requireStored(t, 2, "kept once")
	})

	t.Run("a restart of the API", func(t *testing.T) {
		p := w.newPage(t, "Restart")
		ada, bo := p.opened(t, w.ada, opening{}), p.opened(t, w.bo, opening{})
		ada.save(t, 0, "start", "before")
		bo.awaitText(t, "before")
		a.stop()
		ada.await(t, "the interruption", func(v view) bool { return v.Connection != "open" })
		ada.typeAt(t, 0, "end", " and during")
		startAPIAt(t, a.addr, in.server)
		ada.awaitSaved(t)
		bo.awaitText(t, "before and during")
		p.requireStored(t, 2, "before and during")
	})
}
