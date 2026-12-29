// Package live connects editors to documents over WebSockets.
package live

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"

	"grindstone/prototypes/collaboration/internal/store"
)

// Options are the settings of a Hub.
type Options struct {
	// Check is how often open documents compare themselves with PostgreSQL:
	// for edits whose signal was lost and for access that ended.
	Check time.Duration
	// CompactAfter is the number of stored updates that starts a compaction.
	CompactAfter int64
	// AllowOrigin decides which pages may connect.
	AllowOrigin func(*http.Request) bool
}

// Hub holds the documents that have connections on this server.
type Hub struct {
	store    *store.Store
	bus      *bus
	options  Options
	id       string
	upgrader websocket.Upgrader
	log      *slog.Logger

	// ctx ends when the server stops. It bounds what outlives a request.
	ctx context.Context
	wg  sync.WaitGroup

	mu    sync.Mutex
	rooms map[string]*room
}

// NewHub returns a hub that works until ctx ends. Call Wait afterwards.
func NewHub(ctx context.Context, documents *store.Store, client *redis.Client, options Options, log *slog.Logger) *Hub {
	h := &Hub{
		store:   documents,
		bus:     &bus{client: client, out: make(chan signal, 1024), log: log},
		options: options,
		id:      rand.Text(),
		upgrader: websocket.Upgrader{
			HandshakeTimeout: 10 * time.Second,
			CheckOrigin:      options.AllowOrigin,
		},
		log:   log,
		ctx:   ctx,
		rooms: map[string]*room{},
	}
	h.wg.Go(func() { h.bus.send(ctx) })
	h.wg.Go(func() { h.bus.receive(ctx, h.handle) })
	return h
}

// Wait returns when every connection has ended.
func (h *Hub) Wait() { h.wg.Wait() }

// Saved tells every server, this one first, that a document has new updates.
func (h *Hub) Saved(documentID string) {
	if r := h.room(documentID); r != nil {
		r.wake()
	}
	h.bus.publish(signal{Kind: savedSignal, Server: h.id, Document: documentID})
}

// AccessChanged makes every server check its connections again.
func (h *Hub) AccessChanged() {
	h.checkAll()
	h.bus.publish(signal{Kind: accessSignal, Server: h.id})
}

func (h *Hub) handle(s signal) {
	if s.Server == h.id {
		return
	}
	if s.Kind == accessSignal {
		h.checkAll()
		return
	}
	r := h.room(s.Document)
	if r == nil {
		return
	}
	switch s.Kind {
	case savedSignal:
		r.wake()
	case presenceSignal:
		r.relay(s.Presence)
	case askSignal:
		r.announce()
	}
}

func (h *Hub) checkAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, r := range h.rooms {
		r.wake()
	}
}

func (h *Hub) room(documentID string) *room {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.rooms[documentID]
}

// enter returns the room of a document and counts the caller in. Each call
// needs one of leave.
func (h *Hub) enter(documentID string) *room {
	h.mu.Lock()
	defer h.mu.Unlock()
	r := h.rooms[documentID]
	if r == nil {
		r = newRoom(h, documentID)
		h.rooms[documentID] = r
		h.wg.Go(r.run)
		h.bus.publish(signal{Kind: askSignal, Server: h.id, Document: documentID})
	}
	r.visitors++
	return r
}

func (h *Hub) leave(r *room) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if r.visitors--; r.visitors == 0 {
		delete(h.rooms, r.id)
		close(r.empty)
	}
}

// ServeHTTP connects an editor to the document named by the path value id.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	socket, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		// Upgrade has answered the request.
		h.log.Info("connection refused", "error", err)
		return
	}
	// The request ends with this method, so the hub's context takes over.
	h.wg.Add(1)
	defer h.wg.Done()
	documentID := r.PathValue("id")
	c := newConn(socket)
	h.wg.Go(func() { c.write(h.ctx) })
	defer c.close(websocket.CloseNormalClosure, "")

	access, err := c.authenticate(h.ctx, h.store, documentID)
	if err != nil {
		h.log.Info("connection not authorized", "document", documentID, "error", err)
		c.refuse(err)
		return
	}
	rm := h.enter(documentID)
	defer h.leave(rm)
	if err := rm.join(c, access); err != nil {
		h.log.Error("open document", "document", documentID, "error", err)
		c.close(websocket.CloseInternalServerErr, "document unavailable")
		return
	}
	defer rm.part(c)
	if err := rm.serve(c); err != nil {
		h.log.Info("connection ended", "document", documentID, "user", access.UserID, "reason", err)
	}
}

func (h *Hub) context() (context.Context, context.CancelFunc) {
	return context.WithTimeoutCause(h.ctx, 10*time.Second, fmt.Errorf("PostgreSQL took too long"))
}
