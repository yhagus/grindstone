package migration_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Deln0r/ygo"

	"grindstone/tests/support"
)

// testPageContents writes everything that a page can hold, and reads what it refers to.
func testPageContents(t *testing.T) {
	store := startStorage(t)
	settings := []string{"STORAGE_MAX_FILE_MB=1", "STORAGE_WORKSPACE_QUOTA_MB=1", "STORAGE_ALLOWED_TYPES=text/plain,image/png", "STORAGE_CLEANUP_INTERVAL=1s"}
	addr, _, _ := startServer(t, append(settings, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	t.Run("nodes", func(t *testing.T) { testPageNodes(t, a) })
	t.Run("refused nodes", func(t *testing.T) { testRefusedPageNodes(t, a) })
	t.Run("references", func(t *testing.T) { testPageReferences(t, a) })
	t.Run("files", func(t *testing.T) { testPageFiles(t, a) })
	t.Run("rights on files", func(t *testing.T) { testPageFileRights(t, a) })
	t.Run("lifecycle of files", func(t *testing.T) { testPageFileLifecycle(t, a, store) })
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

// inLine is a paragraph with inline nodes.
func inLine(nodes ...string) string {
	return `{"type":"paragraph","content":[` + strings.Join(nodes, ",") + `]}`
}

// refer is a node of the type that refers to the resource with id.
func refer(node, id string) string { return `{"type":"` + node + `","attrs":{"id":"` + id + `"}}` }

// media is a block of the type that shows the attachment with id.
func media(node, id string) string {
	return `{"type":"` + node + `","attrs":{"attachmentId":"` + id + `"}}`
}

// pageReference is what one reader may know of a reference.
type pageReference struct {
	Kind, ID               string
	Available              bool
	Name, Key, ContentType *string
	SizeBytes              *int64
}

func (r pageReference) String() string {
	if !r.Available {
		if r.Name != nil || r.Key != nil || r.ContentType != nil || r.SizeBytes != nil {
			return "a reference that is not available with details"
		}
		return r.Kind + " -"
	}
	text := r.Kind + " " + *r.Name
	if r.Key != nil {
		text += " " + *r.Key
	}
	if r.ContentType != nil {
		text += fmt.Sprintf(" %s %d", *r.ContentType, *r.SizeBytes)
	}
	return text
}

func described(references []pageReference) []string {
	lines := []string{}
	for _, r := range references {
		lines = append(lines, r.String())
	}
	return lines
}

// requireReferences compares what the owner of token learns about the references of the page.
func (s team) requireReferences(t *testing.T, token string, p wikiPage, want ...string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("pages/"+p.ID+"/references"), "", token, 200, "")
	if got := described(decoded[struct{ Items []pageReference }](t, b).Items); !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the references are %q, want %q", got, want)
	}
}

func testPageReferences(t *testing.T, a identityAdmin) {
	s, other := a.newWorkplace(t, "content-references", "REFER"), a.newPageTeam(t, "content-references-other")
	docs, internal := s.team.folder(t, s.project, "Docs", ""), s.team.folder(t, s.project, "Internal", "")
	guest := s.roles(t)["Guest"]
	readerID, reader := s.member(t, "content-reader")
	s.assign(t, docs.ID, readerID, guest)
	hiddenID, _ := s.member(t, "content-blind")
	plan := s.newPage(t, s.owner, "Plan", inFolder(docs))
	shown, secret := s.newPage(t, s.owner, "Shown", inFolder(docs)), s.newPage(t, s.owner, "Secret", inFolder(internal))
	item := s.newItem(t, s.list.ID, "Secret work", "")
	path := s.path("pages/" + plan.ID + "/references")
	b, _ := apiHTTP(t, a.base, "GET", path, "", reader, 200, "")
	if got, want := compact(t, string(b)), `{"items":[],"revision":0}`; got != want {
		t.Errorf("an empty page refers to %s, want %s", got, want)
	}

	own, foreign := s.attachToPage(t, s.owner, plan, "map.png", "hello"), s.attachToPage(t, s.owner, secret, "secret.txt", "hello")
	s.openEditor(t, a.base, s.owner, plan).save(t, nodes(t, inLine(refer("mention", readerID), refer("mention", hiddenID), refer("mention", other.w.OwnerID),
		refer("pageReference", shown.ID), refer("pageReference", secret.ID), refer("pageReference", other.page.ID), refer("pageReference", unknownID),
		refer("workItemReference", item.ID), refer("workItemReference", unknownID), refer("pageReference", shown.ID), `{"type":"mention"}`)+`,`+
		media("image", own.ID)+`,`+media("file", foreign.ID)+`,`+media("video", unknownID)))
	s.requireReferences(t, s.owner, plan, "user content-reader", "user -", "user -", "page Shown", "page Secret", "page -", "page -",
		"work_item Secret work "+item.Key, "work_item -", "attachment map.png text/plain 5", "attachment -", "attachment -")
	// What the reader may not know looks like what is not there.
	restricted := []string{"user content-reader", "user -", "user -", "page Shown", "page -", "page -", "page -", "work_item -", "work_item -",
		"attachment map.png text/plain 5", "attachment -", "attachment -"}
	s.requireReferences(t, reader, plan, restricted...)
	b, _ = apiHTTP(t, a.base, "GET", s.path("pages/"+plan.ID+"/content"), "", reader, 200, "")
	for _, name := range []string{"Secret", item.Key, "content-blind", "secret.txt"} {
		if strings.Contains(string(b), name) {
			t.Errorf("the content tells the reader about %s: %s", name, b)
		}
	}
	// A reference opens nothing.
	s.open(t, reader, secret, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", s.path("work-items/"+item.ID), "", reader, 404, "NOT_FOUND")

	// Each request asks anew, with the present names.
	s.assign(t, internal.ID, readerID, guest)
	s.assign(t, s.list.ProjectID, readerID, s.role(t, "Worker", all("folder.view", "work_item.view", "page.view")...))
	s.rewrite(t, s.owner, s.open(t, s.owner, secret, 200, ""), `"title":"Open now"`, 200, "")
	s.requireReferences(t, reader, plan, "user content-reader", "user -", "user -", "page Shown", "page Open now", "page -", "page -",
		"work_item Secret work "+item.Key, "work_item -", "attachment map.png text/plain 5", "attachment -", "attachment -")
	s.replace(t, s.owner, internal.ID, readerID, nil, []workspaceRole{guest}, 200, "")
	s.replace(t, s.owner, s.project.ID, readerID, nil, []workspaceRole{s.roles(t)["Worker"]}, 200, "")
	s.requireReferences(t, reader, plan, restricted...)
	s.share(t, s.owner, shown, "private", nil, 200, "")
	s.discard(t, s.owner, "work_item", item.ID)
	s.requireReferences(t, reader, plan, "user content-reader", "user -", "user -", "page -", "page -", "page -", "page -", "work_item -", "work_item -",
		"attachment map.png text/plain 5", "attachment -", "attachment -")
	s.requireReferences(t, s.owner, plan, "user content-reader", "user -", "user -", "page Shown", "page Open now", "page -", "page -",
		"work_item -", "work_item -", "attachment map.png text/plain 5", "attachment -", "attachment -")

	// Without the page there is nothing to ask about, and whoever cannot open it is no longer named.
	s.share(t, s.owner, plan, "private", nil, 200, "")
	apiHTTP(t, a.base, "GET", path, "", reader, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", path, "", other.owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", path, "", a.token, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "GET", path, "", "", 401, "AUTH_UNAUTHENTICATED")
	s.requireReferences(t, s.owner, plan, "user -", "user -", "user -", "page Shown", "page Open now", "page -", "page -",
		"work_item -", "work_item -", "attachment map.png text/plain 5", "attachment -", "attachment -")
}

// onFile makes a request about the files of a page. rest follows their path.
func (s team) onFile(t *testing.T, token, method string, p wikiPage, rest, body string, status int, code string) []byte {
	t.Helper()
	b, _ := apiHTTP(t, s.base, method, s.path("pages/"+p.ID+"/attachments"+rest), body, token, status, code)
	return b
}

// attachToPage sends a text file of the owner of token to the page and returns it.
func (s team) attachToPage(t *testing.T, token string, p wikiPage, name, body string) attachment {
	t.Helper()
	u := decoded[upload](t, s.onFile(t, token, "POST", p, "", attachmentBody(name, "text/plain", len(body)), 201, ""))
	u.send(t, body)
	return decoded[attachment](t, s.onFile(t, token, "POST", p, "/"+u.ID+"/confirmation", "", 200, ""))
}

// requirePageFiles compares the names of the files, the newest first, and what is left of the quota for
// whoever may add one, -1 for anybody else.
func (s team) requirePageFiles(t *testing.T, token string, p wikiPage, available int64, want ...string) {
	t.Helper()
	got := decoded[attachments](t, s.onFile(t, token, "GET", p, "", "", 200, ""))
	names := []string{}
	for _, a := range got.Items {
		names = append(names, a.Name)
	}
	left := int64(-1)
	if got.Limits != nil {
		left = got.Limits.AvailableBytes
	}
	if !slices.Equal(names, append([]string{}, want...)) || left != available || got.CanAdd != (available >= 0) {
		t.Errorf("the files are %q with %d bytes left, and can be added = %t, want %q with %d", names, left, got.CanAdd, want, available)
	}
}

// bytesAt reads what a link for a download leads to.
func bytesAt(t *testing.T, link string) string {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), "GET", link, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("the download = %d %s, %v", res.StatusCode, body, err)
	}
	return string(body)
}

// requirePageFile downloads a file of the page as the owner of token.
func (s team) requirePageFile(t *testing.T, token string, p wikiPage, id, want string) {
	t.Helper()
	link := decoded[struct{ URL string }](t, s.onFile(t, token, "POST", p, "/"+id+"/download-link", "", 200, "")).URL
	if got := bytesAt(t, link); got != want {
		t.Errorf("the file has %q, want %q", got, want)
	}
}

func testPageFiles(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "content-files")
	other := s.newPage(t, s.owner, "Other", inProject(s.project))
	s.requirePageFiles(t, s.member, s.page, 1048576)
	w := watch(t, a.base, s.owner, s.w.ID)
	u := decoded[upload](t, s.onFile(t, s.member, "POST", s.page, "", attachmentBody("notes.txt", "text/plain", 5), 201, ""))
	s.onFile(t, s.member, "POST", s.page, "/"+u.ID+"/confirmation", "", 409, "ATTACHMENT_NOT_UPLOADED")
	s.onFile(t, s.member, "POST", s.page, "/"+u.ID+"/download-link", "", 404, "NOT_FOUND")
	s.requirePageFiles(t, s.owner, s.page, 1048571)
	decoded[upload](t, s.onFile(t, s.member, "POST", s.page, "/"+u.ID+"/upload-link", "", 200, "")).send(t, "hello")
	for _, c := range []struct {
		token string
		page  wikiPage
	}{{s.owner, s.page}, {s.member, other}} {
		s.onFile(t, c.token, "POST", c.page, "/"+u.ID+"/confirmation", "", 404, "NOT_FOUND")
		s.onFile(t, c.token, "DELETE", c.page, "/"+u.ID, "", 404, "NOT_FOUND")
	}
	saved := decoded[attachment](t, s.onFile(t, s.member, "POST", s.page, "/"+u.ID+"/confirmation", "", 200, ""))
	if saved.ID != u.ID || saved.Name != "notes.txt" || saved.ContentType != "text/plain" || saved.SizeBytes != 5 || saved.CreatedBy == nil || saved.CreatedBy.Name != "content-files-bo" {
		t.Errorf("confirmed %+v, want notes.txt with 5 bytes from content-files-bo", saved)
	}
	w.expectPages(t, s.team, []wikiPage{s.page}, nil)
	s.onFile(t, s.member, "POST", s.page, "/"+u.ID+"/confirmation", "", 200, "")
	s.onFile(t, s.member, "POST", s.page, "/"+u.ID+"/upload-link", "", 409, "ATTACHMENT_COMPLETE")
	s.onFile(t, s.member, "DELETE", s.page, "/"+u.ID, "", 409, "ATTACHMENT_COMPLETE")
	s.requirePageFiles(t, s.owner, s.page, 1048571, "notes.txt")
	s.requirePageFiles(t, s.owner, other, 1048571)
	s.requirePageFile(t, s.owner, s.page, u.ID, "hello")
	s.onFile(t, s.owner, "POST", other, "/"+u.ID+"/download-link", "", 404, "NOT_FOUND")

	s.onFile(t, s.owner, "POST", s.page, "", attachmentBody("a.exe", "application/x-msdownload", 5), 400, "ATTACHMENT_TYPE_NOT_ALLOWED")
	s.onFile(t, s.owner, "POST", s.page, "", attachmentBody("big.txt", "text/plain", 1048577), 400, "ATTACHMENT_TOO_LARGE")
	s.onFile(t, s.owner, "POST", s.page, "", attachmentBody("full.txt", "text/plain", 1048572), 409, "ATTACHMENT_QUOTA_EXCEEDED")
	requireFields(t, s.onFile(t, s.owner, "POST", s.page, "", "{}", 400, "VALIDATION_FAILED"), "contentType", "name", "sizeBytes")
	wrong := decoded[upload](t, s.onFile(t, s.owner, "POST", s.page, "", attachmentBody("wrong.txt", "text/plain", 1000), 201, ""))
	s.onFile(t, s.owner, "DELETE", s.page, "/"+wrong.ID, "", 204, "")
	s.requirePageFiles(t, s.owner, s.page, 1048571, "notes.txt")

	open := decoded[upload](t, s.onFile(t, s.owner, "POST", s.page, "", attachmentBody("late.txt", "text/plain", 5), 201, ""))
	open.send(t, "hello")
	aside := s.archive(t, s.owner, s.refreshed(t, s.project), true, 200, "")
	s.onFile(t, s.owner, "POST", s.page, "", attachmentBody("no.txt", "text/plain", 5), 409, "PROJECT_ARCHIVED")
	s.onFile(t, s.owner, "POST", s.page, "/"+open.ID+"/confirmation", "", 409, "PROJECT_ARCHIVED")
	s.requirePageFiles(t, s.owner, s.page, -1, "notes.txt")
	s.requirePageFile(t, s.owner, s.page, u.ID, "hello")
	s.archive(t, s.owner, aside, false, 200, "")
}

func testPageFileRights(t *testing.T, a identityAdmin) {
	s, other := a.newPageTeam(t, "content-rights"), a.newTeam(t, "content-rights-other")
	guest := s.roles(t)["Guest"]
	guestID, reader := s.team.member(t, "content-rights-guest", guest)
	_, editor := s.team.member(t, "content-rights-editor", s.role(t, "Editor", all("page.view", "page.edit")...))
	_, sender := s.team.member(t, "content-rights-sender", s.role(t, "Sender", all("page.view", "attachment.create")...))
	file := s.attachToPage(t, s.owner, s.page, "notes.txt", "hello")
	adding := attachmentBody("no.txt", "text/plain", 5)
	// Adding needs the right to edit and that to attach. Seeing needs the page alone.
	for _, token := range []string{reader, editor, sender} {
		s.requirePageFiles(t, token, s.page, -1, "notes.txt")
		s.requirePageFile(t, token, s.page, file.ID, "hello")
		seen := a.audited(t)
		s.onFile(t, token, "POST", s.page, "", adding, 403, "AUTH_FORBIDDEN")
		requireAudit(t, a, seen, "page.attach", "failure AUTH_FORBIDDEN "+s.w.ID+` {"page_id": "`+s.page.ID+`"}`)
	}
	for _, c := range []struct {
		token, code string
		status      int
	}{{other.owner, "NOT_FOUND", 404}, {a.token, "AUTH_FORBIDDEN", 403}, {"", "AUTH_UNAUTHENTICATED", 401}} {
		s.onFile(t, c.token, "GET", s.page, "", "", c.status, c.code)
		s.onFile(t, c.token, "POST", s.page, "", adding, c.status, c.code)
		s.onFile(t, c.token, "POST", s.page, "/"+file.ID+"/download-link", "", c.status, c.code)
	}

	// The people selected for a page need no role, and only what they were given.
	s.share(t, s.owner, s.page, "restricted", []string{selecting(guestID, "page.edit")}, 200, "")
	s.requirePageFiles(t, reader, s.page, 1048571, "notes.txt")
	u := decoded[upload](t, s.onFile(t, reader, "POST", s.page, "", attachmentBody("guest.txt", "text/plain", 5), 201, ""))
	u.send(t, "guest")
	for _, token := range []string{editor, s.member} {
		s.onFile(t, token, "GET", s.page, "", "", 404, "NOT_FOUND")
		s.onFile(t, token, "POST", s.page, "/"+file.ID+"/download-link", "", 404, "NOT_FOUND")
	}
	s.share(t, s.owner, s.page, "restricted", []string{selecting(guestID)}, 200, "")
	s.onFile(t, reader, "POST", s.page, "/"+u.ID+"/confirmation", "", 403, "AUTH_FORBIDDEN")
	s.requirePageFile(t, reader, s.page, file.ID, "hello")
	s.onFile(t, reader, "DELETE", s.page, "/"+u.ID, "", 204, "")
	s.share(t, s.owner, s.page, "restricted", nil, 200, "")
	s.onFile(t, reader, "POST", s.page, "/"+file.ID+"/download-link", "", 404, "NOT_FOUND")
	s.onFile(t, reader, "GET", s.page, "", "", 404, "NOT_FOUND")
	s.requirePageFiles(t, s.owner, s.page, 1048571, "notes.txt")
}

func testPageFileLifecycle(t *testing.T, a identityAdmin, store support.Storage) {
	s := a.newPageTeam(t, "content-lifecycle")
	next, _ := s.team.project(t, s.owner, "NEXT", "", 201, "")
	below, outside := s.newPage(t, s.owner, "Below", inPage(s.page)), s.newPage(t, s.owner, "Outside", inProject(next))
	file, inner := s.attachToPage(t, s.owner, s.page, "notes.txt", "hello"), s.attachToPage(t, s.owner, below, "inner.txt", "inner")
	keys := []string{a.state.PageObjectKey(t, file.ID), a.state.PageObjectKey(t, inner.ID)}
	s.shift(t, s.owner, s.page, inProject(next), 200, "")
	s.requirePageFile(t, s.owner, s.page, file.ID, "hello")

	deletion := s.discard(t, s.owner, "page", s.page.ID)
	s.onFile(t, s.owner, "GET", s.page, "", "", 404, "NOT_FOUND")
	s.onFile(t, s.owner, "POST", below, "/"+inner.ID+"/download-link", "", 404, "NOT_FOUND")
	// The cleanup takes the file of a purged page and leaves those that can come back.
	dropped := s.newPage(t, s.owner, "Dropped", inProject(next))
	gone := a.state.PageObjectKey(t, s.attachToPage(t, s.owner, dropped, "gone.txt", "gone").ID)
	s.purge(t, s.owner, s.discard(t, s.owner, "page", dropped.ID), 204, "")
	awaitGone(t, store, gone)
	s.requirePageFiles(t, s.owner, outside, 1048566)
	requireBytes(t, store, keys[0], "hello")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requirePageFile(t, s.owner, s.page, file.ID, "hello")
	s.requirePageFile(t, s.owner, below, inner.ID, "inner")

	s.purge(t, s.owner, s.discard(t, s.owner, "page", s.page.ID), 204, "")
	for _, key := range keys {
		awaitGone(t, store, key)
	}
	support.Poll(t, reclaimLimit, "the room of the files", func() bool {
		return decoded[attachments](t, s.onFile(t, s.owner, "GET", outside, "", "", 200, "")).Limits.AvailableBytes == 1048576
	})
}
