package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/go-kratos/kratos/v3/middleware"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
	"github.com/gorilla/websocket"
	"golang.org/x/time/rate"

	"grindstone/internal/biz"
	"grindstone/internal/telemetry"
)

const (
	livePath = "/api/v1/live"
	// liveOperation is the label of the request that opens a connection in logs, traces and
	// metrics. The connection itself has none.
	liveOperation = "live"

	// liveSignInTimeout is how long a new connection may wait to authenticate.
	liveSignInTimeout = 5 * time.Second
	liveMessageLimit  = 16 << 10
	// livePingInterval stays below the minute after which proxies close a silent connection.
	livePingInterval = 25 * time.Second
	// liveReadTimeout allows for one lost answer to a ping.
	liveReadTimeout  = 2*livePingInterval + 10*time.Second
	liveWriteTimeout = 5 * time.Second
	// liveCheckTimeout bounds what one message of the client asks of the database.
	liveCheckTimeout = 10 * time.Second
	// liveCloseTimeout is how long the client may take to answer the end of the connection.
	liveCloseTimeout = time.Second
	// A client sends one message for each workspace that it starts or stops to follow, and one
	// now and then to renew its token. It may send liveMessageBurst at once, and gets
	// room for another each liveMessageInterval.
	liveMessageBurst    = 60
	liveMessageInterval = time.Second
	// liveQueueLength is how many messages may wait for a client that reads slowly.
	liveQueueLength = 64
)

// Close codes of a live connection, which docs/api.md describes for clients.
const (
	closeInvalidMessage  = 4400
	closeUnauthenticated = 4401
	closeAccessEnded     = 4403
	closePageGone        = 4404
	closeSlowReader      = 4408
	closeClientTaken     = 4409
	closeTooMany         = 4429
	closeUnavailable     = 4503
)

// LiveFeed receives the changes that any replica or worker announces.
type LiveFeed interface {
	// Run calls receive for each change until ctx ends, and connected each time it begins
	// to listen.
	Run(ctx context.Context, connected func(), receive func(biz.LiveChange))
}

// Live holds the WebSocket connections of this replica. It is a Kratos server, so they start
// and end with the API. It knows how to authenticate, limit and end a connection. What a
// connection is told is up to the hub.
type Live struct {
	auth   *biz.AuthUsecase
	hub    *biz.LiveHub
	pages  PageLive
	feed   LiveFeed
	logger *slog.Logger

	// ctx ends with Stop.
	ctx    context.Context
	cancel context.CancelFunc

	mu      sync.Mutex
	stopped bool
	// connections counts those that did not end yet. Add to it only with mu held and
	// stopped unset.
	connections sync.WaitGroup
	loops       sync.WaitGroup
}

// NewLive returns a Live for app.Run.
func NewLive(auth *biz.AuthUsecase, hub *biz.LiveHub, pages PageLive, feed LiveFeed, logger *slog.Logger) *Live {
	ctx, cancel := context.WithCancel(context.Background())
	return &Live{auth: auth, hub: hub, pages: pages, feed: feed, logger: logger, ctx: ctx, cancel: cancel}
}

// Start delivers changes and blocks until Stop, as Kratos expects of a server.
func (l *Live) Start(context.Context) error {
	l.loops.Go(func() { l.hub.Run(l.ctx) })
	l.loops.Go(func() {
		l.feed.Run(l.ctx, func() {
			l.hub.Resync()
			l.pages.Rooms.Resync()
		}, func(c biz.LiveChange) {
			l.hub.Announce(c)
			l.pages.Rooms.Announce(c)
		})
	})
	l.loops.Go(func() { l.pages.Feed.Run(l.ctx, l.pages.Rooms.Resync, l.pages.Rooms.Hear) })
	<-l.ctx.Done()
	l.loops.Wait()
	return nil
}

// Stop refuses new connections, tells the open ones to connect again and waits for them.
func (l *Live) Stop(ctx context.Context) error {
	l.mu.Lock()
	l.stopped = true
	l.mu.Unlock()
	l.cancel()
	ended := make(chan struct{})
	go func() {
		l.connections.Wait()
		l.pages.Rooms.Wait()
		close(ended)
	}()
	select {
	case <-ended:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// begin counts a new connection and reports false once Stop was called.
func (l *Live) begin() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.stopped {
		l.connections.Add(1)
	}
	return !l.stopped
}

// handler serves the connections for changes anywhere in a workspace.
func (l *Live) handler(guard Guard, observer Observer) http.Handler {
	return l.accept(guard, observer, liveOperation, func(ctx context.Context, _ *http.Request, socket *websocket.Conn) *liveSocket {
		c := &liveConnection{live: l, liveSocket: newLiveSocket(socket, websocket.TextMessage, liveQueueLength, rate.NewLimiter(rate.Every(liveMessageInterval), liveMessageBurst))}
		c.run(ctx, func(kind int, data []byte) { c.receive(ctx, kind, data) })
		if c.viewer != nil {
			l.hub.Leave(c.viewer)
		}
		return c.liveSocket
	})
}

// accept opens a connection for a request that the guard admits, and has serve handle it until its
// end. The request carries no credentials: the first message does, which no log or proxy sees.
func (l *Live) accept(guard Guard, observer Observer, operation string, serve func(context.Context, *http.Request, *websocket.Conn) *liveSocket) http.Handler {
	upgrader := websocket.Upgrader{HandshakeTimeout: liveWriteTimeout, CheckOrigin: guard.allowsSocket,
		Error: func(w http.ResponseWriter, r *http.Request, status int, _ error) {
			switch status {
			case http.StatusForbidden:
				encodeError(w, r, biz.Forbidden)
			case http.StatusInternalServerError:
				encodeError(w, r, biz.Unavailable)
			default:
				w.Header().Set("Upgrade", "websocket")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUpgradeRequired)
				// Nothing is left to do when the client went away.
				_ = json.NewEncoder(w).Encode(problem{Status: http.StatusUpgradeRequired, Code: "BAD_REQUEST", Message: "Open a WebSocket here"})
			}
		}}
	admit := middleware.Chain(observer.operation, guard.clientAddress, guard.throttle)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		khttp.SetOperation(r.Context(), operation)
		_, err := admit(func(ctx context.Context, _ any) (any, error) {
			if !l.begin() {
				return nil, biz.Unavailable
			}
			socket, err := upgrader.Upgrade(w, r, http.Header{requestIDHeader: {telemetry.RequestID(ctx)}})
			if err != nil {
				l.connections.Done()
				return nil, nil // The upgrader answered.
			}
			// The connection outlives its request, and keeps its ID for the log.
			ctx = telemetry.WithRequestID(l.ctx, telemetry.RequestID(ctx))
			go func() {
				defer l.connections.Done()
				started := time.Now()
				c := serve(ctx, r, socket)
				l.logger.DebugContext(ctx, "live connection ended", "operation", operation, "code", c.code, "duration", time.Since(started))
			}()
			return nil, nil
		})(r.Context(), nil)
		if err != nil {
			encodeError(w, r, err)
		}
	})
}

// liveSocket is one WebSocket. One goroutine reads from it and another writes to it.
type liveSocket struct {
	socket *websocket.Conn
	// kind is that of the messages that the server sends.
	kind  int
	queue chan []byte
	// writeTimeout is how long one message can take.
	writeTimeout time.Duration

	// closing is closed once code and reason say why the connection ends.
	closing chan struct{}
	once    sync.Once
	code    int
	reason  string
	// unread is closed once nothing reads from the socket any more.
	unread chan struct{}

	// messages limits those of the client, because most of them ask the database.
	messages *rate.Limiter
	// expiry closes the connection when its token ends, and before that when none comes.
	expiry *time.Timer
}

func newLiveSocket(socket *websocket.Conn, kind, queued int, messages *rate.Limiter) *liveSocket {
	return &liveSocket{socket: socket, kind: kind, queue: make(chan []byte, queued), writeTimeout: liveWriteTimeout, messages: messages,
		closing: make(chan struct{}), unread: make(chan struct{})}
}

// run hands each message of the client to receive until the connection has ended.
func (c *liveSocket) run(ctx context.Context, receive func(kind int, data []byte)) {
	defer context.AfterFunc(ctx, func() { c.close(closeUnavailable, "restarting") })()
	var writer sync.WaitGroup
	writer.Go(c.write)
	c.read(receive)
	close(c.unread)
	c.close(websocket.CloseNormalClosure, "")
	writer.Wait()
}

// close ends the connection without waiting for it. Only the first call counts. Messages that
// still wait are not sent, because the client may have lost the right to them.
func (c *liveSocket) close(code int, reason string) {
	c.once.Do(func() {
		c.code, c.reason = code, reason
		close(c.closing)
	})
}

// liveConnection tells a client about changes in the workspaces that it follows.
type liveConnection struct {
	*liveSocket
	live *Live
	// viewer is nil until the client authenticated. Only the reader uses it.
	viewer *biz.LiveViewer
}

// EndAccess implements biz.LiveListener.
func (c *liveConnection) EndAccess() { c.close(closeAccessEnded, "access ended") }

// Notify implements biz.LiveListener.
func (c *liveConnection) Notify(e biz.LiveEvent) {
	message := liveMessage{Type: string(e.Kind), WorkspaceID: e.WorkspaceID}
	if e.Kind == biz.LiveWorkItems || e.Kind == biz.LivePages {
		message.Changed, message.Removed = listOf(e.Changed), listOf(e.Removed)
	}
	if e.Kind == biz.LiveComments || e.Kind == biz.LivePageComments || e.Kind == biz.LiveRuns || e.Kind == biz.LiveApprovals {
		message.Changed = listOf(e.Changed)
	}
	c.send(message)
}

// liveMessage is what either side sends. A new kind of message gets a type in handle, or in
// biz.LiveEventKind when the server begins.
type liveMessage struct {
	Type        string    `json:"type"`
	WorkspaceID string    `json:"workspaceId,omitempty"`
	Changed     *[]string `json:"changed,omitempty"`
	Removed     *[]string `json:"removed,omitempty"`
	// AccessToken is only in messages of the client. Never log one.
	AccessToken string `json:"accessToken,omitempty"`
}

// listOf returns ids for JSON, where none is an empty list.
func listOf(ids []string) *[]string {
	list := append([]string{}, ids...)
	return &list
}

// send queues a message.
func (c *liveConnection) send(message liveMessage) {
	encoded, err := json.Marshal(message)
	if err != nil {
		c.close(websocket.CloseInternalServerErr, "")
		return
	}
	c.push(encoded)
}

// push queues an encoded message, or ends the connection when the client does not keep up.
func (c *liveSocket) push(message []byte) {
	select {
	case c.queue <- message:
	default:
		c.close(closeSlowReader, "reading too slowly")
	}
}

// write sends what is queued, and pings, until the connection ends. It then says why, and
// closes the socket, which ends read as well.
func (c *liveSocket) write() {
	defer c.socket.Close()
	ping := time.NewTicker(livePingInterval)
	defer ping.Stop()
	for {
		// The end goes before messages that wait.
		select {
		case <-c.closing:
			c.sayGoodbye()
			return
		default:
		}
		var err error
		select {
		case <-c.closing:
			c.sayGoodbye()
			return
		case message := <-c.queue:
			_ = c.socket.SetWriteDeadline(time.Now().Add(c.writeTimeout)) // It always succeeds.
			err = c.socket.WriteMessage(c.kind, message)
		case <-ping.C:
			err = c.socket.WriteControl(websocket.PingMessage, nil, time.Now().Add(liveWriteTimeout))
		}
		if err != nil {
			c.close(websocket.CloseAbnormalClosure, "")
			return
		}
	}
}

// sayGoodbye sends the reason of the end and gives the client a moment to answer it.
func (c *liveSocket) sayGoodbye() {
	message := websocket.FormatCloseMessage(c.code, c.reason)
	if c.socket.WriteControl(websocket.CloseMessage, message, time.Now().Add(liveCloseTimeout)) != nil {
		return // The client is gone.
	}
	select {
	case <-c.unread:
	case <-time.After(liveCloseTimeout):
	}
}

// read hands the messages of the client to receive until the socket is closed.
func (c *liveSocket) read(receive func(kind int, data []byte)) {
	c.expiry = time.AfterFunc(liveSignInTimeout, func() { c.close(closeUnauthenticated, "not authenticated in time") })
	defer c.expiry.Stop()
	alive := func(string) error { return c.socket.SetReadDeadline(time.Now().Add(liveReadTimeout)) }
	c.socket.SetPongHandler(alive)
	c.socket.SetReadLimit(liveMessageLimit)
	for alive("") == nil {
		kind, data, err := c.socket.ReadMessage()
		if err != nil {
			return
		}
		select {
		case <-c.closing:
			continue // Only the answer to the end matters now.
		default:
		}
		if !c.messages.Allow() {
			c.close(closeTooMany, "too many messages")
			continue
		}
		receive(kind, data)
	}
}

func (c *liveConnection) receive(ctx context.Context, kind int, data []byte) {
	var message liveMessage
	if kind != websocket.TextMessage || json.Unmarshal(data, &message) != nil {
		c.close(closeInvalidMessage, "invalid message")
		return
	}
	c.handle(ctx, message)
}

func (c *liveConnection) handle(ctx context.Context, message liveMessage) {
	ctx, cancel := context.WithTimeout(ctx, liveCheckTimeout)
	defer cancel()
	switch {
	case message.Type == "authenticate":
		c.authenticate(ctx, message.AccessToken)
	case c.viewer == nil:
		c.close(closeUnauthenticated, "authenticate first")
	case message.Type == "subscribe":
		if err := c.live.hub.Subscribe(ctx, c.viewer, message.WorkspaceID); err != nil {
			c.live.logger.WarnContext(ctx, "live subscription not checked", "error", err)
			c.close(closeUnavailable, "try again later")
		}
	case message.Type == "unsubscribe":
		c.live.hub.Unsubscribe(c.viewer, message.WorkspaceID)
	default:
		c.close(closeInvalidMessage, "unknown type")
	}
}

// authenticate begins the session of the connection or, with a newer token of the same session
// and identity, prolongs it.
func (c *liveConnection) authenticate(ctx context.Context, token string) {
	caller, err := c.live.auth.Authenticate(ctx, token)
	if err == nil && c.viewer != nil && !c.viewer.Continues(caller) {
		err = biz.Unauthenticated
	}
	if err == nil && c.viewer == nil {
		c.viewer, err = c.live.hub.Join(ctx, caller, c)
	}
	switch {
	case errors.Is(err, biz.Unauthenticated):
		c.close(closeUnauthenticated, "invalid access token")
		return
	case errors.Is(err, biz.RateLimited):
		c.close(closeTooMany, "too many connections")
		return
	case err != nil:
		c.close(closeUnavailable, "try again later")
		return
	}
	c.expiry.Reset(time.Until(caller.TokenExpiresAt))
	c.send(liveMessage{Type: "ready"})
}
