package compare

import (
	"slices"

	"github.com/reearth/ygo/crdt"
)

// Reearth is github.com/reearth/ygo.
type Reearth struct {
	// KeepFormats turns off that Yjs tidies formats after a change of somebody else.
	KeepFormats bool
}

type reearthDocument struct{ doc *crdt.Doc }

// New implements Library.
func (l Reearth) New() Document {
	return reearthDocument{crdt.New(crdt.WithFormatCleanup(!l.KeepFormats))}
}

// Merge implements Library.
func (Reearth) Merge(updates [][]byte) ([]byte, error) { return crdt.MergeUpdatesV1(updates...) }

// Diff implements Library.
func (Reearth) Diff(update, vector []byte) ([]byte, error) {
	decoded, err := crdt.DecodeStateVectorV1(vector)
	if err != nil {
		return nil, err
	}
	return crdt.DiffUpdateV1(update, decoded)
}

func (d reearthDocument) Apply(update []byte) error { return crdt.ApplyUpdateV1(d.doc, update, nil) }

func (d reearthDocument) Record(update []byte) ([]byte, error) {
	var changes [][]byte
	stop := d.doc.OnUpdate(func(change []byte, _ any) { changes = append(changes, slices.Clone(change)) })
	defer stop()
	if err := d.Apply(update); err != nil {
		return nil, err
	}
	if len(changes) == 0 {
		return nil, nil
	}
	return crdt.MergeUpdatesV1(changes...)
}

func (d reearthDocument) Pending() bool {
	stats := d.doc.PendingStats()
	return stats.Items > 0 || stats.DeleteRanges > 0
}
func (d reearthDocument) State() []byte  { return crdt.EncodeStateAsUpdateV1(d.doc, nil) }
func (d reearthDocument) Vector() []byte { return crdt.EncodeStateVectorV1(d.doc) }

func (d reearthDocument) Read() Node {
	return Node{Type: "doc", Content: reearthChildren(d.doc.GetXmlFragment(field))}
}

func reearthChildren(parent *crdt.YXmlFragment) []Node {
	var nodes []Node
	for _, child := range parent.Children() {
		switch child := any(child).(type) {
		case *crdt.YXmlElement:
			nodes = append(nodes, Node{Type: child.NodeName, Attrs: present(child.GetAttributeValues()), Content: reearthChildren(&child.YXmlFragment)})
		case *crdt.YXmlText:
			for _, op := range child.ToDelta() {
				text, _ := op.Insert.(string)
				nodes = append(nodes, Node{Type: "text", Text: text, Marks: marksOf(op.Attributes)})
			}
		}
	}
	return nodes
}

func (d reearthDocument) Write(content []Node) (change []byte) {
	fragment := d.doc.GetXmlFragment(field)
	stop := d.doc.OnUpdate(func(update []byte, _ any) { change = update })
	defer stop()
	d.doc.Transact(func(txn *crdt.Transaction) { reearthWrite(txn, fragment, content) })
	return change
}

func reearthWrite(txn *crdt.Transaction, parent *crdt.YXmlFragment, content []Node) {
	var text *crdt.YXmlText
	for _, node := range content {
		if node.Type == "text" {
			if text == nil {
				text = crdt.NewYXmlText()
				parent.InsertText(txn, parent.Len(), text)
			}
			// Insert would give text without marks the format before it, where
			// Yjs tells {} from an omitted argument. A delta does not.
			text.ApplyDelta(txn, []crdt.Delta{
				{Op: crdt.DeltaOpRetain, Retain: text.Len()},
				{Op: crdt.DeltaOpInsert, Insert: node.Text, Attributes: formatsOf(node.Marks)},
			})
			continue
		}
		text = nil
		element := crdt.NewYXmlElement(node.Type)
		parent.InsertElement(txn, parent.Len(), element)
		for key, value := range present(node.Attrs) {
			element.SetAttributeValue(txn, key, value)
		}
		reearthWrite(txn, &element.YXmlFragment, node.Content)
	}
}
