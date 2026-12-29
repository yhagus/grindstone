package export

import (
	"context"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	goldmarktext "github.com/yuin/goldmark/text"

	"grindstone/internal/biz"
)

// Markdown writes pages as GitHub Flavored Markdown. The only HTML in it are the line breaks inside the
// cells of tables, for which Markdown has nothing.
type Markdown struct {
	// WebAppURL is where links to the application lead, without a slash at its end.
	WebAppURL string
}

// Render implements biz.PageRenderer.
func (f Markdown) Render(ctx context.Context, e biz.PageExport, w io.Writer) error {
	m := markdown{page: newPage(e, f.WebAppURL), ctx: ctx, inlines: goldmark.New(goldmark.WithExtensions(extension.Strikethrough))}
	lines, err := m.blocks(e.Content.Content)
	if err != nil {
		return err
	}
	if title := m.inline([]run{{text: singleLine(e.Title)}}, " "); title != "" {
		heading := []string{"# " + title}
		if len(lines) > 0 {
			heading = append(heading, "")
		}
		lines = append(heading, lines...)
	}
	for _, line := range lines {
		if _, err := io.WriteString(w, line+"\n"); err != nil {
			return err
		}
	}
	return nil
}

type markdown struct {
	page
	// ctx is that of the one Render for which this exists.
	ctx context.Context
	// inlines checks how readers understand emphasis.
	inlines goldmark.Markdown
}

// blocks returns the lines of blocks, with an empty one between two.
func (m markdown) blocks(nodes []biz.PageNode) ([]string, error) {
	var out []string
	var former biz.PageNode
	// alternate tells the second of two lists apart from the first, which would otherwise go on.
	alternate := false
	for _, n := range nodes {
		alternate = !alternate && sameMarker(former, n)
		lines, err := m.block(n, alternate)
		if err != nil {
			return nil, err
		}
		if len(lines) == 0 {
			continue
		}
		if len(out) > 0 {
			out = append(out, "")
		}
		out, former = append(out, lines...), n
	}
	return out, nil
}

func sameMarker(a, b biz.PageNode) bool {
	bullets := func(n biz.PageNode) bool { return n.Type == "bulletList" || n.Type == "taskList" }
	return bullets(a) && bullets(b) || a.Type == "orderedList" && b.Type == "orderedList"
}

func (m markdown) block(n biz.PageNode, alternate bool) ([]string, error) {
	if err := m.ctx.Err(); err != nil {
		return nil, err
	}
	switch n.Type {
	case "paragraph":
		return m.paragraph(m.runs(n.Content)), nil
	case "heading":
		if line := m.inline(m.runs(n.Content), " "); line != "" {
			return []string{strings.Repeat("#", number(n, "level", 1)) + " " + line}, nil
		}
		return nil, nil
	case "blockquote", "detailsContent":
		return m.quote(n.Content, "")
	case "callout":
		return m.quote(n.Content, alerts[text(n, "kind")])
	case "bulletList", "orderedList", "taskList":
		return m.list(n, alternate)
	case "codeBlock":
		language := text(n, "language")
		if !languageName.MatchString(language) {
			language = ""
		}
		return fenced(source(n), language), nil
	case "diagram":
		return append(m.paragraph([]run{{text: m.diagram + ":", italic: true}}), append([]string{""}, fenced(source(n), "mermaid")...)...), nil
	case "horizontalRule":
		// Dashes and asterisks also begin the items of lists.
		return []string{"___"}, nil
	case "details":
		return m.blocks(n.Content)
	case "detailsSummary":
		return m.paragraph(summary(m.runs(n.Content))), nil
	case "table":
		return m.table(n)
	case "image", "video", "file":
		return m.paragraph(m.named(n, "")), nil
	}
	return nil, nil
}

// summary returns the title of a collapsible section, which has a sign and is bold.
func summary(title []run) []run {
	for i := range title {
		title[i].bold = true
	}
	return append([]run{{text: "▾ ", bold: true}}, title...)
}

// alerts are the callouts of GitHub, which other readers show as a quote.
var alerts = map[string]string{"info": "[!NOTE]", "success": "[!TIP]", "warning": "[!WARNING]", "danger": "[!CAUTION]", "": "[!NOTE]"}

func (m markdown) quote(content []biz.PageNode, alert string) ([]string, error) {
	lines, err := m.blocks(content)
	if err != nil {
		return nil, err
	}
	if alert != "" {
		lines = append([]string{alert}, lines...)
	}
	return m.prefixed(lines, "> ", "> ")
}

// prefixed puts first before the first line and others before the rest. Nested blocks repeat their prefixes
// in each line, so this stops before they outgrow the file.
func (m markdown) prefixed(lines []string, first, others string) ([]string, error) {
	size := 0
	out := make([]string, len(lines))
	for i, line := range lines {
		prefix := others
		if i == 0 {
			prefix = first
		}
		if out[i] = prefix + line; line == "" {
			out[i] = strings.TrimRight(prefix, " ")
		}
		if size += len(out[i]) + 1; size > m.MaxBytes {
			return nil, biz.PageExportTooLarge
		}
	}
	return out, nil
}

// maxListNumber is the largest that CommonMark reads.
const maxListNumber = 999_999_999

func (m markdown) list(n biz.PageNode, alternate bool) ([]string, error) {
	start := min(max(number(n, "start", 1), 0), maxListNumber-len(n.Content))
	loose := false
	var items [][]string
	for i, item := range n.Content {
		marker := "-"
		switch {
		case n.Type == "orderedList" && alternate:
			marker = strconv.Itoa(start+i) + ")"
		case n.Type == "orderedList":
			marker = strconv.Itoa(start+i) + "."
		case alternate:
			marker = "*"
		}
		lines, simple, err := m.item(item)
		if err != nil {
			return nil, err
		}
		loose = loose || !simple
		if lines, err = m.prefixed(lines, marker+" ", strings.Repeat(" ", len(marker)+1)); err != nil {
			return nil, err
		}
		items = append(items, lines)
	}
	var out []string
	for i, item := range items {
		if loose && i > 0 {
			out = append(out, "")
		}
		out = append(out, item...)
	}
	return out, nil
}

// item returns the lines of an item, and whether it is a line of text with nothing but lists below it.
func (m markdown) item(n biz.PageNode) (lines []string, simple bool, err error) {
	box, rest, simple := "", n.Content, true
	if n.Type == "taskItem" {
		box = "[ ] "
		if checked(n) {
			box = "[x] "
		}
	}
	if len(rest) > 0 && rest[0].Type == "paragraph" {
		lines, rest = m.paragraph(m.runs(rest[0].Content)), rest[1:]
	}
	if box != "" && len(lines) == 0 {
		lines = []string{strings.TrimSpace(box)}
	} else if box != "" {
		lines[0] = box + lines[0]
	}
	below, err := m.blocks(rest)
	if err != nil {
		return nil, false, err
	}
	if len(below) > 0 {
		// Only a list that begins with 1 can follow the text without an empty line.
		follows := func(n biz.PageNode) bool {
			return n.Type == "bulletList" || n.Type == "taskList" || n.Type == "orderedList" && number(n, "start", 1) == 1
		}
		simple = len(rest) == 1 && follows(rest[0])
		if len(lines) > 0 && !simple {
			lines = append(lines, "")
		}
		lines = append(lines, below...)
	}
	if len(lines) == 0 {
		lines = []string{""}
	}
	return lines, simple, nil
}

// languageName is what the first line of a block of code can hold without becoming anything else.
var languageName = regexp.MustCompile(`^[\w#+.\-]{1,50}$`)

func fenced(lines []string, language string) []string {
	fence := strings.Repeat("`", max(3, longestRun(strings.Join(lines, "\n"), '`')+1))
	return append(append([]string{fence + language}, lines...), fence)
}

func longestRun(text string, of rune) int {
	longest, current := 0, 0
	for _, r := range text {
		if r != of {
			current = 0
			continue
		}
		current++
		longest = max(longest, current)
	}
	return longest
}

// table returns a table with one line per row. The text of a merged cell is in the first place that the cell
// covers, and the others stay empty.
func (m markdown) table(n biz.PageNode) ([]string, error) {
	grid := arrange(n)
	if grid.columns == 0 {
		return nil, nil
	}
	rows := make([][]tableCell, grid.rows)
	aligned := make([]string, grid.columns)
	for _, c := range grid.cells {
		rows[c.row] = append(rows[c.row], c)
		if aligned[c.column] == "" {
			aligned[c.column] = text(c.node, "align")
		}
	}
	titled := true
	for _, c := range rows[0] {
		titled = titled && c.header()
	}
	var out []string
	size := 0
	add := func(line string) error {
		out = append(out, line)
		if size += len(line) + 1; size > m.MaxBytes {
			return biz.PageExportTooLarge
		}
		return m.ctx.Err()
	}
	rule := "|"
	for _, align := range aligned {
		rule += map[string]string{"left": " :-- |", "center": " :-: |", "right": " --: |", "": " --- |"}[align]
	}
	// The first row of a table in Markdown is always its header.
	if !titled {
		if err := add("|" + strings.Repeat("  |", grid.columns)); err != nil {
			return nil, err
		}
		out = append(out, rule)
	}
	for i, row := range rows {
		var line strings.Builder
		line.WriteString("|")
		column := 0
		for _, c := range row {
			line.WriteString(strings.Repeat("  |", c.column-column))
			line.WriteString(" " + m.cell(c.node, !titled || i > 0) + " |")
			column = c.column + 1
		}
		line.WriteString(strings.Repeat("  |", grid.columns-column))
		if err := add(line.String()); err != nil {
			return nil, err
		}
		if titled && i == 0 {
			out = append(out, rule)
		}
	}
	return out, nil
}

// cellBreak separates the lines in a cell. The spaces keep words apart for readers who drop HTML.
const cellBreak = " <br> "

// cell returns everything in a cell on one line. emphasized is for a header that Markdown does not know as one.
func (m markdown) cell(n biz.PageNode, emphasized bool) string {
	return strings.Join(m.flat(n.Content, emphasized && n.Type == "tableHeader"), cellBreak)
}

// flat returns blocks as lines of inline Markdown, for a place without blocks.
func (m markdown) flat(nodes []biz.PageNode, bold bool) []string {
	var out []string
	add := func(runs ...run) {
		if bold {
			for i := range runs {
				runs[i].bold = true
			}
		}
		if line := m.inline(runs, cellBreak); line != "" {
			out = append(out, line)
		}
	}
	// marked puts a sign before the first line of an item.
	marked := func(sign string, content []biz.PageNode) {
		lines := m.flat(content, bold)
		if len(lines) == 0 {
			lines = []string{""}
		}
		lines[0] = strings.TrimSpace(sign + " " + lines[0])
		out = append(out, lines...)
	}
	for _, n := range nodes {
		switch n.Type {
		case "paragraph", "heading":
			add(m.runs(n.Content)...)
		case "detailsSummary":
			add(summary(m.runs(n.Content))...)
		case "bulletList":
			for _, item := range n.Content {
				marked("•", item.Content)
			}
		case "orderedList":
			for i, item := range n.Content {
				marked(strconv.Itoa(number(n, "start", 1)+i)+".", item.Content)
			}
		case "taskList":
			for _, item := range n.Content {
				sign := "☐"
				if checked(item) {
					sign = "☑"
				}
				marked(sign, item.Content)
			}
		case "codeBlock", "diagram":
			if n.Type == "diagram" {
				add(run{text: m.diagram + ":", italic: true})
			}
			for _, line := range source(n) {
				add(run{text: singleLine(line), code: true})
			}
		case "horizontalRule":
			out = append(out, "—")
		case "image", "video", "file":
			add(m.named(n, "")...)
		case "tableRow":
			var cells []string
			for _, cell := range n.Content {
				if line := m.cell(cell, true); line != "" {
					cells = append(cells, line)
				}
			}
			if len(cells) > 0 {
				out = append(out, strings.Join(cells, " · "))
			}
		default: // Whatever else holds blocks: a quote, a callout, a section, a table.
			out = append(out, m.flat(n.Content, bold)...)
		}
	}
	return out
}

// lineBreak ends a line inside a paragraph.
const lineBreak = "\\\n"

func (m markdown) paragraph(runs []run) []string {
	joined := m.inline(runs, lineBreak)
	if joined == "" {
		return nil
	}
	lines := strings.Split(joined, "\n")
	for i, line := range lines {
		lines[i] = blockStart.ReplaceAllString(line, `$1\$2`)
	}
	return lines
}

// blockStart matches what begins another block at the start of a line, besides what escaped treats everywhere.
var blockStart = regexp.MustCompile(`^(\d{0,9})([#+\-=.)])`)

// inline returns runs as inline Markdown, with breakAs for each line break between two texts.
func (m markdown) inline(runs []run, breakAs string) string {
	marked, emphasized := joined(runs, breakAs)
	if !emphasized {
		return marked
	}
	// Markdown does not take every place for the begin or end of emphasis, for example **"a"**b. The text
	// matters more, so it goes without when signs would remain in it.
	plain := make([]run, len(runs))
	for i, r := range runs {
		plain[i] = r.unmarked()
		plain[i].code = r.code
	}
	unmarked, _ := joined(plain, breakAs)
	if m.read(marked) != m.read(unmarked) {
		return unmarked
	}
	return marked
}

// read returns the letters that a reader of a paragraph sees.
func (m markdown) read(paragraph string) string {
	source := []byte(paragraph)
	var seen strings.Builder
	_ = ast.Walk(m.inlines.Parser().Parse(goldmarktext.NewReader(source)), func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if t, ok := n.(*ast.Text); ok && entering {
			for _, r := range string(t.Segment.Value(source)) {
				if !unicode.IsSpace(r) {
					seen.WriteRune(r)
				}
			}
		}
		return ast.WalkContinue, nil
	})
	return seen.String()
}

// coalesced returns runs without those that continue the format of the former, so that what Markdown
// reads together is in one piece. Markdown has no underline.
func coalesced(runs []run) []run {
	var out []run
	for _, r := range runs {
		r.underline = false
		if last := len(out) - 1; last >= 0 && !r.lineBreak {
			continued := out[last]
			continued.text = r.text
			if continued == r {
				out[last].text += r.text
				continue
			}
		}
		out = append(out, r)
	}
	return out
}

// joined writes runs one after the other. It reports whether it used signs for emphasis.
func joined(runs []run, breakAs string) (_ string, emphasized bool) {
	var out strings.Builder
	// open are the signs whose end is still to come, and space what follows the last text.
	var open []string
	space := ""
	keep := func(wanted []string) {
		common := 0
		for common < len(open) && common < len(wanted) && open[common] == wanted[common] {
			common++
		}
		for len(open) > common {
			out.WriteString(open[len(open)-1])
			open = open[:len(open)-1]
		}
	}
	for _, r := range coalesced(runs) {
		if r.lineBreak {
			space = breakAs
			continue
		}
		body := strings.TrimSpace(r.text)
		if body == "" {
			if space == "" && r.text != "" {
				space = " "
			}
			continue
		}
		if space == "" && !strings.HasPrefix(r.text, body) {
			space = " "
		}
		var wanted []string
		for _, mark := range []struct {
			on   bool
			sign string
		}{{r.bold, "**"}, {r.italic, "*"}, {r.strike, "~~"}} {
			if mark.on {
				wanted, emphasized = append(wanted, mark.sign), true
			}
		}
		keep(wanted)
		if out.Len() > 0 {
			out.WriteString(space)
		}
		for _, sign := range wanted[len(open):] {
			out.WriteString(sign)
			open = append(open, sign)
		}
		written := escaped(body)
		// The brackets of a link come before code for some readers, and so does an address behind a word.
		misread := r.link != "" && strings.Contains(body, "]") || space == "" && out.Len() > 0 && strings.Contains(body, "@")
		if r.code && !misread {
			written = codeSpan(body, breakAs == cellBreak)
		}
		if r.link != "" {
			written = "[" + written + "](" + destination(r.link) + ")"
		}
		out.WriteString(written)
		if space = ""; !strings.HasSuffix(r.text, body) {
			space = " "
		}
	}
	keep(nil)
	return out.String(), emphasized
}

// escaped returns text that Markdown reads as nothing but itself, inside a line.
func escaped(text string) string {
	var out strings.Builder
	runes := []rune(text)
	for i, r := range runes {
		next := rune(0)
		if i+1 < len(runes) {
			next = runes[i+1]
		}
		special := false
		switch r {
		case '\\', '`', '*', '_', '[', ']', '<', '>', '|', '~', '$', '@':
			special = true
		case '&': // A character by its name or number.
			special = next == '#' || unicode.IsLetter(next)
		case '!': // An image, with the link that can follow.
			special = next == '[' || next == 0
		case '#': // The end of a heading.
			special = i == 0 || runes[i-1] == ' '
		case ':': // An address, which becomes a link by itself.
			special = next == '/'
		case '.':
			special = i >= 3 && strings.EqualFold(string(runes[i-3:i]), "www")
		}
		if special {
			out.WriteByte('\\')
		}
		out.WriteRune(r)
	}
	return out.String()
}

// codeSpan returns text as code in a line. In a table a bar ends the cell even there.
func codeSpan(text string, inTable bool) string {
	if inTable && strings.Contains(text, "|") {
		if strings.Contains(text, `\`) {
			return escaped(text)
		}
		text = strings.ReplaceAll(text, "|", `\|`)
	}
	fence := strings.Repeat("`", longestRun(text, '`')+1)
	if strings.HasPrefix(text, "`") || strings.HasSuffix(text, "`") {
		text = " " + text + " "
	}
	return fence + text + fence
}

// destination returns an address for a link. It cannot end the link, nor hold a reference to a character that
// readers would replace.
func destination(address string) string {
	return destinations.Replace(address)
}

var destinations = strings.NewReplacer("<", "%3C", ">", "%3E", "(", "%28", ")", "%29", `\`, "%5C", "`", "%60", "|", "%7C", "*", "%2A",
	" ", "%20", "\n", "", "\r", "", "&", "&amp;")
