package migration_test

import (
	"encoding/binary"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Deln0r/ygo"
	"github.com/Deln0r/ygo/protocol"
	"github.com/gorilla/websocket"
	tc "github.com/testcontainers/testcontainers-go"

	"grindstone/tests/support"
)

// testPageEditing writes on pages through their WebSockets, on two servers that share a database and
// Redis.
func testPageEditing(t *testing.T, redis tc.Container) {
	// Any worker can take the upkeep of a page, so both join its updates soon.
	settings := append([]string{"PAGE_COMPACT_AFTER=5", "PAGE_UPKEEP_INTERVAL=1s"}, generousLimits...)
	addr, _, _ := startServer(t, settings...)
	replicaAddr, _, _ := startServer(t, settings...)
	a, replica := newRoleAdmin(t, addr), "http://"+replicaAddr
	t.Run("concurrent edits", func(t *testing.T) { testConcurrentPageEdits(t, a) })
	t.Run("overlapping formats", func(t *testing.T) { testOverlappingPageFormats(t, a) })
	t.Run("missed messages", func(t *testing.T) { testMissedPageEdits(t, a) })
	t.Run("duplicates", func(t *testing.T) { testDuplicatePageEdits(t, a, replica) })
	t.Run("restart", func(t *testing.T) { testPageRestart(t, a) })
	t.Run("replicas", func(t *testing.T) { testPageReplicas(t, a, replica) })
	t.Run("without Redis", func(t *testing.T) { testPageWithoutRedis(t, a, replica, redis) })
	t.Run("a Redis outage", func(t *testing.T) { testPageDuringRedisOutage(t, a, replica, redis) })
	t.Run("participants", func(t *testing.T) { testPageParticipants(t, a, replica) })
	t.Run("compaction", func(t *testing.T) { testPageCompaction(t, a) })
	t.Run("read only", func(t *testing.T) { testPageReaders(t, a) })
	t.Run("changed access", func(t *testing.T) { testPageAccessChanges(t, a, replica) })
	t.Run("ended sessions", func(t *testing.T) { testPageSessions(t, a, replica) })
	t.Run("tokens", func(t *testing.T) { testPageTokens(t, a) })
	t.Run("no access", func(t *testing.T) { testRefusedPageConnections(t, a) })
	t.Run("refused content", func(t *testing.T) { testRefusedPageContent(t, a) })
	t.Run("malformed messages", func(t *testing.T) { testMalformedPageMessages(t, a) })
	t.Run("limits", func(t *testing.T) { testPageLimits(t, a) })
	t.Run("client IDs", func(t *testing.T) { testPageClientIDs(t, a, replica) })
	t.Run("search", func(t *testing.T) { testPageTextSearch(t, a) })
	t.Run("content", func(t *testing.T) { testPageContent(t, a) })
	t.Run("written by the application", func(t *testing.T) { testApplicationPageContent(t, a) })
	t.Run("trash", func(t *testing.T) { testTrashedPageContent(t, a) })
	t.Run("traces", func(t *testing.T) { testPageTraces(t, a) })
	t.Run("edits without a pause", func(t *testing.T) { testPageFlood(t, a) })
}

// pageTeam is a team with a page in a project, and a member who may edit it.
type pageTeam struct {
	team
	project  project
	page     wikiPage
	memberID string
	member   string // the access token of the member
}

func (a identityAdmin) newPageTeam(t *testing.T, slug string) pageTeam {
	t.Helper()
	s := pageTeam{team: a.newTeam(t, slug)}
	s.project, _ = s.team.project(t, s.owner, "WRITE", "", 201, "")
	s.page = s.newPage(t, s.owner, "Plan", inProject(s.project))
	s.memberID, s.member = s.team.member(t, slug+"-bo", s.roles(t)["Member"])
	return s
}

func testConcurrentPageEdits(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "editing-together")
	ada, bo := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, a.base, s.member, s.page)
	ada.save(t, paragraph("shared"))
	bo.awaitText(t, "shared")

	// Neither has seen the other's edit when they make their own.
	ada.change(t, typed(0, 0, "Ada was here, "))
	bo.change(t, typed(0, 6, ", said Bo"))
	ada.requireAnswer(t, "stored")
	bo.requireAnswer(t, "stored")
	ada.awaitText(t, "Ada was here, shared, said Bo")
	bo.awaitText(t, "Ada was here, shared, said Bo")
	s.requireContent(t, s.page, 3, "Ada was here, shared, said Bo")
	if got, want := string(s.contentOf(t, s.member, s.page).Content), `{"content":[{"content":[{"text":"Ada was here, shared, said Bo","type":"text"}],"type":"paragraph"}],"type":"doc"}`; compact(t, got) != want {
		t.Errorf("the content is %s, want %s", got, want)
	}

	// Whoever comes later gets all of it.
	late := s.openEditor(t, a.base, s.owner, s.page)
	if got := late.text(); got != "Ada was here, shared, said Bo" {
		t.Errorf("a later editor sees %q", got)
	}
}

// testOverlappingPageFormats writes formats that overlap where somebody else deletes the text. Yjs tidies
// formats after a change of others, and what it removes depends on what it has by then. A server that did
// so too would remove the start of the format that Bo's editor keeps.
func testOverlappingPageFormats(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "editing-formats")
	ada, bo := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, a.base, s.member, s.page)
	ada.save(t, paragraph("a-b"))
	bo.awaitText(t, "a-b")
	bo.save(t, struck(0, 0, 1))
	bo.save(t, struck(0, 2, 1))
	ada.save(t, erased(0, 0, 2))
	// Bo has not seen that when he joins the two passages.
	bo.save(t, struck(0, 1, 1))
	bo.awaitText(t, "b")

	want := `{"content":[{"content":[{"marks":[{"type":"strike"}],"text":"b","type":"text"}],"type":"paragraph"}],"type":"doc"}`
	if got := compact(t, string(s.contentOf(t, s.member, s.page).Content)); got != want {
		t.Errorf("the content is %s, want %s", got, want)
	}
	late := s.openEditor(t, a.base, s.owner, s.page)
	for who, e := range map[string]*editor{"Bo": bo, "a later editor": late} {
		if got, want := root(e.doc).ToString(), "<paragraph><strike>b</strike></paragraph>"; got != want {
			t.Errorf("%s sees %s, want %s", who, got, want)
		}
	}
}

func testMissedPageEdits(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "editing-apart")
	ada, bo := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, a.base, s.member, s.page)
	ada.save(t, paragraph("base"))
	bo.awaitText(t, "base")
	bo.socket.Close()
	ada.save(t, typed(0, 4, " online"))
	changed(t, bo.doc, typed(0, 0, "offline "))
	if got := bo.text(); got != "offline base" {
		t.Fatalf("the interrupted editor shows %q", got)
	}

	bo = s.resumeEditor(t, a.base, s.member, s.page, bo.doc)
	if got := bo.text(); got != "offline base online" {
		t.Errorf("the editor shows %q after its return", got)
	}
	ada.awaitText(t, "offline base online")
	s.requireContent(t, s.page, 3, "offline base online")
}

func testDuplicatePageEdits(t *testing.T, a identityAdmin, replica string) {
	s := a.newPageTeam(t, "editing-twice")
	ada, bo := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, a.base, s.member, s.page)
	first := ada.save(t, paragraph("one"))
	second := ada.save(t, typed(0, 3, " two"))
	bo.awaitText(t, "one two")
	for range 2 {
		for _, update := range [][]byte{second, first} {
			ada.sendUpdate(t, update)
			ada.requireAnswer(t, "stored")
		}
	}
	// A client that lost the answers sends everything again, perhaps to another server.
	again := s.resumeEditor(t, replica, s.owner, s.page, ada.doc)
	again.send(t, protocol.EncodeSyncMessage(protocol.EncodeSyncStep2(ygo.EncodeStateAsUpdate(ada.doc))))
	again.requireAnswer(t, "stored")
	s.requireContent(t, s.page, 2, "one two")

	// Nobody was told anything meanwhile.
	again.save(t, typed(0, 7, " three"))
	bo.awaitText(t, "one two three")
	s.requireContent(t, s.page, 3, "one two three")
}

func testPageRestart(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "editing-restart")
	addr, _, server, _ := startProcess(t, "", generousLimits...)
	ada := s.openEditor(t, "http://"+addr, s.owner, s.page)
	ada.save(t, paragraph("kept"))
	ada.save(t, typed(0, 4, " after a crash"))
	if err := server.Signal(os.Kill); err != nil {
		t.Fatal(err)
	}
	for err := error(nil); err == nil; {
		err = ada.receive(t)
	}

	addr, _, _ = startServer(t, generousLimits...)
	s.base = "http://" + addr
	s.requireContent(t, s.page, 2, "kept after a crash")
	changed(t, ada.doc, typed(0, 0, "All "))
	s.resumeEditor(t, s.base, s.owner, s.page, ada.doc)
	s.requireContent(t, s.page, 3, "All kept after a crash")
	bo := s.openEditor(t, s.base, s.member, s.page)
	if got := bo.text(); got != "All kept after a crash" {
		t.Errorf("another editor sees %q", got)
	}
}

func testPageReplicas(t *testing.T, a identityAdmin, replica string) {
	s := a.newPageTeam(t, "editing-replicas")
	ada, bo := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, replica, s.member, s.page)
	ada.save(t, paragraph("near"))
	bo.awaitText(t, "near")
	for range 5 {
		ada.change(t, typed(0, 0, "a"))
		bo.change(t, typed(0, uint64(len(bo.text())), "b"))
	}
	for range 5 {
		ada.requireAnswer(t, "stored")
		bo.requireAnswer(t, "stored")
	}
	ada.awaitText(t, "aaaaanearbbbbb")
	bo.awaitText(t, "aaaaanearbbbbb")
	s.requireContent(t, s.page, 11, "aaaaanearbbbbb")
}

// testPageWithoutRedis writes while no server hears of another.
func testPageWithoutRedis(t *testing.T, a identityAdmin, replica string, redis tc.Container) {
	s := a.newPageTeam(t, "editing-alone")
	ada, bo := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, replica, s.member, s.page)
	command := func(args ...string) {
		t.Helper()
		if code, out, err := redis.Exec(t.Context(), append([]string{"redis-cli"}, args...)); err != nil || code != 0 {
			b, _ := io.ReadAll(out)
			t.Fatalf("redis-cli %v: %v %s", args, err, b)
		}
	}
	command("ACL", "SETUSER", "default", "-publish")
	restored := false
	restore := func() {
		if !restored {
			restored = true
			command("ACL", "SETUSER", "default", "+publish")
		}
	}
	defer restore()
	ada.save(t, paragraph("unheard"))
	// The other server looks by itself.
	bo.awaitText(t, "unheard")
	// Lost rights count at once where the edit is stored, although nobody tells that server.
	s.share(t, s.owner, s.page, "restricted", []string{selecting(s.memberID)}, 200, "")
	bo.change(t, typed(0, 0, "Refused "))
	bo.requireAnswer(t, "READ_ONLY")
	bo.awaitScope(t, "readonly")
	restore()
	s.requireContent(t, s.page, 1, "unheard")
}

// testPageDuringRedisOutage writes and moves cursors while Redis answers nobody, and then loses its connections.
func testPageDuringRedisOutage(t *testing.T, a identityAdmin, replica string, redis tc.Container) {
	s := a.newPageTeam(t, "editing-outage")
	ada, bo := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, replica, s.member, s.page)
	command := func(args ...string) {
		t.Helper()
		if code, out, err := redis.Exec(t.Context(), append([]string{"redis-cli"}, args...)); err != nil || code != 0 {
			b, _ := io.ReadAll(out)
			t.Fatalf("redis-cli %v: %v %s", args, err, b)
		}
	}
	const outage = 15 * time.Second
	begin := time.Now()
	command("CLIENT", "PAUSE", "15000", "ALL")
	ada.save(t, paragraph("Plan"))
	for i := range uint64(10) {
		ada.present(t, ada.doc.ClientID(), `{"cursor":null}`)
		ada.save(t, typed(0, 4+i, "a"))
	}
	// The other server finds the edits by itself.
	bo.awaitText(t, "Planaaaaaaaaaa")
	bo.present(t, bo.doc.ClientID(), `{"cursor":null}`)
	bo.save(t, typed(0, 0, "b"))
	ada.awaitText(t, "bPlanaaaaaaaaaa")
	if waited := time.Since(begin); waited >= outage {
		t.Fatalf("the edits took %s, as long as Redis was away", waited)
	}

	// Redis executes this once it is back.
	command("CLIENT", "KILL", "TYPE", "pubsub")
	if waited := time.Since(begin); waited < outage {
		t.Fatalf("Redis was back after %s, too early to prove anything", waited)
	}
	ada.awaitPeople(t, "editing-outage-bo")
	bo.awaitPeople(t, "editing-outage")
	ada.save(t, typed(0, 0, "a"))
	bo.awaitText(t, "abPlanaaaaaaaaaa")
	s.requireContent(t, s.page, 13, "abPlanaaaaaaaaaa")
}

func testPageParticipants(t *testing.T, a identityAdmin, replica string) {
	s := a.newPageTeam(t, "editing-people")
	guestID, guest := s.team.member(t, "editing-people-guest", s.roles(t)["Guest"])
	ada, bo := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, a.base, s.member, s.page)
	far := s.openEditor(t, replica, guest, s.page)
	ada.present(t, ada.doc.ClientID(), `{"user":{"id":"`+s.memberID+`","name":"Bo","color":"red"},"cursor":{"anchor":1,"head":2},"note":"more"}`)
	bo.awaitPeople(t, "editing-people")
	far.awaitPeople(t, "editing-people")
	state := bo.people[ada.doc.ClientID()]
	user := state["user"].(map[string]any)
	if color, _ := user["color"].(string); user["id"] != s.w.OwnerID || !strings.HasPrefix(color, "#") || len(color) != 7 || len(user) != 3 {
		t.Errorf("the others see the user %v, want the owner of the session with a color", user)
	}
	if cursor, _ := state["cursor"].(map[string]any); cursor["anchor"] != float64(1) || cursor["head"] != float64(2) || len(state) != 2 {
		t.Errorf("the others see the state %v, want the cursor and the user alone", state)
	}

	// A reader takes part, also from another server, and is there for whoever comes later.
	far.present(t, far.doc.ClientID(), `{"cursor":null}`)
	ada.awaitPeople(t, "editing-people-guest")
	bo.awaitPeople(t, "editing-people editing-people-guest")
	late := s.openEditor(t, a.base, s.owner, s.page)
	late.awaitPeople(t, "editing-people editing-people-guest")
	if got := ada.people[far.doc.ClientID()]["user"].(map[string]any)["id"]; got != guestID {
		t.Errorf("the reader is %v, want %s", got, guestID)
	}
	// Whoever goes disappears everywhere, and is seen again after a return.
	ada.socket.Close()
	bo.awaitPeople(t, "editing-people-guest")
	far.awaitPeople(t, "")
	returned := s.resumeEditor(t, a.base, s.owner, s.page, ada.doc)
	returned.clock = ada.clock
	returned.present(t, ada.doc.ClientID(), `{"cursor":null}`)
	far.awaitPeople(t, "editing-people")
	returned.present(t, ada.doc.ClientID(), `null`)
	far.awaitPeople(t, "")
}

func testPageCompaction(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "editing-compaction")
	ada, away := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, a.base, s.member, s.page)
	ada.save(t, block("heading", "Release"))
	ada.save(t, paragraph("Ship today or tomorrow"))
	away.awaitText(t, "Release\nShip today or tomorrow")
	away.socket.Close()
	ada.save(t, erased(1, 10, 12))
	ada.save(t, paragraph("Second"))
	// These wait for the lock of the document while a worker joins what came before.
	for _, letter := range "abcdefghijklmnopqrstuvwxyz" {
		ada.change(t, typed(2, 6, string(letter)))
	}
	for range 26 {
		ada.requireAnswer(t, "stored")
	}
	const text = "Release\nShip today\nSecondzyxwvutsrqponmlkjihgfedcba"
	before := s.contentOf(t, s.owner, s.page)
	support.Poll(t, liveLimit, "a compaction", func() bool { return a.state.PageUpdates(t, s.page.ID) == 0 })
	after := s.contentOf(t, s.owner, s.page)
	if before.Revision != 30 || after.Revision != 30 || before.Text != text || after.Text != text {
		t.Errorf("the page was %+v and is %+v, want %q at revision 30", before, after, text)
	}
	if compact(t, string(after.Content)) != compact(t, string(before.Content)) {
		t.Errorf("the compaction changed %s to %s", before.Content, after.Content)
	}

	// Both the editor who stayed and the one who was away continue.
	ada.save(t, typed(1, 10, "!"))
	changed(t, away.doc, typed(0, 0, "The "))
	away = s.resumeEditor(t, a.base, s.member, s.page, away.doc)
	const merged = "The Release\nShip today!\nSecondzyxwvutsrqponmlkjihgfedcba"
	if got := away.text(); got != merged {
		t.Errorf("the editor who was away sees %q, want %q", got, merged)
	}
	ada.awaitText(t, merged)
	s.requireContent(t, s.page, 32, merged)
	s.awaitFound(t, s.owner, "Ship%20today!", "Plan")
}

func testPageReaders(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "editing-readers")
	_, guest := s.team.member(t, "editing-readers-guest", s.roles(t)["Guest"])
	ada, reader := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, a.base, guest, s.page)
	if reader.scope != "readonly" || ada.scope != "read-write" || reader.asked != nil {
		t.Errorf("the reader has the scope %s and the owner %s, want readonly and read-write", reader.scope, ada.scope)
	}
	ada.save(t, paragraph("open"))
	reader.awaitText(t, "open")
	update := reader.change(t, typed(0, 4, " to all"))
	reader.requireAnswer(t, "READ_ONLY")
	reader.send(t, protocol.EncodeSyncMessage(protocol.EncodeSyncStep2(update)))
	reader.requireAnswer(t, "READ_ONLY")
	// The connection goes on, and nobody got the edit.
	ada.save(t, typed(0, 0, "Still "))
	reader.awaitText(t, "Still open to all")
	if got := ada.text(); got != "Still open" {
		t.Errorf("the owner sees %q, want Still open", got)
	}
	s.requireContent(t, s.page, 2, "Still open")
}

func testPageAccessChanges(t *testing.T, a identityAdmin, replica string) {
	t.Run("the right to edit", func(t *testing.T) {
		s := a.newPageTeam(t, "editing-role")
		ada, bo := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, replica, s.member, s.page)
		ada.save(t, paragraph("text"))
		bo.awaitText(t, "text")
		member, guest := s.roles(t)["Member"], s.roles(t)["Guest"]
		s.replace(t, s.owner, s.w.ID, s.memberID, []workspaceRole{guest}, []workspaceRole{member}, 200, "")
		bo.awaitScope(t, "readonly")
		bo.change(t, typed(0, 0, "Later "))
		bo.requireAnswer(t, "READ_ONLY")
		ada.save(t, typed(0, 4, " goes on"))
		bo.awaitText(t, "Later text goes on")
		s.requireContent(t, s.page, 2, "text goes on")
		// With the right back the server asks for what it refused.
		bo.asked = nil
		s.replace(t, s.owner, s.w.ID, s.memberID, []workspaceRole{member}, []workspaceRole{guest}, 200, "")
		bo.awaitScope(t, "read-write")
		bo.answer(t)
		bo.requireAnswer(t, "stored")
		ada.awaitText(t, "Later text goes on")
	})
	t.Run("a selected person", func(t *testing.T) {
		s := a.newPageTeam(t, "editing-selected")
		s.share(t, s.owner, s.page, "restricted", []string{selecting(s.memberID, "page.edit")}, 200, "")
		ada := s.openEditor(t, a.base, s.owner, s.page)
		near, far := s.openEditor(t, a.base, s.member, s.page), s.openEditor(t, replica, s.member, s.page)
		far.save(t, paragraph("chosen"))
		near.awaitText(t, "chosen")

		// Without the right to edit they still read.
		s.share(t, s.owner, s.page, "restricted", []string{selecting(s.memberID)}, 200, "")
		for _, e := range []*editor{near, far} {
			e.awaitScope(t, "readonly")
			e.change(t, typed(0, 0, "Not "))
			e.requireAnswer(t, "READ_ONLY")
		}
		ada.awaitText(t, "chosen")
		ada.save(t, typed(0, 6, " well"))
		far.awaitText(t, "Not chosen well")
		s.requireContent(t, s.page, 2, "chosen well")

		// Without the selection their role in the project does not help.
		s.share(t, s.owner, s.page, "restricted", nil, 200, "")
		ada.save(t, typed(0, 11, " and hidden"))
		for _, e := range []*editor{near, far} {
			e.awaitEnd(t, 4404)
			if strings.Contains(e.text(), "hidden") {
				t.Errorf("after the end of the selection the client got %q", e.text())
			}
		}
		s.connectPage(t, replica, s.member, s.page, ygo.NewDoc()).awaitEnd(t, 4404)
		s.requireContent(t, s.page, 3, "chosen well and hidden")
	})
	t.Run("an archived project", func(t *testing.T) {
		s := a.newPageTeam(t, "editing-archive")
		ada := s.openEditor(t, a.base, s.owner, s.page)
		archived := s.archive(t, s.owner, s.project, true, 200, "")
		ada.awaitScope(t, "readonly")
		ada.change(t, paragraph("Refused"))
		ada.requireAnswer(t, "READ_ONLY")
		s.requireContent(t, s.page, 0, "")
		s.archive(t, s.owner, archived, false, 200, "")
		ada.awaitScope(t, "read-write")
		ada.answer(t)
		ada.requireAnswer(t, "stored")
		s.requireContent(t, s.page, 1, "Refused")
	})
	for _, tt := range []struct {
		name string
		take func(t *testing.T, s pageTeam)
	}{
		{"a private page", func(t *testing.T, s pageTeam) { s.share(t, s.owner, s.page, "private", nil, 200, "") }},
		{"a private page above", func(t *testing.T, s pageTeam) {
			above := s.newPage(t, s.owner, "Above", inProject(s.project))
			s.share(t, s.owner, above, "private", nil, 200, "")
			s.shift(t, s.owner, s.open(t, s.owner, s.page, 200, ""), inPage(above), 200, "")
		}},
		{"the end of the membership", func(t *testing.T, s pageTeam) {
			apiHTTP(t, s.base, "DELETE", s.path("members/"+s.memberID), "", s.owner, 204, "")
		}},
		{"the last role", func(t *testing.T, s pageTeam) {
			s.replace(t, s.owner, s.w.ID, s.memberID, nil, []workspaceRole{s.roles(t)["Member"]}, 200, "")
		}},
		{"the Trash", func(t *testing.T, s pageTeam) { s.discard(t, s.owner, "page", s.page.ID) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := a.newPageTeam(t, "editing-"+strings.ReplaceAll(strings.ToLower(tt.name), " ", "-"))
			near, far := s.openEditor(t, a.base, s.member, s.page), s.openEditor(t, replica, s.member, s.page)
			near.save(t, paragraph("before"))
			far.awaitText(t, "before")
			tt.take(t, s)
			near.awaitEnd(t, 4404)
			far.awaitEnd(t, 4404)
			again := s.connectPage(t, replica, s.member, s.page, near.doc)
			again.awaitEnd(t, 4404)
			if again.scope != "" || again.asked != nil {
				t.Errorf("the page still answered with the scope %q", again.scope)
			}
		})
	}
}

// currentSession returns the ID of the session that the token belongs to.
func (a identityAdmin) currentSession(t *testing.T, token string) string {
	t.Helper()
	b, _ := authHTTP(t, a.base, "GET", "sessions", "", token, 200, "")
	for _, listed := range decoded[[]listedSession](t, b) {
		if listed.Current {
			return listed.ID
		}
	}
	t.Fatal("no current session")
	return ""
}

func testPageSessions(t *testing.T, a identityAdmin, replica string) {
	s := a.newPageTeam(t, "editing-sessions")
	member := s.roles(t)["Member"]
	ada := s.openEditor(t, a.base, s.owner, s.page)
	for _, tt := range []struct {
		name string
		end  func(t *testing.T, id, token string)
	}{
		{"logout", func(t *testing.T, _, token string) { authHTTP(t, a.base, "POST", "logout", "", token, 204, "") }},
		{"revoked", func(t *testing.T, id, token string) {
			apiHTTP(t, a.base, "DELETE", "users/"+id+"/sessions/"+a.currentSession(t, token), "", a.token, 204, "")
		}},
		{"disabled", func(t *testing.T, id, _ string) {
			apiHTTP(t, a.base, "PUT", "users/"+id+"/identities/staff", enabledBody(false), a.token, 200, "")
		}},
		{"deleted", func(t *testing.T, id, _ string) { apiHTTP(t, a.base, "DELETE", "users/"+id, "", a.token, 204, "") }},
		// Nothing announces the end of a lifetime.
		{"expired", func(t *testing.T, _, token string) { a.state.ExpireSession(t, a.currentSession(t, token)) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			id, token := s.team.member(t, "editing-sessions-"+tt.name, member)
			e := s.openEditor(t, replica, token, s.page)
			e.save(t, paragraph(tt.name))
			tt.end(t, id, token)
			e.awaitEnd(t, 4403)
			ada.await(t, "the edit made before", func() bool { return strings.HasSuffix(ada.text(), tt.name) })
			s.connectPage(t, replica, token, s.page, e.doc).awaitEnd(t, 4401)
		})
	}
	t.Run("an edit in an expired session", func(t *testing.T) {
		_, token := s.team.member(t, "editing-sessions-late", member)
		e := s.openEditor(t, replica, token, s.page)
		before := s.contentOf(t, s.owner, s.page).Revision
		a.state.ExpireSession(t, a.currentSession(t, token))
		e.change(t, paragraph("too late"))
		e.awaitEnd(t, 4403)
		if got := s.contentOf(t, s.owner, s.page); got.Revision != before || strings.Contains(got.Text, "too late") {
			t.Errorf("the page has %+v, want revision %d", got, before)
		}
	})
	t.Run("another identity", func(t *testing.T) {
		dual := a.dual(t, "editing-dual")
		a.state.AddMember(t, s.w.ID, dual.ID)
		s.assign(t, s.w.ID, dual.ID, member)
		choose := func(identity, token string) string {
			b, _ := authHTTP(t, a.base, "POST", "identity", `{"identityType":"`+identity+`"}`, token, 200, "")
			return decoded[signedIn](t, b).AccessToken
		}
		staff := choose("staff", a.signIn(t, "editing-dual").AccessToken)
		e := s.openEditor(t, replica, staff, s.page)
		administrator := choose("administrator", staff)
		e.awaitEnd(t, 4403)
		s.connectPage(t, replica, administrator, s.page, ygo.NewDoc()).awaitEnd(t, 4404)
	})
}

func testPageTokens(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "editing-tokens")
	addr, _, _ := startServer(t, append([]string{"ACCESS_TOKEN_TTL=4s"}, generousLimits...)...)
	base := "http://" + addr
	login := signInAs(t, base, "editing-tokens@people.test", managedPassword)
	t.Run("expired", func(t *testing.T) {
		s.openEditor(t, base, login.AccessToken, s.page).awaitEnd(t, 4401)
	})
	t.Run("renewed", func(t *testing.T) {
		login := signInAs(t, base, "editing-tokens@people.test", managedPassword)
		e := s.openEditor(t, base, login.AccessToken, s.page)
		time.Sleep(2500 * time.Millisecond)
		e.scope = ""
		e.send(t, protocol.EncodeHocuspocusToken(refreshed(t, base, login.RefreshToken).AccessToken))
		e.awaitScope(t, "read-write")
		// Past the end of the first token.
		time.Sleep(2500 * time.Millisecond)
		e.save(t, paragraph("goes on"))
		e.awaitEnd(t, 4401)
	})
	t.Run("of another session or user", func(t *testing.T) {
		for _, token := range []string{a.signIn(t, "editing-tokens").AccessToken, s.member} {
			e := s.openEditor(t, a.base, s.owner, s.page)
			e.send(t, protocol.EncodeHocuspocusToken(token))
			e.awaitEnd(t, 4401)
		}
	})
	t.Run("none", func(t *testing.T) {
		socket, _, err := dialPage(t, a.base, s.w.ID, s.page.ID)
		if err != nil {
			t.Fatal(err)
		}
		e := &editor{socket: socket, doc: ygo.NewDoc()}
		e.send(t, protocol.EncodeSyncMessage(protocol.EncodeSyncStep1([]byte{0})))
		e.awaitEnd(t, 4401)
		s.connectPage(t, a.base, "invalid", s.page, ygo.NewDoc()).awaitEnd(t, 4401)
	})
}

func testRefusedPageConnections(t *testing.T, a identityAdmin) {
	s, foreign := a.newPageTeam(t, "editing-refused"), a.newPageTeam(t, "editing-foreign")
	private := s.newPage(t, s.owner, "Private", inProject(s.project)+`,"visibility":"private"`)
	s.openEditor(t, a.base, s.owner, private).save(t, paragraph("secret"))
	for name, refused := range map[string]struct {
		team  team
		token string
		page  wikiPage
	}{
		"a member":                      {s.team, s.member, private},
		"nobody of the workspace":       {s.team, foreign.owner, s.page},
		"a page of another workspace":   {foreign.team, foreign.owner, s.page},
		"an unknown page":               {s.team, s.owner, wikiPage{ID: "0199f3a5-0000-7000-8000-000000000000"}},
		"something that is no ID":       {s.team, s.owner, wikiPage{ID: "none"}},
		"an administrator, not a staff": {s.team, a.token, s.page},
	} {
		t.Run(name, func(t *testing.T) {
			e := refused.team.connectPage(t, a.base, refused.token, refused.page, ygo.NewDoc())
			e.awaitEnd(t, 4404)
			if e.scope != "" || e.text() != "" {
				t.Errorf("the connection got the scope %q and the text %q", e.scope, e.text())
			}
		})
	}
	// A refusal reads nothing that was written, and does not wait for whoever writes there. So neither its
	// time nor its answer tells a hidden page from none.
	draft := s.newPage(t, s.owner, "Draft", inProject(s.project)+`,"visibility":"private"`)
	refused := []wikiPage{private, draft, {ID: "0199f3a5-0000-7000-8000-000000000000"}}
	for _, table := range []string{"page_documents", "page_updates"} {
		release := a.state.HoldTable(t, table)
		for _, p := range refused {
			s.connectPage(t, a.base, s.member, p, ygo.NewDoc()).awaitEnd(t, 4404)
		}
		release()
	}
	author := s.openEditor(t, a.base, s.owner, draft)
	release := a.state.HoldPageDocument(t, draft.ID)
	author.change(t, paragraph("waits"))
	a.state.AwaitBlocked(t, 1)
	for _, p := range refused {
		s.connectPage(t, a.base, s.member, p, ygo.NewDoc()).awaitEnd(t, 4404)
	}
	release()
	author.requireAnswer(t, "stored")

	// An ID in capitals names the same page.
	upper := s.team
	upper.w.ID = strings.ToUpper(s.w.ID)
	upper.openEditor(t, a.base, s.owner, wikiPage{ID: strings.ToUpper(s.page.ID)}).save(t, paragraph("same"))
	s.requireContent(t, s.page, 1, "same")

	if _, res, err := dialPage(t, a.base, s.w.ID, s.page.ID, "Origin", "https://evil.test"); err == nil || res == nil || res.StatusCode != http.StatusForbidden {
		t.Errorf("another origin got %v, %v, want 403", res, err)
	}
	apiHTTP(t, a.base, "GET", s.path("pages/"+s.page.ID+"/live"), "", s.owner, 426, "BAD_REQUEST")
}

func testRefusedPageContent(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "editing-schema")
	ada := s.openEditor(t, a.base, s.owner, s.page)
	ada.save(t, paragraph("sound"))
	inBlock := func(name string, fill func(*ygo.TransactionMut, *ygo.XmlElement)) func(*ygo.TransactionMut, *ygo.XmlFragment) {
		return func(txn *ygo.TransactionMut, f *ygo.XmlFragment) {
			fill(txn, f.InsertXmlElement(txn, f.Length(), name))
		}
	}
	marked := func(name string, attrs map[string]any) func(*ygo.TransactionMut, *ygo.XmlFragment) {
		return inBlock("paragraph", func(txn *ygo.TransactionMut, e *ygo.XmlElement) {
			if err := e.InsertXmlText(txn, 0).InsertWithAttributes(txn, 0, "text", map[string]any{name: attrs}); err != nil {
				panic(err)
			}
		})
	}
	attribute := func(node, name string, value any) func(*ygo.TransactionMut, *ygo.XmlFragment) {
		return inBlock(node, func(txn *ygo.TransactionMut, e *ygo.XmlElement) { e.SetAttributeAny(txn, name, value) })
	}
	for name, change := range map[string]func(*ygo.TransactionMut, *ygo.XmlFragment){
		"text outside a block": func(txn *ygo.TransactionMut, f *ygo.XmlFragment) {
			if err := f.InsertXmlText(txn, 0).Insert(txn, 0, "loose"); err != nil {
				panic(err)
			}
		},
		"an unknown node":      block("script", "text"),
		"a list without items": block("bulletList", "text"),
		"a paragraph in a paragraph": inBlock("paragraph", func(txn *ygo.TransactionMut, e *ygo.XmlElement) {
			e.InsertXmlElement(txn, 0, "paragraph")
		}),
		"an unknown attribute":   attribute("paragraph", "onclick", "run()"),
		"a heading of level 7":   attribute("heading", "level", int64(7)),
		"a level that is a text": attribute("heading", "level", "1"),
		"an unknown mark":        marked("blink", map[string]any{}),
		"a mark that is a text": func(txn *ygo.TransactionMut, f *ygo.XmlFragment) {
			if err := f.Get(0).(*ygo.XmlElement).Get(0).(*ygo.XmlText).Format(txn, 0, 2, map[string]any{"bold": "yes"}); err != nil {
				panic(err)
			}
		},
		"a link that runs code": marked("link", map[string]any{"href": "java\tscript:alert(1)"}),
		"an object in a text": inBlock("paragraph", func(txn *ygo.TransactionMut, e *ygo.XmlElement) {
			if err := e.InsertXmlText(txn, 0).InsertEmbed(txn, 0, map[string]any{"image": "x"}); err != nil {
				panic(err)
			}
		}),
		"101 levels": func(txn *ygo.TransactionMut, f *ygo.XmlFragment) {
			e := f.InsertXmlElement(txn, 0, "blockquote")
			for range 100 {
				e = e.InsertXmlElement(txn, 0, "blockquote")
			}
		},
		"another root": nil,
	} {
		t.Run(name, func(t *testing.T) {
			e := s.openEditor(t, a.base, s.member, s.page)
			if change == nil {
				hidden := ygo.NewText(e.doc, "hidden")
				change = func(txn *ygo.TransactionMut, _ *ygo.XmlFragment) {
					if err := hidden.Insert(txn, 0, "unseen"); err != nil {
						panic(err)
					}
				}
			}
			e.change(t, change)
			e.requireAnswer(t, "INVALID_CONTENT")
			// What builds on it waits until the client offers everything again.
			e.change(t, paragraph("later"))
			e.requireAnswer(t, "RESYNC")
			e.answer(t)
			e.requireAnswer(t, "INVALID_CONTENT")
		})
	}
	// None of it reached anybody, and the page still works.
	ada.save(t, typed(0, 5, " and alive"))
	s.requireContent(t, s.page, 2, "sound and alive")
	if got := ada.text(); got != "sound and alive" {
		t.Errorf("the other editor sees %q", got)
	}

	t.Run("everything that the editor knows", func(t *testing.T) {
		s := a.newPageTeam(t, "editing-shapes")
		e := s.openEditor(t, a.base, s.owner, s.page)
		e.save(t, func(txn *ygo.TransactionMut, f *ygo.XmlFragment) {
			write := func(into interface {
				InsertXmlText(*ygo.TransactionMut, uint64) *ygo.XmlText
				Length() uint64
			}, text string, marks map[string]any) {
				if err := into.InsertXmlText(txn, into.Length()).InsertWithAttributes(txn, 0, text, marks); err != nil {
					panic(err)
				}
			}
			heading := f.InsertXmlElement(txn, 0, "heading")
			heading.SetAttributeAny(txn, "level", int64(2))
			write(heading, "Release", nil)
			line := f.InsertXmlElement(txn, 1, "paragraph")
			write(line, "Ship", map[string]any{"bold": map[string]any{}, "italic": map[string]any{}, "underline": map[string]any{}, "strike": map[string]any{}})
			line.InsertXmlElement(txn, 1, "hardBreak")
			write(line, "here", map[string]any{"code": map[string]any{}, "link": map[string]any{"href": "https://example.com/a?b=1", "target": "_blank", "rel": "noopener", "class": nil, "title": nil}})
			list := f.InsertXmlElement(txn, 2, "orderedList")
			list.SetAttributeAny(txn, "start", int64(3))
			item := list.InsertXmlElement(txn, 0, "listItem")
			write(item.InsertXmlElement(txn, 0, "paragraph"), "outer", nil)
			inner := item.InsertXmlElement(txn, 1, "bulletList").InsertXmlElement(txn, 0, "listItem")
			write(inner.InsertXmlElement(txn, 0, "paragraph"), "inner", nil)
			code := f.InsertXmlElement(txn, 3, "codeBlock")
			code.SetAttributeAny(txn, "language", "go")
			write(code, "if a {\n}", nil)
			f.InsertXmlElement(txn, 4, "horizontalRule")
			write(f.InsertXmlElement(txn, 5, "blockquote").InsertXmlElement(txn, 0, "paragraph"), "quoted 🚀", nil)
			f.InsertXmlElement(txn, 6, "paragraph")
		})
		got := s.contentOf(t, s.owner, s.page)
		if want := "Release\nShip\nhere\nouter\ninner\nif a {\n}\nquoted 🚀"; got.Text != want {
			t.Errorf("the text is %q, want %q", got.Text, want)
		}
		const want = `{"type":"doc","content":[
			{"type":"heading","attrs":{"level":2},"content":[{"type":"text","text":"Release"}]},
			{"type":"paragraph","content":[
				{"type":"text","text":"Ship","marks":[{"type":"bold"},{"type":"italic"},{"type":"strike"},{"type":"underline"}]},
				{"type":"hardBreak"},
				{"type":"text","text":"here","marks":[{"type":"code"},{"type":"link","attrs":{"href":"https://example.com/a?b=1","rel":"noopener","target":"_blank"}}]}]},
			{"type":"orderedList","attrs":{"start":3},"content":[{"type":"listItem","content":[
				{"type":"paragraph","content":[{"type":"text","text":"outer"}]},
				{"type":"bulletList","content":[{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"inner"}]}]}]}]}]},
			{"type":"codeBlock","attrs":{"language":"go"},"content":[{"type":"text","text":"if a {\n}"}]},
			{"type":"horizontalRule"},
			{"type":"blockquote","content":[{"type":"paragraph","content":[{"type":"text","text":"quoted 🚀"}]}]},
			{"type":"paragraph"}]}`
		if compact(t, string(got.Content)) != compact(t, want) {
			t.Errorf("the content is %s, want %s", got.Content, want)
		}
	})
}

// compact writes JSON without spaces and with its keys in order.
func compact(t *testing.T, text string) string {
	t.Helper()
	return jsonOf(decoded[any](t, []byte(text)))
}

func testMalformedPageMessages(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "editing-malformed")
	ada := s.openEditor(t, a.base, s.owner, s.page)
	update := ada.save(t, paragraph("sound"))
	edit := func(update []byte) []byte { return protocol.EncodeSyncMessage(protocol.EncodeUpdate(update)) }
	participant := func(client uint64, state string) []byte {
		message := binary.AppendUvarint(binary.AppendUvarint([]byte{1}, client), 1)
		return protocol.EncodeAwareness(append(binary.AppendUvarint(message, uint64(len(state))), state...))
	}
	five := []byte{5}
	for client := range byte(5) {
		five = append(five, client+1, 1, 2, '{', '}')
	}
	for name, message := range map[string][]byte{
		"nothing":                      {},
		"an unknown type":              {99},
		"a cut message":                edit(update)[:5],
		"bytes after the message":      append(edit(update), 0),
		"an update that is cut":        edit(update[:len(update)-2]),
		"bytes after the update":       edit(append(append([]byte{}, update...), 1)),
		"an update that is no update":  edit([]byte("hello")),
		"a vector that is no vector":   protocol.EncodeSyncMessage(protocol.EncodeSyncStep1([]byte{250})),
		"a participant without JSON":   participant(1, "{"),
		"a participant that is a list": participant(1, "[]"),
		"a participant of 5 KiB":       participant(1, `{"cursor":"`+strings.Repeat("a", 5<<10)+`"}`),
		"five participants":            protocol.EncodeAwareness(five),
	} {
		t.Run(name, func(t *testing.T) {
			e := s.openEditor(t, a.base, s.member, s.page)
			e.send(t, message)
			e.awaitEnd(t, 4400)
		})
	}
	t.Run("a text frame", func(t *testing.T) {
		e := s.openEditor(t, a.base, s.member, s.page)
		if err := e.socket.WriteMessage(websocket.TextMessage, []byte(`{"type":"subscribe"}`)); err != nil {
			t.Fatal(err)
		}
		e.awaitEnd(t, 4400)
	})
	t.Run("an edit that builds on a missing one", func(t *testing.T) {
		e := s.openEditor(t, a.base, s.member, s.page)
		changed(t, e.doc, typed(0, 0, "un"))
		e.asked = nil
		e.change(t, typed(0, 1, "x"))
		e.requireAnswer(t, "RESYNC")
		// The server asks for all of it, and nothing is lost.
		e.answer(t)
		e.requireAnswer(t, "stored")
		ada.awaitText(t, "uxnsound")
	})
	s.requireContent(t, s.page, 2, "uxnsound")
}

func testPageLimits(t *testing.T, a identityAdmin) {
	t.Run("the size of a page", func(t *testing.T) {
		s := a.newPageTeam(t, "editing-size")
		addr, _, _ := startServer(t, append([]string{"PAGE_MAX_SIZE_KB=16"}, generousLimits...)...)
		e := s.openEditor(t, "http://"+addr, s.owner, s.page)
		e.save(t, paragraph(strings.Repeat("a", 10000)))
		e.change(t, typed(0, 0, strings.Repeat("b", 10000)))
		e.requireAnswer(t, "PAGE_TOO_LARGE")
		s.requireContent(t, s.page, 1, strings.Repeat("a", 10000))
		// Once the author deleted enough, the client offers everything again.
		changed(t, e.doc, erased(0, 0, 9000))
		e.answer(t)
		e.requireAnswer(t, "stored")
		s.requireContent(t, s.page, 2, strings.Repeat("b", 1000)+strings.Repeat("a", 10000))
		// Typing and deleting for long does not use the page up.
		for range 4 {
			e.save(t, typed(0, 0, strings.Repeat("c", 4000)))
			e.save(t, erased(0, 0, 4000))
		}
	})
	t.Run("the size of a message", func(t *testing.T) {
		s := a.newPageTeam(t, "editing-message")
		addr, _, _ := startServer(t, append([]string{"PAGE_MAX_SIZE_KB=16"}, generousLimits...)...)
		e := s.openEditor(t, "http://"+addr, s.owner, s.page)
		e.change(t, paragraph(strings.Repeat("a", 90000)))
		e.awaitEnd(t, websocket.CloseMessageTooBig)
		s.requireContent(t, s.page, 0, "")
		// Before a client signed in it may send even less.
		silent := s.connectPage(t, a.base, strings.Repeat("a", 17<<10), s.page, ygo.NewDoc())
		silent.awaitEnd(t, websocket.CloseMessageTooBig)
	})
	t.Run("the rate of messages", func(t *testing.T) {
		s := a.newPageTeam(t, "editing-rate")
		addr, _, _ := startServer(t, append([]string{"PAGE_MESSAGE_LIMIT=10/1h"}, generousLimits...)...)
		// Opening the page takes three.
		e := s.openEditor(t, "http://"+addr, s.owner, s.page)
		e.save(t, paragraph(""))
		for range 6 {
			e.save(t, typed(0, 0, "a"))
		}
		e.change(t, typed(0, 0, "b"))
		e.awaitEnd(t, 4429)
		s.requireContent(t, s.page, 7, "aaaaaa")
		// Nothing is lost: another connection offers what was not stored.
		s.resumeEditor(t, "http://"+addr, s.owner, s.page, e.doc)
		s.requireContent(t, s.page, 8, "baaaaaa")
	})
	t.Run("the connections of a user", func(t *testing.T) {
		s := a.newPageTeam(t, "editing-connections")
		var open []*editor
		for range 20 {
			open = append(open, s.openEditor(t, a.base, s.owner, s.page))
		}
		s.connectPage(t, a.base, s.owner, s.page, ygo.NewDoc()).awaitEnd(t, 4429)
		s.openEditor(t, a.base, s.member, s.page)
		open[0].socket.Close()
		support.Poll(t, liveLimit, "room for another connection", func() bool {
			e := s.connectPage(t, a.base, s.owner, s.page, ygo.NewDoc())
			return e.receive(t) == nil
		})
	})
}

// testPageClientIDs writes under the client ID of somebody else, whose later edits Yjs would take for
// repeats and drop.
func testPageClientIDs(t *testing.T, a identityAdmin, replica string) {
	under := func(client uint64) *ygo.Doc { return ygo.NewDocWithOptions(ygo.Options{ClientID: client}) }
	t.Run("of an author", func(t *testing.T) {
		s := a.newPageTeam(t, "editing-author")
		ada := s.resumeEditor(t, a.base, s.owner, s.page, under(1001))
		ada.save(t, paragraph("Ada"))
		ada.socket.Close()
		// She writes on while she is away.
		changed(t, ada.doc, typed(0, 3, " writes on"))
		forger := s.openEditor(t, replica, s.member, s.page)
		// It continues where the stored edits under the client ID end.
		taken := under(1001)
		changed(t, taken, paragraph("filled in to reach the clock of the owner and beyond it"))
		update, err := ygo.EncodeDiff(taken, ygo.EncodeStateVector(forger.doc))
		if err != nil {
			t.Fatal(err)
		}
		forger.sendUpdate(t, update)
		forger.requireAnswer(t, "CLIENT_ID_TAKEN")
		s.resumeEditor(t, a.base, s.owner, s.page, ada.doc)
		s.requireContent(t, s.page, 2, "Ada writes on")
	})
	t.Run("of a participant who has not written", func(t *testing.T) {
		s := a.newPageTeam(t, "editing-participant")
		ada := s.resumeEditor(t, a.base, s.owner, s.page, under(2002))
		ada.present(t, 2002, `{"cursor":null}`)
		for _, base := range []string{a.base, replica} {
			forger := s.openEditor(t, base, s.member, s.page)
			forger.awaitPeople(t, "editing-participant")
			forger.sendUpdate(t, changed(t, under(2002), paragraph("forged")))
			forger.requireAnswer(t, "CLIENT_ID_TAKEN")
			forger.present(t, 2002, `{"cursor":null}`)
			forger.awaitEnd(t, 4409)
		}
		ada.save(t, paragraph("mine"))
		s.requireContent(t, s.page, 1, "mine")
	})
	t.Run("of somebody who wrote before", func(t *testing.T) {
		s := a.newPageTeam(t, "editing-former")
		ada := s.resumeEditor(t, a.base, s.owner, s.page, under(3003))
		ada.save(t, paragraph("Ada"))
		ada.socket.Close()
		forger := s.openEditor(t, replica, s.member, s.page)
		forger.present(t, 3003, `{"cursor":null}`)
		forger.awaitEnd(t, 4409)
		// Her own second tab may use it.
		again := s.resumeEditor(t, replica, s.owner, s.page, ada.doc)
		again.present(t, 3003, `{"cursor":null}`)
		again.save(t, typed(0, 3, " again"))
		s.requireContent(t, s.page, 2, "Ada again")
	})
	t.Run("of very many authors", func(t *testing.T) {
		// written has a paragraph from each of n replicas.
		written := func(n int) *ygo.Doc {
			all := ygo.NewDoc()
			for i := range n {
				if err := ygo.ApplyUpdate(all, changed(t, under(uint64(5000+i)), paragraph("a"))); err != nil {
					t.Fatal(err)
				}
			}
			return all
		}
		s := a.newPageTeam(t, "editing-many")
		greedy := s.connectPage(t, a.base, s.member, s.page, written(101))
		greedy.answer(t)
		greedy.awaitEnd(t, 4400)
		s.requireContent(t, s.page, 0, "")
		s.resumeEditor(t, a.base, s.owner, s.page, written(100))
		s.requireContent(t, s.page, 1, strings.TrimSuffix(strings.Repeat("a\n", 100), "\n"))
		// All of them belong to their author now.
		forger := s.openEditor(t, a.base, s.member, s.page)
		forger.present(t, 5099, `{"cursor":null}`)
		forger.awaitEnd(t, 4409)
	})
}

func testPageTextSearch(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "editing-search")
	private := s.newPage(t, s.owner, "Private", inProject(s.project)+`,"visibility":"private"`)
	s.newPage(t, s.owner, "Lighthouse", inProject(s.project))
	plan, secret := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, a.base, s.owner, private)
	plan.save(t, paragraph("The lighthouse is 100% red"))
	secret.save(t, paragraph("Another lighthouse"))
	s.awaitFound(t, s.owner, "lighthouse", "Lighthouse", "Plan", "Private")
	s.requireFound(t, s.member, "LIGHTHOUSE", "Lighthouse", "Plan")
	s.requireFound(t, s.member, "0%25%20red", "Plan")
	plan.save(t, erased(0, 0, 14))
	s.awaitFound(t, s.member, "lighthouse", "Lighthouse")
	s.requireFound(t, s.member, "100%25", "Plan")
	s.discard(t, s.owner, "page", s.page.ID)
	s.requireFound(t, s.owner, "100%25")
}

func testPageContent(t *testing.T, a identityAdmin) {
	s, foreign := a.newPageTeam(t, "editing-content"), a.newTeam(t, "editing-content-other")
	_, guest := s.team.member(t, "editing-content-guest", s.roles(t)["Guest"])
	path := s.path("pages/" + s.page.ID + "/content")
	b, _ := apiHTTP(t, a.base, "GET", path, "", guest, 200, "")
	if got, want := compact(t, string(b)), `{"content":{"type":"doc"},"revision":0,"text":""}`; got != want {
		t.Errorf("a new page has %s, want %s", got, want)
	}
	s.openEditor(t, a.base, s.owner, s.page).save(t, paragraph("open"))
	b, _ = apiHTTP(t, a.base, "GET", path, "", guest, 200, "")
	if got, want := compact(t, string(b)), `{"content":{"content":[{"content":[{"text":"open","type":"text"}],"type":"paragraph"}],"type":"doc"},"revision":1,"text":"open"}`; got != want {
		t.Errorf("the page has %s, want %s", got, want)
	}
	if got := s.open(t, s.owner, s.page, 200, ""); !got.UpdatedAt.Equal(s.page.UpdatedAt) {
		t.Errorf("the edit changed updatedAt to %v, want %v, on which changes of the title build", got.UpdatedAt, s.page.UpdatedAt)
	}
	apiHTTP(t, a.base, "GET", path, "", foreign.owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", path, "", a.token, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "GET", path, "", "", 401, "AUTH_UNAUTHENTICATED")
	apiHTTP(t, a.base, "GET", s.path("pages/0199f3a5-0000-7000-8000-000000000000/content"), "", s.owner, 404, "NOT_FOUND")
	s.share(t, s.owner, s.page, "private", nil, 200, "")
	apiHTTP(t, a.base, "GET", path, "", guest, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", path, "", s.owner, 200, "")
}

// testApplicationPageContent has the application write, as templates and restored versions will.
func testApplicationPageContent(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "editing-written")
	addr, _, _ := startTaggedServer(t, "resourcefixture", generousLimits...)
	base := "http://" + addr
	write := func(token, blocks string, status int, code string) int {
		t.Helper()
		b, _ := apiHTTP(t, base, "PUT", "fixture/"+s.path("pages/"+s.page.ID+"/content"), `{"content":{"type":"doc","content":[`+blocks+`]}}`, token, status, code)
		return decoded[pageContent](t, b).Revision
	}
	line := func(text string) string {
		return `{"type":"paragraph","content":[{"type":"text","text":"` + text + `"}]}`
	}
	if got := write(s.owner, line("first")+","+line("second")+","+line("third"), 200, ""); got != 1 {
		t.Errorf("the first content has revision %d, want 1", got)
	}
	// One editor is connected to another server.
	ada, bo := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, base, s.member, s.page)
	if got := ada.text(); got != "first\nsecond\nthird" {
		t.Errorf("an editor sees %q", got)
	}
	bo.socket.Close()
	changed(t, bo.doc, typed(0, 5, " by Bo"))
	if got := write(s.owner, line("first")+`,{"type":"heading","attrs":{"level":2},"content":[{"type":"text","text":"new","marks":[{"type":"italic"},{"type":"bold"}]}]},`+line("third"), 200, ""); got != 2 {
		t.Errorf("the second content has revision %d, want 2", got)
	}
	ada.awaitText(t, "first\nnew\nthird")
	// The same content changes nothing, in whatever order its formats come.
	if got := write(s.owner, line("first")+`,{"type":"heading","attrs":{"level":2},"content":[{"type":"text","text":"new","marks":[{"type":"bold"},{"type":"italic"}]}]},`+line("third"), 200, ""); got != 2 {
		t.Errorf("the same content has revision %d, want 2", got)
	}
	// An edit made meanwhile in a block that stayed is not lost.
	s.resumeEditor(t, base, s.member, s.page, bo.doc)
	ada.awaitText(t, "first by Bo\nnew\nthird")
	ada.save(t, typed(2, 5, " by Ada"))
	s.requireContent(t, s.page, 4, "first by Bo\nnew\nthird by Ada")

	write(s.owner, `{"type":"script"}`, 500, "INTERNAL_ERROR")
	_, guest := s.team.member(t, "editing-written-guest", s.roles(t)["Guest"])
	write(guest, line("refused"), 403, "AUTH_FORBIDDEN")
	s.requireContent(t, s.page, 4, "first by Bo\nnew\nthird by Ada")
}

func testTrashedPageContent(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "editing-trash")
	below := s.newPage(t, s.owner, "Below", inPage(s.page))
	s.openEditor(t, a.base, s.owner, s.page).save(t, paragraph("above"))
	s.openEditor(t, a.base, s.owner, below).save(t, paragraph("beneath"))
	deletion := s.discard(t, s.owner, "page", s.page.ID)
	apiHTTP(t, a.base, "GET", s.path("pages/"+below.ID+"/content"), "", s.owner, 404, "NOT_FOUND")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireContent(t, s.page, 1, "above")
	s.requireContent(t, below, 1, "beneath")
	s.awaitFound(t, s.owner, "beneath", "Below")
	s.purge(t, s.owner, s.discard(t, s.owner, "page", s.page.ID), 204, "")
	for _, p := range []wikiPage{s.page, below} {
		if left := a.state.PageDocuments(t, p.ID); left != 0 {
			t.Errorf("the purge left %d rows of the document of %s", left, p.Title)
		}
	}
}

func testPageTraces(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "editing-traces")
	addr, _, stop := startServer(t, append([]string{"LOG_LEVEL=debug", "METRICS_ENABLED=true", "METRICS_ALLOWED_NETWORKS=127.0.0.0/8,::1/128"}, generousLimits...)...)
	base := "http://" + addr
	_, guest := s.team.member(t, "editing-traces-guest", s.roles(t)["Guest"])
	ada, reader := s.openEditor(t, base, s.owner, s.page), s.openEditor(t, base, guest, s.page)
	ada.save(t, paragraph("confidential words"))
	ada.present(t, ada.doc.ClientID(), `{"cursor":null}`)
	reader.awaitText(t, "confidential words")
	reader.change(t, paragraph("confidential refusal"))
	reader.requireAnswer(t, "READ_ONLY")
	s.awaitFound(t, s.owner, "confidential", "Plan")
	_, metrics := send(t, "GET", base+"/metrics", "")
	for _, want := range []string{
		`server_requests_total{code="101",operation="page_live",outcome="success",transport="http"} 2`,
		// The first answer of the owner held nothing.
		`page_edits_total{outcome="stored"} 1`, `page_edits_total{outcome="duplicate"} 1`, `page_edits_total{outcome="refused"} 1`,
	} {
		if !strings.Contains(string(metrics), want) {
			t.Errorf("the metrics lack %s", want)
		}
	}
	ended := make(chan string, 1)
	go func() { ended <- stop() }()
	ada.awaitEnd(t, 4503)
	logs := <-ended
	for name, text := range map[string]string{"log": logs, "metrics": string(metrics)} {
		for _, secret := range []string{s.owner, guest, "confidential"} {
			if strings.Contains(text, secret) {
				t.Errorf("the %s holds %q", name, secret)
			}
		}
	}
	if !strings.Contains(logs, "operation=page_live method=GET path=/api/v1/workspaces/"+s.w.ID+"/pages/"+s.page.ID+"/live status=101") || !strings.Contains(logs, "page edit refused") {
		t.Errorf("the log lacks the connections:\n%s", logs)
	}
}

// testPageFlood ends the rights of people while they write on many pages at once. Their edits overlap, so
// without an order among the locks there is never a moment for the revocation, which then times out.
func testPageFlood(t *testing.T, a identityAdmin) {
	const pages = 10
	s := a.newPageTeam(t, "editing-flood")
	member, guest := s.roles(t)["Member"], s.roles(t)["Guest"]
	secondID, second := s.team.member(t, "editing-flood-second", member)
	type writer struct {
		*editor
		page wikiPage
	}
	var writers []writer
	for _, token := range []string{s.member, second} {
		for range pages {
			p := s.newPage(t, s.owner, "Busy", inProject(s.project))
			e := s.openEditor(t, a.base, token, p)
			e.save(t, paragraph("a"))
			writers = append(writers, writer{e, p})
		}
	}
	var writing [2]sync.WaitGroup
	begun := make(chan struct{}, len(writers))
	for i, w := range writers {
		// Each goes on until the server refuses an edit or ends the connection.
		writing[i/pages].Go(func() {
			tick := time.NewTicker(17 * time.Millisecond) // The limit is 60 messages a second.
			defer tick.Stop()
			for stored := 0; ; stored++ {
				if stored == 3 {
					begun <- struct{}{}
				}
				update := protocol.EncodeSyncMessage(protocol.EncodeUpdate(changed(t, w.doc, typed(0, 0, "a"))))
				if w.socket.WriteMessage(websocket.BinaryMessage, update) != nil {
					return
				}
				for w.answers = nil; len(w.answers) == 0; {
					if w.receive(t) != nil {
						return
					}
				}
				if w.answers[0] != "stored" {
					return
				}
				<-tick.C
			}
		})
	}
	for range writers {
		select {
		case <-begun:
		case <-time.After(liveLimit):
			t.Fatal("not everybody could write")
		}
	}

	s.replace(t, s.owner, s.w.ID, secondID, []workspaceRole{guest}, []workspaceRole{member}, 200, "")
	writing[1].Wait()
	apiHTTP(t, a.base, "POST", "auth/logout", "", s.member, 204, "")
	writing[0].Wait()
	for _, w := range writers {
		if got := s.contentOf(t, s.owner, w.page); got.Revision < 4 || len(got.Text) != got.Revision {
			t.Errorf("the page has %d letters at revision %d, want one for each stored edit", len(got.Text), got.Revision)
		}
	}
}
