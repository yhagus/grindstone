package server

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"golang.org/x/time/rate"

	"grindstone/internal/biz"
	"grindstone/internal/document"
)

const (
	pageLivePath = "/api/v1/workspaces/{workspace_id}/pages/{page_id}/live"
	// pageLiveOperation is to an open page what liveOperation is to a workspace.
	pageLiveOperation = "page_live"

	// pageQueueLength is how many messages may wait for a client that reads slowly. Each edit and
	// each move of a cursor is one.
	pageQueueLength = 256
	// pageWriteTimeout lets a slow connection take a large page.
	pageWriteTimeout = 30 * time.Second
	// pageMessageOverhead is what a message can take besides the largest document.
	pageMessageOverhead = 64 << 10
)

// PresenceFeed receives what the replicas tell each other about participants.
type PresenceFeed interface {
	// Run is that of LiveFeed.
	Run(ctx context.Context, connected func(), receive func(biz.PagePresence))
}

// PageLive is what Live needs for open pages.
type PageLive struct {
	Rooms *biz.PageRooms
	Feed  PresenceFeed
	// Limit is how many messages one connection may send, and MaxBytes how large a page can be.
	Limit    rate.Limit
	Burst    int
	MaxBytes int
}

// pageHandler serves the connections for editing one page.
func (l *Live) pageHandler(guard Guard, observer Observer) http.Handler {
	return l.accept(guard, observer, pageLiveOperation, func(ctx context.Context, r *http.Request, socket *websocket.Conn) *liveSocket {
		place := mux.Vars(r)
		c := &pageConnection{live: l, workspaceID: place["workspace_id"], pageID: place["page_id"],
			liveSocket: newLiveSocket(socket, websocket.BinaryMessage, pageQueueLength, rate.NewLimiter(l.pages.Limit, l.pages.Burst))}
		c.writeTimeout = pageWriteTimeout
		c.run(ctx, func(kind int, data []byte) { c.receive(ctx, kind, data) })
		if c.seat != nil {
			l.pages.Rooms.Leave(c.seat)
		}
		return c.liveSocket
	})
}

// pageConnection keeps the copy of one client in step with a page. It implements biz.PageListener.
type pageConnection struct {
	*liveSocket
	live                *Live
	workspaceID, pageID string
	// seat is nil until the client authenticated. Only the reader uses it.
	seat *biz.PageSeat
}

func (c *pageConnection) receive(ctx context.Context, kind int, data []byte) {
	ctx, cancel := context.WithTimeout(ctx, liveCheckTimeout)
	defer cancel()
	message, err := document.Read(data)
	if err != nil || kind != websocket.BinaryMessage {
		c.close(closeInvalidMessage, "invalid message")
		return
	}
	rooms := c.live.pages.Rooms
	switch {
	case message.Kind == document.TokenMessage:
		c.authenticate(ctx, message.Token)
	case c.seat == nil:
		c.close(closeUnauthenticated, "authenticate first")
	case message.Kind == document.VectorMessage:
		rooms.Sync(ctx, c.seat, message.Body)
	case message.Kind == document.PresenceMessage:
		rooms.Present(ctx, c.seat, message.Participants)
	default:
		rooms.Edit(ctx, c.seat, message.Body, message.Kind == document.AnswerMessage)
	}
}

// authenticate opens the page or, with a newer token of the same session and identity, keeps it
// open.
func (c *pageConnection) authenticate(ctx context.Context, token string) {
	caller, err := c.live.auth.Authenticate(ctx, token)
	switch {
	case err != nil:
	case c.seat == nil:
		// Only somebody who signed in may send much.
		c.socket.SetReadLimit(int64(c.live.pages.MaxBytes + pageMessageOverhead))
		c.seat, err = c.live.pages.Rooms.Join(ctx, caller, c.workspaceID, c.pageID, c)
	case c.seat.Continues(caller):
		c.live.pages.Rooms.Renew(c.seat)
	default:
		err = biz.Unauthenticated
	}
	switch {
	case errors.Is(err, biz.Unauthenticated):
		c.close(closeUnauthenticated, "invalid access token")
	case errors.Is(err, biz.NotFound):
		c.Ended(biz.PageGone)
	case errors.Is(err, biz.RateLimited):
		c.close(closeTooMany, "too many open pages")
	case err != nil:
		c.live.logger.WarnContext(ctx, "page not opened", "error", err)
		c.close(closeUnavailable, "try again later")
	default:
		c.expiry.Reset(time.Until(caller.TokenExpiresAt))
	}
}

func (c *pageConnection) Granted(editable bool)   { c.push(document.EncodeAccess(editable)) }
func (c *pageConnection) Requested(vector []byte) { c.push(document.EncodeRequest(vector)) }
func (c *pageConnection) Answered(update []byte)  { c.push(document.EncodeAnswer(update)) }
func (c *pageConnection) Updated(update []byte)   { c.push(document.EncodeUpdate(update)) }
func (c *pageConnection) Stored()                 { c.push(document.EncodeStored()) }

func (c *pageConnection) Refused(why biz.PageRefusal) { c.push(document.EncodeRefused(why)) }

func (c *pageConnection) Participants(participants []biz.PageParticipant) {
	c.push(document.EncodeParticipants(participants))
}

func (c *pageConnection) Ended(why biz.PageEnd) {
	switch why {
	case biz.PageSessionEnded:
		c.close(closeAccessEnded, "access ended")
	case biz.PageGone:
		c.close(closePageGone, "page not available")
	case biz.PageMalformed:
		c.close(closeInvalidMessage, "invalid message")
	case biz.PageClientTaken:
		c.close(closeClientTaken, "client ID taken")
	case biz.PageUnavailable:
		c.close(closeUnavailable, "try again later")
	}
}
