// Package compare holds two Go implementations of Yjs to the same documents,
// made by real Tiptap editors. docs/research/collaboration-experiment.md
// records what it found.
package compare

// Node is a ProseMirror node as Tiptap's getJSON writes it, without the
// attributes that are null.
type Node struct {
	Type    string         `json:"type"`
	Attrs   map[string]any `json:"attrs,omitempty"`
	Content []Node         `json:"content,omitempty"`
	Marks   []Mark         `json:"marks,omitempty"`
	Text    string         `json:"text,omitempty"`
}

// Mark is a ProseMirror mark.
type Mark struct {
	Type  string         `json:"type"`
	Attrs map[string]any `json:"attrs,omitempty"`
}

// Library is what the page editor needs from an implementation of Yjs.
type Library interface {
	New() Document
	// Merge joins updates into one without a document.
	Merge(updates [][]byte) ([]byte, error)
	// Diff returns what update holds beyond the state vector.
	Diff(update, vector []byte) ([]byte, error)
}

// Document is one replica.
type Document interface {
	Apply(update []byte) error
	// Record applies update and returns everything that this changed, which is what the server stores
	// and sends to the others. It is nil when nothing changed.
	Record(update []byte) ([]byte, error)
	// Pending reports whether applied updates wait for others.
	Pending() bool
	State() []byte
	Vector() []byte
	// Read returns the root node of the editor's document.
	Read() Node
	// Write appends content to the document and returns the change alone.
	Write(content []Node) []byte
}

// field is the root that Tiptap's Collaboration extension binds by default.
const field = "default"
