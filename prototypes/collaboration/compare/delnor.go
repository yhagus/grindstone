package compare

import "github.com/Deln0r/ygo"

// Delnor is github.com/Deln0r/ygo.
type Delnor struct{}

type delnorDocument struct{ doc *ygo.Doc }

func (Delnor) New() Document                              { return delnorDocument{ygo.NewDoc()} }
func (Delnor) Merge(updates [][]byte) ([]byte, error)     { return ygo.MergeUpdates(updates) }
func (Delnor) Diff(update, vector []byte) ([]byte, error) { return ygo.DiffUpdate(update, vector) }

func (d delnorDocument) Apply(update []byte) error {
	if err := ygo.ValidateUpdate(update); err != nil {
		return err
	}
	return ygo.ApplyUpdate(d.doc, update)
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
