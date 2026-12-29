package migration_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	tc "github.com/testcontainers/testcontainers-go"

	"grindstone/tests/support"
)

// liveLimit bounds the wait for one message. A replica that lost Redis tries again after a second.
const liveLimit = 15 * time.Second

// liveEvent is any message of the server.
type liveEvent struct {
	Type, WorkspaceID string
	Changed, Removed  []string
}

// watcher is a WebSocket client.
type watcher struct {
	socket *websocket.Conn
}

// dialLive opens a connection without authenticating it. headers are pairs.
func dialLive(t *testing.T, base string, headers ...string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	header := http.Header{}
	for i := 0; i < len(headers); i += 2 {
		header.Set(headers[i], headers[i+1])
	}
	socket, res, err := websocket.DefaultDialer.DialContext(t.Context(), "ws"+strings.TrimPrefix(base, "http")+"/api/v1/live", header)
	if err == nil {
		t.Cleanup(func() { socket.Close() })
	}
	return socket, res, err
}

func connect(t *testing.T, base string) watcher {
	t.Helper()
	socket, _, err := dialLive(t, base)
	if err != nil {
		t.Fatalf("live connection: %v", err)
	}
	return watcher{socket}
}

// watch connects as the owner of token and follows the workspaces.
func watch(t *testing.T, base, token string, workspaceIDs ...string) watcher {
	t.Helper()
	w := connect(t, base)
	w.authenticate(t, token)
	w.expect(t, `{"type":"ready"}`)
	for _, id := range workspaceIDs {
		w.send(t, `{"type":"subscribe","workspaceId":"`+id+`"}`)
		w.expect(t, `{"type":"subscribed","workspaceId":"`+id+`"}`)
	}
	return w
}

func (w watcher) send(t *testing.T, message string) {
	t.Helper()
	if err := w.socket.WriteMessage(websocket.TextMessage, []byte(message)); err != nil {
		t.Fatalf("send: %v", err)
	}
}

func (w watcher) authenticate(t *testing.T, token string) {
	t.Helper()
	w.send(t, `{"type":"authenticate","accessToken":"`+token+`"}`)
}

// next returns the next message that is not about the inbox. A worker fills that whenever it gets
// to it, which testLiveInbox covers.
func (w watcher) next(t *testing.T) string {
	t.Helper()
	for {
		if message := w.read(t); !isInbox(message) {
			return message
		}
	}
}

func isInbox(message string) bool { return strings.HasPrefix(message, `{"type":"inbox",`) }

// read returns the next message.
func (w watcher) read(t *testing.T) string {
	t.Helper()
	_ = w.socket.SetReadDeadline(time.Now().Add(liveLimit))
	_, message, err := w.socket.ReadMessage()
	if err != nil {
		t.Fatalf("no message: %v", err)
	}
	return string(message)
}

// expect requires that the next message is exactly this one.
func (w watcher) expect(t *testing.T, want string) {
	t.Helper()
	if got := w.next(t); got != want {
		t.Fatalf("received %s, want %s", got, want)
	}
}

// expectItems requires that the next message names these work items, in any order.
func (w watcher) expectItems(t *testing.T, workspaceID string, changed, removed []string) {
	t.Helper()
	message := w.next(t)
	got := decoded[liveEvent](t, []byte(message))
	for _, ids := range [][]string{got.Changed, got.Removed, changed, removed} {
		slices.Sort(ids)
	}
	if got.Type != "work_items" || got.WorkspaceID != workspaceID || !slices.Equal(got.Changed, changed) || !slices.Equal(got.Removed, removed) {
		t.Fatalf("received %s, want %q changed and %q removed", message, changed, removed)
	}
}

func (w watcher) expectChanged(t *testing.T, s team, items ...workItem) {
	t.Helper()
	w.expectItems(t, s.w.ID, idsOf(items), nil)
}

func (w watcher) expectRemoved(t *testing.T, s team, items ...workItem) {
	t.Helper()
	w.expectItems(t, s.w.ID, nil, idsOf(items))
}

func (w watcher) expectRefresh(t *testing.T, s team) {
	t.Helper()
	w.expect(t, `{"type":"refresh","workspaceId":"`+s.w.ID+`"}`)
}

func idsOf(items []workItem) []string {
	ids := make([]string, len(items))
	for n, i := range items {
		ids[n] = i.ID
	}
	return ids
}

// expectEnd requires that the server closes the connection with the code, and sends nothing
// before but about the inbox.
func (w watcher) expectEnd(t *testing.T, code int) {
	t.Helper()
	_ = w.socket.SetReadDeadline(time.Now().Add(liveLimit))
	_, message, err := w.socket.ReadMessage()
	for err == nil && isInbox(string(message)) {
		_, message, err = w.socket.ReadMessage()
	}
	if !websocket.IsCloseError(err, code) {
		t.Fatalf("received %q and %v, want the close code %d", message, err, code)
	}
}

// testLiveUpdates watches changes on two servers that share a database and Redis.
func testLiveUpdates(t *testing.T, redis tc.Container) {
	addr, _, _ := startServer(t, generousLimits...)
	other, _, _ := startServer(t, generousLimits...)
	a, replica := newRoleAdmin(t, addr), "http://"+other
	t.Run("every change of a work item", func(t *testing.T) { testLiveChanges(t, a, replica) })
	t.Run("shown references", func(t *testing.T) { testLiveReferences(t, a, replica) })
	t.Run("planning", func(t *testing.T) { testLivePlanning(t, a, replica) })
	t.Run("wide changes", func(t *testing.T) { testLiveRefreshes(t, a, replica) })
	t.Run("viewers with narrow grants", func(t *testing.T) { testNarrowLiveViewers(t, a, replica) })
	t.Run("lost access", func(t *testing.T) { testLostLiveAccess(t, a, replica) })
	t.Run("ended sessions", func(t *testing.T) { testEndedLiveSessions(t, a, replica) })
	t.Run("shared views", func(t *testing.T) { testLiveViews(t, a, replica) })
	t.Run("tokens", func(t *testing.T) { testLiveTokens(t, a) })
	t.Run("subscriptions", func(t *testing.T) { testLiveSubscriptions(t, a) })
	t.Run("messages and limits", func(t *testing.T) { testLiveLimits(t, a) })
	t.Run("origins", func(t *testing.T) { testLiveOrigins(t) })
	t.Run("a change that rolls back", func(t *testing.T) { testLiveRollback(t, a, replica) })
	t.Run("a change that nothing describes", func(t *testing.T) { testUndescribedLiveChange(t, a, replica) })
	t.Run("a worker", func(t *testing.T) { testLiveWorker(t, a, replica) })
	t.Run("a lost Redis connection", func(t *testing.T) { testLiveOutage(t, a, replica, redis) })
	t.Run("a change that Redis refuses", func(t *testing.T) { testRefusedLiveChange(t, a, replica, redis) })
	t.Run("a late replica", func(t *testing.T) { testLateLiveReplica(t, a) })
	t.Run("a slow workspace", func(t *testing.T) { testSlowLiveWorkspace(t, a, replica) })
	t.Run("a slow reader", func(t *testing.T) { testSlowLiveReader(t, a) })
	t.Run("logs, metrics and shutdown", func(t *testing.T) { testLiveTraces(t, a) })
}

func testLiveChanges(t *testing.T, a identityAdmin, replica string) {
	s := a.newWorkplace(t, "live-changes", "LIVE")
	elsewhere, _ := s.team.project(t, s.owner, "ELSE", selects(s.flow.ID), 201, "")
	target := s.team.list(t, elsewhere, "Target", "")
	flow, forward := s.draw(t, s.flow, "Pending", "Ready to Test")
	s.permit(t, s.owner, flow, []matrixChange{allow(s.roles(t)["Owner"], forward)}, 200, "")
	size := s.field(t, "size", "Size", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(size, true, false, ""))
	label, _ := s.label(t, s.owner, s.project.ID, `{"name":"Label","color":"#0091ff"}`, 201, "")
	ada, _ := s.member(t, "live-changes-ada", s.roles(t)["Member"])

	// The changes go to the first server.
	near, far := watch(t, a.base, s.owner, s.w.ID), watch(t, replica, s.owner, s.w.ID)
	both := func(t *testing.T, check func(w watcher)) {
		t.Helper()
		check(near)
		check(far)
	}
	parent := s.newItem(t, s.list.ID, "Parent", "")
	both(t, func(w watcher) {
		w.expect(t, `{"type":"work_items","workspaceId":"`+s.w.ID+`","changed":["`+parent.ID+`"],"removed":[]}`)
	})
	item := s.newItem(t, s.list.ID, "Item", "")
	both(t, func(w watcher) { w.expectChanged(t, s.team, item) })

	for name, change := range map[string]string{
		"title": `"title":"Renamed"`, "the same field again": `"title":"Again"`, "description": `"description":"Text"`,
		"dates": `"startDate":"2026-03-01","dueDate":"2026-03-02"`, "labels": `"labelIds":["` + label.ID + `"]`,
		"assignees": assignment("", ada), "a custom field": setting("size", `"Large"`), "status": moving(forward),
	} {
		t.Run(name, func(t *testing.T) {
			item, _ = s.editItem(t, s.owner, item, change, 200, "")
			both(t, func(w watcher) { w.expectChanged(t, s.team, item) })
		})
	}

	item, _ = s.nest(t, s.owner, item, parent.ID, 200, "")
	both(t, func(w watcher) { w.expectChanged(t, s.team, item, parent) })
	// A sub-item shows the title of its parent.
	parent, _ = s.editItem(t, s.owner, s.readItem(t, s.owner, parent.ID), `"title":"Renamed"`, 200, "")
	both(t, func(w watcher) { w.expectChanged(t, s.team, item, parent) })
	parent, _ = s.editItem(t, s.owner, parent, `"description":"Not shown there"`, 200, "")
	both(t, func(w watcher) { w.expectChanged(t, s.team, parent) })
	item, _ = s.nest(t, s.owner, s.readItem(t, s.owner, item.ID), "", 200, "")
	both(t, func(w watcher) { w.expectChanged(t, s.team, item, parent) })
	s.link(t, s.owner, item.ID, s.kindNamed(t, "Blocks"), "outward", parent.ID, 201, "")
	both(t, func(w watcher) { w.expectChanged(t, s.team, item, parent) })

	item, _ = s.shelve(t, s.owner, s.readItem(t, s.owner, item.ID), true, 200, "")
	both(t, func(w watcher) { w.expectChanged(t, s.team, item) })
	item, _ = s.shelve(t, s.owner, item, false, 200, "")
	both(t, func(w watcher) { w.expectChanged(t, s.team, item) })
	// It has nothing that the other project lacks.
	item = s.newItem(t, s.list.ID, "Plain", "")
	both(t, func(w watcher) { w.expectChanged(t, s.team, item) })
	s.moveOne(t, target.ID, item)
	both(t, func(w watcher) { w.expectChanged(t, s.team, item) })

	deletion := s.discard(t, s.owner, "work_item", item.ID)
	both(t, func(w watcher) {
		w.expect(t, `{"type":"work_items","workspaceId":"`+s.w.ID+`","changed":[],"removed":["`+item.ID+`"]}`)
	})
	s.restore(t, s.owner, deletion, "", 204, "")
	both(t, func(w watcher) { w.expectChanged(t, s.team, item) })
	deletion = s.discard(t, s.owner, "work_item", item.ID)
	both(t, func(w watcher) { w.expectRemoved(t, s.team, item) })
	s.purge(t, s.owner, deletion, 204, "")
	both(t, func(w watcher) { w.expectRemoved(t, s.team, item) })

	child := s.newItem(t, s.list.ID, "Child", "")
	both(t, func(w watcher) { w.expectChanged(t, s.team, child) })
	child, _ = s.nest(t, s.owner, child, parent.ID, 200, "")
	both(t, func(w watcher) { w.expectChanged(t, s.team, child, parent) })
	trash := func(i workItem) string {
		deletion := s.discard(t, s.owner, "work_item", i.ID)
		both(t, func(w watcher) { w.expectRemoved(t, s.team, i) })
		return deletion
	}
	// Alone the sub-item returns without its parent, which comes back later.
	childDeletion, parentDeletion := trash(child), trash(parent)
	s.restore(t, s.owner, childDeletion, "", 204, "")
	both(t, func(w watcher) { w.expectChanged(t, s.team, child) })
	s.restore(t, s.owner, parentDeletion, "", 204, "")
	both(t, func(w watcher) { w.expectChanged(t, s.team, child, parent) })
	// The next time it does not, and the sub-item gets free.
	childDeletion, parentDeletion = trash(child), trash(parent)
	s.restore(t, s.owner, childDeletion, "", 204, "")
	both(t, func(w watcher) { w.expectChanged(t, s.team, child) })
	s.purge(t, s.owner, parentDeletion, 204, "")
	both(t, func(w watcher) { w.expectItems(t, s.w.ID, []string{child.ID}, []string{parent.ID}) })
}

// testLiveReferences changes a work item whose key and title another one shows in a custom field.
func testLiveReferences(t *testing.T, a identityAdmin, replica string) {
	s := a.newWorkplace(t, "live-references", "REFS")
	elsewhere, _ := s.team.project(t, s.owner, "AWAY", selects(s.flow.ID), 201, "")
	away := s.team.list(t, elsewhere, "Away", "")
	related := s.field(t, "related", "Related", "work_items", "")
	s.enable(t, "projects/"+s.project.ID, activation(related, true, false, ""))
	shown := s.newItem(t, s.list.ID, "Shown", "")
	showing := s.newItem(t, s.list.ID, "Showing", setting("related", `["`+shown.ID+`"]`))
	w := watch(t, replica, s.owner, s.w.ID)

	shown, _ = s.editItem(t, s.owner, shown, `"title":"Renamed"`, 200, "")
	w.expectChanged(t, s.team, shown, showing)
	shown, _ = s.editItem(t, s.owner, shown, `"description":"Not shown there"`, 200, "")
	w.expectChanged(t, s.team, shown)
	// It gets the key of the other project.
	shown = s.moveOne(t, away.ID, shown)
	w.expectChanged(t, s.team, shown, showing)
	deletion := s.discard(t, s.owner, "work_item", shown.ID)
	w.expectItems(t, s.w.ID, []string{showing.ID}, []string{shown.ID})
	s.restore(t, s.owner, deletion, "", 204, "")
	w.expectChanged(t, s.team, shown, showing)

	a.state.InsertSubItems(t, showing.ID, 99, false)
	shown, _ = s.editItem(t, s.owner, s.readItem(t, s.owner, shown.ID), `"title":"Shown by 100"`, 200, "")
	w.expectRefresh(t, s.team)
	deletion = s.discard(t, s.owner, "work_item", shown.ID)
	w.expectRefresh(t, s.team)
	s.purge(t, s.owner, deletion, 204, "")
	w.expectRefresh(t, s.team)
}

// testLivePlanning estimates work and plans it in cycles and modules. A guest of one folder hears only of
// the work there.
func testLivePlanning(t *testing.T, a identityAdmin, replica string) {
	s := a.newWorkplace(t, "live-planning", "SOON")
	p := s.project.ID
	points, hours := s.scales(t)[0], s.scales(t)[3]
	s.chooseScale(t, p, points.ID)
	folder := s.folder(t, s.project, "Open", "")
	inside := s.team.list(t, s.project, "Inside", folder.ID)
	shown, hidden := s.newItem(t, inside.ID, "Shown", ""), s.newItem(t, s.list.ID, "Hidden", "")
	first, second := s.newCycle(t, p, "First", "2027-01-01", "2027-01-31"), s.newCycle(t, p, "Second", "2027-02-01", "2027-02-28")
	m := s.newModule(t, p, "Module")
	guestID, guestToken := s.member(t, "live-planning-guest")
	s.assign(t, folder.ID, guestID, s.role(t, "Folder guest", all("folder.view", "work_item.view")...))
	owner, guest := watch(t, replica, s.owner, s.w.ID), watch(t, replica, guestToken, s.w.ID)

	for _, tt := range []struct {
		name   string
		change func(t *testing.T, items ...workItem)
	}{
		{"an estimate", func(t *testing.T, items ...workItem) {
			for _, i := range items {
				s.editItem(t, s.owner, s.readItem(t, s.owner, i.ID), estimate(points.value(t, "5")), 200, "")
			}
		}},
		{"into a cycle", func(t *testing.T, items ...workItem) { s.commit(t, s.owner, p, first, itemIDs(items...), 200, "") }},
		{"out of a cycle", func(t *testing.T, items ...workItem) {
			for _, i := range items {
				s.withdraw(t, s.owner, p, first, i.ID, 204, "")
			}
		}},
		{"into a module", func(t *testing.T, items ...workItem) { s.group(t, s.owner, p, m, itemIDs(items...), 200, "") }},
		{"out of a module", func(t *testing.T, items ...workItem) {
			for _, i := range items {
				s.ungroup(t, s.owner, p, m, i.ID, 204, "")
			}
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.change(t, hidden)
			owner.expectChanged(t, s.team, hidden)
			// It is the first message to the guest, who hears nothing about the other one.
			tt.change(t, shown)
			owner.expectChanged(t, s.team, shown)
			guest.expectChanged(t, s.team, shown)
		})
	}

	s.commit(t, s.owner, p, first, itemIDs(shown, hidden), 200, "")
	owner.expectChanged(t, s.team, shown, hidden)
	guest.expectChanged(t, s.team, shown)
	// These change what other work items show and count, whether somebody may view one of them or not.
	for _, tt := range []struct {
		name   string
		change func(t *testing.T)
	}{
		{"another scale", func(t *testing.T) { s.chooseScale(t, p, hours.ID) }},
		{"a renamed value", func(t *testing.T) { s.rescale(t, s.owner, points, `"name":"Points"`, 200, "") }},
		{"a renamed cycle", func(t *testing.T) { s.replan(t, s.owner, p, second, `"name":"Later"`, 200, "") }},
		{"a started cycle", func(t *testing.T) { s.startCycle(t, s.owner, p, first.ID, 200, "") }},
		{"a closed cycle", func(t *testing.T) { s.closeCycle(t, s.owner, p, first, "", 200, "") }},
		{"a transfer", func(t *testing.T) {
			s.transfer(t, s.owner, p, first, into(second), 200, "")
			s.requireCommitted(t, s.owner, p, second, "Hidden", "Shown")
		}},
		{"an archived module", func(t *testing.T) { s.shelveModule(t, s.owner, p, m, true, 200, "") }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.change(t)
			owner.expectRefresh(t, s.team)
			guest.expectRefresh(t, s.team)
		})
	}
}

func testLiveRefreshes(t *testing.T, a identityAdmin, replica string) {
	s := a.newWorkplace(t, "live-wide", "WIDE")
	folder := s.folder(t, s.project, "Folder", "")
	top := s.newItem(t, s.list.ID, "Top", "")
	a.state.InsertSubItems(t, top.ID, 100, false)
	ada, _ := s.member(t, "live-wide-ada", s.roles(t)["Member"])
	size := s.field(t, "size", "Size", "text", "")
	w := watch(t, replica, s.owner, s.w.ID)
	for _, tt := range []struct {
		name   string
		change func(t *testing.T)
	}{
		{"a new list", func(t *testing.T) { s.team.list(t, s.project, "Second", folder.ID) }},
		{"a restriction", func(t *testing.T) { s.restrict(t, s.owner, folder, true, 200, "") }},
		{"a list in the Trash", func(t *testing.T) {
			lists := s.team.list(t, s.project, "Third", "")
			w.expectRefresh(t, s.team)
			s.discard(t, s.owner, "list", lists.ID)
		}},
		{"a catalog", func(t *testing.T) {
			s.choice(t, typeCatalog, s.owner, `{"name":"Incident","color":"#0091ff"}`, 201, "")
		}},
		{"a workflow", func(t *testing.T) { s.draw(t, s.flow, "Pending", "Ready to Test") }},
		{"the fields of a project", func(t *testing.T) { s.enable(t, "projects/"+s.project.ID, activation(size, true, false, "")) }},
		{"a label", func(t *testing.T) { s.label(t, s.owner, s.project.ID, `{"name":"Label","color":"#0091ff"}`, 201, "") }},
		{"a role", func(t *testing.T) { s.role(t, "Reader", all("work_item.view")...) }},
		{"more than 100 work items", func(t *testing.T) { s.shelve(t, s.owner, top, true, 200, "") }},
		{"the name of a member", func(t *testing.T) { apiHTTP(t, a.base, "PATCH", "users/"+ada, `{"name":"Ada"}`, a.token, 200, "") }},
		{"a deleted user", func(t *testing.T) { apiHTTP(t, a.base, "DELETE", "users/"+ada, "", a.token, 204, "") }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.change(t)
			w.expectRefresh(t, s.team)
		})
	}
}

func testNarrowLiveViewers(t *testing.T, a identityAdmin, replica string) {
	s := a.newWorkplace(t, "live-narrow", "SLIM")
	open, secret := s.folder(t, s.project, "Open", ""), s.folder(t, s.project, "Secret", "")
	inside, hidden := s.team.list(t, s.project, "Inside", open.ID), s.team.list(t, s.project, "Hidden", secret.ID)
	assignedOnly := s.role(t, "Assigned only", grant("view", "ASSIGNED_TO_ME", ""))
	ada, adaToken := s.member(t, "live-narrow-ada", assignedOnly)
	guest, guestToken := s.member(t, "live-narrow-guest")
	s.assign(t, open.ID, guest, s.role(t, "Folder guest", all("folder.view", "work_item.view")...))
	assignee, folderGuest := watch(t, replica, adaToken, s.w.ID), watch(t, replica, guestToken, s.w.ID)

	// Neither may know of the first.
	private := s.newItem(t, hidden.ID, "Private", "")
	mine := s.newItem(t, hidden.ID, "Mine", assignment("", ada))
	assignee.expectChanged(t, s.team, mine)
	shown := s.newItem(t, inside.ID, "Shown", "")
	folderGuest.expectChanged(t, s.team, shown)

	mine, _ = s.editItem(t, s.owner, mine, `"assignees":[]`, 200, "")
	assignee.expectRemoved(t, s.team, mine)
	mine, _ = s.editItem(t, s.owner, mine, `"title":"No longer theirs"`, 200, "")
	private, _ = s.editItem(t, s.owner, private, assignment("", ada), 200, "")
	assignee.expectChanged(t, s.team, private)
	assignee.expectNoneBefore(t, s, private)

	// A move out of the folder and back in.
	shown = s.moveOne(t, hidden.ID, shown)
	folderGuest.expectRemoved(t, s.team, shown)
	shown, _ = s.editItem(t, s.owner, shown, `"title":"Out of reach"`, 200, "")
	shown = s.moveOne(t, inside.ID, shown)
	folderGuest.expectChanged(t, s.team, shown)
	s.discard(t, s.owner, "work_item", shown.ID)
	folderGuest.expectRemoved(t, s.team, shown)
	s.discard(t, s.owner, "work_item", mine.ID)
	last := s.newItem(t, inside.ID, "Last", assignment("", ada))
	folderGuest.expectChanged(t, s.team, last)
	assignee.expectChanged(t, s.team, last)
}

// expectNoneBefore edits an item that the viewer may view, and requires that nothing about
// others was on its way.
func (w watcher) expectNoneBefore(t *testing.T, s workplace, visible workItem) {
	t.Helper()
	s.editItem(t, s.owner, s.readItem(t, s.owner, visible.ID), `"description":"Marker"`, 200, "")
	w.expectChanged(t, s.team, visible)
}

func testLostLiveAccess(t *testing.T, a identityAdmin, replica string) {
	s := a.newWorkplace(t, "live-lost", "LOST")
	marked := a.newWorkplace(t, "live-marked", "MARK")
	folder := s.folder(t, s.project, "Folder", "")
	inside := s.team.list(t, s.project, "Inside", folder.ID)
	viewer := s.role(t, "Viewer", all("folder.view", "work_item.view")...)
	narrow := s.role(t, "Narrow", grant("view", "ASSIGNED_TO_ME", ""))
	assigned := func(t *testing.T, name string) (id, token string) {
		t.Helper()
		id, token = s.member(t, name, viewer)
		// The other workspace shows afterwards that the connection still works.
		a.state.AddMember(t, marked.w.ID, id)
		marked.assign(t, marked.w.ID, id, marked.roles(t)["Member"])
		return id, token
	}

	t.Run("a removed membership", func(t *testing.T) {
		id, token := assigned(t, "live-lost-removed")
		w := watch(t, replica, token, s.w.ID, marked.w.ID)
		apiHTTP(t, a.base, "DELETE", s.path("members/"+id), "", s.owner, 204, "")
		w.expect(t, `{"type":"refused","workspaceId":"`+s.w.ID+`"}`)
		s.newItem(t, inside.ID, "Private", "")
		w.expectChanged(t, marked.team, marked.newItem(t, marked.list.ID, "Marker", ""))
		w.send(t, `{"type":"subscribe","workspaceId":"`+s.w.ID+`"}`)
		w.expect(t, `{"type":"refused","workspaceId":"`+s.w.ID+`"}`)
	})
	t.Run("leaving", func(t *testing.T) {
		_, token := assigned(t, "live-lost-leaving")
		w := watch(t, replica, token, s.w.ID, marked.w.ID)
		apiHTTP(t, a.base, "POST", s.path("leave"), "", token, 204, "")
		w.expect(t, `{"type":"refused","workspaceId":"`+s.w.ID+`"}`)
		s.newItem(t, inside.ID, "Private", "")
		w.expectChanged(t, marked.team, marked.newItem(t, marked.list.ID, "Marker", ""))
	})
	// The others stay members, so they get the refresh and then no more of the private list.
	for _, tt := range []struct {
		name string
		lose func(t *testing.T, id string)
	}{
		{"a narrower role", func(t *testing.T, id string) {
			s.replace(t, s.owner, s.w.ID, id, []workspaceRole{narrow}, []workspaceRole{viewer}, 200, "")
		}},
		{"a role of the project alone", func(t *testing.T, id string) { s.assign(t, s.project.ID, id, narrow) }},
		{"a narrower grant", func(t *testing.T, _ string) {
			viewer = s.edit(t, s.owner, viewer, `"grants":`+jsonOf([]roleGrant{grant("view", "ASSIGNED_TO_ME", "")}), 200, "")
		}},
		{"a restricted folder", func(t *testing.T, _ string) {
			folder, _ = s.node(t, s.owner, folder, 200, "")
			folder, _ = s.restrict(t, s.owner, folder, true, 200, "")
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// The former test can have changed the role.
			viewer = s.edit(t, s.owner, viewer, `"grants":`+jsonOf(all("folder.view", "work_item.view")), 200, "")
			id, token := assigned(t, "live-lost-"+strings.ReplaceAll(tt.name, " ", "-"))
			before := s.newItem(t, inside.ID, "Before", "")
			w := watch(t, replica, token, s.w.ID, marked.w.ID)
			before, _ = s.editItem(t, s.owner, before, `"title":"Seen"`, 200, "")
			w.expectChanged(t, s.team, before)
			tt.lose(t, id)
			w.expectRefresh(t, s.team)
			s.editItem(t, s.owner, before, `"title":"Private"`, 200, "")
			s.newItem(t, inside.ID, "Private too", "")
			w.expectChanged(t, marked.team, marked.newItem(t, marked.list.ID, "Marker", ""))
		})
	}
}

func testEndedLiveSessions(t *testing.T, a identityAdmin, replica string) {
	s := a.newWorkplace(t, "live-ended", "ENDS")
	member := s.roles(t)["Member"]
	sessionOf := func(t *testing.T, token string) string {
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
	for _, tt := range []struct {
		name string
		end  func(t *testing.T, id, token string)
	}{
		{"logout", func(t *testing.T, _, token string) { authHTTP(t, a.base, "POST", "logout", "", token, 204, "") }},
		{"revoked by an administrator", func(t *testing.T, id, token string) {
			apiHTTP(t, a.base, "DELETE", "users/"+id+"/sessions/"+sessionOf(t, token), "", a.token, 204, "")
		}},
		{"a changed password", func(t *testing.T, id, _ string) {
			apiHTTP(t, a.base, "PATCH", "users/"+id, `{"password":"another-long-secret"}`, a.token, 200, "")
		}},
		{"a disabled identity", func(t *testing.T, id, _ string) {
			apiHTTP(t, a.base, "PUT", "users/"+id+"/identities/staff", enabledBody(false), a.token, 200, "")
		}},
		{"a deleted account", func(t *testing.T, id, _ string) {
			apiHTTP(t, a.base, "DELETE", "users/"+id, "", a.token, 204, "")
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			name := "live-ended-" + strings.ReplaceAll(tt.name, " ", "-")
			id, token := s.member(t, name, member)
			w := watch(t, replica, token, s.w.ID)
			// No work item changes.
			tt.end(t, id, token)
			w.expectEnd(t, 4403)
			again := connect(t, replica)
			again.authenticate(t, token)
			again.expectEnd(t, 4401)
		})
	}

	t.Run("another identity", func(t *testing.T) {
		dual := a.dual(t, "live-dual")
		a.state.AddMember(t, s.w.ID, dual.ID)
		login := a.signIn(t, "live-dual")
		choose := func(identity, token string) string {
			b, _ := authHTTP(t, a.base, "POST", "identity", `{"identityType":"`+identity+`"}`, token, 200, "")
			return decoded[signedIn](t, b).AccessToken
		}
		staff := choose("staff", login.AccessToken)
		w := watch(t, replica, staff, s.w.ID)
		administrator := choose("administrator", staff)
		w.expectEnd(t, 4403)
		w = watch(t, replica, administrator)
		w.send(t, `{"type":"subscribe","workspaceId":"`+s.w.ID+`"}`)
		w.expect(t, `{"type":"refused","workspaceId":"`+s.w.ID+`"}`)
	})
	t.Run("another session of the user stays", func(t *testing.T) {
		_, token := s.member(t, "live-ended-twice", member)
		second := a.signIn(t, "live-ended-twice").AccessToken
		first, kept := watch(t, replica, token, s.w.ID), watch(t, replica, second, s.w.ID)
		authHTTP(t, a.base, "POST", "logout", "", token, 204, "")
		first.expectEnd(t, 4403)
		kept.expectChanged(t, s.team, s.newItem(t, s.list.ID, "Marker", ""))
	})
}

func testLiveViews(t *testing.T, a identityAdmin, replica string) {
	s := a.newWorkplace(t, "live-views", "TABS")
	ada, narrow := s.member(t, "live-views-narrow", s.role(t, "Assigned only", grant("view", "ASSIGNED_TO_ME", "")))
	owner, other := watch(t, replica, s.owner, s.w.ID), watch(t, replica, narrow, s.w.ID)
	views := `{"type":"views","workspaceId":"` + s.w.ID + `"}`

	s.newTab(t, s.owner, "Personal", `"listId":"`+s.list.ID+`"`)
	v := s.newTab(t, s.owner, "Shared", `"listId":"`+s.list.ID+`","visibility":"shared"`)
	owner.expect(t, views)
	v, _ = s.editTab(t, s.owner, v, `"name":"Renamed"`, 200, "")
	owner.expect(t, views)
	v, _ = s.editTab(t, s.owner, v, `"visibility":"personal"`, 200, "")
	owner.expect(t, views)
	s.dropTab(t, s.owner, v.ID, 204, "")
	// Nothing so far concerned the narrow viewer.
	mine := s.newItem(t, s.list.ID, "Mine", assignment("", ada))
	owner.expectChanged(t, s.team, mine)
	other.expectChanged(t, s.team, mine)
	// Everybody finds those of the workspace.
	w := s.newTab(t, s.owner, "Everywhere", `"visibility":"shared"`)
	owner.expect(t, views)
	other.expect(t, views)
	s.dropTab(t, s.owner, w.ID, 204, "")
	owner.expect(t, views)
	other.expect(t, views)
	owner.expectNoneBefore(t, s, s.liveMarker(t, owner))
}

// liveMarker creates a work item and has the viewer receive it.
func (s workplace) liveMarker(t *testing.T, w watcher) workItem {
	t.Helper()
	i := s.newItem(t, s.list.ID, "Marker", "")
	w.expectChanged(t, s.team, i)
	return i
}

func testLiveTokens(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "live-tokens", "TOKN")
	addr, _, _ := startServer(t, append([]string{"ACCESS_TOKEN_TTL=4s"}, generousLimits...)...)
	base := "http://" + addr

	t.Run("an expired one", func(t *testing.T) {
		login := signInAs(t, base, "live-tokens@people.test", managedPassword)
		w := watch(t, base, login.AccessToken, s.w.ID)
		w.expectEnd(t, 4401)
		late := connect(t, base)
		late.authenticate(t, login.AccessToken)
		late.expectEnd(t, 4401)
	})
	t.Run("a renewed one", func(t *testing.T) {
		login := signInAs(t, base, "live-tokens@people.test", managedPassword)
		w := watch(t, base, login.AccessToken, s.w.ID)
		time.Sleep(2500 * time.Millisecond)
		w.authenticate(t, refreshed(t, base, login.RefreshToken).AccessToken)
		w.expect(t, `{"type":"ready"}`)
		// Past the end of the first token. The subscription goes on.
		time.Sleep(2500 * time.Millisecond)
		s.liveMarker(t, w)
		w.expectEnd(t, 4401)
	})
	t.Run("one of another session", func(t *testing.T) {
		w := watch(t, a.base, s.owner, s.w.ID)
		w.authenticate(t, a.signIn(t, "live-tokens").AccessToken)
		w.expectEnd(t, 4401)
	})
	t.Run("one of another user", func(t *testing.T) {
		w := watch(t, a.base, s.owner, s.w.ID)
		w.authenticate(t, a.token)
		w.expectEnd(t, 4401)
	})
	t.Run("none", func(t *testing.T) {
		w := connect(t, a.base)
		w.send(t, `{"type":"subscribe","workspaceId":"`+s.w.ID+`"}`)
		w.expectEnd(t, 4401)
		w = connect(t, a.base)
		w.authenticate(t, "invalid")
		w.expectEnd(t, 4401)
		w = connect(t, a.base)
		started := time.Now()
		w.expectEnd(t, 4401)
		if waited := time.Since(started); waited < 4*time.Second || waited > 8*time.Second {
			t.Errorf("the silent connection ended after %s, want about 5s", waited)
		}
	})
}

func testLiveSubscriptions(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "live-subscriptions", "SUBS")
	foreign := a.newWorkplace(t, "live-foreign", "FORE")
	w := watch(t, a.base, s.owner, s.w.ID)
	for _, id := range []string{foreign.w.ID, "0199f3a5-0000-7000-8000-000000000000", "none"} {
		w.send(t, `{"type":"subscribe","workspaceId":"`+id+`"}`)
		w.expect(t, `{"type":"refused","workspaceId":"`+id+`"}`)
	}
	foreign.newItem(t, foreign.list.ID, "Foreign", "")
	s.liveMarker(t, w)

	ids := []string{}
	for _, slug := range []string{"live-second", "live-third", "live-fourth", "live-fifth", "live-sixth"} {
		ids = append(ids, a.newWorkspace(t, slug, "live-subscriptions").ID)
	}
	for _, id := range ids[:4] {
		w.send(t, `{"type":"subscribe","workspaceId":"`+id+`"}`)
		w.expect(t, `{"type":"subscribed","workspaceId":"`+id+`"}`)
	}
	w.send(t, `{"type":"subscribe","workspaceId":"`+ids[4]+`"}`)
	w.expect(t, `{"type":"refused","workspaceId":"`+ids[4]+`"}`)
	w.send(t, `{"type":"unsubscribe","workspaceId":"`+s.w.ID+`"}`)
	w.send(t, `{"type":"subscribe","workspaceId":"`+ids[4]+`"}`)
	w.expect(t, `{"type":"subscribed","workspaceId":"`+ids[4]+`"}`)
	s.newItem(t, s.list.ID, "Not followed", "")
	apiHTTP(t, a.base, "POST", "workspaces/"+ids[4]+"/projects", `{"name":"Marker","identifier":"MARK"}`, s.owner, 201, "")
	w.expect(t, `{"type":"refresh","workspaceId":"`+ids[4]+`"}`)

	t.Run("another spelling of the ID", func(t *testing.T) {
		for _, spelled := range []string{strings.ToUpper(s.w.ID), "urn:uuid:" + s.w.ID, strings.ReplaceAll(s.w.ID, "-", "")} {
			w := watch(t, a.base, s.owner, spelled)
			item := s.newItem(t, s.list.ID, "Spelled", "")
			w.expect(t, `{"type":"work_items","workspaceId":"`+spelled+`","changed":["`+item.ID+`"],"removed":[]}`)
			w.send(t, `{"type":"unsubscribe","workspaceId":"`+s.w.ID+`"}`)
			w.send(t, `{"type":"subscribe","workspaceId":"`+ids[0]+`"}`)
			w.expect(t, `{"type":"subscribed","workspaceId":"`+ids[0]+`"}`)
			// Whatever still came of the former workspace would be next.
			s.newItem(t, s.list.ID, "Not followed", "")
			s.liveMarker(t, watch(t, a.base, s.owner, s.w.ID))
			w.send(t, `{"type":"subscribe","workspaceId":"none"}`)
			w.expect(t, `{"type":"refused","workspaceId":"none"}`)
		}
	})
	t.Run("one that is there already", func(t *testing.T) {
		w := watch(t, a.base, s.owner, s.w.ID)
		// The server cannot ask for the rights now, and does not have to.
		release := a.state.HoldTable(t, "access_scopes")
		defer release()
		w.send(t, `{"type":"subscribe","workspaceId":"`+s.w.ID+`"}`)
		w.expect(t, `{"type":"subscribed","workspaceId":"`+s.w.ID+`"}`)
	})
}

func testLiveLimits(t *testing.T, a identityAdmin) {
	a.create(t, "live-limits")
	token := a.signIn(t, "live-limits").AccessToken
	for name, tt := range map[string]struct {
		message string
		code    int
	}{
		"no JSON":           {`authenticate`, 4400},
		"an unknown type":   {`{"type":"publish"}`, 4400},
		"more than 16 KiB":  {`{"type":"subscribe","workspaceId":"` + strings.Repeat("a", 16<<10) + `"}`, 1009},
		"a wrong JSON type": {`{"type":1}`, 4400},
	} {
		t.Run(name, func(t *testing.T) {
			w := watch(t, a.base, token)
			w.send(t, tt.message)
			w.expectEnd(t, tt.code)
		})
	}
	t.Run("messages of one connection", func(t *testing.T) {
		s := a.newWorkplace(t, "live-flood", "FLUD")
		subscribe, subscribed := `{"type":"subscribe","workspaceId":"`+s.w.ID+`"}`, `{"type":"subscribed","workspaceId":"`+s.w.ID+`"}`
		w := watch(t, a.base, s.owner, s.w.ID)
		for range 50 {
			w.send(t, subscribe)
			w.expect(t, subscribed)
		}
		for range 100 {
			// The server can have closed the connection already.
			_ = w.socket.WriteMessage(websocket.TextMessage, []byte(subscribe))
		}
		_ = w.socket.SetReadDeadline(time.Now().Add(liveLimit))
		for answers := 0; ; answers++ {
			_, _, err := w.socket.ReadMessage()
			if err != nil {
				if !websocket.IsCloseError(err, 4429) {
					t.Errorf("the connection ended with %v, want the close code 4429", err)
				}
				break
			}
			if answers == 100 {
				t.Fatal("the server answered every message")
			}
		}
	})
	t.Run("connections of one user", func(t *testing.T) {
		a.create(t, "live-crowd")
		crowded := a.signIn(t, "live-crowd").AccessToken
		var first watcher
		for range 20 {
			first = watch(t, a.base, crowded)
		}
		w := connect(t, a.base)
		w.authenticate(t, crowded)
		w.expectEnd(t, 4429)
		// Another user has a limit of their own, and an ended connection makes room.
		watch(t, a.base, token)
		first.socket.Close()
		support.Poll(t, liveLimit, "room for a connection", func() bool {
			w := connect(t, a.base)
			w.authenticate(t, crowded)
			_ = w.socket.SetReadDeadline(time.Now().Add(liveLimit))
			_, message, err := w.socket.ReadMessage()
			return err == nil && string(message) == `{"type":"ready"}`
		})
	})
	t.Run("a plain request", func(t *testing.T) {
		res, body := send(t, "GET", a.base+"/api/v1/live", "")
		expect(t, res, body, 426, "BAD_REQUEST")
	})
}

func testLiveOrigins(t *testing.T) {
	addr, _, _ := startServer(t, append([]string{"CORS_ORIGINS=" + trustedOrigin}, generousLimits...)...)
	base := "http://" + addr
	for name, headers := range map[string][]string{
		"its own": {"Origin", base}, "a trusted one": {"Origin", trustedOrigin, "Sec-Fetch-Site", "same-site"},
		"its own behind a proxy": {"Origin", "https://app.example.test", "Sec-Fetch-Site", "same-origin"}, "no browser": nil,
	} {
		if _, _, err := dialLive(t, base, headers...); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, headers := range map[string][]string{
		"another": {"Origin", hostileOrigin}, "a site": {"Origin", hostileOrigin, "Sec-Fetch-Site", "cross-site"}, "none that has a name": {"Origin", "null"},
	} {
		_, res, err := dialLive(t, base, headers...)
		if err == nil || res == nil {
			t.Fatalf("%s: connected, error %v", name, err)
		}
		body, _ := io.ReadAll(res.Body)
		expect(t, res, body, 403, "AUTH_FORBIDDEN")
	}
}

func testLiveRollback(t *testing.T, a identityAdmin, replica string) {
	s := a.newWorkplace(t, "live-rollback", "ROLL")
	item, marker := s.newItem(t, s.list.ID, "Item", ""), s.newItem(t, s.list.ID, "Marker", "")
	w := watch(t, replica, s.owner, s.w.ID)
	repair := a.state.FailRows(t, "INSERT", "work_item_activities")
	func() {
		defer repair()
		s.editItem(t, s.owner, item, `"title":"Never"`, 500, "INTERNAL_ERROR")
	}()
	s.editItem(t, s.owner, marker, `"title":"Stored"`, 200, "")
	w.expectChanged(t, s.team, marker)
}

// testUndescribedLiveChange makes a change of tables that the server does not know, as an operation
// would whose author did not think of open views.
func testUndescribedLiveChange(t *testing.T, a identityAdmin, replica string) {
	addr, _, _ := startTaggedServer(t, "resourcefixture", generousLimits...)
	fixture := a
	fixture.base = "http://" + addr
	a.state.CreateFixtureItems(t)
	s := fixture.newItemTeam(t, "live-undescribed")
	item := a.state.InsertFixtureItem(t, s.w.ID, s.w.ID, s.w.OwnerID)
	w := watch(t, replica, s.owner, s.w.ID)
	apiHTTP(t, s.base, "PATCH", s.itemPath(item), `{"title":"Changed"}`, s.owner, 200, "")
	w.expectRefresh(t, s)
}

// testLiveWorker has a worker purge what expired. Its server gets no request.
func testLiveWorker(t *testing.T, a identityAdmin, replica string) {
	s := a.newWorkplace(t, "live-worker", "WORK")
	item := s.newItem(t, s.list.ID, "Item", "")
	expired := s.discard(t, s.owner, "work_item", item.ID)
	w := watch(t, replica, s.owner, s.w.ID)
	a.state.BackdateDeletion(t, expired, 31*24*time.Hour)
	startServer(t, append([]string{"TRASH_CLEANUP_INTERVAL=1s"}, generousLimits...)...)
	w.expectRemoved(t, s.team, item)
}

// testLiveOutage cuts the connections on which the servers listen, and makes a change that
// nobody hears before they are back.
func testLiveOutage(t *testing.T, a identityAdmin, replica string, redis tc.Container) {
	s := a.newWorkplace(t, "live-outage", "LOSS")
	item := s.newItem(t, s.list.ID, "Item", "")
	w := watch(t, replica, s.owner, s.w.ID)
	if code, out, err := redis.Exec(t.Context(), []string{"redis-cli", "CLIENT", "KILL", "TYPE", "pubsub"}); err != nil || code != 0 {
		b, _ := io.ReadAll(out)
		t.Fatalf("cut the connections: %v %s", err, b)
	}
	item, _ = s.editItem(t, s.owner, item, `"title":"Missed"`, 200, "")
	w.expectRefresh(t, s.team)
	s.editItem(t, s.owner, item, `"title":"Heard"`, 200, "")
	w.expectChanged(t, s.team, item)
}

// testRefusedLiveChange makes a change while Redis publishes nothing.
func testRefusedLiveChange(t *testing.T, a identityAdmin, replica string, redis tc.Container) {
	s := a.newWorkplace(t, "live-refused", "KEEP")
	item := s.newItem(t, s.list.ID, "Item", "")
	w := watch(t, replica, s.owner, s.w.ID)
	command := func(t *testing.T, args ...string) string {
		t.Helper()
		code, out, err := redis.Exec(context.WithoutCancel(t.Context()), append([]string{"redis-cli"}, args...))
		if err != nil || code != 0 {
			t.Fatalf("redis-cli %v: exit code %d, %v", args, code, err)
		}
		b, _ := io.ReadAll(out)
		return string(b)
	}
	command(t, "ACL", "LOG", "RESET")
	command(t, "ACL", "SETUSER", "default", "-publish")
	allow := func() { command(t, "ACL", "SETUSER", "default", "+publish") }
	defer allow()
	item, _ = s.editItem(t, s.owner, item, `"title":"Kept"`, 200, "")
	support.Poll(t, liveLimit, "a refused message", func() bool { return strings.Contains(command(t, "ACL", "LOG"), "publish") })
	allow()
	w.expectChanged(t, s.team, item)
}

// testLateLiveReplica stops a replica for a while, so that it learns of a change when more
// has happened already.
func testLateLiveReplica(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "live-late", "LATE")
	open, secret := s.folder(t, s.project, "Open", ""), s.folder(t, s.project, "Secret", "")
	inside, hidden := s.team.list(t, s.project, "Inside", open.ID), s.team.list(t, s.project, "Hidden", secret.ID)
	guest, guestToken := s.member(t, "live-late-guest")
	s.assign(t, open.ID, guest, s.role(t, "Folder guest", all("folder.view", "work_item.view")...))
	addr, _, server, _ := startProcess(t, "", generousLimits...)
	pause := func(t *testing.T) (resume func()) {
		t.Helper()
		if err := server.Signal(syscall.SIGSTOP); err != nil {
			t.Fatal(err)
		}
		resume = func() { _ = server.Signal(syscall.SIGCONT) } // Doing so twice is harmless.
		t.Cleanup(resume)
		return resume
	}

	t.Run("a move after an edit", func(t *testing.T) {
		item := s.newItem(t, inside.ID, "Item", "")
		near, late := watch(t, a.base, s.owner, s.w.ID), watch(t, "http://"+addr, guestToken, s.w.ID)
		resume := pause(t)
		s.editItem(t, s.owner, item, `"title":"Edited"`, 200, "")
		near.expectChanged(t, s.team, item)
		// The announcement of a move can come later still, so this one has none.
		a.state.PlaceWorkItem(t, item.ID, hidden.ID, s.flow.status(t, "Pending"))
		resume()
		late.expectRemoved(t, s.team, item)
	})
	t.Run("a database that does not answer", func(t *testing.T) {
		item := s.newItem(t, hidden.ID, "Private", "")
		near, late := watch(t, a.base, s.owner, s.w.ID), watch(t, "http://"+addr, guestToken, s.w.ID)
		resume := pause(t)
		s.editItem(t, s.owner, item, `"title":"Edited"`, 200, "")
		near.expectChanged(t, s.team, item)
		release := a.state.HoldTable(t, "access_scopes")
		resume()
		a.state.AwaitBlocked(t, 1)
		// The replica gives up, and tries again a moment later.
		a.state.AwaitBlocked(t, 0)
		release()
		late.expectRefresh(t, s.team)
	})
}

// testSlowLiveWorkspace ends a session while the rights in a workspace cannot be read.
func testSlowLiveWorkspace(t *testing.T, a identityAdmin, replica string) {
	s := a.newWorkplace(t, "live-slow", "SLOW")
	member := s.roles(t)["Member"]
	ada, _ := s.member(t, "live-slow-ada", member)
	_, bob := s.member(t, "live-slow-bob", member)
	ended, waiting := watch(t, replica, bob, s.w.ID), watch(t, replica, s.owner, s.w.ID)
	release := a.state.HoldTable(t, "access_scopes")
	apiHTTP(t, a.base, "PATCH", "users/"+ada, `{"name":"Ada"}`, a.token, 200, "")
	a.state.AwaitBlocked(t, 1)
	started := time.Now()
	authHTTP(t, a.base, "POST", "logout", "", bob, 204, "")
	ended.expectEnd(t, 4403)
	// The read gives up after 5 seconds.
	if took := time.Since(started); took > 3*time.Second {
		t.Errorf("the session ended after %s, as if it had to wait for the workspace", took)
	}
	release()
	waiting.expectRefresh(t, s.team)
}

// testSlowLiveReader has a client read nothing until the server has given up on it.
func testSlowLiveReader(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "live-reader", "READ")
	// The system keeps little of what the client does not read, so the server notices soon.
	dialer := websocket.Dialer{NetDialContext: (&net.Dialer{Control: func(_, _ string, connection syscall.RawConn) error {
		var failed error
		err := connection.Control(func(fd uintptr) {
			failed = errors.Join(syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_RCVBUF, 4<<10),
				syscall.SetsockoptInt(int(fd), syscall.IPPROTO_TCP, syscall.TCP_MAXSEG, 1000))
		})
		return errors.Join(err, failed)
	}}).DialContext}
	socket, _, err := dialer.DialContext(t.Context(), "ws"+strings.TrimPrefix(a.base, "http")+"/api/v1/live", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	slow, fast := watcher{socket}, watch(t, a.base, s.owner, s.w.ID)
	slow.authenticate(t, s.owner)
	slow.expect(t, `{"type":"ready"}`)
	slow.send(t, `{"type":"subscribe","workspaceId":"`+s.w.ID+`"}`)
	slow.expect(t, `{"type":"subscribed","workspaceId":"`+s.w.ID+`"}`)

	// Each is answered with as much, which soon fills the connection.
	long := strings.Repeat("a", 16000)
	for range 55 {
		slow.send(t, `{"type":"subscribe","workspaceId":"`+long+`"}`)
	}
	// The other connection tells when the server has had these for both.
	for range 25 {
		s.liveMarker(t, fast)
	}
	_ = socket.SetReadDeadline(time.Now().Add(liveLimit))
	for err == nil {
		_, _, err = socket.ReadMessage()
	}
	if !websocket.IsCloseError(err, 4408) {
		t.Errorf("the connection ended with %v, want the close code 4408", err)
	}
}

func testLiveTraces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "live-traces", "LOGS")
	addr, _, stop := startServer(t, append([]string{"LOG_LEVEL=debug", "METRICS_ENABLED=true", "METRICS_ALLOWED_NETWORKS=127.0.0.0/8,::1/128"}, generousLimits...)...)
	base := "http://" + addr
	w, wrong := watch(t, base, s.owner, s.w.ID), connect(t, base)
	wrong.authenticate(t, s.owner+"x")
	wrong.expectEnd(t, 4401)
	s.liveMarker(t, w)

	_, metrics := send(t, "GET", base+"/metrics", "")
	if want := `server_requests_total{code="101",operation="live",outcome="success",transport="http"} 2`; !strings.Contains(string(metrics), want) {
		t.Errorf("the metrics lack %s", want)
	}
	ended := make(chan string, 1)
	started := time.Now()
	go func() { ended <- stop() }()
	w.expectEnd(t, 4503)
	logs := <-ended
	if took := time.Since(started); took > 8*time.Second {
		t.Errorf("the server took %s to stop with an open connection", took)
	}
	for name, text := range map[string]string{"log": logs, "metrics": string(metrics)} {
		if strings.Contains(text, s.owner) {
			t.Errorf("the %s holds the access token", name)
		}
	}
	if !strings.Contains(logs, "operation=live method=GET path=/api/v1/live status=101") || !strings.Contains(logs, "live connection ended") {
		t.Errorf("the log lacks the connection:\n%s", logs)
	}
}
