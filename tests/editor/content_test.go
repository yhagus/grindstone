package editor_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"grindstone/tests/support"
)

// kind is something that a page can contain. Every node, mark and attribute of the editor needs an entry that
// has it: "every kind of the editor" fails otherwise.
type kind struct {
	name string
	// blocks are the content in JSON, without attributes that are null. Marks are in the order of the
	// editor.
	blocks string
	// text is what a search finds.
	text string
}

var kinds = []kind{
	{"paragraphs", `{"type":"paragraph","content":[{"type":"text","text":"First"}]},{"type":"paragraph"},{"type":"paragraph","content":[{"type":"text","text":"Third"}]}`, "First\nThird"},
	{"text beyond ASCII", `{"type":"paragraph","content":[{"type":"text","text":"naïve 🚀 日本 שלום <b>&amp;"}]}`, "naïve 🚀 日本 שלום <b>&amp;"},
	{"headings", `{"type":"heading","attrs":{"level":1},"content":[{"type":"text","text":"Top"}]},{"type":"heading","attrs":{"level":6},"content":[{"type":"text","text":"Deep"}]}`, "Top\nDeep"},
	{"quote", `{"type":"blockquote","content":[{"type":"paragraph","content":[{"type":"text","text":"Said"}]},{"type":"blockquote","content":[{"type":"paragraph","content":[{"type":"text","text":"Quoted"}]}]}]}`, "Said\nQuoted"},
	{"bullet list", `{"type":"bulletList","content":[{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"Outer"}]},{"type":"bulletList","content":[{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"Inner"}]}]}]}]},{"type":"listItem","content":[{"type":"heading","attrs":{"level":3},"content":[{"type":"text","text":"Titled"}]}]}]}`, "Outer\nInner\nTitled"},
	{"numbered list", `{"type":"orderedList","attrs":{"start":3,"type":"a"},"content":[{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"Third"}]}]}]}`, "Third"},
	{"code block", `{"type":"codeBlock","attrs":{"language":"go"},"content":[{"type":"text","text":"if a < b {\n\treturn\n}"}]},{"type":"codeBlock","content":[{"type":"text","text":"plain"}]}`, "if a < b {\n\treturn\n}\nplain"},
	{"divider", `{"type":"paragraph","content":[{"type":"text","text":"Above"}]},{"type":"horizontalRule"},{"type":"paragraph","content":[{"type":"text","text":"Below"}]}`, "Above\nBelow"},
	{"line break", `{"type":"paragraph","content":[{"type":"text","text":"One"},{"type":"hardBreak"},{"type":"text","text":"line"}]}`, "One\nline"},
	{"bold", `{"type":"paragraph","content":[{"type":"text","text":"so "},{"type":"text","marks":[{"type":"bold"}],"text":"loud"}]}`, "so loud"},
	{"italic", `{"type":"paragraph","content":[{"type":"text","text":"so "},{"type":"text","marks":[{"type":"italic"}],"text":"subtle"}]}`, "so subtle"},
	{"strike", `{"type":"paragraph","content":[{"type":"text","text":"so "},{"type":"text","marks":[{"type":"strike"}],"text":"wrong"}]}`, "so wrong"},
	{"underline", `{"type":"paragraph","content":[{"type":"text","text":"so "},{"type":"text","marks":[{"type":"underline"}],"text":"firm"}]}`, "so firm"},
	{"code", `{"type":"paragraph","content":[{"type":"text","text":"run "},{"type":"text","marks":[{"type":"code"}],"text":"make"}]}`, "run make"},
	{"link", `{"type":"paragraph","content":[{"type":"text","marks":[{"type":"link","attrs":{"href":"https://example.com/a?b=1&c=2#d"}}],"text":"plain"},{"type":"text","text":" and "},{"type":"text","marks":[{"type":"link","attrs":{"href":"mailto:ada@example.com","target":"_blank","rel":"nofollow","class":"button","title":"Write to Ada"}}],"text":"full"}]}`, "plain and full"},
	{"marks on the same text", `{"type":"paragraph","content":[{"type":"text","marks":[{"type":"link","attrs":{"href":"https://example.com"}},{"type":"bold"},{"type":"italic"},{"type":"strike"},{"type":"underline"},{"type":"code"}],"text":"all"},{"type":"text","marks":[{"type":"bold"}],"text":" but one"}]}`, "all but one"},
	{"table", `{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableHeader","attrs":{"colspan":2,"rowspan":1,"colwidth":[120,80],"align":"center"},"content":[{"type":"paragraph","content":[{"type":"text","text":"Head"}]}]}]},{"type":"tableRow","content":[{"type":"tableCell","attrs":{"colspan":1,"rowspan":1,"colwidth":[120],"align":"right"},"content":[{"type":"paragraph","content":[{"type":"text","text":"One"}]}]},{"type":"tableCell","attrs":{"colspan":1,"rowspan":1,"colwidth":[80]},"content":[{"type":"paragraph","content":[{"type":"text","text":"Two"}]}]}]}]}`, "Head\nOne\nTwo"},
	{"task list", `{"type":"taskList","content":[{"type":"taskItem","attrs":{"checked":true},"content":[{"type":"paragraph","content":[{"type":"text","text":"Done"}]},{"type":"taskList","content":[{"type":"taskItem","attrs":{"checked":false},"content":[{"type":"paragraph","content":[{"type":"text","text":"Open"}]}]}]}]}]}`, "Done\nOpen"},
	{"collapsible section", `{"type":"details","attrs":{"open":true},"content":[{"type":"detailsSummary","content":[{"type":"text","text":"Title"}]},{"type":"detailsContent","content":[{"type":"paragraph","content":[{"type":"text","text":"Inside"}]}]}]}`, "Title\nInside"},
	{"callout", `{"type":"callout","attrs":{"kind":"warning"},"content":[{"type":"paragraph","content":[{"type":"text","text":"Careful"}]}]}`, "Careful"},
	{"diagram", `{"type":"diagram","content":[{"type":"text","text":"graph TD\n  A-->B"}]}`, "graph TD\n  A-->B"},
	{"files", `{"type":"image","attrs":{"attachmentId":"0b9c3f3e-1111-4222-8333-444455556661","alt":"A chart","width":240}},{"type":"video","attrs":{"attachmentId":"0b9c3f3e-1111-4222-8333-444455556662","alt":"A film","width":480}},{"type":"file","attrs":{"attachmentId":"0b9c3f3e-1111-4222-8333-444455556663"}}`, "A chart\nA film"},
	{"references", `{"type":"paragraph","content":[{"type":"mention","attrs":{"id":"0b9c3f3e-1111-4222-8333-444455556664","mentionSuggestionChar":"@"}},{"type":"text","text":" and "},{"type":"pageReference","attrs":{"id":"0b9c3f3e-1111-4222-8333-444455556665"}},{"type":"text","text":" or "},{"type":"workItemReference","attrs":{"id":"0b9c3f3e-1111-4222-8333-444455556666"}}]}`, "@… and … or …"},
}

// testContent writes each kind in one editor, and reads it through the API and in the editor of somebody else,
// before and after the API joined the edits and was started again.
func testContent(t *testing.T, in installation) {
	settings := []string{"PAGE_COMPACT_AFTER=1", "PAGE_UPKEEP_INTERVAL=1s"}
	a := startAPI(t, in.server, settings...)
	w := newWorkspace(t, a.base, "content")
	writer, reader := newTab(t), newTab(t)

	t.Run("every kind of the editor", func(t *testing.T) {
		var known []string
		writer.do(t, map[string]any{"command": "listKinds"}, &known)
		covered := map[string]bool{}
		for _, k := range kinds {
			collectKinds(document(t, k.blocks), covered)
		}
		slices.Sort(known)
		if got := slices.Sorted(maps.Keys(covered)); !slices.Equal(got, known) {
			t.Errorf("the entries of kinds have %q, and the editor knows %q", got, known)
		}
	})

	pages := map[string]page{}
	for _, k := range kinds {
		p := w.newPage(t, k.name)
		pages[k.name] = p
		writer.open(t, p, w.ada, opening{})
		writer.await(t, "the page for "+k.name, func(v view) bool { return v.IsEditable })
		writer.insert(t, k.blocks)
		writer.awaitSaved(t)
		writer.close(t)
	}
	requireKinds := func(t *testing.T) {
		for _, k := range kinds {
			t.Run(k.name, func(t *testing.T) {
				p, want := pages[k.name], document(t, k.blocks)
				got := p.read(t)
				requireSame(t, "the API", got.Content, withSortedMarks(document(t, k.blocks)))
				if got.Revision != 1 || got.Text != k.text {
					t.Errorf("the API has the text %q at revision %d, want %q at 1", got.Text, got.Revision, k.text)
				}
				reader.open(t, p, w.bo, opening{})
				shown := reader.await(t, "the page", func(v view) bool { return v.IsEditable })
				requireSame(t, "the other editor", shown.Content, want)
				if shown.IsOutdated {
					t.Error("the application takes the content for that of a later version")
				}
				// An editor that repairs what it opens would have written by now.
				reader.awaitSaved(t)
				reader.close(t)
				if again := p.read(t).Revision; again != 1 {
					t.Errorf("opening the page made revision %d, want 1", again)
				}
			})
		}
	}
	t.Run("stored", requireKinds)
	for name, p := range pages {
		support.Poll(t, patience, "the compaction of "+name, func() bool { return in.state.PageUpdates(t, p.id()) == 0 })
	}
	a.stop()
	startAPIAt(t, a.addr, in.server, settings...)
	t.Run("after a compaction and a restart", requireKinds)
}

// collectKinds adds the nodes, marks and attributes of the content, as client.mjs names them.
func collectKinds(value any, found map[string]bool) {
	node, _ := value.(map[string]any)
	name, _ := node["type"].(string)
	found[name] = true
	attrs, _ := node["attrs"].(map[string]any)
	for attribute := range attrs {
		found[name+"."+attribute] = true
	}
	for _, list := range []string{"content", "marks"} {
		children, _ := node[list].([]any)
		for _, child := range children {
			collectKinds(child, found)
		}
	}
}

// withSortedMarks puts the marks of each text in the order of their names, which is that of the API.
func withSortedMarks(value any) any {
	node, _ := value.(map[string]any)
	marks, _ := node["marks"].([]any)
	slices.SortFunc(marks, func(one, other any) int {
		return strings.Compare(one.(map[string]any)["type"].(string), other.(map[string]any)["type"].(string))
	})
	children, _ := node["content"].([]any)
	for _, child := range children {
		withSortedMarks(child)
	}
	return value
}
