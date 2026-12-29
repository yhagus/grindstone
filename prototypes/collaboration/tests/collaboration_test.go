package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/Deln0r/ygo/protocol"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5"
)

func TestCollaboration(t *testing.T) {
	env := start(t)
	t.Run("concurrent_edits", env.concurrentEdits)
	t.Run("interrupted_network", env.interruptedNetwork)
	t.Run("lost_acknowledgement", env.lostAcknowledgement)
	t.Run("duplicate_update", env.duplicateUpdate)
	t.Run("read_only", env.readOnly)
	t.Run("changed_role", env.changedRole)
	t.Run("unannounced_change", env.unannouncedChange)
	t.Run("ended_session", env.endedSession)
	t.Run("restart", env.restart)
	t.Run("two_replicas", env.twoReplicas)
	t.Run("text_and_compaction", env.textAndCompaction)
	t.Run("automatic_compaction", env.automaticCompaction)
	t.Run("restore", env.restore)
	t.Run("copy", env.copy)
	t.Run("malformed", env.malformed)
}

func (e *environment) concurrentEdits(t *testing.T) {
	s := e.server(t)
	doc := s.document()
	ada := s.join(doc, "Ada", "read-write")
	ada.setContent(paragraph("shared"))
	bo := s.join(doc, "Bo", "read-write")
	bo.shows("shared")

	ada.typeAt("start", "Ada was here, ")
	bo.typeAt("end", ", said Bo")
	for _, p := range []*participant{ada, bo} {
		p.shows("Ada was here, shared, said Bo")
		p.saved()
	}
	if got := s.text(doc); got != "Ada was here, shared, said Bo" {
		t.Errorf("stored text = %q", got)
	}

	// Both claimed to be Mallory.
	bo.do("focus", nil, nil)
	ada.until("Ada sees Bo and his cursor", func(now state) bool {
		return slices.Equal(now.Others, []string{"Bo"}) && now.Carets == 1
	})
	bo.do("disconnect", nil, nil)
	ada.until("Bo is gone", func(now state) bool { return len(now.Others) == 0 && now.Carets == 0 })
}

func (e *environment) interruptedNetwork(t *testing.T) {
	s := e.server(t)
	doc := s.document()
	bo := s.join(doc, "Bo", "read-write")
	bo.setContent(paragraph("base"))
	bo.saved()

	network := newProxy(t, s.addr)
	ada := open(t, network.addr(), doc, doc+"-Ada")
	ada.shows("base")
	network.cut()
	ada.until("Ada is offline", func(now state) bool { return now.Connection != "connected" })
	bo.until("Ada has left", func(now state) bool { return len(now.Others) == 0 })
	ada.typeAt("start", "offline ")
	bo.typeAt("end", " online")
	bo.saved()
	if now := ada.state(); !now.Unsaved {
		t.Error("Ada's offline edit counts as saved")
	}
	if got := s.text(doc); got != "base online" {
		t.Errorf("stored text = %q before Ada returned", got)
	}

	network.restore()
	for _, p := range []*participant{ada, bo} {
		p.shows("offline base online")
		p.saved()
	}
	if got := s.text(doc); got != "offline base online" {
		t.Errorf("stored text = %q", got)
	}
	bo.until("Ada is back", func(now state) bool { return slices.Equal(now.Others, []string{"Ada"}) })
}

// The server stores an edit, and the network fails before it can say so.
func (e *environment) lostAcknowledgement(t *testing.T) {
	s := e.server(t)
	doc := s.document()
	network := newProxy(t, s.addr)
	ada := open(t, network.addr(), doc, doc+"-Ada")
	ada.until("Ada may write", func(now state) bool { return now.Scope == "read-write" && !now.Unsaved })
	ada.setContent(paragraph("one"))
	ada.saved()

	network.mute()
	ada.typeAt("end", " two")
	eventually(t, "the edit is stored", func() bool { return s.text(doc) == "one two" })
	if now := ada.state(); !now.Unsaved {
		t.Error("Ada's edit counts as saved without an answer")
	}

	network.cut()
	network.restore()
	ada.until("the repeated edit is acknowledged", func(now state) bool { return now.Connection == "connected" && !now.Unsaved })
	ada.shows("one two")
	if got := s.text(doc); got != "one two" {
		t.Errorf("stored text = %q", got)
	}
}

func (e *environment) duplicateUpdate(t *testing.T) {
	s := e.server(t)
	doc := s.document()
	ada := s.join(doc, "Ada", "read-write")
	ada.setContent(paragraph("once"))
	ada.typeAt("end", " more")
	ada.saved()

	again := s.dial(doc)
	again.handshake(doc+"-Bo", ada.update("fullUpdate"))
	for range 3 {
		again.send(protocol.EncodeSyncMessage(protocol.EncodeUpdate(ada.update("lastUpdate"))))
	}
	if got := again.answers(4); !slices.Equal(got, []bool{true, true, true, true}) {
		t.Errorf("answers to repeated updates = %v, want all stored", got)
	}
	ada.shows("once more")
	if got := s.text(doc); got != "once more" {
		t.Errorf("stored text = %q", got)
	}
	// setContent and typeAt made one update each. The repeats made none.
	var compacted struct{ RemovedUpdates int }
	s.call(doc+"-Ada", "POST", "/documents/"+doc+"/compact", nil, http.StatusOK, &compacted)
	if compacted.RemovedUpdates != 2 {
		t.Errorf("stored updates = %d, want 2", compacted.RemovedUpdates)
	}
}

func (e *environment) readOnly(t *testing.T) {
	s := e.server(t)
	doc := s.document()
	ada := s.join(doc, "Ada", "read-write")
	ada.setContent(paragraph("for reading"))
	ada.saved()
	rae := s.join(doc, "Rae", "readonly")
	rae.shows("for reading")
	ada.until("Ada sees the reader", func(now state) bool { return slices.Equal(now.Others, []string{"Rae"}) })

	// The page would not let her type. Her edit stays local, and sending it
	// anyway gets it refused.
	rae.typeAt("end", " and writing")
	if now := rae.state(); !now.Unsaved {
		t.Error("a reader's edit counts as saved")
	}
	hostile := s.dial(doc)
	hostile.handshake(doc+"-Rae", rae.update("fullUpdate"))
	hostile.send(protocol.EncodeSyncMessage(protocol.EncodeUpdate(rae.update("lastUpdate"))))
	if got := hostile.answers(2); !slices.Equal(got, []bool{false, false}) {
		t.Errorf("answers to a reader = %v, want both refused", got)
	}
	for _, request := range []string{"/revisions", "/revisions/1/restore", "/compact"} {
		s.call(doc+"-Rae", "POST", "/documents/"+doc+request, map[string]string{"name": "x"}, http.StatusForbidden, nil)
	}

	// Reading goes on after the refusal.
	ada.typeAt("start", "still ")
	rae.shows("still for reading and writing")
	if got := s.text(doc); got != "still for reading" {
		t.Errorf("stored text = %q", got)
	}
	ada.shows("still for reading")
}

func (e *environment) changedRole(t *testing.T) {
	s := e.server(t)
	doc := s.document()
	ada := s.join(doc, "Ada", "read-write")
	ada.setContent(paragraph("base"))
	ada.saved()
	bo := s.join(doc, "Bo", "read-write")

	s.allow(doc, "Bo", "reader")
	bo.until("Bo may only read", func(now state) bool { return now.Scope == "readonly" })
	bo.typeAt("end", " kept")
	ada.typeAt("start", "the ")
	bo.shows("the base kept")
	if got := s.text(doc); got != "the base" {
		t.Errorf("stored text = %q while Bo may only read", got)
	}

	// The edit he could not save is asked for when he may write again.
	s.allow(doc, "Bo", "editor")
	bo.saved()
	ada.shows("the base kept")

	s.fixture("DELETE", "/documents/"+doc+"/access/Bo", nil)
	bo.until("Bo is out", func(now state) bool { return now.Connection == "closed" && now.CloseCode == 4403 })
	bo.typeAt("end", " lost")
	ada.typeAt("end", " and private")
	ada.saved()
	if got := bo.text(); got != "the base kept lost" {
		t.Errorf("Bo sees %q after his access ended", got)
	}
	if got := s.text(doc); got != "the base kept and private" {
		t.Errorf("stored text = %q", got)
	}
	s.call(doc+"-Bo", "GET", "/documents/"+doc+"/text", nil, http.StatusForbidden, nil)
	late := s.dial(doc)
	late.handshake(doc+"-Bo", bo.update("fullUpdate"))
	if code := late.ended(); code != 4403 {
		t.Errorf("a new connection without access ends with %d, want 4403", code)
	}
}

// The role changes and no server hears of it. The next edit still fails,
// because it is checked where it is stored.
func (e *environment) unannouncedChange(t *testing.T) {
	s := e.server(t, "CHECK_INTERVAL=1h")
	doc := s.document()
	ada := s.join(doc, "Ada", "read-write")
	bo := s.join(doc, "Bo", "read-write")
	ada.setContent(paragraph("base"))
	bo.shows("base")
	db, err := pgx.Connect(t.Context(), e.database)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close(t.Context())
	if _, err := db.Exec(t.Context(), "UPDATE access SET role = 'reader' WHERE document_id = $1 AND user_id = 'Bo'", doc); err != nil {
		t.Fatal(err)
	}
	bo.typeAt("end", " refused")
	bo.until("Bo learns of the change", func(now state) bool { return now.Scope == "readonly" && now.Refused && now.Unsaved })
	ada.typeAt("start", "the ")
	ada.saved()
	ada.shows("the base")
	if got := s.text(doc); got != "the base" {
		t.Errorf("stored text = %q", got)
	}
}

func (e *environment) endedSession(t *testing.T) {
	for name, end := range map[string]func(s *server, token string){
		"revoked": func(s *server, token string) { s.fixture("DELETE", "/sessions/"+token, nil) },
		// Somebody else signs in where Bo was.
		"other_user": func(s *server, token string) { s.signIn(token, "Ada", time.Hour) },
		// The check runs every hour here, so only the session's own end can
		// close the connection.
		"expired": func(s *server, token string) { s.signIn(token, "Bo", time.Second) },
	} {
		t.Run(name, func(t *testing.T) {
			s := e.server(t, "CHECK_INTERVAL=1h")
			doc := s.document()
			ada := s.join(doc, "Ada", "read-write")
			bo := s.join(doc, "Bo", "read-write")
			bo.setContent(paragraph("base"))
			bo.saved()
			end(s, doc+"-Bo")
			bo.until("the session is over", func(now state) bool { return now.Connection == "closed" && now.CloseCode == 4401 })
			bo.typeAt("end", " lost")
			ada.typeAt("end", " goes on")
			ada.saved()
			if got := s.text(doc); got != "base goes on" {
				t.Errorf("stored text = %q", got)
			}
		})
	}
	t.Run("renewed", func(t *testing.T) {
		s := e.server(t, "CHECK_INTERVAL=1h")
		doc := s.document()
		bo := s.join(doc, "Bo", "read-write")
		bo.setContent(paragraph("base"))
		s.signIn(doc+"-next", "Bo", time.Hour)
		bo.do("renew", map[string]any{"token": doc + "-next"}, nil)
		bo.until("the new token is in use", func(now state) bool { return !now.Renewing && !now.Unsaved })
		s.fixture("DELETE", "/sessions/"+doc+"-Bo", nil)
		bo.typeAt("end", " goes on")
		bo.saved()
		if got := s.text(doc); got != "base goes on" {
			t.Errorf("stored text = %q", got)
		}
		if now := bo.state(); now.Connection != "connected" {
			t.Errorf("connection = %+v after the old token ended", now)
		}
		bo.do("renew", map[string]any{"token": doc + "-Ada"}, nil)
		bo.until("the token of another user ends it", func(now state) bool { return now.CloseCode == 4401 })
	})
}

func (e *environment) restart(t *testing.T) {
	s := e.server(t)
	doc := s.document()
	ada := s.join(doc, "Ada", "read-write")
	ada.setContent(paragraph("acknowledged"))
	ada.saved()
	ada.do("disconnect", nil, nil)

	// The process gets no chance to save anything, and nobody is connected
	// who could bring the text back.
	s.stop(syscall.SIGKILL)
	s.start()
	bo := s.join(doc, "Bo", "read-write")
	bo.shows("acknowledged")

	// An orderly stop, with an editor who goes on typing.
	s.stop(syscall.SIGTERM)
	bo.until("Bo is offline", func(now state) bool { return now.Connection != "connected" })
	bo.typeAt("end", " and offline")
	s.start()
	bo.saved()
	if got := s.text(doc); got != "acknowledged and offline" {
		t.Errorf("stored text = %q", got)
	}
}

func (e *environment) twoReplicas(t *testing.T) {
	first, second := e.server(t, "CHECK_INTERVAL=1s"), e.server(t, "CHECK_INTERVAL=1s")
	doc := first.document()
	ada := first.join(doc, "Ada", "read-write")
	ada.setContent(paragraph("base"))
	bo := second.join(doc, "Bo", "read-write")
	bo.shows("base")
	ada.until("Ada sees Bo", func(now state) bool { return slices.Equal(now.Others, []string{"Bo"}) })
	bo.until("Bo sees Ada", func(now state) bool { return slices.Equal(now.Others, []string{"Ada"}) })

	ada.typeAt("start", "first ")
	bo.typeAt("end", " second")
	for _, p := range []*participant{ada, bo} {
		p.shows("first base second")
		p.saved()
	}

	// Without Redis edits are still saved and still arrive, a check later.
	e.redisProxy.cut()
	ada.typeAt("end", " third")
	ada.saved()
	bo.shows("first base second third")
	e.redisProxy.restore()

	// A change on one server reaches the connections of the other.
	first.fixture("DELETE", "/documents/"+doc+"/access/Bo", nil)
	bo.until("Bo is out", func(now state) bool { return now.CloseCode == 4403 })
	ada.until("Ada is alone", func(now state) bool { return len(now.Others) == 0 })
	for _, s := range []*server{first, second} {
		if got := s.text(doc); got != "first base second third" {
			t.Errorf("stored text = %q", got)
		}
	}
}

// rich holds the shapes a page needs, in the JSON of Tiptap without null
// attributes.
const rich = `{"type":"doc","content":[
	{"type":"heading","attrs":{"level":2},"content":[{"type":"text","text":"Release plan"}]},
	{"type":"paragraph","content":[
		{"type":"text","text":"Ship "},
		{"type":"text","text":"today","marks":[{"type":"bold"}]},
		{"type":"text","text":" 🚀 naïve "},
		{"type":"text","text":"both","marks":[{"type":"discussion","attrs":{"thread":"t1"}},{"type":"discussion","attrs":{"thread":"t2"}}]},
		{"type":"mention","attrs":{"id":7,"label":"Bo"}},
		{"type":"hardBreak"},
		{"type":"text","text":"next line"}]},
	{"type":"bulletList","content":[{"type":"listItem","content":[
		{"type":"paragraph","content":[{"type":"text","text":"outer"}]},
		{"type":"bulletList","content":[{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"inner"}]}]}]}]}]},
	{"type":"codeBlock","attrs":{"language":"go"},"content":[{"type":"text","text":"if a < b {\n\treturn\n}"}]},
	{"type":"table","content":[{"type":"tableRow","content":[
		{"type":"tableHeader","attrs":{"colspan":1,"rowspan":1},"content":[{"type":"paragraph","content":[{"type":"text","text":"Name"}]}]},
		{"type":"tableCell","attrs":{"colspan":2,"rowspan":1,"colwidth":[120,80]},"content":[{"type":"paragraph","content":[{"type":"text","text":"Ada"}]}]}]}]}
]}`

const richText = "Release plan\nShip today 🚀 naïve both@Bo\nnext line\nouter\ninner\nif a < b {\n\treturn\n}\nName\nAda"

// content decodes JSON of the editor for a comparison: without null
// attributes, which say nothing, and with sorted marks, whose order in the
// editor follows its schema.
func content(t *testing.T, body []byte) any {
	t.Helper()
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		t.Fatal(err)
	}
	var clean func(any)
	clean = func(value any) {
		switch value := value.(type) {
		case []any:
			for _, item := range value {
				clean(item)
			}
		case map[string]any:
			for name, field := range value {
				clean(field)
				if list, ok := field.([]any); ok && name == "marks" {
					slices.SortFunc(list, func(a, b any) int { return strings.Compare(fmt.Sprint(a), fmt.Sprint(b)) })
				}
				if attrs, ok := field.(map[string]any); field == nil || ok && len(attrs) == 0 {
					delete(value, name)
				}
			}
		}
	}
	clean(value)
	return value
}

func (p *participant) hasContent(want string) {
	p.t.Helper()
	var last json.RawMessage
	eventually(p.t, "the editor has the content", func() bool {
		p.do("content", nil, &last)
		return reflect.DeepEqual(content(p.t, last), content(p.t, []byte(want)))
	}, &last)
}

func (s *server) hasContent(document, want string) {
	s.t.Helper()
	var got json.RawMessage
	s.call(document+"-Ada", "GET", "/documents/"+document+"/content", nil, http.StatusOK, &got)
	if !reflect.DeepEqual(content(s.t, got), content(s.t, []byte(want))) {
		s.t.Errorf("content = %s\nwant %s", got, want)
	}
}

func (s *server) compact(document string) (removed int) {
	s.t.Helper()
	var answer struct{ RemovedUpdates int }
	s.call(document+"-Ada", "POST", "/documents/"+document+"/compact", nil, http.StatusOK, &answer)
	return answer.RemovedUpdates
}

type revision struct {
	ID      int64
	Name    string
	Content json.RawMessage
}

func (s *server) saveRevision(document, name string) (saved revision) {
	s.t.Helper()
	s.call(document+"-Ada", "POST", "/documents/"+document+"/revisions", map[string]string{"name": name}, http.StatusCreated, &saved)
	return saved
}

func (s *server) revisionHas(document string, id int64, want string) {
	s.t.Helper()
	var got revision
	s.call(document+"-Rae", "GET", fmt.Sprintf("/documents/%s/revisions/%d", document, id), nil, http.StatusOK, &got)
	if !reflect.DeepEqual(content(s.t, got.Content), content(s.t, []byte(want))) {
		s.t.Errorf("revision %d = %s\nwant %s", id, got.Content, want)
	}
}

func plain(text string) string {
	return `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"` + text + `"}]}]}`
}

func (e *environment) textAndCompaction(t *testing.T) {
	s := e.server(t)
	doc := s.document()
	ada := s.join(doc, "Ada", "read-write")
	bo := s.join(doc, "Bo", "read-write")
	ada.setContent(paragraph("draft"))
	ada.saved()
	bo.shows("draft")
	draft := s.saveRevision(doc, "Draft")

	// Bo edits the draft offline while Ada replaces it.
	bo.do("disconnect", nil, nil)
	bo.typeAt("end", " from Bo")
	bo.do("setContent", map[string]any{"content": json.RawMessage(rich)}, nil)
	ada.do("setContent", map[string]any{"content": json.RawMessage(rich)}, nil)
	ada.saved()
	check := func(when string) {
		t.Helper()
		if got := s.text(doc); got != richText {
			t.Errorf("text %s = %q\nwant %q", when, got, richText)
		}
		s.hasContent(doc, rich)
		s.revisionHas(doc, draft.ID, plain("draft"))
	}
	check("before compaction")
	if removed := s.compact(doc); removed < 2 {
		t.Errorf("compaction removed %d updates, want all of at least 2", removed)
	}
	check("after compaction")
	if removed := s.compact(doc); removed != 0 {
		t.Errorf("a second compaction removed %d updates, want 0", removed)
	}

	// The open editor, a new one and a restarted server agree.
	ada.hasContent(rich)
	s.stop(syscall.SIGKILL)
	s.start()
	check("after a restart")
	rae := s.join(doc, "Rae", "readonly")
	rae.hasContent(rich)

	// Bo's edits are based on text that compaction has removed. Both versions
	// of the content stay, and everybody sees the same.
	bo.do("connect", nil, nil)
	bo.saved()
	ada.saved()
	merged := s.text(doc)
	if strings.Count(merged, "Release plan") != 2 {
		t.Errorf("text after Bo's return = %q, want the content of both", merged)
	}
	var shown json.RawMessage
	s.call(doc+"-Ada", "GET", "/documents/"+doc+"/content", nil, http.StatusOK, &shown)
	for _, p := range []*participant{ada, bo, rae} {
		p.hasContent(string(shown))
	}
}

func (e *environment) automaticCompaction(t *testing.T) {
	const letters = 1000
	s := e.server(t, "COMPACT_AFTER=100")
	doc := s.document()
	ada := s.join(doc, "Ada", "read-write")
	bo := s.join(doc, "Bo", "read-write")
	ada.setContent(paragraph("x"))
	begin := time.Now()
	for range letters {
		ada.typeAt("end", "a")
	}
	ada.saved()
	t.Logf("%d edits typed and acknowledged in %v", letters, time.Since(begin))
	want := "x" + strings.Repeat("a", letters)
	bo.shows(want)
	eventually(t, "the server compacts by itself", func() bool { return s.compact(doc) < 100 })
	if got := s.text(doc); got != want {
		t.Errorf("stored text has %d letters, want %d", len(got), len(want))
	}
}

func (e *environment) restore(t *testing.T) {
	s := e.server(t)
	doc := s.document()
	ada := s.join(doc, "Ada", "read-write")
	bo := s.join(doc, "Bo", "read-write")
	ada.do("setContent", map[string]any{"content": json.RawMessage(rich)}, nil)
	ada.saved()
	first := s.saveRevision(doc, "A")
	ada.setContent(paragraph("version B"))
	ada.saved()
	second := s.saveRevision(doc, "B")
	s.compact(doc)
	bo.shows("version B")

	var restored revision
	path := fmt.Sprintf("/documents/%s/revisions/%d/restore", doc, first.ID)
	s.call(doc+"-Rae", "POST", path, nil, http.StatusForbidden, nil)
	bo.shows("version B")
	s.call(doc+"-Ada", "POST", path, nil, http.StatusCreated, &restored)
	for _, p := range []*participant{ada, bo} {
		p.hasContent(rich)
		p.saved()
	}
	s.hasContent(doc, rich)
	if restored.ID <= second.ID || restored.Name != "Restored A" {
		t.Errorf("restored revision = %d %q, want a new one named \"Restored A\"", restored.ID, restored.Name)
	}
	s.revisionHas(doc, second.ID, plain("version B"))
	s.revisionHas(doc, restored.ID, rich)

	// Editing goes on, and B can come back too.
	bo.typeAt("start", "New ")
	bo.saved()
	if got := s.text(doc); got != "New "+richText {
		t.Errorf("stored text = %q", got)
	}
	s.call(doc+"-Ada", "POST", fmt.Sprintf("/documents/%s/revisions/%d/restore", doc, second.ID), nil, http.StatusCreated, nil)
	ada.shows("version B")
	bo.shows("version B")
	s.call(doc+"-Ada", "POST", "/documents/"+doc+"/revisions/999999/restore", nil, http.StatusNotFound, nil)
}

func (e *environment) copy(t *testing.T) {
	s := e.server(t)
	doc := s.document()
	ada := s.join(doc, "Ada", "read-write")
	ada.do("setContent", map[string]any{"content": json.RawMessage(rich)}, nil)
	ada.saved()
	var made struct{ ID string }
	s.call(doc+"-Ada", "POST", "/documents/"+doc+"/copies", nil, http.StatusCreated, &made)

	copied := open(t, s.addr, made.ID, doc+"-Ada")
	copied.hasContent(rich)
	copied.typeAt("start", "Copy of ")
	copied.saved()
	ada.typeAt("start", "Original ")
	ada.saved()
	copied.shows("Copy of " + ada.text()[len("Original "):])
	if got := s.text(doc); got != "Original "+richText {
		t.Errorf("text of the original = %q", got)
	}
	s.call(doc+"-Bo", "POST", "/documents/"+made.ID+"/copies", nil, http.StatusForbidden, nil)
}

func (e *environment) malformed(t *testing.T) {
	s := e.server(t)
	doc := s.document()
	ada := s.join(doc, "Ada", "read-write")
	ada.setContent(paragraph("intact"))
	ada.saved()

	step2 := func(update string) []byte {
		return protocol.EncodeSyncMessage(protocol.EncodeSyncStep2([]byte(update)))
	}
	empty := "\x00\x00"
	for _, c := range []struct {
		name    string
		message []byte
		code    int
	}{
		{"nothing", nil, websocket.CloseInvalidFramePayloadData},
		{"unknown type", []byte{99}, websocket.CloseInvalidFramePayloadData},
		{"cut sync message", []byte{0, 2, 200}, websocket.CloseInvalidFramePayloadData},
		{"no update", step2("not an update"), websocket.CloseInvalidFramePayloadData},
		{"countless clients", step2("\xff\xff\xff\xff\xff\xff\xff\x0f"), websocket.CloseInvalidFramePayloadData},
		{"bytes after the update", step2(empty + "\x00"), websocket.CloseInvalidFramePayloadData},
		// Yjs accepts this one, and then the editor of every reader throws.
		{"text outside a block", step2("\x01\x01\x05\x00\x04\x01\x07default\x01a\x00"), websocket.CloseInvalidFramePayloadData},
		{"builds on missing edits", step2("\x01\x01\x05\x09\x84\x05\x08\x01a\x00"), 4409},
		{"awareness of nobody known", []byte{1, 3, 200, 1, 1}, websocket.CloseInvalidFramePayloadData},
		{"message beyond the limit", make([]byte, 5<<20), websocket.CloseMessageTooBig},
	} {
		t.Run(strings.ReplaceAll(c.name, " ", "_"), func(t *testing.T) {
			hostile := s.dial(doc)
			hostile.handshake(doc+"-Bo", []byte(empty))
			hostile.send(c.message)
			if code := hostile.ended(); code != c.code {
				t.Errorf("connection ends with %d, want %d", code, c.code)
			}
		})
	}

	t.Run("no_token", func(t *testing.T) {
		stranger := s.dial(doc)
		stranger.send(step2(empty))
		if code := stranger.ended(); code != websocket.CloseInvalidFramePayloadData {
			t.Errorf("connection ends with %d, want 1007", code)
		}
	})
	t.Run("unknown_token", func(t *testing.T) {
		stranger := s.dial(doc)
		stranger.handshake("nobody", []byte(empty))
		if code := stranger.ended(); code != 4401 {
			t.Errorf("connection ends with %d, want 4401", code)
		}
	})
	t.Run("foreign_page", func(t *testing.T) {
		_, response, err := websocket.DefaultDialer.Dial("ws://"+s.addr+"/documents/"+doc+"/live", http.Header{"Origin": {"https://evil.example"}})
		if err == nil || response == nil || response.StatusCode != http.StatusForbidden {
			t.Errorf("connection from another origin: %v, want status 403", err)
		}
	})

	// Nobody else noticed.
	ada.typeAt("end", " still")
	ada.saved()
	if now := ada.state(); now.Connection != "connected" || now.CloseCode != 0 {
		t.Errorf("Ada's connection = %+v, want it undisturbed", now)
	}
	if got := s.text(doc); got != "intact still" {
		t.Errorf("stored text = %q", got)
	}
}
