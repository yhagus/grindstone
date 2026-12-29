package biz

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
)

// PageNode is a node of the content of a page, in the JSON form that the editor reads and
// writes. The root has the type "doc". Attributes that are null are absent.
type PageNode struct {
	Type    string         `json:"type"`
	Attrs   map[string]any `json:"attrs,omitempty"`
	Content []PageNode     `json:"content,omitempty"`
	Marks   []PageMark     `json:"marks,omitempty"`
	Text    string         `json:"text,omitempty"`
}

// PageMark is a format of a piece of text.
type PageMark struct {
	Type  string         `json:"type"`
	Attrs map[string]any `json:"attrs,omitempty"`
}

// ErrInvalidPageContent is wrapped by the error for content that the editor could not show. An
// editor that opens it would throw, or delete what it does not know for everybody.
var ErrInvalidPageContent = errors.New("invalid page content")

const (
	pageRoot = "doc"
	pageText = "text"
	// Groups of nodes that a pageNodeRule can name in holds.
	blockNodes  = "block"
	inlineNodes = "inline"

	// maxPageDepth is more than anybody nests, and bounds what reads the content recursively.
	maxPageDepth = 100
)

// pageNodeRule says where a node can stand and what it can have.
type pageNodeRule struct {
	// group is blockNodes, inlineNodes or empty for a node that only its parent names.
	group string
	// holds are the groups and names of the nodes that can stand inside.
	holds []string
	// plain is for text without marks.
	plain bool
	attrs map[string]pageAttribute
	// text returns what a node without content stands for in the text of the page. It never tells
	// what a reference leads to, because not every reader may know.
	text func(PageNode) string
}

// pageMarkRule says what a mark can have.
type pageMarkRule struct {
	attrs map[string]pageAttribute
	// repeatable marks can cover the same text more than once, as the editor says with
	// excludes: "".
	repeatable bool
}

// pageAttribute reports whether a value is one that the editor writes.
type pageAttribute func(value any) bool

// pageNodes and pageMarks are everything that a page can contain. They have to follow the
// extensions of the page editor in the web application: an edit with anything else is refused.
//
// A rule must only forbid what one edit can cause alone. Two valid edits that are merged can
// leave a list without items or bold code, so nothing here asks for a minimum of children or for
// marks that exclude each other. Refusing these would keep an honest editor from saving.
var (
	pageNodes = map[string]pageNodeRule{
		pageRoot:         {holds: []string{blockNodes}},
		"paragraph":      {group: blockNodes, holds: []string{inlineNodes}},
		"heading":        {group: blockNodes, holds: []string{inlineNodes}, attrs: map[string]pageAttribute{"level": wholeNumber(1, 6)}},
		"blockquote":     {group: blockNodes, holds: []string{blockNodes}},
		"bulletList":     {group: blockNodes, holds: []string{"listItem"}},
		"orderedList":    {group: blockNodes, holds: []string{"listItem"}, attrs: map[string]pageAttribute{"start": wholeNumber(math.MinInt32, math.MaxInt32), "type": shortText}},
		"listItem":       {holds: []string{blockNodes}},
		"codeBlock":      {group: blockNodes, holds: []string{pageText}, plain: true, attrs: map[string]pageAttribute{"language": shortText}},
		"horizontalRule": {group: blockNodes},
		"table":          {group: blockNodes, holds: []string{"tableRow"}},
		"tableRow":       {holds: []string{"tableCell", "tableHeader"}},
		"tableCell":      {holds: []string{blockNodes}, attrs: cellAttributes},
		"tableHeader":    {holds: []string{blockNodes}, attrs: cellAttributes},
		"taskList":       {group: blockNodes, holds: []string{"taskItem"}},
		"taskItem":       {holds: []string{blockNodes}, attrs: map[string]pageAttribute{"checked": yesOrNo}},
		"details":        {group: blockNodes, holds: []string{"detailsSummary", "detailsContent"}, attrs: map[string]pageAttribute{"open": yesOrNo}},
		"detailsSummary": {holds: []string{pageText}},
		"detailsContent": {holds: []string{blockNodes}},
		"callout":        {group: blockNodes, holds: []string{blockNodes}, attrs: map[string]pageAttribute{"kind": oneOf("info", "success", "warning", "danger")}},
		// The text of a diagram is its source, which the browser draws.
		"diagram":             {group: blockNodes, holds: []string{pageText}, plain: true},
		imageNode:             {group: blockNodes, attrs: mediaAttributes, text: alternative},
		videoNode:             {group: blockNodes, attrs: mediaAttributes, text: alternative},
		fileNode:              {group: blockNodes, attrs: map[string]pageAttribute{attachmentAttribute: resourceID}},
		mentionNode:           {group: inlineNodes, attrs: map[string]pageAttribute{referenceAttribute: resourceID, "mentionSuggestionChar": oneOf("@")}, text: func(PageNode) string { return "@" + omitted }},
		pageReferenceNode:     {group: inlineNodes, attrs: map[string]pageAttribute{referenceAttribute: resourceID}, text: func(PageNode) string { return omitted }},
		workItemReferenceNode: {group: inlineNodes, attrs: map[string]pageAttribute{referenceAttribute: resourceID}, text: func(PageNode) string { return omitted }},

		pageText:    {group: inlineNodes, text: func(n PageNode) string { return n.Text }},
		"hardBreak": {group: inlineNodes, text: func(PageNode) string { return "\n" }},
	}
	pageMarks = map[string]pageMarkRule{
		"bold": {}, "italic": {}, "strike": {}, "underline": {}, "code": {},
		"link": {attrs: map[string]pageAttribute{"href": linkAddress, "target": shortText, "rel": shortText, "class": shortText, "title": anyText}},
	}
)

// The nodes that refer to something else, and their attribute with its ID. They hold no name or
// title: that would grow stale, and tell it to readers who may not know it.
const (
	imageNode             = "image"
	videoNode             = "video"
	fileNode              = "file"
	mentionNode           = "mention"
	pageReferenceNode     = "pageReference"
	workItemReferenceNode = "workItemReference"

	attachmentAttribute = "attachmentId"
	referenceAttribute  = "id"
)

var (
	// The limit of 1000 is that of HTML for columns. The editor takes time for each cell covered.
	cellAttributes = map[string]pageAttribute{"colspan": wholeNumber(1, 1000), "rowspan": wholeNumber(1, 1000),
		"colwidth": listOf(1000, wholeNumber(0, 10000)), "align": oneOf("left", "center", "right")}
	mediaAttributes = map[string]pageAttribute{attachmentAttribute: resourceID, "alt": anyText, "width": wholeNumber(1, 10000)}
)

// alternative returns what the author wrote for readers who do not see n.
func alternative(n PageNode) string {
	text, _ := n.Attrs["alt"].(string)
	return text
}

// RepeatablePageMark reports whether the mark can cover the same text more than once.
func RepeatablePageMark(name string) bool { return pageMarks[name].repeatable }

func wholeNumber(least, most float64) pageAttribute {
	return func(value any) bool {
		var number float64
		switch value := value.(type) {
		case int64:
			number = float64(value)
		case float64:
			number = value
		default:
			return false
		}
		return number == math.Trunc(number) && number >= least && number <= most
	}
}

func yesOrNo(value any) bool {
	_, ok := value.(bool)
	return ok
}

func oneOf(values ...string) pageAttribute {
	return func(value any) bool {
		text, ok := value.(string)
		return ok && slices.Contains(values, text)
	}
}

func listOf(most int, accepts pageAttribute) pageAttribute {
	return func(value any) bool {
		list, ok := value.([]any)
		return ok && len(list) <= most && !slices.ContainsFunc(list, func(entry any) bool { return !accepts(entry) })
	}
}

// resourceID accepts an ID in the form in which the API writes it, so that equal IDs compare.
func resourceID(value any) bool {
	text, _ := value.(string)
	id, valid := canonicalID(text)
	return valid && id == text
}

func shortText(value any) bool {
	text, ok := value.(string)
	return ok && len(text) <= 200 && !strings.Contains(text, "\x00")
}

func anyText(value any) bool {
	text, ok := value.(string)
	return ok && !strings.Contains(text, "\x00")
}

// linkSchemes are those that the editor accepts in an address. Another scheme, such as
// javascript, could run code for whoever follows the link.
var linkSchemes = []string{"http", "https", "ftp", "ftps", "mailto", "tel", "callto", "sms", "cid", "xmpp"}

var (
	// ignoredInAddress are the characters that browsers and the editor skip in a scheme.
	ignoredInAddress = regexp.MustCompile(`[\x00-\x20\x{00A0}\x{1680}\x{180E}\x{2000}-\x{2029}\x{205F}\x{3000}]`)
	addressScheme    = regexp.MustCompile(`^([a-zA-Z][a-zA-Z0-9+.\-]*):`)
)

func linkAddress(value any) bool {
	if !anyText(value) {
		return false
	}
	scheme := addressScheme.FindStringSubmatch(ignoredInAddress.ReplaceAllString(value.(string), ""))
	return scheme == nil || slices.Contains(linkSchemes, strings.ToLower(scheme[1]))
}

// SafeLink reports whether an address has a scheme that a page may link to, or none.
func SafeLink(address string) bool { return linkAddress(address) }

// Validate returns an error that wraps ErrInvalidPageContent unless n is a whole document that
// the editor can show. The error never repeats what somebody wrote.
func (n PageNode) Validate() error {
	if n.Type != pageRoot {
		return fmt.Errorf("%w: the root is no %s", ErrInvalidPageContent, pageRoot)
	}
	return n.validate(1)
}

func (n PageNode) validate(depth int) error {
	rule, known := pageNodes[n.Type]
	switch {
	case !known:
		return fmt.Errorf("%w: unknown node", ErrInvalidPageContent)
	case depth > maxPageDepth:
		return fmt.Errorf("%w: more than %d levels", ErrInvalidPageContent, maxPageDepth)
	case (n.Type == pageText) != (n.Text != ""), strings.Contains(n.Text, "\x00"):
		return fmt.Errorf("%w: text of a %s", ErrInvalidPageContent, n.Type)
	case n.Type != pageText && len(n.Marks) > 0:
		return fmt.Errorf("%w: marks on a %s", ErrInvalidPageContent, n.Type)
	}
	if err := validateAttributes(n.Type, n.Attrs, rule.attrs); err != nil {
		return err
	}
	for _, mark := range n.Marks {
		allowed, known := pageMarks[mark.Type]
		if !known {
			return fmt.Errorf("%w: unknown mark", ErrInvalidPageContent)
		}
		if err := validateAttributes(mark.Type, mark.Attrs, allowed.attrs); err != nil {
			return err
		}
	}
	for _, child := range n.Content {
		if !rule.admits(child.Type) {
			return fmt.Errorf("%w: a node that does not belong in a %s", ErrInvalidPageContent, n.Type)
		}
		if rule.plain && len(child.Marks) > 0 {
			return fmt.Errorf("%w: marks in a %s", ErrInvalidPageContent, n.Type)
		}
		if err := child.validate(depth + 1); err != nil {
			return err
		}
	}
	return nil
}

// admits reports whether a node of the type can stand inside.
func (r pageNodeRule) admits(name string) bool {
	group := pageNodes[name].group
	return slices.Contains(r.holds, name) || group != "" && slices.Contains(r.holds, group)
}

func validateAttributes(name string, attrs map[string]any, allowed map[string]pageAttribute) error {
	for attribute, value := range attrs {
		accepts, known := allowed[attribute]
		switch {
		case !known:
			return fmt.Errorf("%w: unknown attribute of a %s", ErrInvalidPageContent, name)
		case !accepts(value):
			return fmt.Errorf("%w: %s of a %s", ErrInvalidPageContent, attribute, name)
		}
	}
	return nil
}

// PlainText returns the text of n for search and export, with one line for each block that has
// some.
func (n PageNode) PlainText() string {
	var text strings.Builder
	// begun is whether the current line has text, and written whether an earlier one has.
	begun, written := false, false
	var walk func(PageNode)
	walk = func(n PageNode) {
		if rule := pageNodes[n.Type]; rule.text != nil {
			block := rule.group == blockNodes
			if stands := rule.text(n); stands != "" {
				if (!begun || block) && written {
					text.WriteByte('\n')
				}
				begun, written = true, true
				text.WriteString(stands)
			}
			begun = begun && !block
			return
		}
		begun = false
		for _, child := range n.Content {
			walk(child)
		}
		begun = false
	}
	walk(n)
	return text.String()
}
