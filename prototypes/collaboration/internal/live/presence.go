package live

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/Deln0r/ygo"
	"github.com/Deln0r/ygo/protocol"
)

const (
	// maxClients bounds the awareness IDs of one connection. An editor uses one.
	maxClients = 4
	// maxParticipants bounds the IDs of one document.
	maxParticipants = 1000
	// maxState bounds the JSON of one participant.
	maxState = 4 << 10
)

func newPresence() *ygo.Awareness {
	// 0 is no participant: Yjs draws IDs above it.
	presence := ygo.NewAwareness(0)
	presence.SetMaxClients(maxParticipants)
	return presence
}

// updatePresence applies and passes on what c says about its participant.
func (r *room) updatePresence(c *conn, update []byte) error {
	entries, err := readPresence(update)
	if err != nil {
		return err
	}
	var accepted []presenceEntry
	for _, entry := range entries {
		if !c.clients[entry.client] {
			if r.usedByAnother(c, entry.client) || len(c.clients) == maxClients {
				continue
			}
			c.clients[entry.client] = true
		}
		if entry.state != nil {
			// The name comes from the session, so nobody can pose as another.
			entry.state["user"] = map[string]any{
				"id": c.access.UserID, "name": c.access.UserName, "color": colorOf(c.access.UserID),
			}
		}
		accepted = append(accepted, entry)
	}
	if len(accepted) == 0 {
		return nil
	}
	return r.applyPresence(c, writePresence(accepted))
}

func (r *room) usedByAnother(c *conn, client uint64) bool {
	for other := range r.conns {
		if other != c && other.clients[client] {
			return true
		}
	}
	return false
}

func (r *room) applyPresence(c *conn, update []byte) error {
	if _, err := r.presence.Apply(update, nil); err != nil {
		return fmt.Errorf("%w: %v", protocol.ErrMalformed, err)
	}
	r.sharePresence(update, c)
	return nil
}

func (r *room) sharePresence(update []byte, except *conn) {
	r.broadcast(protocol.EncodeAwareness(update), except)
	r.hub.bus.publish(signal{Kind: presenceSignal, Server: r.hub.id, Document: r.id, Presence: update})
}

// removePresence takes the participants of a closed connection away.
func (r *room) removePresence(c *conn) {
	if len(c.clients) == 0 {
		return
	}
	var gone []uint64
	for client := range c.clients {
		r.presence.RemoveState(client)
		gone = append(gone, client)
	}
	r.sharePresence(r.presence.Encode(gone), nil)
}

// relay applies what another server says about its participants.
func (r *room) relay(update []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, err := r.presence.Apply(update, nil); err != nil {
		r.hub.log.Error("relay presence", "document", r.id, "error", err)
		return
	}
	r.broadcast(protocol.EncodeAwareness(update), nil)
}

// announce tells the other servers who is connected here.
func (r *room) announce() {
	r.mu.Lock()
	defer r.mu.Unlock()
	var here []uint64
	for c := range r.conns {
		for client := range c.clients {
			here = append(here, client)
		}
	}
	if len(here) > 0 {
		r.hub.bus.publish(signal{Kind: presenceSignal, Server: r.hub.id, Document: r.id, Presence: r.presence.Encode(here)})
	}
}

// sweep removes participants nobody renewed, such as those of a server that
// crashed. Clients renew theirs every 15 seconds.
func (r *room) sweep() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if gone := r.presence.SweepOutdated(ygo.DefaultAwarenessTimeout); len(gone) > 0 {
		r.broadcast(protocol.EncodeAwareness(r.presence.Encode(gone)), nil)
	}
	r.presence.PurgeTombstones(10 * ygo.DefaultAwarenessTimeout)
}

var colors = []string{"#b42318", "#b54708", "#027a48", "#175cd3", "#5925dc", "#c11574"}

func colorOf(userID string) string {
	sum := 0
	for _, b := range []byte(userID) {
		sum += int(b)
	}
	return colors[sum%len(colors)]
}

// presenceEntry is one participant in an awareness update. A nil state means
// that the participant left.
type presenceEntry struct {
	client, clock uint64
	state         map[string]any
}

func readPresence(update []byte) ([]presenceEntry, error) {
	malformed := func(what string) error { return fmt.Errorf("%w: awareness %s", protocol.ErrMalformed, what) }
	next := func() (uint64, bool) {
		value, size := binary.Uvarint(update)
		if size <= 0 {
			return 0, false
		}
		update = update[size:]
		return value, true
	}
	count, ok := next()
	if !ok || count > maxClients {
		return nil, malformed("count")
	}
	var entries []presenceEntry
	for range count {
		client, ok1 := next()
		clock, ok2 := next()
		size, ok3 := next()
		if !ok1 || !ok2 || !ok3 || size > maxState || size > uint64(len(update)) {
			return nil, malformed("entry")
		}
		entry := presenceEntry{client: client, clock: clock}
		if err := json.Unmarshal(update[:size], &entry.state); err != nil {
			return nil, malformed("state")
		}
		update = update[size:]
		entries = append(entries, entry)
	}
	return entries, nil
}

func writePresence(entries []presenceEntry) []byte {
	update := binary.AppendUvarint(nil, uint64(len(entries)))
	for _, entry := range entries {
		state, err := json.Marshal(entry.state)
		if err != nil {
			// It was decoded from JSON.
			panic(err)
		}
		update = binary.AppendUvarint(update, entry.client)
		update = binary.AppendUvarint(update, entry.clock)
		update = binary.AppendUvarint(update, uint64(len(state)))
		update = slices.Concat(update, state)
	}
	return update
}
