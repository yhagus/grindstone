package compare

import (
	"encoding/binary"
	"fmt"
	"slices"
	"testing"
	"time"
)

// TestConflictScan times updates that are valid but built to be slow: one
// client writes a long text letter by letter, and another places each of its
// letters behind the first one, which can pass over the whole text every time.
func TestConflictScan(t *testing.T) {
	const letters = 10000
	text := binary.AppendUvarint(nil, letters)
	// The first letter is in a root the editor does not read.
	text = append(text, 1, 0, 4, 1, 1, 'x', 1, 'a')
	for clock := range uint64(letters - 1) {
		text = append(text, 0x84, 1)
		text = binary.AppendUvarint(text, clock)
		text = append(text, 1, 'a')
	}
	behind := binary.AppendUvarint(nil, letters)
	behind = append(behind, 2, 0)
	for range letters {
		behind = append(behind, 0x84, 1, 0, 1, 'b')
	}
	forms := map[string][]hexBytes{
		"one update":  {slices.Concat([]byte{2}, behind, text, []byte{0})},
		"two updates": {slices.Concat([]byte{1}, text, []byte{0}), slices.Concat([]byte{1}, behind, []byte{0})},
	}
	for form, updates := range forms {
		size := len(slices.Concat(raw(updates)...))
		for name, library := range libraries {
			t.Run(fmt.Sprintf("%s/%s", form, name), func(t *testing.T) {
				start := time.Now()
				doc := library.New()
				for _, update := range updates {
					if err := doc.Apply(update); err != nil {
						t.Fatal(err)
					}
				}
				t.Logf("%d bytes took %v", size, time.Since(start))
			})
		}
		t.Run(form+"/Yjs", func(t *testing.T) {
			start := time.Now()
			var got []reading
			node(t, "read.mjs", [][]hexBytes{updates}, &got)
			t.Logf("%d bytes took %v, start of Node included", size, time.Since(start))
		})
	}
}
