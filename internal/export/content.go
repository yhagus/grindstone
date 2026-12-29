package export

import (
	"net/url"
	"strings"

	"grindstone/internal/biz"
	"grindstone/internal/notice"
)

// page is what both formats need to know about the page that they write.
type page struct {
	biz.PageExport
	words
	links notice.Links
}

func newPage(e biz.PageExport, webAppURL string) page {
	return page{e, languages[e.Language], notice.Links{Base: webAppURL, Slug: e.WorkspaceSlug}}
}

// address is where the application shows the page. Files lead there as well, because a link to their
// bytes would either expire soon or outlive the access of the reader.
func (p page) address() string { return p.links.Page(p.ID) }

// run is a piece of text with one format.
type run struct {
	text                            string
	bold, italic, strike, underline bool
	code                            bool
	// link is a safe absolute address, or empty.
	link string
	// lineBreak is for a run without text that ends the line.
	lineBreak bool
}

// unmarked returns the run without marks but for the link.
func (r run) unmarked() run { return run{text: r.text, link: r.link, lineBreak: r.lineBreak} }

// runs returns inline nodes as text, with the present names of what the reader may see.
func (p page) runs(nodes []biz.PageNode) []run {
	var out []run
	for _, n := range nodes {
		switch n.Type {
		case "text":
			out = append(out, p.formatted(n)...)
		case "hardBreak":
			out = append(out, run{lineBreak: true})
		default:
			out = append(out, p.reference(n))
		}
	}
	return out
}

func (p page) formatted(n biz.PageNode) []run {
	r := run{text: singleLine(n.Text)}
	var lost string
	for _, m := range n.Marks {
		switch m.Type {
		case "bold":
			r.bold = true
		case "italic":
			r.italic = true
		case "strike":
			r.strike = true
		case "underline":
			r.underline = true
		case "code":
			r.code = true
		case "link":
			href, _ := m.Attrs["href"].(string)
			if r.link = p.absolute(href); r.link == "" && href != "" && href != n.Text {
				lost = " (" + singleLine(href) + ")"
			}
		}
	}
	if lost != "" {
		return []run{r, {text: lost}}
	}
	return []run{r}
}

// absolute returns an address that works outside the application, or nothing for one that may not be a
// link or is none.
func (p page) absolute(href string) string {
	if !biz.SafeLink(href) {
		return ""
	}
	base, err := url.Parse(p.address())
	if err != nil {
		return ""
	}
	target, err := base.Parse(strings.TrimSpace(href))
	if err != nil || !biz.SafeLink(target.String()) {
		return ""
	}
	return target.String()
}

// reference returns the name of what an inline node refers to, or the words for what the reader may not know.
func (p page) reference(n biz.PageNode) run {
	ref := p.Reference(n)
	if !ref.Available {
		return run{text: p.unavailable}
	}
	switch ref.Kind {
	case biz.PageLink:
		return run{text: singleLine(ref.Name), link: p.links.Page(ref.ID)}
	case biz.WorkItemLink:
		return run{text: ref.Key + " " + singleLine(ref.Name), link: p.links.Item(biz.ItemReference{Key: ref.Key})}
	default:
		return run{text: "@" + singleLine(ref.Name)}
	}
}

// named returns a line that names the file of a block, with reason when the reader would expect more.
func (p page) named(n biz.PageNode, reason string) []run {
	line := []run{{text: p.media(n.Type) + ": "}}
	ref := p.Reference(n)
	if !ref.Available {
		return append(line, run{text: p.unavailable})
	}
	line = append(line, run{text: singleLine(ref.Name), link: p.address()})
	if alt := alternative(n); alt != "" {
		line = append(line, run{text: " (" + alt + ")"})
	}
	if reason != "" {
		line = append(line, run{text: " – " + reason})
	}
	return line
}

// alternative returns what the author wrote for readers who do not see an image or a video.
func alternative(n biz.PageNode) string { return strings.TrimSpace(singleLine(text(n, "alt"))) }

func text(n biz.PageNode, attribute string) string {
	value, _ := n.Attrs[attribute].(string)
	return value
}

func number(n biz.PageNode, attribute string, otherwise int) int {
	switch value := n.Attrs[attribute].(type) {
	case int64:
		return int(value)
	case float64:
		return int(value)
	}
	return otherwise
}

func checked(n biz.PageNode) bool {
	value, _ := n.Attrs["checked"].(bool)
	return value
}

// source returns the plain text of a block of code or a diagram as lines.
func source(n biz.PageNode) []string {
	var all strings.Builder
	for _, child := range n.Content {
		all.WriteString(child.Text)
	}
	lines := strings.Split(strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(all.String()), "\n")
	for i, line := range lines {
		lines[i] = printable(line)
	}
	return lines
}

// singleLine returns text as a browser shows it in a paragraph: whatever ends a line there is a space.
func singleLine(text string) string {
	return printable(strings.Map(func(r rune) rune {
		switch r {
		case '\t', '\n', '\v', '\f', '\r', '\u0085', '\u2028', '\u2029':
			return ' '
		}
		return r
	}, text))
}

// printable makes control characters visible, which could otherwise do something to a terminal or a viewer.
func printable(text string) string {
	return strings.Map(func(r rune) rune {
		if r < ' ' && r != '\t' || r >= 0x7f && r <= 0x9f {
			return '\uFFFD'
		}
		return r
	}, text)
}
