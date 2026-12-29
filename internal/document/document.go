// Package document reads and changes the content of pages as Yjs documents, and speaks the protocol
// with which editors exchange them. It is the only package that knows which Go implementation of
// Yjs is in use.
package document

import (
	"fmt"
	"maps"
	"slices"

	"github.com/Deln0r/ygo"

	"grindstone/internal/biz"
)

// field is the root that the editor's Collaboration extension binds by default.
const field = "default"

// document implements biz.PageDocument.
type document struct {
	doc *ygo.Doc
	// laidOut is what layout returned since the last change.
	laidOut *layout
}

// Open returns an empty document.
func Open() biz.PageDocument { return open() }

func open() *document {
	doc := ygo.NewDoc()
	// After a change of somebody else Yjs removes formats that look useless, and which ones those are
	// depends on what has arrived. Each editor does so and sends what it removed. A server that also did
	// could remove what an editor keeps, and a passage would lose its format. The library has no option
	// for that. It asks after these handlers whether the change is local, as after an edit made here.
	doc.OnAfterTransaction(func(txn *ygo.TransactionMut) { txn.Local = true })
	return &document{doc: doc}
}

// Load implements biz.PageDocument.
func (d *document) Load(update []byte) error {
	d.laidOut = nil
	if err := ygo.ApplyUpdate(d.doc, update); err != nil {
		return fmt.Errorf("apply stored page update: %w", err)
	}
	if ygo.HasPending(d.doc) {
		return fmt.Errorf("apply stored page update: %w", biz.ErrMissingUpdates)
	}
	return nil
}

// Apply implements biz.PageDocument.
func (d *document) Apply(update []byte) (edit biz.PageEdit, err error) {
	// The bytes come from outside. A panic in the library must cost its sender the connection and
	// not everybody the server.
	defer func() {
		if cause := recover(); cause != nil {
			edit, err = biz.PageEdit{}, fmt.Errorf("%w: panic: %v", biz.ErrMalformedUpdate, cause)
		}
	}()
	// The check comes first because applying ignores bytes after an update.
	if err := ygo.ValidateUpdate(update); err != nil {
		return biz.PageEdit{}, fmt.Errorf("%w: %v", biz.ErrMalformedUpdate, err)
	}
	edit, written, err := d.record(func() error {
		if err := ygo.ApplyUpdate(d.doc, update); err != nil {
			return fmt.Errorf("%w: %v", biz.ErrMalformedUpdate, err)
		}
		if ygo.HasPending(d.doc) {
			return biz.ErrMissingUpdates
		}
		return nil
	})
	edit.Buried = err == nil && buried(d.doc, written)
	return edit, err
}

// record runs change and returns what it added, and which part of it each replica wrote. The library can
// report one change in several updates.
func (d *document) record(change func() error) (edit biz.PageEdit, written ygo.UpdateMeta, err error) {
	d.laidOut = nil
	var updates [][]byte
	stop := d.doc.OnUpdate(func(update []byte, _ any) { updates = append(updates, slices.Clone(update)) })
	defer stop()
	if err := change(); err != nil {
		return biz.PageEdit{}, ygo.UpdateMeta{}, err
	}
	switch len(updates) {
	case 0:
		return edit, written, nil
	case 1:
		edit.Update = updates[0]
	default:
		merged, err := ygo.MergeUpdates(updates)
		if err != nil {
			return biz.PageEdit{}, ygo.UpdateMeta{}, fmt.Errorf("merge page updates: %w", err)
		}
		edit.Update = merged
	}
	written, err = ygo.ParseUpdateMeta(edit.Update)
	if err != nil {
		return biz.PageEdit{}, ygo.UpdateMeta{}, fmt.Errorf("read authors of a page update: %w", err)
	}
	edit.Clients = slices.Sorted(maps.Keys(written.To))
	return edit, written, nil
}

// Vector implements biz.PageDocument.
func (d *document) Vector() []byte { return ygo.EncodeStateVector(d.doc) }

// Missing implements biz.PageDocument.
func (d *document) Missing(vector []byte) ([]byte, error) {
	update, err := ygo.EncodeDiff(d.doc, vector)
	if err != nil {
		return nil, fmt.Errorf("%w: state vector: %v", biz.ErrMalformedUpdate, err)
	}
	return update, nil
}

// State implements biz.PageDocument.
func (d *document) State() []byte { return ygo.EncodeStateAsUpdate(d.doc) }

// Content implements biz.PageDocument.
func (d *document) Content() (biz.PageNode, error) {
	if err := d.requireOneRoot(); err != nil {
		return biz.PageNode{}, err
	}
	content, err := children(ygo.NewXmlFragment(d.doc, field), 1)
	if err != nil {
		return biz.PageNode{}, err
	}
	return biz.PageNode{Type: "doc", Content: content}, nil
}

// requireOneRoot refuses content beside that of the editor, which nobody would see.
func (d *document) requireOneRoot() error {
	txn := d.doc.ReadTxn()
	defer txn.Close()
	for name := range txn.RootBranches() {
		if name != field {
			return fmt.Errorf("%w: another root", biz.ErrInvalidPageContent)
		}
	}
	return nil
}

// Replace implements biz.PageDocument.
func (d *document) Replace(content biz.PageNode) (biz.PageEdit, error) {
	present, err := d.Content()
	if err != nil {
		return biz.PageEdit{}, err
	}
	from, to := present.Content, canonical(content).Content
	kept := biz.KeptBlocks(from, to)
	if len(kept) == len(from) && len(from) == len(to) {
		return biz.PageEdit{}, nil
	}
	fragment := ygo.NewXmlFragment(d.doc, field)
	edit, _, err := d.record(func() error {
		txn := d.doc.WriteTxn()
		defer txn.Commit()
		// From the last gap between them to the first, so that the positions before stay as they are.
		end := [2]int{len(from), len(to)}
		for i := len(kept); i >= 0; i-- {
			begin := [2]int{}
			if i > 0 {
				begin = [2]int{kept[i-1][0] + 1, kept[i-1][1] + 1}
			}
			if gone := end[0] - begin[0]; gone > 0 {
				fragment.Delete(txn, uint64(begin[0]), uint64(gone))
			}
			if err := insert(txn, fragment, uint64(begin[0]), to[begin[1]:end[1]]); err != nil {
				return err
			}
			if i > 0 {
				end = kept[i-1]
			}
		}
		return nil
	})
	edit.Removed = len(kept) < len(from)
	return edit, err
}
