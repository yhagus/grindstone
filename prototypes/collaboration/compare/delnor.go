package compare

import (
	"slices"

	"github.com/Deln0r/ygo"
)

// Delnor is github.com/Deln0r/ygo.
type Delnor struct {
	// KeepFormats turns off that Yjs tidies formats after a change of somebody else.
	KeepFormats bool
}

type delnorDocument struct{ doc *ygo.Doc }

// New implements Library.
func (l Delnor) New() Document {
	doc := ygo.NewDoc()
	if l.KeepFormats {
		// The library tidies after a transaction that is not local, and asks after these handlers ran.
		doc.OnAfterTransaction(func(txn *ygo.TransactionMut) { txn.Local = true })
	}
	return delnorDocument{doc}
}

// Merge implements Library.
func (Delnor) Merge(updates [][]byte) ([]byte, error) { return ygo.MergeUpdates(updates) }

// Diff implements Library.
func (Delnor) Diff(update, vector []byte) ([]byte, error) { return ygo.DiffUpdate(update, vector) }

func (d delnorDocument) Apply(update []byte) error {
	if err := ygo.ValidateUpdate(update); err != nil {
		return err
	}
	return ygo.ApplyUpdate(d.doc, update)
}

func (d delnorDocument) Record(update []byte) ([]byte, error) {
	var changes [][]byte
	stop := d.doc.OnUpdate(func(change []byte, _ any) { changes = append(changes, slices.Clone(change)) })
	defer stop()
	if err := d.Apply(update); err != nil {
		return nil, err
	}
	if len(changes) == 0 {
		return nil, nil
	}
	return ygo.MergeUpdates(changes)
}

func (d delnorDocument) Pending() bool  { return ygo.HasPending(d.doc) }
func (d delnorDocument) State() []byte  { return ygo.EncodeStateAsUpdate(d.doc) }
func (d delnorDocument) Vector() []byte { return ygo.EncodeStateVector(d.doc) }

func (d delnorDocument) Read() Node {
	fragment := ygo.NewXmlFragment(d.doc, field)
	return Node{Type: "doc", Content: delnorChildren(fragment)}
}

func delnorChildren(parent interface {
	Range(func(uint64, any) bool)
}) []Node {
	var nodes []Node
	parent.Range(func(_ uint64, child any) bool {
		switch child := child.(type) {
		case *ygo.XmlElement:
			nodes = append(nodes, Node{Type: child.NodeName(), Attrs: present(child.AttributesAny()), Content: delnorChildren(child)})
		case *ygo.XmlText:
			for _, op := range child.ToDelta() {
				nodes = append(nodes, Node{Type: "text", Text: op.Insert, Marks: marksOf(op.Attributes)})
			}
		}
		return true
	})
	return nodes
}

func (d delnorDocument) Write(content []Node) (change []byte) {
	fragment := ygo.NewXmlFragment(d.doc, field)
	stop := d.doc.OnUpdate(func(update []byte, _ any) { change = update })
	defer stop()
	txn := d.doc.WriteTxn()
	delnorWrite(txn, fragment, content)
	txn.Commit()
	return change
}

func delnorWrite(txn *ygo.TransactionMut, parent interface {
	Length() uint64
	InsertXmlElement(*ygo.TransactionMut, uint64, string) *ygo.XmlElement
	InsertXmlText(*ygo.TransactionMut, uint64) *ygo.XmlText
}, content []Node) {
	var text *ygo.XmlText
	for _, node := range content {
		if node.Type == "text" {
			if text == nil {
				text = parent.InsertXmlText(txn, parent.Length())
			}
			if err := text.InsertWithAttributes(txn, text.Length(), node.Text, formatsOf(node.Marks)); err != nil {
				panic(err)
			}
			continue
		}
		text = nil
		element := parent.InsertXmlElement(txn, parent.Length(), node.Type)
		for key, value := range present(node.Attrs) {
			element.SetAttributeAny(txn, key, value)
		}
		delnorWrite(txn, element, node.Content)
	}
}
