package live

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/Deln0r/ygo"
	"github.com/Deln0r/ygo/protocol"
	"github.com/gorilla/websocket"

	"grindstone/prototypes/collaboration/internal/document"
	"grindstone/prototypes/collaboration/internal/store"
)

// room is a document with connections on this server. Its copy of the document
// holds only what PostgreSQL has committed, so it can be dropped at any time.
type room struct {
	hub *Hub
	id  string
	// visitors is guarded by the hub's lock. empty closes when it drops to 0.
	visitors int
	empty    chan struct{}
	// check asks run to compare the room with PostgreSQL.
	check chan struct{}
	// compact asks run to compact the stored updates.
	compact chan struct{}

	mu sync.Mutex
	// doc is nil before the first load and after a refused update, which may
	// have left a part of itself behind.
	doc *document.Document
	// seq is the number up to which doc has all updates.
	seq      int64
	conns    map[*conn]bool
	presence *ygo.Awareness
}

func newRoom(h *Hub, documentID string) *room {
	return &room{
		hub: h, id: documentID, empty: make(chan struct{}),
		check: make(chan struct{}, 1), compact: make(chan struct{}, 1),
		conns: map[*conn]bool{}, presence: newPresence(),
	}
}

// wake asks for a comparison with PostgreSQL. Several requests may become one.
func (r *room) wake() { request(r.check) }

func request(work chan struct{}) {
	select {
	case work <- struct{}{}:
	default:
	}
}

// run does the work that no message of a client starts, until the room is
// empty.
func (r *room) run() {
	ticker := time.NewTicker(r.hub.options.Check)
	defer ticker.Stop()
	for {
		select {
		case <-r.empty:
			return
		case <-r.compact:
			r.compactUpdates()
		case <-r.check:
			r.compare()
		case <-ticker.C:
			r.compare()
			r.sweep()
		}
	}
}

func (r *room) compactUpdates() {
	ctx, cancel := r.hub.context()
	defer cancel()
	removed, err := r.hub.store.Compact(ctx, r.id)
	if err != nil {
		r.hub.log.Error("compact document", "document", r.id, "error", err)
		return
	}
	r.hub.log.Info("document compacted", "document", r.id, "updates", removed)
}

// compare fetches missed updates and applies changed rights.
func (r *room) compare() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.conns) == 0 {
		return
	}
	// First the rights, so that nobody who lost them gets the missed updates.
	changed := map[*conn]store.Access{}
	for c := range r.conns {
		if access, ok := r.authorize(c); ok && access != c.access {
			changed[c] = access
		}
	}
	if err := r.refresh(); err != nil {
		// The next check tries again.
		r.hub.log.Error("compare document", "document", r.id, "error", err)
		return
	}
	for c, access := range changed {
		r.grant(c, access)
	}
}

// refresh loads what doc lacks and passes on what the clients lack.
func (r *room) refresh() error {
	ctx, cancel := r.hub.context()
	defer cancel()
	from := r.seq
	if r.doc == nil {
		from = 0
	}
	stored, err := r.hub.store.Load(ctx, r.id, from)
	if err != nil {
		return err
	}
	if r.doc == nil {
		if r.doc, err = document.Open(); err != nil {
			return err
		}
	}
	for _, s := range stored {
		if err := r.doc.Load(s.Body); err != nil {
			r.doc = nil
			return fmt.Errorf("update %d: %w", s.Seq, err)
		}
		if s.Seq > r.seq {
			r.broadcast(protocol.EncodeSyncMessage(protocol.EncodeUpdate(s.Body)), nil)
			r.seq = s.Seq
		}
	}
	return nil
}

func (r *room) broadcast(message []byte, except *conn) {
	for c := range r.conns {
		if c != except {
			c.send(message)
		}
	}
}

// join adds a connection and starts the handshake.
func (r *room) join(c *conn, access store.Access) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.refresh(); err != nil {
		return err
	}
	r.conns[c] = true
	r.grant(c, access)
	if states := r.presence.ClientIDs(); len(states) > 0 {
		c.send(protocol.EncodeAwareness(r.presence.EncodeLive()))
	}
	return nil
}

func (r *room) part(c *conn) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.conns, c)
	if c.expiry != nil {
		c.expiry.Stop()
	}
	r.removePresence(c)
}

// authorize looks up what c may do now. It closes c and reports false when
// that is nothing.
func (r *room) authorize(c *conn) (store.Access, bool) {
	ctx, cancel := r.hub.context()
	defer cancel()
	access, err := r.hub.store.Authorize(ctx, r.id, c.access.Token)
	if err == nil && access.UserID != c.access.UserID {
		err = store.ErrSession
	}
	if err != nil {
		r.hub.log.Info("access ended", "document", r.id, "user", c.access.UserID, "error", err)
		c.refuse(err)
		return store.Access{}, false
	}
	return access, true
}

// grant applies access to c and announces it. A client that may write is
// asked for the edits the server lacks unless it already sent them.
func (r *room) grant(c *conn, access store.Access) {
	c.access = access
	if c.expiry != nil {
		c.expiry.Stop()
	}
	c.expiry = time.AfterFunc(time.Until(access.ExpiresAt), r.wake)
	if access.Role != store.Editor {
		c.outdated = true
		c.send(protocol.EncodeHocuspocusAuthenticated("readonly"))
		return
	}
	c.send(protocol.EncodeHocuspocusAuthenticated("read-write"))
	if c.outdated {
		c.send(protocol.EncodeSyncMessage(protocol.EncodeSyncStep1(r.doc.Vector())))
	}
}

// serve handles the messages of c until the connection ends, and returns why.
func (r *room) serve(c *conn) error {
	for {
		message, err := c.read()
		if err == nil {
			err = r.receive(c, message)
		}
		if err == nil {
			continue
		}
		switch {
		case errors.Is(err, protocol.ErrMalformed), errors.Is(err, document.ErrInvalid):
			c.close(websocket.CloseInvalidFramePayloadData, "malformed message")
		case errors.Is(err, document.ErrGap):
			c.close(closeResync, "missing updates")
		case errors.Is(err, store.ErrSession), errors.Is(err, store.ErrDenied):
			c.refuse(err)
		default:
			// A failure of ours, or a connection that is gone already.
			c.close(websocket.CloseInternalServerErr, "try again")
		}
		return err
	}
}

func (r *room) receive(c *conn, message protocol.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	select {
	case <-c.closed:
		// Access may have ended while this message waited for the lock.
		return errors.New("closed by the server")
	default:
	}
	if r.doc == nil {
		if err := r.refresh(); err != nil {
			return err
		}
	}
	switch message.Type {
	case protocol.MessageSync:
		if message.Sync.Type == protocol.SyncStep1 {
			missing, err := r.doc.Missing(message.Sync.Payload)
			if err != nil {
				return err
			}
			c.send(protocol.EncodeSyncMessage(protocol.EncodeSyncStep2(missing)))
			return nil
		}
		stored, err := r.save(c, message.Sync)
		if err != nil {
			return err
		}
		c.send(protocol.EncodeSyncStatus(stored))
		return nil
	case protocol.MessageAwareness:
		return r.updatePresence(c, message.Payload)
	case protocol.MessageAuth:
		return r.renew(c, message)
	default:
		return fmt.Errorf("%w: type %d", protocol.ErrMalformed, message.Type)
	}
}

// save stores the edit in message and passes it on. It reports false when c
// may not make it. PostgreSQL has committed the edit when it reports true.
func (r *room) save(c *conn, message protocol.SyncMessage) (bool, error) {
	if c.access.Role != store.Editor {
		return false, nil
	}
	if message.Type == protocol.SyncStep2 {
		c.outdated = false
	} else if c.outdated {
		return false, nil
	}
	change, err := r.doc.Apply(message.Payload)
	if err != nil {
		r.doc = nil
		return false, err
	}
	if change == nil {
		// The document has it, and holds only what is committed.
		return true, nil
	}
	ctx, cancel := r.hub.context()
	defer cancel()
	seq, backlog, err := r.hub.store.Append(ctx, r.id, c.access, change)
	if err != nil {
		r.doc = nil
		if errors.Is(err, store.ErrDenied) || errors.Is(err, store.ErrSession) {
			c.outdated = true
			r.wake()
			return false, nil
		}
		return false, err
	}
	if seq == r.seq+1 {
		r.seq = seq
	} else {
		// Another server saved edits in between.
		r.wake()
	}
	r.broadcast(protocol.EncodeSyncMessage(protocol.EncodeUpdate(change)), c)
	r.hub.bus.publish(signal{Kind: savedSignal, Server: r.hub.id, Document: r.id})
	if backlog >= r.hub.options.CompactAfter {
		request(r.compact)
	}
	return true, nil
}

// renew replaces the token of c, so a session can outlast its access tokens.
func (r *room) renew(c *conn, message protocol.Message) error {
	token, err := readToken(message)
	if err != nil {
		return err
	}
	ctx, cancel := r.hub.context()
	defer cancel()
	access, err := r.hub.store.Authorize(ctx, r.id, token)
	if err != nil {
		return err
	}
	if access.UserID != c.access.UserID {
		return store.ErrSession
	}
	r.grant(c, access)
	return nil
}
