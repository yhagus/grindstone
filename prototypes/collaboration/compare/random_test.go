package compare

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"strconv"
	"testing"
)

// scenario is a page that several people edited at once in Yjs, as client/random.mjs makes it.
type scenario struct {
	Updates []hexBytes
	// AnyOrder and CausalOrder name updates by index. Those of one step are joined first.
	AnyOrder, CausalOrder [][]int
	// State, Vector and Content are those of everybody at the end.
	State, Vector hexBytes
	Content       Node
	Converged     bool
}

func (s scenario) steps(order [][]int) [][]hexBytes {
	steps := make([][]hexBytes, len(order))
	for i, indexes := range order {
		for _, index := range indexes {
			steps[i] = append(steps[i], s.Updates[index])
		}
	}
	return steps
}

// replay asks for what Yjs makes of the steps.
type replay struct {
	Steps   [][]hexBytes `json:"steps"`
	Cleanup bool         `json:"cleanup"`
}

type replayed struct {
	Content Node
	Vector  hexBytes
	Waits   bool
	Deleted [][]uint64
}

// yjs is a running client/random.mjs.
type yjs struct {
	requests *json.Encoder
	answers  *json.Decoder
}

func startYjs(t *testing.T) yjs {
	t.Helper()
	cmd := exec.Command("node", "../client/random.mjs")
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		in.Close()
		_, _ = io.Copy(io.Discard, out)
		if err := cmd.Wait(); err != nil {
			t.Errorf("random.mjs: %v", err)
		}
	})
	return yjs{json.NewEncoder(in), json.NewDecoder(bufio.NewReader(out))}
}

func (y yjs) ask(t *testing.T, request, answer any) {
	t.Helper()
	if err := y.requests.Encode(request); err != nil {
		t.Fatal(err)
	}
	if err := y.answers.Decode(answer); err != nil {
		t.Fatal(err)
	}
}

// tally counts in how many documents something differed, and keeps the first seeds.
type tally map[string][]int

func (d tally) add(what string, seed int) {
	if seeds := d[what]; len(seeds) == 0 || seeds[len(seeds)-1] != seed {
		d[what] = append(seeds, seed)
	}
}

func (d tally) String() string {
	text := ""
	for _, what := range slices.Sorted(maps.Keys(d)) {
		text += fmt.Sprintf("\n  %6d  %s, seeds %v", len(d[what]), what, d[what][:min(5, len(d[what]))])
	}
	if text == "" {
		return " no differences"
	}
	return text
}

func setting(t *testing.T, name string, otherwise int) int {
	t.Helper()
	text := os.Getenv(name)
	if text == "" {
		return otherwise
	}
	value, err := strconv.Atoi(text)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return value
}

// candidate is a library in one of its settings. The server uses chosen.
type candidate struct {
	name    string
	library Library
	// keeps says that library does not tidy formats.
	keeps bool
}

const chosen = "Deln0r keeps formats"

var candidates = []candidate{
	{chosen, Delnor{KeepFormats: true}, true},
	{"Deln0r", Delnor{}, false},
	{"reearth keeps formats", Reearth{KeepFormats: true}, true},
	{"reearth", Reearth{}, false},
}

// orders are those in which every candidate gets the updates.
var orders = [2]string{"any order", "order of the server"}

// TestRandomDocuments makes pages that several people edited at once, applies their updates in other orders
// and compares the result with what Yjs shows everybody. Only a difference of the chosen candidate
// fails, the others are for reference. RANDOM_SEED is the first document and RANDOM_DOCUMENTS the
// number of them.
func TestRandomDocuments(t *testing.T) {
	first, documents := setting(t, "RANDOM_SEED", 1), setting(t, "RANDOM_DOCUMENTS", 1000)
	found := map[string]tally{"Yjs": {}, "Yjs keeps formats": {}}
	for _, c := range candidates {
		found[c.name] = tally{}
	}
	node, updates := startYjs(t), 0
	for seed := first; seed < first+documents; seed++ {
		var s scenario
		node.ask(t, map[string]int{"seed": seed}, &s)
		if !s.Converged {
			t.Fatalf("seed %d: Yjs itself did not converge", seed)
		}
		updates += len(s.Updates)
		s.Content = normal(t, s.Content)
		tidied, kept := s.replay(t, node, true), s.replay(t, node, false)
		for name, own := range map[string][2]replayed{"Yjs": tidied, "Yjs keeps formats": kept} {
			for i, order := range orders {
				if own[i].Waits {
					found[name].add(order+": waits for one more update", seed)
				} else if !reflect.DeepEqual(own[i].Content, s.Content) {
					found[name].add(order+": content", seed)
				}
			}
		}
		for _, c := range candidates {
			expected := tidied
			if c.keeps {
				expected = kept
			}
			compareRandom(t, node, c.library, s, expected, func(what string) { found[c.name].add(what, seed) })
		}
	}
	for _, name := range slices.Sorted(maps.Keys(found)) {
		t.Logf("%s, %d documents, %d updates:%v", name, documents, updates, found[name])
	}
	if len(found[chosen]) > 0 {
		t.Errorf("%s differs from Yjs:%v", chosen, found[chosen])
	}
}

// replay returns what Yjs has after each of the orders.
func (s scenario) replay(t *testing.T, node yjs, cleanup bool) (after [2]replayed) {
	t.Helper()
	node.ask(t, map[string]any{"replays": []replay{{s.steps(s.AnyOrder), cleanup}, {s.steps(s.CausalOrder), cleanup}}}, &after)
	for i := range after {
		after[i].Content = normal(t, after[i].Content)
	}
	return after
}

// compareRandom reports each kind of difference between library and Yjs. expected holds what Yjs has after
// the same orders.
func compareRandom(t *testing.T, node yjs, library Library, s scenario, expected [2]replayed, differs func(what string)) {
	t.Helper()
	apply := func(steps ...[]byte) Document {
		doc := library.New()
		for _, update := range steps {
			if err := doc.Apply(update); err != nil {
				differs("refused an update: " + err.Error())
			}
		}
		return doc
	}
	shown := func(doc Document) Node { return normal(t, doc.Read()) }
	is := func(what string, got, want Node) {
		if !reflect.DeepEqual(got, want) {
			differs(what)
		}
	}

	joined := make([][]byte, len(s.AnyOrder))
	for i, step := range s.steps(s.AnyOrder) {
		joined[i] = step[0]
		if len(step) > 1 {
			var err error
			if joined[i], err = library.Merge(raw(step)); err != nil {
				t.Fatal(err)
			}
		}
	}
	late := apply(joined...)
	// The server stores what each update changed, builds the page from that, and compacts it.
	served := library.New()
	var stored [][]byte
	for _, step := range s.CausalOrder {
		change, err := served.Record(s.Updates[step[0]])
		if err != nil {
			t.Fatal(err)
		}
		if served.Pending() {
			differs("order of the server: updates wait")
		}
		if change != nil {
			stored = append(stored, change)
		}
	}
	docs := [2]Document{late, served}
	for i, order := range orders {
		content := shown(docs[i])
		var got []replayed
		state := [][]hexBytes{{docs[i].State()}}
		node.ask(t, map[string]any{"replays": []replay{{state, true}, {state, false}}}, &got)
		is(order+": content of Yjs after the same order", content, expected[i].Content)
		if docs[i].Pending() != expected[i].Waits {
			differs(order + ": waits, or Yjs does")
		}
		if expected[i].Waits {
			if err := docs[i].Apply(s.State); err != nil {
				t.Fatal(err)
			}
			is(order+": content after one more update", shown(docs[i]), s.Content)
			continue
		}
		if !reflect.DeepEqual(got[1].Deleted, expected[i].Deleted) {
			differs(order + ": deleted parts of Yjs after the same order")
		}
		is(order+": content", content, s.Content)
		is(order+": content after compaction", shown(apply(docs[i].State())), content)
		is(order+": what Yjs makes of the state", normal(t, got[0].Content), content)
		if !slices.Equal(got[0].Vector, s.Vector) {
			differs(order + ": state vector")
		}
	}
	is("content of the stored changes", shown(apply(stored...)), shown(served))
	is("content of the state of Yjs", shown(apply(s.State)), s.Content)
}
