package document

import (
	"cmp"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"slices"

	"github.com/Deln0r/ygo"

	"grindstone/internal/biz"
)

// maxDepth bounds the recursion of children. biz.PageNode.Validate refuses less already.
const maxDepth = 200

// parent is a fragment or an element.
type parent interface {
	Length() uint64
	Range(func(uint64, any) bool)
	InsertXmlElement(*ygo.TransactionMut, uint64, string) *ygo.XmlElement
	InsertXmlText(*ygo.TransactionMut, uint64) *ygo.XmlText
}

// children returns what an editor shows in p.
func children(p parent, depth int) ([]biz.PageNode, error) {
	if depth > maxDepth {
		return nil, fmt.Errorf("%w: more than %d levels", biz.ErrInvalidPageContent, maxDepth)
	}
	var nodes []biz.PageNode
	var err error
	seen := uint64(0)
	p.Range(func(_ uint64, child any) bool {
		seen++
		switch child := child.(type) {
		case *ygo.XmlElement:
			node := biz.PageNode{Type: child.NodeName(), Attrs: attributes(child.AttributesAny())}
			node.Content, err = children(child, depth+1)
			nodes = append(nodes, node)
		case *ygo.XmlText:
			nodes, err = appendText(nodes, child)
		default:
			err = fmt.Errorf("%w: neither an element nor a text", biz.ErrInvalidPageContent)
		}
		return err == nil
	})
	if err == nil && seen != p.Length() {
		err = fmt.Errorf("%w: neither an element nor a text", biz.ErrInvalidPageContent)
	}
	return nodes, err
}

func appendText(nodes []biz.PageNode, text *ygo.XmlText) ([]biz.PageNode, error) {
	if len(text.Attributes()) > 0 {
		return nil, fmt.Errorf("%w: attributes of a text", biz.ErrInvalidPageContent)
	}
	for _, op := range text.ToDelta() {
		if op.Embed != nil {
			return nil, fmt.Errorf("%w: object in a text", biz.ErrInvalidPageContent)
		}
		found, err := marks(op.Attributes)
		if err != nil {
			return nil, err
		}
		// Two texts side by side are one for the editor.
		if last := len(nodes) - 1; last >= 0 && nodes[last].Type == "text" && reflect.DeepEqual(nodes[last].Marks, found) {
			nodes[last].Text += op.Insert
			continue
		}
		nodes = append(nodes, biz.PageNode{Type: "text", Text: op.Insert, Marks: found})
	}
	return nodes, nil
}

// hashed matches the key of a repeatable mark. A Yjs text holds one value for each key, so the
// editor adds a hash of the mark.
var hashed = regexp.MustCompile(`^(.*)--[a-zA-Z0-9+/=]{8}$`)

func marks(formats map[string]any) ([]biz.PageMark, error) {
	var list []biz.PageMark
	for key, value := range formats {
		attrs, ok := value.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%w: a mark without attributes", biz.ErrInvalidPageContent)
		}
		if match := hashed.FindStringSubmatch(key); match != nil {
			key = match[1]
		}
		list = append(list, biz.PageMark{Type: key, Attrs: attributes(attrs)})
	}
	sortMarks(list)
	return list, nil
}

// sortMarks gives marks an order of their own, because formats of a text have none.
func sortMarks(list []biz.PageMark) {
	slices.SortFunc(list, func(a, b biz.PageMark) int {
		// Attributes only matter between repeated marks. fmt prints a map in the order of its keys.
		return cmp.Or(cmp.Compare(a.Type, b.Type), cmp.Compare(fmt.Sprint(a.Attrs), fmt.Sprint(b.Attrs)))
	})
}

// attributes returns attrs as JSON has them: numbers are float64 and null is absent.
func attributes(attrs map[string]any) map[string]any {
	var kept map[string]any
	for name, value := range attrs {
		if value = plain(ygo.JSONValue(value)); value == nil {
			continue
		}
		if kept == nil {
			kept = map[string]any{}
		}
		kept[name] = value
	}
	return kept
}

func plain(value any) any {
	switch value := value.(type) {
	case int:
		return float64(value)
	case int32:
		return float64(value)
	case int64:
		return float64(value)
	case []any:
		list := make([]any, len(value))
		for i := range value {
			list[i] = plain(value[i])
		}
		return list
	case map[string]any:
		object := make(map[string]any, len(value))
		for name := range value {
			object[name] = plain(value[name])
		}
		return object
	}
	return value
}

// canonical returns n as children would after insert, so that the two compare.
func canonical(n biz.PageNode) biz.PageNode {
	out := biz.PageNode{Type: n.Type, Attrs: attributes(n.Attrs), Text: n.Text}
	for _, mark := range n.Marks {
		out.Marks = append(out.Marks, biz.PageMark{Type: mark.Type, Attrs: attributes(mark.Attrs)})
	}
	sortMarks(out.Marks)
	for _, child := range n.Content {
		child = canonical(child)
		if last := len(out.Content) - 1; last >= 0 && child.Type == "text" && out.Content[last].Type == "text" && reflect.DeepEqual(out.Content[last].Marks, child.Marks) {
			out.Content[last].Text += child.Text
			continue
		}
		out.Content = append(out.Content, child)
	}
	return out
}

func same(a, b biz.PageNode) bool { return reflect.DeepEqual(a, b) }

// insert adds canonical nodes to p from the index at on.
func insert(txn *ygo.TransactionMut, p parent, at uint64, content []biz.PageNode) error {
	var text *ygo.XmlText
	for _, node := range content {
		if node.Type == "text" {
			if text == nil {
				text = p.InsertXmlText(txn, at)
				at++
			}
			format, err := formats(node.Marks)
			if err != nil {
				return err
			}
			if err := text.InsertWithAttributes(txn, text.Length(), node.Text, format); err != nil {
				return fmt.Errorf("insert text: %w", err)
			}
			continue
		}
		text = nil
		element := p.InsertXmlElement(txn, at, node.Type)
		at++
		for name, value := range node.Attrs {
			element.SetAttributeAny(txn, name, stored(value))
		}
		if err := insert(txn, element, 0, node.Content); err != nil {
			return err
		}
	}
	return nil
}

func formats(list []biz.PageMark) (map[string]any, error) {
	result := map[string]any{}
	for _, mark := range list {
		key := mark.Type
		if biz.RepeatablePageMark(key) {
			// The editor only needs keys that differ, not its own hash.
			body, err := json.Marshal(mark)
			if err != nil {
				return nil, fmt.Errorf("encode mark: %w", err)
			}
			sum := sha256.Sum256(body)
			key += "--" + base64.StdEncoding.EncodeToString(sum[:])[:8]
		}
		attrs := map[string]any{}
		for name, value := range mark.Attrs {
			attrs[name] = stored(value)
		}
		result[key] = attrs
	}
	return result, nil
}

// stored gives whole numbers the type that they have when an editor writes them. JSON makes every
// number a float, which Yjs encodes differently.
func stored(value any) any {
	switch value := value.(type) {
	case float64:
		if whole := int64(value); float64(whole) == value {
			return whole
		}
	case []any:
		list := make([]any, len(value))
		for i := range value {
			list[i] = stored(value[i])
		}
		return list
	case map[string]any:
		object := make(map[string]any, len(value))
		for name := range value {
			object[name] = stored(value[name])
		}
		return object
	}
	return value
}
