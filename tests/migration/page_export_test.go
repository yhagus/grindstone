package migration_test

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/ledongthuc/pdf"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
)

// testPageExports downloads pages as Markdown and PDF.
func testPageExports(t *testing.T) {
	startStorage(t)
	settings := append([]string{"WEB_APP_URL=https://app.example.test", "STORAGE_MAX_FILE_MB=4", "STORAGE_ALLOWED_TYPES=text/plain,image/png,image/jpeg,image/gif,image/webp,image/avif"}, generousLimits...)
	addr, _, _ := startServer(t, settings...)
	a := newRoleAdmin(t, addr)
	t.Run("nodes", func(t *testing.T) { testExportedNodes(t, a) })
	t.Run("tables", func(t *testing.T) { testExportedTables(t, a) })
	t.Run("lists", func(t *testing.T) { testExportedLists(t, a) })
	t.Run("headings", func(t *testing.T) { testExportedHeadings(t, a) })
	t.Run("references", func(t *testing.T) { testExportedReferences(t, a) })
	t.Run("images", func(t *testing.T) { testExportedImages(t, a) })
	t.Run("present content", func(t *testing.T) { testExportedEdits(t, a) })
	t.Run("access", func(t *testing.T) { testExportAccess(t, a) })
	t.Run("markup in texts", func(t *testing.T) { testExportedMarkup(t, a) })
	t.Run("scripts", func(t *testing.T) { testExportedScripts(t, a) })
	t.Run("file", func(t *testing.T) { testExportedFile(t, a) })
	t.Run("language", func(t *testing.T) { testExportLanguage(t, a) })
	t.Run("limits", func(t *testing.T) { testExportLimits(t, a) })
}

// exportPage downloads the page in a format as the owner of token.
func (s team) exportPage(t *testing.T, base, token string, p wikiPage, format string) (*http.Response, []byte) {
	t.Helper()
	res, body := send(t, "GET", base+"/api/v1/"+s.path("pages/"+p.ID+"/export?format="+format), "", "Authorization", "Bearer "+token)
	expect(t, res, body, 200, "")
	return res, body
}

// requireExportRefused asks for both formats.
func (s team) requireExportRefused(t *testing.T, token string, p wikiPage, status int, code string) {
	t.Helper()
	for _, format := range []string{"markdown", "pdf"} {
		apiHTTP(t, s.base, "GET", s.path("pages/"+p.ID+"/export?format="+format), "", token, status, code)
	}
}

func (s team) requireMarkdown(t *testing.T, token string, p wikiPage, want string) {
	t.Helper()
	if _, got := s.exportPage(t, s.base, token, p, "markdown"); string(got) != want {
		t.Errorf("the Markdown is\n%s\nwant\n%s", got, want)
	}
}

// readPDF opens a document and returns the text on its pages as a person can select it, in lines without
// the spaces around them.
func readPDF(t *testing.T, body []byte) (*pdf.Reader, []string) {
	t.Helper()
	doc, err := pdf.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatalf("the PDF does not open: %v", err)
	}
	var lines []string
	for i := range doc.NumPage() {
		text, err := doc.Page(i + 1).GetPlainText(nil)
		if err != nil {
			t.Fatal(err)
		}
		for line := range strings.SplitSeq(text, "\n") {
			if line = strings.TrimSpace(line); line != "" {
				lines = append(lines, line)
			}
		}
	}
	return doc, lines
}

// requirePDF compares the text of the PDF with the lines.
func (s team) requirePDF(t *testing.T, token string, p wikiPage, want ...string) {
	t.Helper()
	_, body := s.exportPage(t, s.base, token, p, "pdf")
	if _, got := readPDF(t, body); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the PDF says\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func testExportedTables(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "export-tables")
	cell := func(kind, attrs, blocks string) string {
		return `{"type":"` + kind + `","attrs":{` + attrs + `},"content":[` + blocks + `]}`
	}
	row := func(cells ...string) string {
		return `{"type":"tableRow","content":[` + strings.Join(cells, ",") + `]}`
	}
	table := func(rows ...string) string { return `{"type":"table","content":[` + strings.Join(rows, ",") + `]}` }
	merged := s.newPage(t, s.owner, "Merged", inProject(s.project))
	s.openEditor(t, a.base, s.owner, merged).save(t, nodes(t, table(
		row(cell("tableHeader", `"align":"right"`, words("Region")), cell("tableHeader", `"colspan":2,"align":"center"`, words("Sales"))),
		row(cell("tableCell", `"rowspan":2`, words("North")), cell("tableCell", ``, words("May")), cell("tableCell", ``, words("12 | 13"))),
		row(cell("tableCell", ``, words("June")), cell("tableCell", ``, words("14")+","+
			`{"type":"bulletList","content":[{"type":"listItem","content":[`+words("one")+`]},{"type":"listItem","content":[`+words("two")+`]}]}`)),
	)))
	s.requireMarkdown(t, s.owner, merged, `# Merged

| Region | Sales |  |
| --: | :-: | --- |
| North | May | 12 \| 13 |
|  | June | 14 <br> • one <br> • two |
`)
	s.requirePDF(t, s.owner, merged, "Merged", "Region", "Sales", "North", "May", "12 | 13", "June", "14", "•", "one", "•", "two", "1 / 1")

	// Without a header row Markdown still has one, and the header of a row is bold.
	sides := s.newPage(t, s.owner, "Sides", inProject(s.project))
	s.openEditor(t, a.base, s.owner, sides).save(t, nodes(t, table(
		row(cell("tableHeader", ``, words("Owner")), cell("tableCell", ``, words("Ada"))),
		row(cell("tableHeader", ``, words("State")), cell("tableCell", ``, words("Open"))))+`,`+table(row(), row())))
	s.requireMarkdown(t, s.owner, sides, `# Sides

|  |  |
| --- | --- |
| **Owner** | Ada |
| **State** | Open |
`)
	s.requirePDF(t, s.owner, sides, "Sides", "Owner", "Ada", "State", "Open", "1 / 1")

	// A table with more columns than fit on paper goes below each other.
	var headers, cells []string
	for _, name := range strings.Fields("a b c d e f g h i j k l m n") {
		headers = append(headers, cell("tableHeader", ``, words(name)))
		cells = append(cells, cell("tableCell", ``, words(name+name)))
	}
	wide := s.newPage(t, s.owner, "Wide", inProject(s.project))
	s.openEditor(t, a.base, s.owner, wide).save(t, nodes(t, table(row(headers...), row(cells...))))
	_, body := s.exportPage(t, a.base, s.owner, wide, "pdf")
	if _, lines := readPDF(t, body); !strings.Contains(strings.Join(lines, "\n"), "Row 2, column 14\nnn") {
		t.Errorf("the wide table says %q, want nn in row 2, column 14", lines)
	}

	// A row that is higher than a page goes on with the next.
	var paragraphs []string
	for range 120 {
		paragraphs = append(paragraphs, words("line"))
	}
	long := s.newPage(t, s.owner, "Long", inProject(s.project))
	s.openEditor(t, a.base, s.owner, long).save(t, nodes(t, table(row(cell("tableCell", `"rowspan":2`, strings.Join(paragraphs, ",")), cell("tableCell", ``, words("beside"))),
		row(cell("tableCell", ``, words("below"))))))
	_, body = s.exportPage(t, a.base, s.owner, long, "pdf")
	doc, lines := readPDF(t, body)
	if got := strings.Count(strings.Join(lines, "\n"), "line"); got != 120 || doc.NumPage() < 3 || lines[len(lines)-2] != "below" {
		t.Errorf("the long table has %d lines on %d pages and ends with %q, want 120 on 3 or more, then below", got, doc.NumPage(), lines[len(lines)-2:])
	}
}

// testExportedHeadings ends a sheet with room for a heading and the gap after it, but not for what follows.
func testExportedHeadings(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "export-headings")
	filled := make([]string, 29)
	for i := range filled {
		filled[i] = words("line")
	}
	heading := func(text string) string {
		return `{"type":"heading","attrs":{"level":6},"content":[{"type":"text","text":"` + text + `"}]}`
	}
	item := func(blocks string) string { return `{"type":"listItem","content":[` + blocks + `]}` }
	for _, c := range []struct{ name, blocks, want string }{
		{"Paragraph", heading("Costs") + "," + words("follow"), "Costs follow 2 / 2"},
		{"Quotation", `{"type":"blockquote","content":[` + heading("Costs") + "," + words("follow") + `]}`, "Costs follow 2 / 2"},
		{"List", `{"type":"bulletList","content":[` + item(heading("Costs")) + "," + item(words("follow")) + `]}`, "• Costs • follow 2 / 2"},
	} {
		p := s.newDocument(t, c.name, strings.Join(filled, ",")+","+c.blocks)
		_, body := s.exportPage(t, a.base, s.owner, p, "pdf")
		doc, lines := readPDF(t, body)
		first := slices.Index(lines, "1 / 2")
		if doc.NumPage() != 2 || first < 0 || lines[first-1] != "line" || strings.Join(lines[first+1:], " ") != c.want {
			t.Errorf("%s: the PDF has %d pages that end with %q, want the heading on the second", c.name, doc.NumPage(), lines[len(lines)-5:])
		}
	}
}

// newDocument is a page with these blocks.
func (s pageTeam) newDocument(t *testing.T, title, blocks string) wikiPage {
	t.Helper()
	p := s.newPage(t, s.owner, title, inProject(s.project))
	s.openEditor(t, s.base, s.owner, p).save(t, nodes(t, blocks))
	return p
}

// titled is an empty page with any title.
func (s pageTeam) titled(t *testing.T, title string) wikiPage {
	t.Helper()
	return s.rewrite(t, s.owner, s.newPage(t, s.owner, "Page", inProject(s.project)), `"title":`+jsonOf(title), 200, "")
}

// plain is a text without marks, and withMark one with a mark.
func plain(text string) string { return `{"type":"text","text":` + jsonOf(text) + `}` }
func withMark(text string, marks ...string) string {
	for i, mark := range marks {
		if !strings.HasPrefix(mark, "{") {
			marks[i] = `{"type":"` + mark + `"}`
		}
	}
	return `{"type":"text","text":` + jsonOf(text) + `,"marks":[` + strings.Join(marks, ",") + `]}`
}
func linkTo(address string) string {
	return `{"type":"link","attrs":{"href":` + jsonOf(address) + `}}`
}

func testExportedNodes(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "export-nodes")
	p := s.newDocument(t, "Release plan", `{"type":"heading","attrs":{"level":2},"content":[`+plain("Goals")+`]},`+
		inLine(plain("Ship "), withMark("early", "bold"), plain(" and "), withMark("often", "italic"), plain(", not "), withMark("never", "strike"),
			plain(". See "), withMark("the guide", linkTo("https://docs.example.test/a?b=1&c=2")), plain(" and run "), withMark("make up", "code"), plain("."), `{"type":"hardBreak"}`,
			plain("Second "), withMark("line", "underline"))+`,
		{"type":"blockquote","content":[`+words("Quoted")+`,`+words("Twice")+`]},
		{"type":"callout","attrs":{"kind":"warning"},"content":[`+words("Careful")+`]},
		{"type":"details","attrs":{"open":false},"content":[{"type":"detailsSummary","content":[`+plain("More")+`]},{"type":"detailsContent","content":[`+words("Hidden at first")+`]}]},
		{"type":"codeBlock","attrs":{"language":"go"},"content":[`+plain("func main() {\n\tprintln(\"```\")\n}")+`]},
		{"type":"horizontalRule"},
		{"type":"diagram","content":[`+plain("graph TD\nA --> B")+`]},`+words("End"))
	s.requireMarkdown(t, s.owner, p, `# Release plan

## Goals

Ship **early** and *often*, not ~~never~~. See [the guide](https://docs.example.test/a?b=1&amp;c=2) and run `+"`make up`"+`.\
Second line

> Quoted
>
> Twice

> [!WARNING]
> Careful

**▾ More**

> Hidden at first

`+"````go\nfunc main() {\n\tprintln(\"```\")\n}\n````"+`

___

*Diagram, shown as its source:*

`+"```mermaid\ngraph TD\nA --> B\n```"+`

End
`)
	s.requirePDF(t, s.owner, p, "Release plan", "Goals", "Ship", "early", "and", "often", ", not", "never", ". See", "the guide", "and run", "make up", ".",
		"Second", "line", "Quoted", "Twice", "Warning", "Careful", "▾ More", "Hidden at first", "func main() {", "println(\"```\")", "}",
		"Diagram, shown as its source:", "graph TD", "A --> B", "End", "1 / 1")
	// A page that nobody wrote on is a title.
	s.requireMarkdown(t, s.owner, s.page, "# Plan\n")
	s.requirePDF(t, s.owner, s.page, "Plan", "1 / 1")
}

func testExportedLists(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "export-lists")
	item := func(blocks ...string) string {
		return `{"type":"listItem","content":[` + strings.Join(blocks, ",") + `]}`
	}
	list := func(kind, attrs string, items ...string) string {
		return `{"type":"` + kind + `","attrs":{` + attrs + `},"content":[` + strings.Join(items, ",") + `]}`
	}
	task := func(checked, text string, below ...string) string {
		return `{"type":"taskItem","attrs":{"checked":` + checked + `},"content":[` + strings.Join(append([]string{words(text)}, below...), ",") + `]}`
	}
	p := s.newDocument(t, "Lists", list("orderedList", `"start":9`, item(words("nine"), list("bulletList", "", item(words("below")), item(words("beside"), list("orderedList", "", item(words("deep")))))), item(words("ten"), words("more")))+`,`+
		list("bulletList", "", item(words("first list")))+`,`+list("bulletList", "", item(words("second list")), item())+`,`+
		list("taskList", "", task("true", "done", list("taskList", "", task("false", "open")))))
	s.requireMarkdown(t, s.owner, p, `# Lists

9. nine
   - below
   - beside
     1. deep

10. ten

    more

- first list

* second list
*

- [x] done
  - [ ] open
`)
	s.requirePDF(t, s.owner, p, "Lists", "9.", "nine", "•", "below", "•", "beside", "1.", "deep", "10.", "ten", "more", "•", "first list", "•", "second list", "•",
		"☑", "done", "☐", "open", "1 / 1")
}

// contents returns everything in a file: its bytes, and those of each compressed part of a PDF.
func contents(t *testing.T, file []byte) []byte {
	t.Helper()
	all := slices.Clone(file)
	for _, found := range regexp.MustCompile(`(?s)stream\r?\n(.*?)endstream`).FindAllSubmatch(file, -1) {
		if r, err := zlib.NewReader(bytes.NewReader(found[1])); err == nil {
			part, _ := io.ReadAll(r) // the line end after a part is no part of it
			all = append(all, part...)
		}
	}
	return all
}

// holds reports whether a file has the text, also in the encoding of text in a PDF.
func holds(file []byte, text string) bool {
	var encoded []byte
	for _, unit := range utf16.Encode([]rune(text)) {
		encoded = binary.BigEndian.AppendUint16(encoded, unit)
	}
	return bytes.Contains(file, []byte(text)) || bytes.Contains(file, encoded)
}

func testExportedReferences(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "export-references", "EXREF")
	docs, internal := s.folder(t, s.project, "Docs", ""), s.folder(t, s.project, "Internal", "")
	guest := s.roles(t)["Guest"]
	readerID, reader := s.member(t, "export-reader")
	s.assign(t, docs.ID, readerID, guest)
	hiddenID, _ := s.member(t, "export-blind")
	plan := s.newPage(t, s.owner, "Plan", inFolder(docs))
	shown, secret := s.newPage(t, s.owner, "Shown", inFolder(docs)), s.newPage(t, s.owner, "Secret page", inFolder(internal))
	item := s.newItem(t, s.list.ID, "Secret work", "")
	own, foreign := s.attachToPage(t, s.owner, plan, "notes.txt", "hello"), s.attachToPage(t, s.owner, secret, "secret.txt", "classified")
	s.openEditor(t, a.base, s.owner, plan).save(t, nodes(t, inLine(refer("mention", readerID), plain(" "), refer("mention", hiddenID), plain(" "),
		refer("pageReference", shown.ID), plain(" "), refer("pageReference", secret.ID), plain(" "), refer("workItemReference", item.ID))+`,`+
		media("file", own.ID)+`,`+media("file", foreign.ID)+`,{"type":"image","attrs":{"attachmentId":"`+foreign.ID+`","alt":"the secret map"}},{"type":"video","attrs":{"attachmentId":"`+unknownID+`"}}`))
	at := "https://app.example.test/export-references/"
	s.requireMarkdown(t, s.owner, plan, `# Plan

\@export-reader (not available) [Shown](`+at+`pages/`+shown.ID+`) [Secret page](`+at+`pages/`+secret.ID+`) [`+item.Key+` Secret work](`+at+`work-items/`+item.Key+`)

File: [notes.txt](`+at+`pages/`+plan.ID+`)

File: (not available)

Image: (not available)

Video: (not available)
`)
	s.requireMarkdown(t, reader, plan, `# Plan

\@export-reader (not available) [Shown](`+at+`pages/`+shown.ID+`) (not available) (not available)

File: [notes.txt](`+at+`pages/`+plan.ID+`)

File: (not available)

Image: (not available)

Video: (not available)
`)
	s.requirePDF(t, reader, plan, "Plan", "@export-reader (not available)", "Shown", "(not available) (not available)", "File:", "notes.txt", "File: (not available)",
		"Image: (not available)", "Video: (not available)", "1 / 1")
	for _, format := range []string{"markdown", "pdf"} {
		_, whole := s.exportPage(t, a.base, s.owner, plan, format)
		_, limited := s.exportPage(t, a.base, reader, plan, format)
		whole, limited = contents(t, whole), contents(t, limited)
		// The owner has them, so the search can find them.
		for _, part := range []string{"Secret page", secret.ID, item.Key + " Secret work"} {
			if !holds(whole, part) {
				t.Errorf("the %s of the owner lacks %q", format, part)
			}
		}
		for _, part := range []string{"Secret", secret.ID, item.ID, item.Key, "export-blind", hiddenID, "secret.txt", foreign.ID, "secret map", "classified", unknownID, "X-Amz"} {
			if holds(limited, part) {
				t.Errorf("the %s tells the reader %q", format, part)
			}
		}
	}

	// Each export asks anew.
	s.assign(t, internal.ID, readerID, guest)
	s.rewrite(t, s.owner, s.open(t, s.owner, secret, 200, ""), `"title":"Open now"`, 200, "")
	if _, got := s.exportPage(t, a.base, reader, plan, "markdown"); !strings.Contains(string(got), "[Open now]("+at+"pages/"+secret.ID+")") {
		t.Errorf("the reader who may open the page now gets\n%s", got)
	}
	s.replace(t, s.owner, internal.ID, readerID, nil, []workspaceRole{guest}, 200, "")
	for _, format := range []string{"markdown", "pdf"} {
		if _, got := s.exportPage(t, a.base, reader, plan, format); holds(contents(t, got), "Open now") || holds(contents(t, got), secret.ID) {
			t.Errorf("the %s names a page after its grant was revoked", format)
		}
	}
}

// attachImage sends bytes of the media type to the page.
func (s team) attachImage(t *testing.T, p wikiPage, name, contentType string, body []byte) attachment {
	t.Helper()
	u := decoded[upload](t, s.onFile(t, s.owner, "POST", p, "", attachmentBody(name, contentType, len(body)), 201, ""))
	u.send(t, string(body))
	return decoded[attachment](t, s.onFile(t, s.owner, "POST", p, "/"+u.ID+"/confirmation", "", 200, ""))
}

// painted is an image in one color, with a transparent half when clear is set.
func painted(width, height int, c color.Color, clear bool) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			if !clear || x < width/2 {
				img.Set(x, y, c)
			}
		}
	}
	return img
}

func encodedPNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// imagesIn returns the size in pixels of each image on the pages.
func imagesIn(doc *pdf.Reader) []image.Point {
	var sizes []image.Point
	for i := range doc.NumPage() {
		objects := doc.Page(i + 1).Resources().Key("XObject")
		for _, name := range objects.Keys() {
			if object := objects.Key(name); object.Key("Subtype").Name() == "Image" {
				sizes = append(sizes, image.Pt(int(object.Key("Width").Int64()), int(object.Key("Height").Int64())))
			}
		}
	}
	slices.SortFunc(sizes, func(a, b image.Point) int { return a.X - b.X })
	return slices.Compact(sizes)
}

func testExportedImages(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "export-images")
	var photo, animation bytes.Buffer
	if err := jpeg.Encode(&photo, painted(60, 30, color.RGBA{200, 0, 0, 255}, false), nil); err != nil {
		t.Fatal(err)
	}
	if err := gif.Encode(&animation, painted(50, 25, color.RGBA{0, 0, 200, 255}, false), nil); err != nil {
		t.Fatal(err)
	}
	// The camera was held upright, and noted that and where it was.
	exif := "Exif\x00\x00MM\x00\x2a\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00\x00\x00\x00\x00at home"
	turned := slices.Concat(photo.Bytes()[:2], []byte{0xFF, 0xE1, 0, byte(len(exif) + 2)}, []byte(exif), photo.Bytes()[2:])
	drawing := s.attachImage(t, s.page, "map.png", "image/png", encodedPNG(t, painted(40, 20, color.RGBA{0, 200, 0, 255}, true)))
	portrait := s.attachImage(t, s.page, "photo.jpg", "image/jpeg", turned)
	moving := s.attachImage(t, s.page, "moving.gif", "image/gif", animation.Bytes())
	broken := s.attachImage(t, s.page, "broken.png", "image/png", []byte("no image"))
	s.openEditor(t, a.base, s.owner, s.page).save(t, nodes(t, `{"type":"image","attrs":{"attachmentId":"`+drawing.ID+`","alt":"The way","width":200}},`+
		media("image", portrait.ID)+`,`+media("image", moving.ID)+`,`+media("image", broken.ID)+`,`+media("image", drawing.ID)+`,`+words("After")))
	at := "https://app.example.test/export-images/pages/" + s.page.ID
	s.requireMarkdown(t, s.member, s.page, `# Plan

Image: [map.png](`+at+`) (The way)

Image: [photo.jpg](`+at+`)

Image: [moving.gif](`+at+`)

Image: [broken.png](`+at+`)

Image: [map.png](`+at+`)

After
`)
	_, body := s.exportPage(t, a.base, s.member, s.page, "pdf")
	doc, lines := readPDF(t, body)
	if want := []string{"Plan", "The way", "Image:", "broken.png", "– cannot be shown here", "After", "1 / 1"}; !slices.Equal(lines, want) {
		t.Errorf("the PDF says %q, want %q", lines, want)
	}
	// The photo stands upright, and an image that is there twice is stored once.
	if got, want := imagesIn(doc), []image.Point{{X: 30, Y: 60}, {X: 40, Y: 20}, {X: 50, Y: 25}}; !slices.Equal(got, want) {
		t.Errorf("the PDF has the images %v, want %v", got, want)
	}
	if holds(contents(t, body), "at home") {
		t.Error("the PDF tells where the photo was taken")
	}
	// The files do not hold the images of the page for whoever may not open it.
	s.share(t, s.owner, s.page, "private", nil, 200, "")
	s.requireExportRefused(t, s.member, s.page, 404, "NOT_FOUND")
	s.onFile(t, s.member, "POST", s.page, "/"+drawing.ID+"/download-link", "", 404, "NOT_FOUND")
}

func testExportedEdits(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "export-edits")
	e := s.openEditor(t, a.base, s.member, s.page)
	e.save(t, paragraph("first"))
	s.requireMarkdown(t, s.owner, s.page, "# Plan\n\nfirst\n")
	e.save(t, typed(0, 0, "saved by another person, "))
	s.requireMarkdown(t, s.owner, s.page, "# Plan\n\nsaved by another person, first\n")
	s.requirePDF(t, s.owner, s.page, "Plan", "saved by another person, first", "1 / 1")
	e.save(t, erased(0, 0, 25))
	s.rewrite(t, s.owner, s.page, `"title":"New plan"`, 200, "")
	s.requireMarkdown(t, s.owner, s.page, "# New plan\n\nfirst\n")
	// An export changes nothing.
	s.requireContent(t, s.page, 3, "first")
}

func testExportAccess(t *testing.T, a identityAdmin) {
	s, other := a.newPageTeam(t, "export-access"), a.newPageTeam(t, "export-access-other")
	s.openEditor(t, a.base, s.owner, s.page).save(t, paragraph("inside"))
	_, stranger := s.team.member(t, "export-access-none")
	_, guest := s.team.member(t, "export-access-guest", s.roles(t)["Guest"])
	s.requireMarkdown(t, guest, s.page, "# Plan\n\ninside\n")
	s.requirePDF(t, guest, s.page, "Plan", "inside", "1 / 1")
	s.requireExportRefused(t, stranger, s.page, 404, "NOT_FOUND")
	s.requireExportRefused(t, other.owner, s.page, 404, "NOT_FOUND")
	s.requireExportRefused(t, a.token, s.page, 403, "AUTH_FORBIDDEN")
	s.requireExportRefused(t, "", s.page, 401, "AUTH_UNAUTHENTICATED")
	s.requireExportRefused(t, s.owner, wikiPage{ID: unknownID}, 404, "NOT_FOUND")
	for _, query := range []string{"", "?format=html"} {
		b, _ := apiHTTP(t, a.base, "GET", s.path("pages/"+s.page.ID+"/export"+query), "", s.owner, 400, "VALIDATION_FAILED")
		requireFields(t, b, "format")
	}

	s.share(t, s.owner, s.page, "restricted", []string{selecting(s.memberID, "page.view")}, 200, "")
	s.requireExportRefused(t, guest, s.page, 404, "NOT_FOUND")
	s.requireMarkdown(t, s.member, s.page, "# Plan\n\ninside\n")
	s.share(t, s.owner, s.open(t, s.owner, s.page, 200, ""), "private", nil, 200, "")
	s.requireExportRefused(t, s.member, s.page, 404, "NOT_FOUND")
	s.requireMarkdown(t, s.owner, s.page, "# Plan\n\ninside\n")

	aside := s.archive(t, s.owner, s.refreshed(t, s.project), true, 200, "")
	s.requireMarkdown(t, s.owner, s.page, "# Plan\n\ninside\n")
	s.archive(t, s.owner, aside, false, 200, "")
	deletion := s.discard(t, s.owner, "page", s.page.ID)
	s.requireExportRefused(t, s.owner, s.page, 404, "NOT_FOUND")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireMarkdown(t, s.owner, s.page, "# Plan\n\ninside\n")
}

// testExportedMarkup exports texts that look like Markdown and HTML, and reads the file as a viewer would.
func testExportedMarkup(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "export-markup")
	for _, c := range []struct{ name, blocks, html string }{
		{"html", words("<script>alert(1)</script> &lt; &#60; <!-- x"), "<p>&lt;script&gt;alert(1)&lt;/script&gt; &amp;lt; &amp;#60; &lt;!-- x</p>\n"},
		{"a link", words("[x](javascript:alert(1)) ![y](http://z.test/i) <javascript:alert(1)> [r]: /u"),
			"<p>[x](javascript:alert(1)) ![y](http://z.test/i) &lt;javascript:alert(1)&gt; [r]: /u</p>\n"},
		{"an address", words("https://evil.test www.evil.test me@evil.test"), "<p>https://evil.test www.evil.test me@evil.test</p>\n"},
		{"emphasis", words("*a* _b_ **c** ~~d~~ `e`"), "<p>*a* _b_ **c** ~~d~~ `e`</p>\n"},
		{"blocks", words("# a") + "," + words("- b") + "," + words("1. c") + "," + words("> d") + "," + words("---") + "," + words("    e") + "," + words("+ f") + "," + words("| g | h |") + "," + words("~~~"),
			"<p># a</p>\n<p>- b</p>\n<p>1. c</p>\n<p>&gt; d</p>\n<p>---</p>\n<p>e</p>\n<p>+ f</p>\n<p>| g | h |</p>\n<p>~~~</p>\n"},
		{"lines", inLine(plain("a\n\n# b\r- c")) + "," + inLine(plain("d"), `{"type":"hardBreak"}`, plain("# e"), `{"type":"hardBreak"}`, plain("===")),
			"<p>a  # b - c</p>\n<p>d<br>\n# e<br>\n===</p>\n"},
		{"split texts", inLine(plain("!"), withMark("x", linkTo("https://a.test/(b)")), plain(" 1"), withMark(". &", "underline"), plain("lt; ["), withMark("y]", "underline"), plain("(z)")),
			"<p>!<a href=\"https://a.test/%28b%29\">x</a> 1. &amp;lt; [y](z)</p>\n"},
		{"code", inLine(withMark("` a|b \\`", "code")) + `,{"type":"codeBlock","attrs":{"language":"x\"><b>"},"content":[` + plain("```\n</code>\n````") + `]}`,
			"<p><code>` a|b \\`</code></p>\n<pre><code>```\n&lt;/code&gt;\n````\n</code></pre>\n"},
		{"code in a link", inLine(withMark("a]: b", "code", linkTo("https://a.test/")), plain(",")), "<p><a href=\"https://a.test/\">a]: b</a>,</p>\n"},
		{"quote", `{"type":"blockquote","content":[` + words("[!NOTE]") + `]}`, "<blockquote>\n<p>[!NOTE]</p>\n</blockquote>\n"},
		{"task", `{"type":"bulletList","content":[{"type":"listItem","content":[` + words("[x] no task") + `]}]}`, "<ul>\n<li>[x] no task</li>\n</ul>\n"},
		{"cell", `{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableHeader","content":[` + words("a | b") + `]},{"type":"tableHeader","content":[` + inLine(withMark("c|d", "code")) + `]}]}]}`,
			"<table>\n<thead>\n<tr>\n<th>a | b</th>\n<th><code>c|d</code></th>\n</tr>\n</thead>\n</table>\n"},
		// Where Markdown cannot say it, the emphasis goes and the text stays.
		{"emphasis inside words", inLine(plain("a"), withMark("(b)", "bold"), plain("c ")) + "," + inLine(withMark(" d ", "bold"), withMark("e", "bold", "italic")), "<p>a(b)c</p>\n<p><strong>d <em>e</em></strong></p>\n"},
		{"links", inLine(withMark("home", linkTo("/start")), plain(" "), withMark("mail", linkTo("mailto:a@b.test?subject=x y")), plain(" "), withMark("odd", linkTo("https://[bad"))),
			"<p><a href=\"https://app.example.test/start\">home</a> <a href=\"mailto:a@b.test?subject=x%20y\">mail</a> odd (https://[bad)</p>\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := s.newDocument(t, "T", c.blocks)
			_, body := s.exportPage(t, a.base, s.owner, p, "markdown")
			var page bytes.Buffer
			if err := goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithRendererOptions(html.WithUnsafe())).Convert(body, &page); err != nil {
				t.Fatal(err)
			}
			if got, want := page.String(), "<h1>T</h1>\n"+c.html; got != want {
				t.Errorf("the Markdown\n%s\nreads as\n%s\nwant\n%s", body, got, want)
			}
		})
	}
	t.Run("title", func(t *testing.T) {
		p := s.titled(t, `</h1>](x) /Title (a\) *b* #`)
		s.requireMarkdown(t, s.owner, p, "# \\</h1\\>\\](x) /Title (a\\\\) \\*b\\* \\#\n")
		_, body := s.exportPage(t, a.base, s.owner, p, "pdf")
		doc, lines := readPDF(t, body)
		if want := `</h1>](x) /Title (a\) *b* #`; doc.Trailer().Key("Info").Key("Title").Text() != want || lines[0] != want {
			t.Errorf("the PDF has the title %q and begins with %q, want %q", doc.Trailer().Key("Info").Key("Title").Text(), lines[0], want)
		}
	})
}

func testExportedScripts(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "export-scripts")
	covered := s.newDocument(t, "Čeština", words("Ελληνικά Кириллица Tiếng Việt → ½")+`,`+
		inLine(withMark("Ж", "bold"), withMark("λ", "italic"), withMark("đ", "code")))
	s.requirePDF(t, s.owner, covered, "Čeština", "Ελληνικά Кириллица Tiếng Việt → ½", "Ж", "λ", "đ", "1 / 1")
	other := s.newDocument(t, "漢", words("字 مر 😀 ok"))
	s.requireMarkdown(t, s.owner, other, "# 漢\n\n字 مر 😀 ok\n")
	_, body := s.exportPage(t, a.base, s.owner, other, "pdf")
	doc, lines := readPDF(t, body)
	got := strings.Join(lines, " ")
	for _, want := range []string{"The fonts of this file lack some characters.", "[U+6F22]", "[U+5B57] [U+0645][U+0631] [U+1F600] ok"} {
		if !strings.Contains(got, want) {
			t.Errorf("the PDF says %q, want %q in it", got, want)
		}
	}
	if title := doc.Trailer().Key("Info").Key("Title").Text(); title != "漢" {
		t.Errorf("the title of the document is %q, want 漢", title)
	}
}

func testExportedFile(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "export-file")
	for title, want := range map[string]string{
		"Plan":                   `attachment; filename=Plan.`,
		`a/b\c: "d" ..`:          `attachment; filename="a-b-c- -d-.`,
		"../../etc/passwd":       `attachment; filename=-..-etc-passwd.`,
		"CON":                    `attachment; filename="page CON.`,
		"Résumé\u202egnp":        `attachment; filename*=utf-8''R%C3%A9sum%C3%A9gnp.`,
		strings.Repeat("é", 150): `attachment; filename*=utf-8''` + strings.Repeat("%C3%A9", 100) + `.`,
	} {
		p := s.titled(t, title)
		for format, kind := range map[string][2]string{"markdown": {"md", "text/markdown; charset=utf-8"}, "pdf": {"pdf", "application/pdf"}} {
			res, _ := s.exportPage(t, a.base, s.owner, p, format)
			disposition := strings.TrimSuffix(res.Header.Get("Content-Disposition"), `"`)
			if disposition != want+kind[0] {
				t.Errorf("%q has the Content-Disposition %s, want %s", title, disposition, want+kind[0])
			}
			for name, value := range map[string]string{"Content-Type": kind[1], "Cache-Control": "no-store", "X-Content-Type-Options": "nosniff"} {
				if got := res.Header.Get(name); got != value {
					t.Errorf("%s = %q, want %q", name, got, value)
				}
			}
		}
	}
}

func testExportLanguage(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "export-language")
	p := s.newDocument(t, "Rencana", media("file", unknownID))
	read := func(accept string) string {
		t.Helper()
		res, body := send(t, "GET", a.base+"/api/v1/"+s.path("pages/"+p.ID+"/export?format=markdown"), "", "Authorization", "Bearer "+s.member, "Accept-Language", accept)
		expect(t, res, body, 200, "")
		return string(body)
	}
	english, indonesian := "# Rencana\n\nFile: (not available)\n", "# Rencana\n\nBerkas: (tidak tersedia)\n"
	if got := read("id-ID"); got != indonesian {
		t.Errorf("a device in Indonesian gets %q, want %q", got, indonesian)
	}
	if got := read("fr"); got != english {
		t.Errorf("a device in French gets %q, want %q", got, english)
	}
	apiHTTP(t, a.base, "PATCH", "auth/me/preferences", `{"language":"id"}`, s.member, 200, "")
	if got := read("en"); got != indonesian {
		t.Errorf("who chose Indonesian gets %q, want %q", got, indonesian)
	}
}

// silentStorage accepts connections without ever answering. It announces each.
func silentStorage(t *testing.T) (address string, asked <-chan struct{}) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	connections := make(chan struct{}, 100)
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			defer connection.Close()
			connections <- struct{}{}
		}
	}()
	return "http://" + listener.Addr().String(), connections
}

func testExportLimits(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "export-limits")
	noise := image.NewGray(image.Rect(0, 0, 1200, 1000))
	random := rand.New(rand.NewPCG(1, 2))
	for i := range noise.Pix {
		noise.Pix[i] = byte(random.Uint32())
	}
	loud := s.attachImage(t, s.page, "loud.png", "image/png", encodedPNG(t, noise))
	small := s.attachImage(t, s.page, "small.png", "image/png", encodedPNG(t, painted(20, 10, color.Black, false)))
	s.openEditor(t, a.base, s.owner, s.page).save(t, nodes(t, media("image", loud.ID)+`,`+media("image", small.ID)))
	serve := func(t *testing.T, env ...string) string {
		t.Helper()
		addr, _, _ := startServer(t, append(env, generousLimits...)...)
		return "http://" + addr
	}
	refuse := func(t *testing.T, base string, p wikiPage, format string, status int, code string) {
		t.Helper()
		apiHTTP(t, base, "GET", s.path("pages/"+p.ID+"/export?format="+format), "", s.owner, status, code)
	}
	t.Run("the size of the file", func(t *testing.T) {
		base := serve(t, "PAGE_EXPORT_MAX_MB=1")
		refuse(t, base, s.page, "pdf", 409, "PAGE_EXPORT_TOO_LARGE")
		long := s.newDocument(t, "Long", words(strings.Repeat("*", 600_000)))
		refuse(t, base, long, "markdown", 409, "PAGE_EXPORT_TOO_LARGE")
		// Neither keeps the next from being written.
		s.exportPage(t, base, s.owner, s.page, "markdown")
		s.exportPage(t, base, s.owner, long, "pdf")
	})
	t.Run("the images", func(t *testing.T) {
		for name, limit := range map[string]string{"bytes": "PAGE_EXPORT_IMAGES_MB=1", "pixels": "PAGE_EXPORT_IMAGE_MEGAPIXELS=1"} {
			_, body := s.exportPage(t, serve(t, limit), s.owner, s.page, "pdf")
			doc, lines := readPDF(t, body)
			if want := []string{"Plan", "Image:", "loud.png", "– too large for this file", "1 / 1"}; !slices.Equal(lines, want) {
				t.Errorf("with a limit of %s the PDF says %q, want %q", name, lines, want)
			}
			if got := imagesIn(doc); !slices.Equal(got, []image.Point{{X: 20, Y: 10}}) {
				t.Errorf("with a limit of %s the PDF has the images %v, want the small one", name, got)
			}
		}
	})
	t.Run("at the same time", func(t *testing.T) {
		silent, asked := silentStorage(t)
		base := serve(t, "CORS_ORIGINS="+trustedOrigin, "PAGE_EXPORT_CONCURRENCY=1", "STORAGE_ENDPOINT="+silent)
		written := make(chan []byte, 1)
		go func() {
			req, err := http.NewRequestWithContext(t.Context(), "GET", base+"/api/v1/"+s.path("pages/"+s.page.ID+"/export?format=pdf"), nil)
			if err != nil {
				written <- nil
				return
			}
			req.Header.Set("Authorization", "Bearer "+s.owner)
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				written <- nil
				return
			}
			defer res.Body.Close()
			body, _ := io.ReadAll(res.Body) // a part of the file does not open
			written <- body
		}()
		<-asked
		res, body := send(t, "GET", base+"/api/v1/"+s.path("pages/"+s.page.ID+"/export?format=markdown"), "", "Authorization", "Bearer "+s.owner, "Origin", trustedOrigin)
		expect(t, res, body, 503, "PAGE_EXPORT_BUSY")
		if got := res.Header.Get("Retry-After"); got != "5" {
			t.Errorf("Retry-After = %q, want 5", got)
		}
		requireExposed(t, res)
		// Whoever may not see the page learns nothing else.
		apiHTTP(t, base, "GET", s.path("pages/"+unknownID+"/export?format=pdf"), "", s.owner, 404, "NOT_FOUND")
		// A storage that does not answer costs the images, not the file.
		_, lines := readPDF(t, <-written)
		if want := []string{"Plan", "Image:", "loud.png", "– cannot be shown here", "Image:", "small.png", "– cannot be shown here", "1 / 1"}; !slices.Equal(lines, want) {
			t.Errorf("without the storage the PDF says %q, want %q", lines, want)
		}
		res, body = send(t, "GET", base+"/api/v1/"+s.path("pages/"+s.page.ID+"/export?format=markdown"), "", "Authorization", "Bearer "+s.owner, "Origin", trustedOrigin)
		expect(t, res, body, 200, "")
		if got := res.Header.Get("Content-Disposition"); got != "attachment; filename=Plan.md" {
			t.Errorf("Content-Disposition = %q, want the name Plan.md", got)
		}
		requireExposed(t, res)
	})
	t.Run("the time", func(t *testing.T) {
		silent, _ := silentStorage(t)
		refuse(t, serve(t, "REQUEST_TIMEOUT=1s", "STORAGE_ENDPOINT="+silent), s.page, "pdf", 409, "PAGE_EXPORT_TOO_LARGE")
	})
}
