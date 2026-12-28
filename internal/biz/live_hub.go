package biz

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	// maxLiveWorkspaces is how many workspaces one connection can follow.
	maxLiveWorkspaces = 5
	// maxLiveConnections is how many connections one user can have to one replica.
	maxLiveConnections = 20
	// liveSweepInterval is how often every session is checked although nothing announced
	// a change, in case an announcement was lost with the process that made it.
	liveSweepInterval = time.Minute
	liveRetryDelay    = time.Second
	liveReadTimeout   = 5 * time.Second
	// liveReaders is how many workspaces are read at the same time.
	liveReaders = 4
)

// LiveSession is the session that a live connection belongs to, in the identity that it had
// when the connection began.
type LiveSession struct {
	ID, UserID string
	// Generation is Session.IdentityGeneration.
	Generation int
}

// LiveRepo reads what decides about live connections.
type LiveRepo interface {
	// LiveSessions returns those of sessions that have not ended and can still act under
	// the same identity.
	LiveSessions(ctx context.Context, sessions []LiveSession) ([]LiveSession, error)
	// LiveAccess returns the state of AccessState for the whole workspace, and those
	// of sessions that LiveSessions would return and that belong to a member who acts as Staff.
	// All of it comes from one moment. It returns NotFound when there is no such workspace.
	LiveAccess(ctx context.Context, workspaceID string, sessions []LiveSession) (AccessState, []LiveSession, error)
}

// LiveListener is the connection of a viewer. The hub calls it while it holds a lock, so no
// method may block or call the hub.
type LiveListener interface {
	Notify(LiveEvent)
	// EndAccess closes the connection, because its session ended or changed its identity.
	EndAccess()
}

// LiveViewer is a connection that joined a LiveHub.
type LiveViewer struct {
	session  LiveSession
	listener LiveListener
	// workspaces are those that it follows. LiveHub.mu guards it.
	workspaces map[string]bool
}

// LiveHub tells the connections of one API replica about changes, wherever they were made.
// It asks the database for the rights of each viewer every time, and keeps none.
type LiveHub struct {
	repo   LiveRepo
	logger *slog.Logger

	mu      sync.Mutex
	viewers map[*LiveViewer]bool
	pending LiveChange
	// wake holds a signal while pending may have something to do.
	wake chan struct{}
}

// NewLiveHub returns a hub without connections. Call Run to deliver changes.
func NewLiveHub(repo LiveRepo, logger *slog.Logger) *LiveHub {
	return &LiveHub{repo: repo, logger: logger, viewers: map[*LiveViewer]bool{}, wake: make(chan struct{}, 1)}
}

// Join adds the connection of a caller, whom AuthUsecase.Authenticate returned. It returns
// RateLimited when the user has too many, and Unauthenticated when the session ended
// meanwhile. Call Leave at the end unless Join fails.
func (h *LiveHub) Join(ctx context.Context, caller Identity, listener LiveListener) (*LiveViewer, error) {
	v := &LiveViewer{session: LiveSession{ID: caller.SessionID, UserID: caller.Profile.ID, Generation: caller.Generation}, listener: listener, workspaces: map[string]bool{}}
	h.mu.Lock()
	held := 0
	for other := range h.viewers {
		if other.session.UserID == v.session.UserID {
			held++
		}
	}
	if held < maxLiveConnections {
		h.viewers[v] = true
	}
	h.mu.Unlock()
	if held >= maxLiveConnections {
		return nil, RateLimited
	}
	// The session can have ended after Authenticate and before the hub knew of the viewer.
	live, err := h.repo.LiveSessions(ctx, []LiveSession{v.session})
	if err == nil && len(live) == 1 {
		return v, nil
	}
	h.Leave(v)
	if err != nil {
		return nil, Unavailable
	}
	return nil, Unauthenticated
}

// Leave removes the connection. Leaving twice is harmless.
func (h *LiveHub) Leave(v *LiveViewer) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.viewers, v)
}

// Continues reports whether the caller is the one who joined as v: the same user in the same
// session under the same identity.
func (v *LiveViewer) Continues(caller Identity) bool {
	return v.session == LiveSession{ID: caller.SessionID, UserID: caller.Profile.ID, Generation: caller.Generation}
}

// Subscribe lets v follow the workspace and answers with LiveSubscribed or LiveRefused. It
// returns an error only when nobody can tell whether v may.
func (h *LiveHub) Subscribe(ctx context.Context, v *LiveViewer, workspaceID string) error {
	refused := LiveEvent{Kind: LiveRefused, WorkspaceID: workspaceID}
	if uuid.Validate(workspaceID) != nil {
		v.listener.Notify(refused)
		return nil
	}
	workspaceID = strings.ToLower(workspaceID)
	refused.WorkspaceID = workspaceID
	h.mu.Lock()
	following := v.workspaces[workspaceID]
	full := !following && len(v.workspaces) >= maxLiveWorkspaces
	if !full {
		// Before the check, so that a change after it finds the subscription.
		v.workspaces[workspaceID] = true
	}
	h.mu.Unlock()
	if full {
		v.listener.Notify(refused)
		return nil
	}
	_, members, err := h.repo.LiveAccess(ctx, workspaceID, []LiveSession{v.session})
	if err != nil && !errors.Is(err, NotFound) {
		h.Unsubscribe(v, workspaceID)
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if !v.workspaces[workspaceID] {
		return nil // A change ended it meanwhile and told so.
	}
	if len(members) == 0 {
		delete(v.workspaces, workspaceID)
		v.listener.Notify(refused)
		return nil
	}
	v.listener.Notify(LiveEvent{Kind: LiveSubscribed, WorkspaceID: workspaceID})
	return nil
}

// Unsubscribe ends what Subscribe began.
func (h *LiveHub) Unsubscribe(v *LiveViewer, workspaceID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(v.workspaces, strings.ToLower(workspaceID))
}

// Announce hands over a change that was committed anywhere. It does not wait for the
// delivery, and several changes can be delivered as one.
func (h *LiveHub) Announce(c LiveChange) {
	h.mu.Lock()
	h.pending = h.pending.Merge(c)
	h.mu.Unlock()
	h.signal()
}

// Resync checks every connection and has every viewer read again. Call it once changes
// arrive again after some can have been missed.
func (h *LiveHub) Resync() { h.Announce(LiveChange{Everything: true, Sessions: true}) }

func (h *LiveHub) signal() {
	select {
	case h.wake <- struct{}{}:
	default: // The next round takes everything that waits.
	}
}

// Run delivers changes until ctx ends.
func (h *LiveHub) Run(ctx context.Context) {
	sweep := time.NewTicker(liveSweepInterval)
	defer sweep.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-sweep.C:
			h.Announce(LiveChange{Sessions: true})
		case <-h.wake:
			h.deliver(ctx)
		}
	}
}

// deliver tells the viewers about everything that waits. What it cannot decide, because the
// database does not answer, it sends to nobody and tries again as a refresh.
func (h *LiveHub) deliver(ctx context.Context) {
	h.mu.Lock()
	change := h.pending
	h.pending = LiveChange{}
	followed := map[string]WorkspaceChange{}
	for v := range h.viewers {
		for id := range v.workspaces {
			if c, changed := change.Workspaces[id]; change.Everything {
				followed[id] = WorkspaceChange{Wide: true}
			} else if changed {
				followed[id] = c
			}
		}
	}
	h.mu.Unlock()

	var failed LiveChange
	if change.Sessions || change.Everything {
		if err := h.checkSessions(ctx); err != nil {
			h.logger.WarnContext(ctx, "live sessions not checked", "error", err)
			failed.Sessions = true
		}
	}
	var mu sync.Mutex
	var running sync.WaitGroup
	free := make(chan struct{}, liveReaders)
	for id, c := range followed {
		free <- struct{}{}
		running.Go(func() {
			defer func() { <-free }()
			if err := h.deliverIn(ctx, id, c); err != nil {
				h.logger.WarnContext(ctx, "live change not delivered", "workspace_id", id, "error", err)
				mu.Lock()
				defer mu.Unlock()
				failed = failed.Merge(LiveChange{Workspaces: map[string]WorkspaceChange{id: {Wide: true}}})
			}
		})
	}
	running.Wait()
	if failed.IsEmpty() || ctx.Err() != nil {
		return
	}
	h.mu.Lock()
	h.pending = failed.Merge(h.pending)
	h.mu.Unlock()
	time.AfterFunc(liveRetryDelay, h.signal)
}

// checkSessions ends the connections whose session does not permit them any more.
func (h *LiveHub) checkSessions(ctx context.Context) error {
	viewers := h.viewersOf("")
	if len(viewers) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, liveReadTimeout)
	defer cancel()
	live, err := h.repo.LiveSessions(ctx, sessionsOf(viewers))
	if err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, v := range viewers {
		if !slices.Contains(live, v.session) {
			h.end(v)
		}
	}
	return nil
}

// end closes the connection of v. Call it with mu held.
func (h *LiveHub) end(v *LiveViewer) {
	if h.viewers[v] {
		delete(h.viewers, v)
		clear(v.workspaces)
		v.listener.EndAccess()
	}
}

// deliverIn tells those who follow the workspace about a change in it. The rights of all of
// them come from one read after the change.
func (h *LiveHub) deliverIn(ctx context.Context, workspaceID string, c WorkspaceChange) error {
	viewers := h.viewersOf(workspaceID)
	if len(viewers) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, liveReadTimeout)
	defer cancel()
	state, members, err := h.repo.LiveAccess(ctx, workspaceID, sessionsOf(viewers))
	if err != nil && !errors.Is(err, NotFound) {
		return err
	}
	allowed := make(map[LiveSession]bool, len(members))
	for _, s := range members {
		allowed[s] = true
	}
	// Tabs of one user have the same answer.
	events := map[string][]LiveEvent{}
	for s := range allowed {
		if _, known := events[s.UserID]; !known {
			events[s.UserID] = liveEvents(state, s.UserID, c)
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, v := range viewers {
		if !v.workspaces[workspaceID] {
			continue // It ended meanwhile.
		}
		if !allowed[v.session] {
			delete(v.workspaces, workspaceID)
			v.listener.Notify(LiveEvent{Kind: LiveRefused, WorkspaceID: workspaceID})
			continue
		}
		for _, e := range events[v.session.UserID] {
			v.listener.Notify(e)
		}
	}
	return nil
}

// viewersOf returns those who follow the workspace, or all of them without one.
func (h *LiveHub) viewersOf(workspaceID string) []*LiveViewer {
	h.mu.Lock()
	defer h.mu.Unlock()
	var viewers []*LiveViewer
	for v := range h.viewers {
		if workspaceID == "" || v.workspaces[workspaceID] {
			viewers = append(viewers, v)
		}
	}
	return viewers
}

func sessionsOf(viewers []*LiveViewer) []LiveSession {
	sessions := make([]LiveSession, len(viewers))
	for i, v := range viewers {
		sessions[i] = v.session
	}
	return sessions
}
