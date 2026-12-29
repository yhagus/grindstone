package compare

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

var libraries = map[string]Library{"Deln0r": Delnor{KeepFormats: true}, "reearth": Reearth{KeepFormats: true}}

type sample struct {
	Name    string
	Updates []hexBytes
	State   hexBytes
	Content Node
}

type hexBytes []byte

func (h *hexBytes) UnmarshalText(text []byte) (err error) {
	*h, err = hex.DecodeString(string(text))
	return err
}
func (h hexBytes) MarshalText() ([]byte, error) { return []byte(hex.EncodeToString(h)), nil }

// node runs a script of the client and decodes what it prints.
func node(t *testing.T, script string, input, answer any) {
	t.Helper()
	body, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "node", "../client/"+script)
	cmd.Stdin, cmd.Stderr = bytes.NewReader(body), os.Stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s: %v", script, err)
	}
	if err := json.Unmarshal(out, answer); err != nil {
		t.Fatalf("%s: %v", script, err)
	}
}

func samples(t *testing.T) []sample {
	t.Helper()
	var all []sample
	node(t, "samples.mjs", nil, &all)
	if len(all) == 0 {
		t.Fatal("no samples")
	}
	return all
}

func raw(updates []hexBytes) [][]byte {
	plain := make([][]byte, len(updates))
	for i, update := range updates {
		plain[i] = update
	}
	return plain
}

// normal removes the differences JSON and Tiptap make without meaning one:
// null attributes, the order of marks, the types of numbers and where a text
// is cut.
func normal(t *testing.T, n Node) Node {
	t.Helper()
	body, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	var plain Node
	if err := json.Unmarshal(body, &plain); err != nil {
		t.Fatal(err)
	}
	var clean func(n *Node)
	clean = func(n *Node) {
		if n.Attrs = present(n.Attrs); len(n.Attrs) == 0 {
			n.Attrs = nil
		}
		for i := range n.Marks {
			if n.Marks[i].Attrs = present(n.Marks[i].Attrs); len(n.Marks[i].Attrs) == 0 {
				n.Marks[i].Attrs = nil
			}
		}
		if sortMarks(n.Marks); len(n.Marks) == 0 {
			n.Marks = nil
		}
		var content []Node
		for _, child := range n.Content {
			clean(&child)
			// Texts side by side with the same marks are one for the editor.
			if last := len(content) - 1; last >= 0 && child.Type == "text" && content[last].Type == "text" && reflect.DeepEqual(content[last].Marks, child.Marks) {
				content[last].Text += child.Text
				continue
			}
			content = append(content, child)
		}
		n.Content = content
	}
	clean(&plain)
	return plain
}

func same(t *testing.T, what string, got, want Node) {
	t.Helper()
	got, want = normal(t, got), normal(t, want)
	if !reflect.DeepEqual(got, want) {
		a, _ := json.Marshal(got)
		b, _ := json.Marshal(want)
		t.Errorf("%s:\n got %.1500s\nwant %.1500s", what, a, b)
	}
}

type reading struct {
	Content Node
	Changed bool
}

func TestDocuments(t *testing.T) {
	all := samples(t)
	for name, library := range libraries {
		for _, s := range all {
			t.Run(name+"/"+s.Name, func(t *testing.T) {
				start := time.Now()
				doc := library.New()
				for _, update := range s.Updates {
					if err := doc.Apply(update); err != nil {
						t.Fatal(err)
					}
				}
				applied := time.Since(start)
				if doc.Pending() {
					t.Error("updates still wait after all were applied")
				}
				same(t, "content after the single updates", doc.Read(), s.Content)

				start = time.Now()
				loaded := library.New()
				if err := loaded.Apply(s.State); err != nil {
					t.Fatal(err)
				}
				took := time.Since(start)
				same(t, "content after the state of Yjs", loaded.Read(), s.Content)

				merged, err := library.Merge(raw(s.Updates))
				if err != nil {
					t.Fatal(err)
				}
				// Half of the updates, then only what is missing.
				half := library.New()
				for _, update := range s.Updates[:len(s.Updates)/2] {
					if err := half.Apply(update); err != nil {
						t.Fatal(err)
					}
				}
				missing, err := library.Diff(merged, half.Vector())
				if err != nil {
					t.Fatal(err)
				}
				if err := half.Apply(missing); err != nil {
					t.Fatal(err)
				}
				same(t, "content after half of the updates and the difference", half.Read(), s.Content)

				// The same content written by Go, once as a new document and
				// once behind the existing one.
				fresh := library.New()
				fresh.Write(s.Content.Content)
				change := doc.Write(s.Content.Content)

				var got []reading
				node(t, "read.mjs", [][]hexBytes{{doc.State()}, {merged}, {fresh.State()}, {s.State, change}}, &got)
				twice := Node{Type: "doc", Content: slices.Concat(s.Content.Content, s.Content.Content)}
				for i, want := range []Node{twice, s.Content, s.Content, twice} {
					what := []string{"state written by Go", "merged updates", "new document from Go", "change made by Go"}[i]
					same(t, "Tiptap reads the "+what, got[i].Content, want)
					if got[i].Changed {
						t.Errorf("Tiptap repaired the %s", what)
					}
				}
				t.Logf("%d updates applied in %v, state of %d bytes loaded in %v, re-encoded as %d, merged as %d",
					len(s.Updates), applied, len(s.State), took, len(loaded.State()), len(merged))
			})
		}
	}
}

// TestGap checks that a missing update can be noticed before it is stored. It
// leaves out one that inserts: a missing update that only deletes takes no
// clock, so no implementation of Yjs can notice it.
func TestGap(t *testing.T) {
	s := samples(t)[2]
	for name, library := range libraries {
		t.Run(name, func(t *testing.T) {
			doc := library.New()
			for _, update := range slices.Concat(s.Updates[:5], s.Updates[6:7]) {
				if err := doc.Apply(update); err != nil {
					t.Fatal(err)
				}
			}
			if !doc.Pending() {
				t.Error("the document does not report the missing update")
			}
			if err := doc.Apply(s.Updates[5]); err != nil {
				t.Fatal(err)
			}
			if doc.Pending() {
				t.Error("the document still waits after the missing update arrived")
			}
		})
	}
}

// TestMalformed damages real updates and offers crafted ones. No input may
// panic, hang or take memory out of proportion to its size.
func TestMalformed(t *testing.T) {
	s := samples(t)[0]
	crafted := map[string]string{
		"empty":                                "",
		"text":                                 hex.EncodeToString([]byte("not an update")),
		"claims 2^53 clients":                  "ffffffffffffff0f",
		"claims 2^53 structs":                  "01ffffffffffffff0f0100",
		"deleted range of 2^53":                "00010101ffffffffffffff0f",
		"skip of 2^53":                         "010101000affffffffffffff0f00",
		"garbage collected run of 2^53":        "0101010000ffffffffffffff0f00",
		"string longer than the update":        "0101010004010764656661756c74ffffffff0f6100",
		"bytes after the update":               "000000",
		"item in a parent that does not exist": "010101000700" + "0909" + "030161" + "00",
	}
	for name, library := range libraries {
		t.Run(name, func(t *testing.T) {
			for what, input := range crafted {
				update, err := hex.DecodeString(input)
				if err != nil {
					t.Fatal(what, err)
				}
				outcome := offer(t, library, what, update)
				t.Logf("%-38s %s", what, outcome)
			}
			random := rand.New(rand.NewPCG(1, 2))
			outcomes := map[string]int{}
			for i := range 20000 {
				update := slices.Clone([]byte(s.State))
				if i%4 == 0 {
					update = update[:random.IntN(len(update))]
				}
				for range 1 + random.IntN(4) {
					if len(update) > 0 {
						update[random.IntN(len(update))] = byte(random.Uint32())
					}
				}
				outcomes[offer(t, library, fmt.Sprintf("damaged update %d (%x)", i, update), update)]++
			}
			t.Logf("20000 damaged updates: %v", outcomes)
		})
	}
}

func offer(t *testing.T, library Library, what string, update []byte) (outcome string) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%.3000s: panic: %v", what, r)
			outcome = "panic"
		}
	}()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	doc := library.New()
	err := doc.Apply(update)
	if err == nil {
		doc.Read()
		doc.State()
	}
	took := time.Since(start)
	runtime.ReadMemStats(&after)
	if grew := after.TotalAlloc - before.TotalAlloc; grew > 64<<20 || took > 2*time.Second {
		t.Errorf("%.3000s: took %v and allocated %d bytes", what, took, grew)
	}
	switch {
	case err != nil:
		return "refused"
	case doc.Pending():
		return "waits"
	}
	return "applied"
}
