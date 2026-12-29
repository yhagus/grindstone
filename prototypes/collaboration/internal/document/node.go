package document

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/Deln0r/ygo"
)

// Node is a node of the editor's document, in the JSON form Tiptap reads and
// writes. Attributes that are null are absent, as they are in the document.
type Node struct {
	Type    string         `json:"type"`
	Attrs   map[string]any `json:"attrs,omitempty"`
	Content []Node         `json:"content,omitempty"`
	Marks   []Mark         `json:"marks,omitempty"`
	Text    string         `json:"text,omitempty"`
}

// Mark is a format of a piece of text.
type Mark struct {
	Type  string         `json:"type"`
	Attrs map[string]any `json:"attrs,omitempty"`
}

// inline lists the nodes that stand in a line of text, with the text they
// stand for. Every other node starts a line of its own.
var inline = map[string]func(Node) string{
	"hardBreak": func(Node) string { return "\n" },
	"mention":   func(n Node) string { return "@" + fmt.Sprint(n.Attrs["label"]) },
}

// repeatable lists the marks that may cover the same text more than once.
var repeatable = []string{"discussion"}

// PlainText returns the text of n for search, one line for each block.
func (n Node) PlainText() string {
	var lines []string
	fresh := true
	write := func(text string) {
		if fresh {
			lines = append(lines, "")
			fresh = false
		}
		lines[len(lines)-1] += text
	}
	var walk func(Node)
	walk = func(n Node) {
		if n.Type == "text" {
			write(n.Text)
			return
		}
		if text, ok := inline[n.Type]; ok {
			write(text(n))
			return
		}
		fresh = true
		for _, child := range n.Content {
			walk(child)
		}
		fresh = true
	}
	walk(n)
	return strings.Join(lines, "\n")
}

type parent interface {
	Length() uint64
	Range(func(uint64, any) bool)
	InsertXmlElement(*ygo.TransactionMut, uint64, string) *ygo.XmlElement
	InsertXmlText(*ygo.TransactionMut, uint64) *ygo.XmlText
}

func children(p parent) []Node {
	var nodes []Node
	p.Range(func(_ uint64, child any) bool {
		switch child := child.(type) {
		case *ygo.XmlElement:
			nodes = append(nodes, Node{Type: child.NodeName(), Attrs: present(child.AttributesAny()), Content: children(child)})
		case *ygo.XmlText:
			for _, op := range child.ToDelta() {
				nodes = append(nodes, Node{Type: "text", Text: op.Insert, Marks: marks(op.Attributes)})
			}
		}
		return true
	})
	return nodes
}

// check reports content that Yjs accepts and the editors cannot show. Text
// beside the blocks makes the editor of every participant throw.
func (d *Document) check() error {
	return checkChildren(ygo.NewXmlFragment(d.doc, field), 1)
}

func checkChildren(p parent, depth int) error {
	if depth > maxDepth {
		return fmt.Errorf("nodes nest deeper than %d levels", maxDepth)
	}
	var err error
	seen := uint64(0)
	p.Range(func(_ uint64, child any) bool {
		switch child := child.(type) {
		case *ygo.XmlElement:
			err = checkChildren(child, depth+1)
		case *ygo.XmlText:
			if depth == 1 {
				err = errors.New("text outside a block")
			}
			for _, op := range child.ToDelta() {
				if op.Embed != nil {
					err = errors.New("object embedded in a text")
				}
			}
		default:
			err = fmt.Errorf("child of type %T", child)
		}
		seen++
		return err == nil
	})
	if err == nil && seen != p.Length() {
		err = errors.New("child that is neither an element nor a text")
	}
	return err
}

// hashed matches the key of a repeatable mark. A Yjs text holds one value for
// each key, so y-prosemirror adds a hash of the mark.
var hashed = regexp.MustCompile(`^(.*)--[a-zA-Z0-9+/=]{8}$`)

func marks(formats map[string]any) []Mark {
	var list []Mark
	for _, key := range slices.Sorted(maps.Keys(formats)) {
		attrs, _ := formats[key].(map[string]any)
		if match := hashed.FindStringSubmatch(key); match != nil {
			key = match[1]
		}
		list = append(list, Mark{Type: key, Attrs: present(attrs)})
	}
	return list
}

func formats(list []Mark) (map[string]any, error) {
	result := map[string]any{}
	for _, mark := range list {
		key := mark.Type
		if slices.Contains(repeatable, key) {
			// The editor only needs keys that differ, not its own hash.
			body, err := json.Marshal(mark)
			if err != nil {
				return nil, fmt.Errorf("encode mark %s: %w", mark.Type, err)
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

func insert(txn *ygo.TransactionMut, p parent, content []Node) error {
	var text *ygo.XmlText
	for _, node := range content {
		if node.Type == "text" {
			if text == nil {
				text = p.InsertXmlText(txn, p.Length())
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
		element := p.InsertXmlElement(txn, p.Length(), node.Type)
		for name, value := range present(node.Attrs) {
			element.SetAttributeAny(txn, name, stored(value))
		}
		if err := insert(txn, element, node.Content); err != nil {
			return err
		}
	}
	return nil
}

func present(attrs map[string]any) map[string]any {
	kept := map[string]any{}
	for name, value := range attrs {
		if value != nil {
			kept[name] = ygo.JSONValue(value)
		}
	}
	return kept
}

// stored gives whole numbers the type they have when an editor writes them.
// JSON makes every number a float, which Yjs encodes differently.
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
