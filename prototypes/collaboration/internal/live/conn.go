package live

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/Deln0r/ygo/protocol"
	"github.com/gorilla/websocket"

	"grindstone/prototypes/collaboration/internal/store"
)

// Close codes besides the standard ones. A client does not reconnect after
// the first two.
const (
	closeSession = 4401 // The session ended, expired or belongs to another user now.
	closeAccess  = 4403 // The user may not read the document any more.
	closeResync  = 4409 // The client has to start over with the sync handshake.
)

const (
	// maxMessage bounds one message, and with it the largest paste.
	maxMessage = 4 << 20
	// maxQueue bounds the messages that wait for a slow client.
	maxQueue    = 256
	writeWait   = 10 * time.Second
	tokenWait   = 10 * time.Second
	pingEvery   = 25 * time.Second
	silenceWait = 60 * time.Second
)

// conn is one WebSocket connection. Its room's lock guards the fields below
// the blank line.
type conn struct {
	socket *websocket.Conn
	out    chan []byte
	once   sync.Once
	closed chan struct{}
	code   int
	reason string

	access store.Access
	expiry *time.Timer
	// outdated is set while the server lacks an edit of this client, before
	// the first handshake and after a refusal. Later edits may build on it, so
	// only a full answer to a sync step 1 is accepted then.
	outdated bool
	// clients holds the awareness IDs this connection uses.
	clients map[uint64]bool
}

func newConn(socket *websocket.Conn) *conn {
	return &conn{
		socket: socket, out: make(chan []byte, maxQueue), closed: make(chan struct{}),
		outdated: true, clients: map[uint64]bool{},
	}
}

// send queues a message. A client that does not keep up loses the connection
// and gets what it missed when it returns.
func (c *conn) send(message []byte) {
	select {
	case <-c.closed:
		return
	default:
	}
	select {
	case c.out <- message:
	default:
		c.close(websocket.CloseTryAgainLater, "too slow")
	}
}

// close ends the connection. Only the first call counts.
func (c *conn) close(code int, reason string) {
	c.once.Do(func() {
		c.code, c.reason = code, reason
		close(c.closed)
	})
}

// refuse closes the connection with the code for a missing right to it.
func (c *conn) refuse(err error) {
	switch {
	case errors.Is(err, store.ErrSession):
		c.close(closeSession, "session has ended")
	case errors.Is(err, store.ErrDenied):
		c.close(closeAccess, "access denied")
	case errors.Is(err, protocol.ErrMalformed):
		c.close(websocket.CloseInvalidFramePayloadData, "malformed message")
	default:
		c.close(websocket.CloseInternalServerErr, "access unknown")
	}
}

// write sends the queued messages until the connection or ctx ends.
func (c *conn) write(ctx context.Context) {
	defer c.socket.Close()
	ping := time.NewTicker(pingEvery)
	defer ping.Stop()
	for {
		var err error
		select {
		case message := <-c.out:
			_ = c.socket.SetWriteDeadline(time.Now().Add(writeWait))
			err = c.socket.WriteMessage(websocket.BinaryMessage, message)
		case <-ping.C:
			err = c.socket.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeWait))
		case <-ctx.Done():
			c.close(websocket.CloseGoingAway, "server stops")
		case <-c.closed:
			message := websocket.FormatCloseMessage(c.code, c.reason)
			_ = c.socket.WriteControl(websocket.CloseMessage, message, time.Now().Add(writeWait))
			return
		}
		if err != nil {
			c.close(websocket.CloseAbnormalClosure, "")
			return
		}
	}
}

// read returns the next message.
func (c *conn) read() (protocol.Message, error) {
	kind, body, err := c.socket.ReadMessage()
	if err != nil {
		return protocol.Message{}, fmt.Errorf("read message: %w", err)
	}
	if kind != websocket.BinaryMessage {
		return protocol.Message{}, fmt.Errorf("%w: text frame", protocol.ErrMalformed)
	}
	message, rest, err := protocol.Read(body)
	if err != nil {
		return protocol.Message{}, err
	}
	if len(rest) > 0 {
		return protocol.Message{}, fmt.Errorf("%w: bytes after the message", protocol.ErrMalformed)
	}
	return message, nil
}

// authenticate waits for the first message, which has to carry a token. The
// token is not in the URL because URLs end up in logs.
func (c *conn) authenticate(ctx context.Context, documents *store.Store, documentID string) (store.Access, error) {
	c.socket.SetReadLimit(maxMessage)
	_ = c.socket.SetReadDeadline(time.Now().Add(tokenWait))
	message, err := c.read()
	if err != nil {
		return store.Access{}, err
	}
	token, err := readToken(message)
	if err != nil {
		return store.Access{}, err
	}
	alive := func(string) error { return c.socket.SetReadDeadline(time.Now().Add(silenceWait)) }
	c.socket.SetPongHandler(alive)
	if err := alive(""); err != nil {
		return store.Access{}, fmt.Errorf("set deadline: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, tokenWait)
	defer cancel()
	return documents.Authorize(ctx, documentID, token)
}

func readToken(message protocol.Message) (string, error) {
	if message.Type != protocol.MessageAuth {
		return "", fmt.Errorf("%w: type %d where a token belongs", protocol.ErrMalformed, message.Type)
	}
	auth, err := protocol.ReadHocuspocusAuth(message.Payload)
	if err != nil {
		return "", err
	}
	if auth.Type != protocol.HocuspocusToken || auth.Request {
		return "", fmt.Errorf("%w: no token", protocol.ErrMalformed)
	}
	return auth.Value, nil
}
