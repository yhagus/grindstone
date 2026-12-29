package biz

import (
	"bytes"
	"context"
	"iter"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	// maxQuote is how many UTF-16 units of a passage are kept. A longer one has only its anchors
	// to be found by.
	maxQuote = 1000
	// maxAnchors limits those of one passage. Those in the middle are left out first.
	maxAnchors = 100
	// passageContext is how many UTF-16 units around a passage help to find it again.
	passageContext = 32
	// maxPlaces is among how many places with the same words a passage is looked for.
	maxPlaces = 1000
	// maxPassages is how many threads of a page can be about a text of it, and how many work items can
	// come from one. It bounds each round of the upkeep, which looks for all of them.
	maxPassages = 500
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
	// KnownBy is on how many sides of a place everything has to be as around the passage, for that place to be the
	// passage: 1, or 2 when another place with the same words can come to look like it. With 0 even that is
	// not certain, and only the anchors lead to the passage. An end of the page counts as a side only beside another.
	KnownBy int
}

func (t PassageTrace) equal(other PassageTrace) bool {
	same := func(a, b PageAnchor) bool { return bytes.Equal(a.Start, b.Start) && bytes.Equal(a.End, b.End) }
	return t.Text == other.Text && t.Before == other.Before && t.After == other.After && t.KnownBy == other.KnownBy && slices.EqualFunc(t.Anchors, other.Anchors, same)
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
	// pairs is made on the first call, because only some readers search the text.
	pairs func() *pairIndex
}

// pairIndex tells where two units can stand beside each other, so that a search for one of a thousand passages does not
// read the whole page. The places with the same hash are at[from[hash]:from[hash+1]], in order.
type pairIndex struct {
	from [1<<16 + 1]int
	at   []int
}

// pairHash is the same for few pairs of letters.
func pairHash(a, b uint16) uint16 { return a*257 ^ b }

func newPairIndex(units []uint16) *pairIndex {
	index := new(pairIndex)
	if len(units) < 2 {
		return index
	}
	index.at = make([]int, len(units)-1)
	for i := range index.at {
		index.from[int(pairHash(units[i], units[i+1]))+1]++
	}
	for hash := range 1 << 16 {
		index.from[hash+1] += index.from[hash]
	}
	next := index.from
	for i := range index.at {
		hash := pairHash(units[i], units[i+1])
		index.at[next[hash]] = i
		next[hash]++
	}
	return index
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
	text.pairs = sync.OnceValue(func() *pairIndex { return newPairIndex(text.units) })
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

// around returns up to limit units of the text before the unit first and after the unit last-1.
func (t placedText) around(first, last, limit int) (before, after string) {
	return string(utf16.Decode(t.units[max(first-limit, 0):first])), string(utf16.Decode(t.units[last:min(last+limit, len(t.units))]))
}

// surroundings compares what stands on one side of a place now with what stood there beside the passage.
type surroundings struct {
	// whole is set when all of that is still there. Nothing at all proves nothing.
	whole bool
	// empty is set when the page ended there and still does.
	empty bool
	// contradicts is set when even the nearest word is another one, or gone.
	contradicts bool
}

// side is what stood on one side of a passage, from the nearest unit on. Spaces and the ends of blocks do not
// count, because the Enter key changes them.
type side struct {
	units []uint16
	// word is how many of the units are the nearest word.
	word int
}

// uncounted reports whether the unit is a space, or stands for the half of a character where the text was cut.
func uncounted(unit uint16) bool { return unicode.IsSpace(rune(unit)) || unit == utf8.RuneError }

// sides returns what stood around the passage.
func (t PassageTrace) sides() (before, after side) {
	counted := func(text []uint16) side {
		var s side
		for _, unit := range text {
			switch {
			case !uncounted(unit):
				s.units = append(s.units, unit)
			case s.word == 0:
				s.word = len(s.units)
			}
		}
		if s.word == 0 {
			s.word = len(s.units)
		}
		return s
	}
	ahead := utf16.Encode([]rune(t.Before))
	slices.Reverse(ahead)
	return counted(ahead), counted(utf16.Encode([]rune(t.After)))
}

// compare compares the side with what stands at the index at and further on, in steps of 1 or -1.
func (t placedText) compare(former side, at, step int) surroundings {
	same, word := 0, 0
	// More than the trace has, because there can be more spaces now.
	for range 4 * passageContext {
		if at < 0 || at >= len(t.units) {
			break
		}
		unit := t.units[at]
		at += step
		if uncounted(unit) {
			if word == 0 {
				word = same
			}
			continue
		}
		if same == len(former.units) {
			// Something stands there, and all of the side was found before it.
			return surroundings{whole: same > 0}
		}
		if unit != former.units[same] {
			return surroundings{contradicts: word == 0 || word != former.word}
		}
		same++
	}
	if same == len(former.units) {
		return surroundings{whole: same > 0, empty: same == 0}
	}
	if word == 0 {
		word = same
	}
	return surroundings{contradicts: word == 0 || word != former.word}
}

// wordsToFind returns the units of the text of the trace, or nothing when it cannot be looked for.
func (t PassageTrace) wordsToFind() []uint16 {
	words := utf16.Encode([]rune(t.Text))
	// Of a longer passage the end is not known.
	if len(words) >= maxQuote-1 {
		return nil
	}
	return words
}

// places returns where the words stand, as indexes of their first units. They can overlap.
func (t placedText) places(words []uint16) iter.Seq[int] {
	return func(yield func(int) bool) {
		if len(words) == 1 {
			for first, unit := range t.units {
				if unit == words[0] && !yield(first) {
					return
				}
			}
		}
		if len(words) < 2 {
			return
		}
		index, hash := t.pairs(), int(pairHash(words[0], words[1]))
		for _, first := range index.at[index.from[hash]:index.from[hash+1]] {
			last := first + len(words)
			if last <= len(t.units) && slices.Equal(t.units[first:last], words) && !yield(first) {
				return
			}
		}
	}
}

// knownBy returns the PassageTrace.KnownBy of the passage with the trace, whose first unit is own. Deleting the passage
// also changes what follows a place ahead of it, or what precedes a place behind it. The other side of that
// place stays, so only a place where that side already looks like the passage can be taken for it.
func (t placedText) knownBy(trace PassageTrace, own int) int {
	words := trace.wordsToFind()
	if len(words) == 0 {
		return 0
	}
	before, after := trace.sides()
	sides, seen := 1, 0
	for first := range t.places(words) {
		if seen++; seen > maxPlaces {
			return 0
		}
		if first == own {
			continue
		}
		staying := t.compare(before, first-1, -1)
		if first > own {
			staying = t.compare(after, first+len(words), 1)
		}
		switch {
		case staying.whole:
			return 0
		case !staying.contradicts:
			sides = 2
		}
	}
	return sides
}

// find returns where the text of the trace stands now. The same words can be in several places, also when their own
// was deleted. So all has to be as it was on as many sides as the trace asks for, the other side may not
// contradict, and only one place may be the best.
func (t placedText) find(trace PassageTrace) (PageSpan, bool) {
	if trace.KnownBy == 0 {
		return PageSpan{}, false
	}
	words := trace.wordsToFind()
	before, after := trace.sides()
	var found PageSpan
	best, places, seen := 0, 0, 0
	for first := range t.places(words) {
		if seen++; seen > maxPlaces {
			return PageSpan{}, false
		}
		last := first + len(words)
		ahead, behind := t.compare(before, first-1, -1), t.compare(after, last, 1)
		same := 0
		switch {
		case ahead.whole && (behind.whole || behind.empty), behind.whole && ahead.empty:
			same = 2
		case ahead.whole || behind.whole:
			same = 1
		}
		switch {
		case same < trace.KnownBy || same < best || ahead.contradicts || behind.contradicts:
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

// trace returns the place of a span with what leads to it later, except for KnownBy. It reports false when no text is
// there.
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
	trace.Before, trace.After = p.text.around(first, last, passageContext)
	return place, trace, true, nil
}

// complete returns the trace of the place with its KnownBy. That reads the whole text, so only what is stored gets it.
func (p openPage) complete(place FoundPassage, trace PassageTrace) PassageTrace {
	first, _ := p.text.between(place.PageSpan)
	trace.KnownBy = p.text.knownBy(trace, first)
	return trace
}

// locate returns where the passage with the trace is now, with the trace that leads there from now on, as trace does.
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
	place, trace, found, err := p.trace(PageSpan{min(begin[0].From, end[0].From), max(begin[0].From, end[0].From)})
	if err != nil {
		return PagePassage{}, err
	}
	if !found {
		return PagePassage{}, UnknownPassage
	}
	return PagePassage{Quote: trace.Text, PassageTrace: p.complete(place, trace)}, nil
}

// requireRoomForPassage returns PassageLimit when the page has as many passages of the kind as it can.
func requireRoomForPassage(ctx context.Context, r passageWriter, pageID string, ofThreads bool) error {
	count, err := r.CountPassages(ctx, pageID, ofThreads)
	if err == nil && count >= maxPassages {
		return PassageLimit
	}
	return err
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
	// CountPassages counts those of the threads of the page, or those of the work items that are not purged.
	CountPassages(ctx context.Context, pageID string, ofThreads bool) (int, error)
	InsertPassage(ctx context.Context, p PagePassage) error
}
