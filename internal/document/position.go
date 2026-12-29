package document

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/Deln0r/ygo"

	"grindstone/internal/biz"
)

// The sides to which a relative position can stick.
const (
	toNext     = 0
	toPrevious = -1
)

// slot is a child of an element or of the root, and where the editor sees it.
type slot struct {
	parent parent
	index  uint64
	// text is nil for an element, and element for a text.
	text    *ygo.XmlText
	element *ygo.XmlElement
	// from and to are the positions around the child, as the editor counts them: one for each UTF-16
	// unit of a text, one for a node that can hold nothing, and one on each side of the content of any
	// other node.
	from, to int
}

// holdsNothing reports whether the slot is an element in which nothing can stand.
func (s slot) holdsNothing() bool { return s.element != nil && biz.IsPageLeaf(s.element.NodeName()) }

// layout is everything in a document at one moment, for finding many positions.
type layout struct {
	root *ygo.Branch
	// slots are in the order of the document, parents first.
	slots []slot
	// pieces are the texts and the elements that hold nothing, as indexes of slots. None overlaps another.
	pieces []int
	// at finds a text or an element in slots, and children what is directly in the root or in an element.
	at       map[*ygo.Branch]int
	children map[*ygo.Branch][]int
}

// layout returns that of the present content. It is made once and kept until the content changes.
func (d *document) layout() *layout {
	if d.laidOut != nil {
		return d.laidOut
	}
	root := ygo.NewXmlFragment(d.doc, field)
	l := &layout{root: root.Branch(), at: map[*ygo.Branch]int{}, children: map[*ygo.Branch][]int{}}
	l.add(root, 0, 1)
	d.laidOut = l
	return l
}

// add takes in what is inside p, whose content begins at the position from, and returns where that ends.
func (l *layout) add(p parent, from, depth int) (to int) {
	at := from
	if depth > maxDepth {
		return at
	}
	p.Range(func(index uint64, child any) bool {
		s := slot{parent: p, index: index, from: at, to: at}
		own := len(l.slots)
		l.slots = append(l.slots, s)
		l.children[p.Branch()] = append(l.children[p.Branch()], own)
		switch child := child.(type) {
		case *ygo.XmlText:
			s.text, s.to = child, at+int(child.Length())
			l.at[child.Branch()] = own
			l.pieces = append(l.pieces, own)
		case *ygo.XmlElement:
			s.element, s.to = child, at+1
			l.at[child.Branch()] = own
			if s.holdsNothing() {
				l.pieces = append(l.pieces, own)
			} else {
				s.to = l.add(child, at+1, depth+1) + 1
			}
		}
		l.slots[own], at = s, s.to
		return true
	})
	return at
}

// Anchors implements biz.PageDocument.
func (d *document) Anchors(from, to int) ([]biz.PageAnchor, error) {
	var anchors []biz.PageAnchor
	l := d.layout()
	begins, _ := slices.BinarySearchFunc(l.pieces, from, func(piece, from int) int { return cmp.Compare(l.slots[piece].to, from) })
	for _, piece := range l.pieces[begins:] {
		s := l.slots[piece]
		if s.from >= to {
			break
		}
		begin, end := max(from, s.from), min(to, s.to)
		if begin >= end {
			continue
		}
		var in ygo.SharedType = s.parent
		first, last := s.index, s.index+1
		if s.text != nil {
			in, first, last = s.text, uint64(begin-s.from), uint64(end-s.from)
		}
		// Each end sticks to what is inside, so text beside the passage stays outside.
		start, err := encodedPosition(in, first, toNext)
		if err != nil {
			return nil, err
		}
		stop, err := encodedPosition(in, last, toPrevious)
		if err != nil {
			return nil, err
		}
		anchors = append(anchors, biz.PageAnchor{Start: start, End: stop})
	}
	return anchors, nil
}

func encodedPosition(in ygo.SharedType, index uint64, side int64) ([]byte, error) {
	position, err := ygo.CreateRelativePositionFromTypeIndex(in, index, side)
	if err != nil {
		return nil, fmt.Errorf("anchor a position: %w", err)
	}
	encoded, err := ygo.EncodeRelativePosition(position)
	if err != nil {
		return nil, fmt.Errorf("encode a position: %w", err)
	}
	return encoded, nil
}

// Spans implements biz.PageDocument.
func (d *document) Spans(anchors []biz.PageAnchor) []biz.PageSpan {
	var spans []biz.PageSpan
	for _, a := range anchors {
		from, begins := d.position(a.Start)
		to, ends := d.position(a.End)
		if begins && ends {
			spans = append(spans, biz.PageSpan{From: from, To: to})
		}
	}
	return spans
}

// position returns where the editor counts an encoded relative position now. It reports false for
// one whose block is gone, that the document does not know, and that is none at all.
func (d *document) position(encoded []byte) (at int, found bool) {
	// The bytes can come from outside, see Apply.
	defer func() {
		if recover() != nil {
			at, found = 0, false
		}
	}()
	relative, err := ygo.DecodeRelativePosition(encoded)
	// The library would add any other root to the document.
	if err != nil || relative.TName != nil && *relative.TName != field {
		return 0, false
	}
	absolute, exists := ygo.CreateAbsolutePositionFromRelativePosition(d.doc, relative)
	if !exists {
		return 0, false
	}
	l := d.layout()
	at = 0
	if absolute.Branch != l.root {
		own, exists := l.at[absolute.Branch]
		if !exists {
			return 0, false
		}
		if l.slots[own].text != nil {
			return l.slots[own].from + int(absolute.Index), true
		}
		at = l.slots[own].from + 1
	}
	// The position is after the last child before it.
	children := l.children[absolute.Branch]
	after, _ := slices.BinarySearchFunc(children, absolute.Index, func(child int, index uint64) int { return cmp.Compare(l.slots[child].index, index) })
	if after > 0 {
		at = l.slots[children[after-1]].to
	}
	return at, true
}

// Mentions implements biz.PageDocument.
func (d *document) Mentions() []biz.PageMention {
	var mentions []biz.PageMention
	for _, s := range d.layout().slots {
		if s.element == nil {
			continue
		}
		userID, refers := biz.MentionedOnPage(biz.PageNode{Type: s.element.NodeName(), Attrs: attributes(s.element.AttributesAny())})
		item := s.element.Branch().Item
		if refers && item != nil {
			mentions = append(mentions, biz.PageMention{UserID: userID, Client: item.ID.Client, Clock: item.ID.Clock})
		}
	}
	return mentions
}
