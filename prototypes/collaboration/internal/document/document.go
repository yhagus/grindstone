// Package document reads and changes one collaborative document. It is the
// only package that knows which Go implementation of Yjs is in use.
package document

import (
	"errors"
	"fmt"

	"github.com/Deln0r/ygo"
)

// field is the root that Tiptap's Collaboration extension binds by default.
const field = "default"

// maxDepth is more than an editor nests in practice. Reading recurses, so an
// update must not decide how deep.
const maxDepth = 100

var (
	// ErrInvalid is wrapped by the error for bytes that are no update, and for
	// an update whose result no editor could show.
	ErrInvalid = errors.New("invalid update")
	// ErrGap is returned for an update that builds on others this document
	// has not received.
	ErrGap = errors.New("update builds on missing updates")
)

// Document is one replica. It is not safe for concurrent use. After an error
// from Apply it may hold part of the refused update: discard it.
type Document struct {
	doc *ygo.Doc
}

// Open builds a document from its stored updates, a snapshot first if any.
func Open(updates ...[]byte) (*Document, error) {
	d := &Document{doc: ygo.NewDoc()}
	for _, update := range updates {
		if err := d.Load(update); err != nil {
			return nil, err
		}
	}
	return d, nil
}

// Load adds the next stored update. It skips the checks of Apply, which the
// update passed before it was stored.
func (d *Document) Load(update []byte) error {
	if err := ygo.ApplyUpdate(d.doc, update); err != nil {
		return fmt.Errorf("apply stored update: %w", err)
	}
	if ygo.HasPending(d.doc) {
		return fmt.Errorf("apply stored update: %w", ErrGap)
	}
	return nil
}

// Apply adds an update from outside and returns the part that was new, nil if
// the document held all of it.
func (d *Document) Apply(update []byte) (change []byte, err error) {
	// The check comes first because applying ignores bytes after an update.
	if err := ygo.ValidateUpdate(update); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	change, err = d.record(func() error { return ygo.ApplyUpdate(d.doc, update) })
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if ygo.HasPending(d.doc) {
		return nil, ErrGap
	}
	if change == nil {
		return nil, nil
	}
	if err := d.check(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	return change, nil
}

// record runs edit and returns the update that carries what it changed.
func (d *Document) record(edit func() error) (change []byte, err error) {
	stop := d.doc.OnUpdate(func(update []byte, _ any) { change = update })
	defer stop()
	err = edit()
	return change, err
}

// Vector returns the state vector, which tells a peer what this document has.
func (d *Document) Vector() []byte { return ygo.EncodeStateVector(d.doc) }

// Missing returns an update with what a peer with the given state vector lacks.
func (d *Document) Missing(vector []byte) ([]byte, error) {
	update, err := ygo.EncodeDiff(d.doc, vector)
	if err != nil {
		return nil, fmt.Errorf("%w: state vector: %v", ErrInvalid, err)
	}
	return update, nil
}

// State returns the document as one update, without the content that was
// deleted.
func (d *Document) State() []byte { return ygo.EncodeStateAsUpdate(d.doc) }

// Content returns what an editor shows.
func (d *Document) Content() Node {
	return Node{Type: "doc", Content: children(ygo.NewXmlFragment(d.doc, field))}
}

// Replace makes content the document's content and returns the change. The
// change is an ordinary edit, so connected editors merge it with their own.
func (d *Document) Replace(content Node) (change []byte, err error) {
	if content.Type != "doc" {
		return nil, fmt.Errorf("replace content: root is %q, not a doc", content.Type)
	}
	fragment := ygo.NewXmlFragment(d.doc, field)
	return d.record(func() (err error) {
		txn := d.doc.WriteTxn()
		defer func() { txn.Commit() }()
		fragment.Delete(txn, 0, fragment.Length())
		return insert(txn, fragment, content.Content)
	})
}
