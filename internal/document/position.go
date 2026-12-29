package document

import (
	"fmt"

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

// slots returns everything in the document in its order, parents first.
func (d *document) slots() []slot {
	var found []slot
	var walk func(p parent, at, depth int) int
	walk = func(p parent, at, depth int) int {
		if depth > maxDepth {
			return at
		}
		p.Range(func(index uint64, child any) bool {
			s := slot{parent: p, index: index, from: at, to: at}
			own := len(found)
			found = append(found, s)
			switch child := child.(type) {
			case *ygo.XmlText:
				s.text, s.to = child, at+int(child.Length())
			case *ygo.XmlElement:
				s.element, s.to = child, at+1
				if !biz.IsPageLeaf(child.NodeName()) {
					s.to = walk(child, at+1, depth+1) + 1
				}
			}
			found[own], at = s, s.to
			return true
		})
		return at
	}
	walk(ygo.NewXmlFragment(d.doc, field), 0, 1)
	return found
}

// Anchors implements biz.PageDocument.
func (d *document) Anchors(from, to int) ([]biz.PageAnchor, error) {
	var anchors []biz.PageAnchor
	for _, s := range d.slots() {
		begin, end := max(from, s.from), min(to, s.to)
		if begin >= end {
			continue
		}
		var in ygo.SharedType
		var first, last uint64
		switch {
		case s.text != nil:
			in, first, last = s.text, uint64(begin-s.from), uint64(end-s.from)
		case s.element != nil && biz.IsPageLeaf(s.element.NodeName()):
			in, first, last = s.parent, s.index, s.index+1
		default:
			continue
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
	slots := d.slots()
	for _, a := range anchors {
		from, begins := d.position(slots, a.Start)
		to, ends := d.position(slots, a.End)
		if begins && ends {
			spans = append(spans, biz.PageSpan{From: from, To: to})
		}
	}
	return spans
}

// position returns where the editor counts an encoded relative position now. It reports false for
// one whose block is gone, that the document does not know, and that is none at all.
func (d *document) position(slots []slot, encoded []byte) (at int, found bool) {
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
	root := ygo.NewXmlFragment(d.doc, field)
	at, found = 0, absolute.Branch == root.Branch()
	for _, s := range slots {
		switch {
		case s.text != nil && s.text.Branch() == absolute.Branch:
			return s.from + int(absolute.Index), true
		case s.element != nil && s.element.Branch() == absolute.Branch:
			at, found = s.from+1, true
		case s.parent.Branch() == absolute.Branch && s.index < absolute.Index:
			at = s.to
		}
	}
	return at, found
}

// Mentions implements biz.PageDocument.
func (d *document) Mentions() []biz.PageMention {
	var mentions []biz.PageMention
	for _, s := range d.slots() {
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
