package migration_test

import (
	"encoding/binary"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Deln0r/ygo"
	"github.com/Deln0r/ygo/protocol"
	"github.com/gorilla/websocket"

	"grindstone/tests/support"
)

// editor is a client of one open page with a Yjs document of its own, as the web application has. It
// writes the shapes that Tiptap's Collaboration extension writes: elements below the root
// "default", with their text in XML texts.
type editor struct {
	socket *websocket.Conn
	doc    *ygo.Doc
	// scope is read-write or readonly, and empty before the server decided.
	scope string
	// scopes, answers and refusals are everything that the server said so far. An answer is
	// "stored" or the reason of the refusal.
	scopes, answers []string
	// asked is the vector of the last request of the server for everything it lacks.
	asked []byte
	// synced is set once the server answered with what the client lacked.
	synced bool
	// people are the states of the others by client ID.
	people map[uint64]map[string]any
	// clock is that of the client's own participant.
	clock uint64
}

// dialPage opens a connection to the page without authenticating it.
func dialPage(t *testing.T, base, workspaceID, pageID string, headers ...string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	header := http.Header{}
	for i := 0; i < len(headers); i += 2 {
		header.Set(headers[i], headers[i+1])
	}
	socket, res, err := websocket.DefaultDialer.DialContext(t.Context(), "ws"+strings.TrimPrefix(base, "http")+"/api/v1/workspaces/"+workspaceID+"/pages/"+pageID+"/live", header)
	if err == nil {
		t.Cleanup(func() { socket.Close() })
	}
	return socket, res, err
}

// connectPage opens a connection for the document doc and sends the token, without waiting for an
// answer.
func (s team) connectPage(t *testing.T, base, token string, p wikiPage, doc *ygo.Doc) *editor {
	t.Helper()
	socket, _, err := dialPage(t, base, s.w.ID, p.ID)
	if err != nil {
		t.Fatalf("connection to the page: %v", err)
	}
	e := &editor{socket: socket, doc: doc, people: map[uint64]map[string]any{}}
	e.send(t, protocol.EncodeHocuspocusToken(token))
	return e
}

// openEditor opens the page with an empty document and waits until both sides have everything.
func (s team) openEditor(t *testing.T, base, token string, p wikiPage) *editor {
	t.Helper()
	return s.resumeEditor(t, base, token, p, ygo.NewDoc())
}

// resumeEditor is openEditor for a document that has something already.
func (s team) resumeEditor(t *testing.T, base, token string, p wikiPage, doc *ygo.Doc) *editor {
	t.Helper()
	e := s.connectPage(t, base, token, p, doc)
	e.await(t, "the scope", func() bool { return e.scope != "" })
	e.synchronize(t)
	if e.scope == "read-write" {
		e.answer(t)
		e.requireAnswer(t, "stored")
	}
	return e
}

// synchronize gets what the client lacks.
func (e *editor) synchronize(t *testing.T) {
	t.Helper()
	e.synced = false
	e.send(t, protocol.EncodeSyncMessage(protocol.EncodeSyncStep1(ygo.EncodeStateVector(e.doc))))
	e.await(t, "the document", func() bool { return e.synced })
}

// answer sends everything that the server lacks, once it asked for that.
func (e *editor) answer(t *testing.T) {
	t.Helper()
	e.await(t, "the request for edits", func() bool { return e.asked != nil })
	update, err := ygo.EncodeDiff(e.doc, e.asked)
	if err != nil {
		t.Fatal(err)
	}
	e.send(t, protocol.EncodeSyncMessage(protocol.EncodeSyncStep2(update)))
}

func (e *editor) send(t *testing.T, message []byte) {
	t.Helper()
	if err := e.socket.WriteMessage(websocket.BinaryMessage, message); err != nil {
		t.Fatalf("send: %v", err)
	}
}

func (e *editor) sendUpdate(t *testing.T, update []byte) {
	t.Helper()
	e.send(t, protocol.EncodeSyncMessage(protocol.EncodeUpdate(update)))
}

// receive takes in the next message.
func (e *editor) receive(t *testing.T) error {
	t.Helper()
	_ = e.socket.SetReadDeadline(time.Now().Add(liveLimit))
	kind, data, err := e.socket.ReadMessage()
	if err != nil {
		return err
	}
	message, rest, err := protocol.Read(data)
	if err != nil || len(rest) > 0 || kind != websocket.BinaryMessage {
		t.Fatalf("received %x of kind %d: %v", data, kind, err)
	}
	switch message.Type {
	case protocol.MessageAuth:
		auth, err := protocol.ReadHocuspocusAuth(message.Payload)
		if err != nil || auth.Type != protocol.HocuspocusAuthenticated {
			t.Fatalf("received the authentication %+v, %v", auth, err)
		}
		e.scope = auth.Value
		e.scopes = append(e.scopes, auth.Value)
	case protocol.MessageSync:
		if message.Sync.Type == protocol.SyncStep1 {
			e.asked = message.Sync.Payload
			return nil
		}
		if err := ygo.ApplyUpdate(e.doc, message.Sync.Payload); err != nil || ygo.HasPending(e.doc) {
			t.Fatalf("received an update that does not apply: %v", err)
		}
		e.synced = e.synced || message.Sync.Type == protocol.SyncStep2
	case protocol.MessageSyncStatus:
		answer := "stored"
		if message.Payload[0] == 0 {
			length := int(message.Payload[1])
			answer = string(message.Payload[2 : 2+length])
		}
		e.answers = append(e.answers, answer)
	case protocol.MessageAwareness:
		e.meet(t, message.Payload)
	default:
		t.Fatalf("received a message of type %d", message.Type)
	}
	return nil
}

// meet takes in who came, moved or left.
func (e *editor) meet(t *testing.T, update []byte) {
	t.Helper()
	next := func() uint64 {
		value, size := binary.Uvarint(update)
		if size <= 0 {
			t.Fatalf("received participants that end early")
		}
		update = update[size:]
		return value
	}
	for range next() {
		client := next()
		next() // The clock.
		size := next()
		var state map[string]any
		if err := json.Unmarshal(update[:size], &state); err != nil {
			t.Fatalf("received the participant %s: %v", update[:size], err)
		}
		update = update[size:]
		if state == nil {
			delete(e.people, client)
		} else {
			e.people[client] = state
		}
	}
}

// await receives messages until done is true.
func (e *editor) await(t *testing.T, what string, done func() bool) {
	t.Helper()
	for !done() {
		if err := e.receive(t); err != nil {
			t.Fatalf("waiting for %s with the text %q: %v", what, e.text(), err)
		}
	}
}

// awaitEnd requires that the server closes the connection with the code.
func (e *editor) awaitEnd(t *testing.T, code int) {
	t.Helper()
	var err error
	for err == nil {
		err = e.receive(t)
	}
	if !websocket.IsCloseError(err, code) {
		t.Fatalf("the connection ended with %v, want the close code %d", err, code)
	}
}

// requireAnswer requires that the server answers the next edit so.
func (e *editor) requireAnswer(t *testing.T, want string) {
	t.Helper()
	e.await(t, "an answer", func() bool { return len(e.answers) > 0 })
	got := e.answers[0]
	e.answers = e.answers[1:]
	if got != want {
		t.Fatalf("the server answered %s, want %s", got, want)
	}
}

func (e *editor) awaitText(t *testing.T, want string) {
	t.Helper()
	e.await(t, "the text "+want, func() bool { return e.text() == want })
}

func (e *editor) awaitScope(t *testing.T, want string) {
	t.Helper()
	e.await(t, "the scope "+want, func() bool { return e.scope == want })
}

func root(doc *ygo.Doc) *ygo.XmlFragment { return ygo.NewXmlFragment(doc, "default") }

// text returns the text of the client's document, with a line for each block at the top.
func (e *editor) text() string { return textOf(e.doc) }

func textOf(doc *ygo.Doc) string {
	var lines []string
	root(doc).Range(func(_ uint64, block any) bool {
		line := ""
		block.(*ygo.XmlElement).Range(func(_ uint64, child any) bool {
			line += child.(*ygo.XmlText).String()
			return true
		})
		lines = append(lines, line)
		return true
	})
	return strings.Join(lines, "\n")
}

// changed changes a document and returns the update that says so.
func changed(t *testing.T, doc *ygo.Doc, change func(*ygo.TransactionMut, *ygo.XmlFragment)) []byte {
	t.Helper()
	fragment := root(doc)
	before := ygo.EncodeStateVector(doc)
	txn := doc.WriteTxn()
	change(txn, fragment)
	txn.Commit()
	update, err := ygo.EncodeDiff(doc, before)
	if err != nil {
		t.Fatal(err)
	}
	return update
}

// paragraph adds one with the text at the end.
func paragraph(text string) func(*ygo.TransactionMut, *ygo.XmlFragment) {
	return block("paragraph", text)
}

func block(name, text string) func(*ygo.TransactionMut, *ygo.XmlFragment) {
	return func(txn *ygo.TransactionMut, f *ygo.XmlFragment) {
		content := f.InsertXmlElement(txn, f.Length(), name).InsertXmlText(txn, 0)
		if err := content.Insert(txn, 0, text); err != nil {
			panic(err)
		}
	}
}

// typed inserts the text into a block at the top, which has one text, at the index.
func typed(block, at uint64, text string) func(*ygo.TransactionMut, *ygo.XmlFragment) {
	return func(txn *ygo.TransactionMut, f *ygo.XmlFragment) {
		if err := f.Get(block).(*ygo.XmlElement).Get(0).(*ygo.XmlText).Insert(txn, at, text); err != nil {
			panic(err)
		}
	}
}

// erased deletes length characters of a block at the top from the index on.
func erased(block, at, length uint64) func(*ygo.TransactionMut, *ygo.XmlFragment) {
	return func(txn *ygo.TransactionMut, f *ygo.XmlFragment) {
		if err := f.Get(block).(*ygo.XmlElement).Get(0).(*ygo.XmlText).Delete(txn, at, length); err != nil {
			panic(err)
		}
	}
}

// struck strikes length characters of a block at the top through, from the index on.
func struck(block, at, length uint64) func(*ygo.TransactionMut, *ygo.XmlFragment) {
	return func(txn *ygo.TransactionMut, f *ygo.XmlFragment) {
		if err := f.Get(block).(*ygo.XmlElement).Get(0).(*ygo.XmlText).Format(txn, at, length, ygo.Attrs{"strike": map[string]any{}}); err != nil {
			panic(err)
		}
	}
}

// change makes a change and sends it, without waiting for the answer.
func (e *editor) change(t *testing.T, change func(*ygo.TransactionMut, *ygo.XmlFragment)) (update []byte) {
	t.Helper()
	update = changed(t, e.doc, change)
	e.sendUpdate(t, update)
	return update
}

// save is change for something that is stored.
func (e *editor) save(t *testing.T, change func(*ygo.TransactionMut, *ygo.XmlFragment)) (update []byte) {
	t.Helper()
	update = e.change(t, change)
	e.requireAnswer(t, "stored")
	return update
}

// present says where the cursor of the client is. claimed is what it says about its user.
func (e *editor) present(t *testing.T, client uint64, state string) {
	t.Helper()
	e.clock++
	update := binary.AppendUvarint([]byte{1}, client)
	update = binary.AppendUvarint(update, e.clock)
	update = append(binary.AppendUvarint(update, uint64(len(state))), state...)
	e.send(t, protocol.EncodeAwareness(update))
}

// peopleIn returns the names of the others whom the client sees, in order.
func (e *editor) peopleIn() string {
	var names []string
	for state := range maps.Values(e.people) {
		names = append(names, state["user"].(map[string]any)["name"].(string))
	}
	slices.Sort(names)
	return strings.Join(names, " ")
}

func (e *editor) awaitPeople(t *testing.T, want string) {
	t.Helper()
	e.await(t, "the participants "+want, func() bool { return e.peopleIn() == want })
}

// pageContent is what the API answers about the content of a page.
type pageContent struct {
	Revision int
	Content  json.RawMessage
	Text     string
}

func (s team) contentOf(t *testing.T, token string, p wikiPage) pageContent {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("pages/"+p.ID+"/content"), "", token, 200, "")
	return decoded[pageContent](t, b)
}

// requireContent compares what is stored for the page with the revision and the text.
func (s team) requireContent(t *testing.T, p wikiPage, revision int, text string) {
	t.Helper()
	if got := s.contentOf(t, s.owner, p); got.Revision != revision || got.Text != text {
		t.Errorf("the page has the text %q at revision %d, want %q at %d", got.Text, got.Revision, text, revision)
	}
}

// awaitFound waits until a search finds exactly these pages, because their text follows in the
// background.
func (s team) awaitFound(t *testing.T, token, query string, want ...string) {
	t.Helper()
	support.Poll(t, liveLimit, "the search for "+query, func() bool { return slices.Equal(s.find(t, token, query), want) })
}
