package tests

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/Deln0r/ygo/protocol"
)

func TestCollaboration(t *testing.T) {
	env := start(t)
	t.Run("concurrent_edits", env.concurrentEdits)
	t.Run("interrupted_network", env.interruptedNetwork)
	t.Run("lost_acknowledgement", env.lostAcknowledgement)
	t.Run("duplicate_update", env.duplicateUpdate)
	t.Run("read_only", env.readOnly)
	t.Run("changed_role", env.changedRole)
	t.Run("ended_session", env.endedSession)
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
		bo.saved()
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
