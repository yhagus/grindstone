package migration_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Deln0r/ygo"
)

// testPageContents writes everything that a page can hold, and reads what it refers to.
func testPageContents(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("nodes", func(t *testing.T) { testPageNodes(t, a) })
	t.Run("refused nodes", func(t *testing.T) { testRefusedPageNodes(t, a) })
}

// contentNode is a node in the JSON form of the editor.
type contentNode struct {
	Type    string
	Attrs   map[string]any
	Content []contentNode
	Text    string
	Marks   []struct {
		Type  string
		Attrs map[string]any
	}
}

// yjsValue returns a value from JSON as an editor stores it, with whole numbers as such.
func yjsValue(value any) any {
	switch value := value.(type) {
	case float64:
		if value == float64(int64(value)) {
			return int64(value)
		}
	case []any:
		list := make([]any, len(value))
		for i := range value {
			list[i] = yjsValue(value[i])
		}
		return list
	}
	return value
}

// nodes adds blocks from their JSON at the end, as an editor would.
func nodes(t *testing.T, blocks string) func(*ygo.TransactionMut, *ygo.XmlFragment) {
	t.Helper()
	var content []contentNode
	if err := json.Unmarshal([]byte("["+blocks+"]"), &content); err != nil {
		t.Fatalf("%s: %v", blocks, err)
	}
	return func(txn *ygo.TransactionMut, f *ygo.XmlFragment) { insertNodes(txn, f, content) }
}

func insertNodes(txn *ygo.TransactionMut, parent interface {
	Length() uint64
	InsertXmlElement(*ygo.TransactionMut, uint64, string) *ygo.XmlElement
	InsertXmlText(*ygo.TransactionMut, uint64) *ygo.XmlText
}, content []contentNode) {
	for _, n := range content {
		if n.Type == "text" {
			marks := map[string]any{}
			for _, m := range n.Marks {
				attrs := map[string]any{}
				for name, value := range m.Attrs {
					attrs[name] = yjsValue(value)
				}
				marks[m.Type] = attrs
			}
			if err := parent.InsertXmlText(txn, parent.Length()).InsertWithAttributes(txn, 0, n.Text, marks); err != nil {
				panic(err)
			}
			continue
		}
		e := parent.InsertXmlElement(txn, parent.Length(), n.Type)
		for name, value := range n.Attrs {
			e.SetAttributeAny(txn, name, yjsValue(value))
		}
		insertNodes(txn, e, n.Content)
	}
}

// requireNodes compares what is on the page with the JSON of its blocks.
func (s team) requireNodes(t *testing.T, token string, p wikiPage, blocks string) {
	t.Helper()
	got, want := s.contentOf(t, token, p).Content, `{"type":"doc","content":[`+blocks+`]}`
	var gotNode, wantNode any
	if err := json.Unmarshal(got, &gotNode); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &wantNode); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotNode, wantNode) {
		t.Errorf("the page has %s, want %s", got, want)
	}
}

// words is a paragraph with a text.
func words(text string) string {
	return `{"type":"paragraph","content":[{"type":"text","text":"` + text + `"}]}`
}

func testPageNodes(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "content-nodes")
	for _, c := range []struct{ name, blocks, text string }{
		{"table", `{"type":"table","content":[
			{"type":"tableRow","content":[
				{"type":"tableHeader","attrs":{"colspan":2,"rowspan":1,"colwidth":[120,0],"align":"center"},"content":[` + words("Rule") + `]}]},
			{"type":"tableRow","content":[
				{"type":"tableCell","attrs":{"colspan":1,"rowspan":1},"content":[` + words("One") + `]},
				{"type":"tableCell","attrs":{"colspan":1,"rowspan":1},"content":[{"type":"bulletList","content":[{"type":"listItem","content":[` + words("Two") + `]}]}]}]}]}`,
			"Rule\nOne\nTwo"},
		{"checklist", `{"type":"taskList","content":[
			{"type":"taskItem","attrs":{"checked":true},"content":[` + words("Done") + `,
				{"type":"taskList","content":[{"type":"taskItem","attrs":{"checked":false},"content":[` + words("Open") + `]}]}]}]}`,
			"Done\nOpen"},
		{"nested lists", `{"type":"orderedList","attrs":{"start":3},"content":[{"type":"listItem","content":[` + words("Three") + `,
			{"type":"bulletList","content":[{"type":"listItem","content":[` + words("Below") + `]}]}]}]}`,
			"Three\nBelow"},
		{"collapsible section", `{"type":"details","attrs":{"open":true},"content":[
			{"type":"detailsSummary","content":[{"type":"text","text":"More"}]},
			{"type":"detailsContent","content":[` + words("Hidden at first") + `]}]}`,
			"More\nHidden at first"},
		{"code", `{"type":"codeBlock","attrs":{"language":"go"},"content":[{"type":"text","text":"var a int\nvar b int"}]}`, "var a int\nvar b int"},
		{"callouts", `{"type":"callout","attrs":{"kind":"info"},"content":[` + words("Note") + `]},{"type":"callout","attrs":{"kind":"success"},"content":[` + words("Fine") + `]},
			{"type":"callout","attrs":{"kind":"warning"},"content":[` + words("Careful") + `]},{"type":"callout","attrs":{"kind":"danger"},"content":[` + words("Stop") + `]}`,
			"Note\nFine\nCareful\nStop"},
		{"divider and quote", words("Above") + `,{"type":"horizontalRule"},{"type":"blockquote","content":[` + words("Quoted") + `]}`, "Above\nQuoted"},
		{"diagram", `{"type":"diagram","content":[{"type":"text","text":"graph TD\nA --> B"}]}`, "graph TD\nA --> B"},
		{"media", `{"type":"image","attrs":{"attachmentId":"` + unknownID + `","alt":"A map","width":320}},{"type":"video","attrs":{"attachmentId":"` + unknownID + `","alt":"A tour","width":640}},
			{"type":"file","attrs":{"attachmentId":"` + unknownID + `"}},` + words("After"), "A map\nA tour\nAfter"},
		{"references", `{"type":"paragraph","content":[{"type":"text","text":"Ask "},{"type":"mention","attrs":{"id":"` + unknownID + `","mentionSuggestionChar":"@"}},
			{"type":"text","text":" about "},{"type":"pageReference","attrs":{"id":"` + unknownID + `"}},{"type":"text","text":" and "},{"type":"workItemReference","attrs":{"id":"` + unknownID + `"}}]}`,
			"Ask @… about … and …"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := s.newPage(t, s.owner, c.name, inProject(s.project))
			s.openEditor(t, a.base, s.member, p).save(t, nodes(t, c.blocks))
			s.requireNodes(t, s.owner, p, c.blocks)
			s.requireContent(t, p, 1, c.text)
		})
	}
}

func testRefusedPageNodes(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "content-refused")
	s.openEditor(t, a.base, s.owner, s.page).save(t, nodes(t, words("sound")))
	inline := func(node string) string { return `{"type":"paragraph","content":[` + node + `]}` }
	cell := func(attrs string) string {
		return `{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","attrs":{` + attrs + `},"content":[` + words("cell") + `]}]}]}`
	}
	for _, c := range []struct{ name, blocks string }{
		{"a table without rows", `{"type":"table","content":[` + words("loose") + `]}`},
		{"a cell outside a table", `{"type":"tableCell","content":[` + words("loose") + `]}`},
		{"a cell over 1001 columns", cell(`"colspan":1001`)},
		{"a cell over no row", cell(`"rowspan":0`)},
		{"a width that is a text", cell(`"colwidth":["wide"]`)},
		{"a width that is no list", cell(`"colwidth":120`)},
		{"an unknown alignment", cell(`"align":"justify"`)},
		{"a checklist with a common item", `{"type":"taskList","content":[{"type":"listItem","content":[` + words("item") + `]}]}`},
		{"a check that is a text", `{"type":"taskList","content":[{"type":"taskItem","attrs":{"checked":"yes"},"content":[` + words("item") + `]}]}`},
		{"a section with loose text", `{"type":"details","content":[` + words("loose") + `]}`},
		{"a callout of an unknown kind", `{"type":"callout","attrs":{"kind":"party"},"content":[` + words("cake") + `]}`},
		{"a formatted diagram", `{"type":"diagram","content":[{"type":"text","text":"graph","marks":[{"type":"bold"}]}]}`},
		{"an image from elsewhere", `{"type":"image","attrs":{"src":"https://example.com/pixel.png"}}`},
		{"an image that names its file", `{"type":"image","attrs":{"attachmentId":"` + unknownID + `","title":"secret.png"}}`},
		{"an image without a proper ID", `{"type":"image","attrs":{"attachmentId":"../secret"}}`},
		{"an image that is too wide", `{"type":"image","attrs":{"attachmentId":"` + unknownID + `","width":10001}}`},
		{"an image in a line", inline(`{"type":"image","attrs":{"attachmentId":"` + unknownID + `"}}`)},
		{"a file with its name", `{"type":"file","attrs":{"attachmentId":"` + unknownID + `","name":"secret.txt"}}`},
		{"a mention with a name", inline(`{"type":"mention","attrs":{"id":"` + unknownID + `","label":"Ada"}}`)},
		{"a mention with another sign", inline(`{"type":"mention","attrs":{"id":"` + unknownID + `","mentionSuggestionChar":"Ada"}}`)},
		{"a mention without a proper ID", inline(`{"type":"mention","attrs":{"id":"ada"}}`)},
		{"a page reference with a title", inline(`{"type":"pageReference","attrs":{"id":"` + unknownID + `","title":"Secret"}}`)},
		{"a page reference on its own", `{"type":"pageReference","attrs":{"id":"` + unknownID + `"}}`},
		{"a work item reference with a key", inline(`{"type":"workItemReference","attrs":{"id":"` + unknownID + `","key":"PAY-1"}}`)},
		{"an ID in capitals", inline(`{"type":"workItemReference","attrs":{"id":"0199F3A5-0000-7000-8000-00000000000A"}}`)},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := s.openEditor(t, a.base, s.member, s.page)
			e.change(t, nodes(t, c.blocks))
			e.requireAnswer(t, "INVALID_CONTENT")
		})
	}
	s.requireNodes(t, s.owner, s.page, words("sound"))
}
