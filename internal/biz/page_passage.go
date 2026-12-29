package biz

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"unicode/utf16"
)

const (
	// maxQuote is how many UTF-16 units of a passage are kept. A longer one has only its anchors
	// to be found by.
	maxQuote = 1000
	// maxAnchors limits those of one passage. Those in the middle are left out first.
	maxAnchors = 100
	// passageContext is how many UTF-16 units around a passage help to find it again.
	passageContext = 32
)

// PageAnchor is a piece of a page between two positions that follow it through every edit, as
// Y.encodeRelativePosition writes them. The first sticks to what comes after it and the second to
// what comes before it.
type PageAnchor struct {
	Start []byte `json:"start"`
	End   []byte `json:"end"`
}

// PageSpan is a piece of a page between two positions in one content, as the editor counts them: the
// first block begins at 0, and a position is one further for each UTF-16 unit of text, for each node
// without content, and for each side of any other node.
type PageSpan struct{ From, To int }

// PagePassage is a piece of the text of a page to which a thread or a work item refers.
type PagePassage struct {
	ID, WorkspaceID, PageID string
	// CommentID is the comment that started the thread. Otherwise the passage is the source of a work
	// item: CreationKey is what the client made for its creation, and ItemID is empty once it is purged.
	CommentID, CreationKey, ItemID string
	// Quote is the start of what somebody selected. It stays whatever becomes of the page.
	Quote string
	PassageTrace
}

// PassageTrace is what leads to a passage. It is that of the moment when the passage was last found, so
// it stays useful while the page changes.
type PassageTrace struct {
	Anchors []PageAnchor
	// Text is the start of the passage, and Before and After what stands around it. They find a
	// passage whose block was written anew, as when somebody splits a paragraph or the page gets the
	// content of an earlier version. Then the anchors lead nowhere, although the text is there.
	Text, Before, After string
}

func (t PassageTrace) equal(other PassageTrace) bool {
	same := func(a, b PageAnchor) bool { return bytes.Equal(a.Start, b.Start) && bytes.Equal(a.End, b.End) }
	return t.Text == other.Text && t.Before == other.Before && t.After == other.After && slices.EqualFunc(t.Anchors, other.Anchors, same)
}

// FoundPassage is where a passage is in one content of its page.
type FoundPassage struct {
	Revision int64
	PageSpan
	// Anchor goes around the whole passage, for an editor that shows it while people write.
	Anchor PageAnchor
	Text   string
}

// ReachedPassage is a passage with the place where it is now, nil when its text is gone.
type ReachedPassage struct {
	PagePassage
	Place *FoundPassage
}

// placedText is the text of a content with the position of each UTF-16 unit. A line break between two
// blocks has the position where the second one begins.
type placedText struct {
	units []uint16
	at    []int
}

// textWithPositions returns the text of n, a whole content, as PlainText does.
func (n PageNode) textWithPositions() placedText {
	var text placedText
	begun := false
	add := func(units []uint16, position func(i int) int) {
		if !begun && len(text.units) > 0 {
			text.units, text.at = append(text.units, '\n'), append(text.at, position(0))
		}
		begun = true
		for i, unit := range units {
			text.units, text.at = append(text.units, unit), append(text.at, position(i))
		}
	}
	at := 0
	var walk func(PageNode)
	walk = func(n PageNode) {
		rule, from := pageNodes[n.Type], at
		block := rule.group == blockNodes
		switch {
		case n.Type == pageText:
			units := utf16.Encode([]rune(n.Text))
			add(units, func(i int) int { return from + i })
			at += len(units)
		case IsPageLeaf(n.Type):
			begun = begun && !block
			if rule.text != nil {
				if units := utf16.Encode([]rune(rule.text(n))); len(units) > 0 {
					add(units, func(int) int { return from })
				}
			}
			begun = begun && !block
			at++
		default:
			begun = false
			at++
			for _, child := range n.Content {
				walk(child)
			}
			begun = false
			at++
		}
	}
	// The root itself has no positions around it.
	for _, child := range n.Content {
		walk(child)
	}
	return text
}

// IsPageLeaf reports whether nothing can stand inside a node of the type, a text included.
func IsPageLeaf(name string) bool { return len(pageNodes[name].holds) == 0 }

// between returns the units from first up to last that belong to s, as indexes of t.
func (t placedText) between(s PageSpan) (first, last int) {
	first, _ = slices.BinarySearch(t.at, s.From)
	last, _ = slices.BinarySearch(t.at, s.To)
	for first < last && t.units[first] == '\n' {
		first++
	}
	for first < last && t.units[last-1] == '\n' {
		last--
	}
	return first, last
}

// limitedText returns the start of the units, and never half of a character.
func limitedText(units []uint16) string {
	units = units[:min(len(units), maxQuote)]
	if len(units) > 0 && utf16.IsSurrogate(rune(units[len(units)-1])) && units[len(units)-1] < 0xDC00 {
		units = units[:len(units)-1]
	}
	return string(utf16.Decode(units))
}

// around returns the text before the unit first and after the unit last-1.
func (t placedText) around(first, last int) (before, after string) {
	return string(utf16.Decode(t.units[max(first-passageContext, 0):first])), string(utf16.Decode(t.units[last:min(last+passageContext, len(t.units))]))
}

// find returns where the text of the trace stands now. The same words can be in several places, so
// something around them has to be as it was, and only one place may be the best.
func (t placedText) find(trace PassageTrace) (PageSpan, bool) {
	words := utf16.Encode([]rune(trace.Text))
	// Of a longer passage the end is not known.
	if len(words) == 0 || len(words) >= maxQuote-1 {
		return PageSpan{}, false
	}
	var found PageSpan
	best, places := 0, 0
	for first := range len(t.units) - len(words) + 1 {
		last := first + len(words)
		if !slices.Equal(t.units[first:last], words) {
			continue
		}
		before, after := t.around(first, last)
		same := 0
		if before == trace.Before {
			same++
		}
		if after == trace.After {
			same++
		}
		switch {
		case same == 0 || same < best:
		case same == best:
			places++
		default:
			best, places, found = same, 1, PageSpan{t.at[first], t.at[last-1] + 1}
		}
	}
	return found, places == 1
}

// openPage is the content of a page at one revision, in which passages can be found.
type openPage struct {
	doc      PageDocument
	revision int64
	text     placedText
}

// openText returns the present content of the page for finding passages.
func (c PageContents) openText(ctx context.Context, r PageUpdateReader, pageID string) (openPage, error) {
	doc, revision, err := c.load(ctx, r, pageID)
	if err != nil {
		return openPage{}, err
	}
	content, err := doc.Content()
	if err != nil {
		return openPage{}, err
	}
	return openPage{doc: doc, revision: revision, text: content.textWithPositions()}, nil
}

// trace returns the place of a span with what leads to it later. It reports false when no text is there.
func (p openPage) trace(s PageSpan) (FoundPassage, PassageTrace, bool, error) {
	first, last := p.text.between(s)
	text := limitedText(p.text.units[first:last])
	if strings.TrimSpace(text) == "" {
		return FoundPassage{}, PassageTrace{}, false, nil
	}
	anchors, err := p.doc.Anchors(s.From, s.To)
	if err != nil || len(anchors) == 0 {
		return FoundPassage{}, PassageTrace{}, false, err
	}
	place := FoundPassage{Revision: p.revision, PageSpan: s, Text: text, Anchor: PageAnchor{Start: anchors[0].Start, End: anchors[len(anchors)-1].End}}
	if len(anchors) > maxAnchors {
		anchors = slices.Concat(anchors[:maxAnchors-1], anchors[len(anchors)-1:])
	}
	trace := PassageTrace{Anchors: anchors, Text: text}
	trace.Before, trace.After = p.text.around(first, last)
	return place, trace, true, nil
}

// locate returns where the passage with the trace is now, with the trace that leads there from now on.
// It reports false when its text is gone.
func (p openPage) locate(trace PassageTrace) (FoundPassage, PassageTrace, bool, error) {
	var whole PageSpan
	for _, s := range p.doc.Spans(trace.Anchors) {
		switch {
		case s.From >= s.To:
		case whole.To == 0:
			whole = s
		default:
			whole = PageSpan{min(whole.From, s.From), max(whole.To, s.To)}
		}
	}
	if whole.To > 0 {
		if place, next, found, err := p.trace(whole); found || err != nil {
			return place, next, found, err
		}
	}
	if s, found := p.text.find(trace); found {
		return p.trace(s)
	}
	return FoundPassage{}, PassageTrace{}, false, nil
}

// reach returns the passage with the place where it is now.
func (p openPage) reach(passage PagePassage) (ReachedPassage, error) {
	place, _, found, err := p.locate(passage.PassageTrace)
	if err != nil || !found {
		return ReachedPassage{PagePassage: passage}, err
	}
	return ReachedPassage{PagePassage: passage, Place: &place}, nil
}

// selected returns the passage between the two positions of a selection, in either order. It
// returns UnknownPassage when they do not lead to a text that the stored page has.
func (p openPage) selected(selection PageAnchor) (PagePassage, error) {
	begin, end := p.doc.Spans([]PageAnchor{{selection.Start, selection.Start}}), p.doc.Spans([]PageAnchor{{selection.End, selection.End}})
	if len(begin) == 0 || len(end) == 0 {
		return PagePassage{}, UnknownPassage
	}
	_, trace, found, err := p.trace(PageSpan{min(begin[0].From, end[0].From), max(begin[0].From, end[0].From)})
	if err == nil && !found {
		err = UnknownPassage
	}
	return PagePassage{Quote: trace.Text, PassageTrace: trace}, err
}

// passageReader reads the passages of pages.
type passageReader interface {
	// CommentPassages returns the passages of the threads that the comments started, by the ID of the comment.
	CommentPassages(ctx context.Context, commentIDs []string) (map[string]PagePassage, error)
	// ItemPassage returns the passage from which the work item with id was created, or nil. It does not ask who
	// may view the page.
	ItemPassage(ctx context.Context, workspaceID, id string) (*PagePassage, error)
	// Passage returns the passage with id of the page, or NotFound.
	Passage(ctx context.Context, pageID, id string) (PagePassage, error)
}

// passageWriter stores the passages of pages.
type passageWriter interface {
	passageReader
	// CreatedPassage returns the passage of the creation with the key on the page, or NotFound.
	CreatedPassage(ctx context.Context, pageID, key string) (PagePassage, error)
	InsertPassage(ctx context.Context, p PagePassage) error
}
