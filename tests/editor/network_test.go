package editor_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/gorilla/websocket"

	"grindstone/tests/support"
)

// network passes the messages between one tab and the API on, and fails as a test asks it to.
type network struct {
	base string // for the tab

	mu     sync.Mutex
	isDown bool
	// tab and api are the ends of the current connection, nil without one.
	tab, api *websocket.Conn
	// up carries messages to the API and down those to the tab.
	up, down direction
	lastEdit []byte
}

// direction is one way through the network.
type direction struct {
	isHeld bool
	held   [][]byte
}

// newNetwork starts a network in front of the API, which ends with t.
func newNetwork(t *testing.T, a api) *network {
	t.Helper()
	n := &network{}
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.mu.Lock()
		isDown := n.isDown
		n.mu.Unlock()
		if isDown {
			http.Error(w, "the network is down", http.StatusBadGateway)
			return
		}
		api, res, err := websocket.DefaultDialer.DialContext(r.Context(), "ws://"+a.addr+r.URL.Path, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer api.Close()
		res.Body.Close()
		tab, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer tab.Close()
		n.mu.Lock()
		n.tab, n.api = tab, api
		n.mu.Unlock()
		go func() {
			defer tab.Close()
			n.pass(api, tab, &n.down)
		}()
		n.pass(tab, api, &n.up)
	}))
	n.base = server.URL
	t.Cleanup(func() {
		n.cut()
		server.Close()
	})
	return n
}

// pass forwards messages until one of the ends closes.
func (n *network) pass(from, to *websocket.Conn, d *direction) {
	for {
		_, message, err := from.ReadMessage()
		if err != nil {
			return
		}
		if !n.forward(message, to, d) {
			return
		}
	}
}

func (n *network) forward(message []byte, to *websocket.Conn, d *direction) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	if d == &n.up && isEdit(message) {
		n.lastEdit = message
	}
	if d.isHeld {
		d.held = append(d.held, message)
		return true
	}
	return to.WriteMessage(websocket.BinaryMessage, message) == nil
}

// isEdit reports whether the message is a sync message with an answer or an update.
func isEdit(message []byte) bool {
	return len(message) > 1 && message[0] == 0 && (message[1] == 1 || message[1] == 2)
}

// cut ends the connection without a word and allows no other. What is held is lost.
func (n *network) cut() {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.isDown = true
	n.up, n.down = direction{}, direction{}
	if n.tab != nil {
		n.tab.Close()
		n.api.Close()
	}
}

// restore lets the tab connect again.
func (n *network) restore() {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.isDown = false
}

// holdEdits keeps back what the tab sends, and holdAnswers what the API sends.
func (n *network) holdEdits()   { n.hold(&n.up) }
func (n *network) holdAnswers() { n.hold(&n.down) }

func (n *network) hold(d *direction) {
	n.mu.Lock()
	defer n.mu.Unlock()
	d.isHeld = true
}

// awaitStatus waits until the API said of an edit whether it is stored, while its answers are held.
func (n *network) awaitStatus(t *testing.T) {
	t.Helper()
	const status = 8
	support.Poll(t, patience, "the status of an edit", func() bool {
		n.mu.Lock()
		defer n.mu.Unlock()
		return slices.ContainsFunc(n.down.held, func(message []byte) bool { return message[0] == status })
	})
}

// release delivers what was held, in its order.
func (n *network) release(t *testing.T) {
	t.Helper()
	n.mu.Lock()
	defer n.mu.Unlock()
	for _, way := range []struct {
		d  *direction
		to *websocket.Conn
	}{{&n.up, n.api}, {&n.down, n.tab}} {
		for _, message := range way.d.held {
			if err := way.to.WriteMessage(websocket.BinaryMessage, message); err != nil {
				t.Fatalf("release a message: %v", err)
			}
		}
		*way.d = direction{}
	}
}

// repeatEdit sends the last edit of the tab once more.
func (n *network) repeatEdit(t *testing.T) {
	t.Helper()
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.lastEdit == nil {
		t.Fatal("the tab sent no edit")
	}
	if err := n.api.WriteMessage(websocket.BinaryMessage, n.lastEdit); err != nil {
		t.Fatalf("repeat an edit: %v", err)
	}
}
