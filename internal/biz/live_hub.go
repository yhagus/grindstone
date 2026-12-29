package biz

import (
	"context"
	"log/slog"
	"slices"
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
	// LiveRights returns what sessions may learn about the workspace, its work items with
	// itemIDs and its pages with pageIDs. All of it comes from one moment.
	LiveRights(ctx context.Context, workspaceID string, sessions []LiveSession, itemIDs, pageIDs []string) (LiveRights, error)
}

// LiveRights decides what some sessions learn about a workspace.
type LiveRights struct {
	// Live are the sessions that LiveSessions would return, and Members those of them that
	// belong to a member who acts as Staff.
	Live, Members []LiveSession
	// State is that of the whole workspace. It, Items and Pages are empty without Members.
	State AccessState
	// Items are the work items that are stored, by their ID.
	Items map[string]PlacedItem
	// Pages are the pages that are stored, by their ID.
	Pages map[string]PlacedPage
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
	// workspaces are those that it follows, each by its ID with the spelling that the client
	// uses. LiveHub.mu guards it.
	workspaces map[string]string
}

// LiveHub tells the connections of one API replica about changes, wherever they were made.
// It asks the database for the rights of each viewer every time, and keeps none.
type LiveHub struct {
	repo   LiveRepo
	logger *slog.Logger

	mu      sync.Mutex
	viewers map[*LiveViewer]bool
	// pending holds what waits for those who follow a workspace, and delivering the workspaces
	// of which a goroutine delivers a change. There is one for each, so its events keep
	// their order and wait for no other workspace.
	pending    map[string]WorkspaceChange
	delivering map[string]bool
	// ended are the sessions to check, and checking is set while a goroutine does so.
	ended    SessionChange
	checking bool
	// wake holds a signal while there may be something to do.
	wake chan struct{}
}

// NewLiveHub returns a hub without connections. Call Run to deliver changes.
func NewLiveHub(repo LiveRepo, logger *slog.Logger) *LiveHub {
	return &LiveHub{repo: repo, logger: logger, viewers: map[*LiveViewer]bool{}, pending: map[string]WorkspaceChange{}, delivering: map[string]bool{},
		wake: make(chan struct{}, 1)}
}

// Join adds the connection of a caller, whom AuthUsecase.Authenticate returned. It returns
// RateLimited when the user has too many, and Unauthenticated when the session ended
// meanwhile. Call Leave at the end unless Join fails.
func (h *LiveHub) Join(ctx context.Context, caller Identity, listener LiveListener) (*LiveViewer, error) {
	v := &LiveViewer{session: LiveSession{ID: caller.SessionID, UserID: caller.Profile.ID, Generation: caller.Generation}, listener: listener, workspaces: map[string]string{}}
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

// Subscribe lets v follow the workspace and answers with LiveSubscribed or LiveRefused, or ends
// the connection when its session ended. spelled is the ID in any valid form, which the events
// repeat. It returns an error only when nobody can tell whether v may.
func (h *LiveHub) Subscribe(ctx context.Context, v *LiveViewer, spelled string) error {
	refused := LiveEvent{Kind: LiveRefused, WorkspaceID: spelled}
	subscribed := LiveEvent{Kind: LiveSubscribed, WorkspaceID: spelled}
	id, err := uuid.Parse(spelled)
	if err != nil {
		v.listener.Notify(refused)
		return nil
	}
	workspaceID := id.String()
	if !h.follow(v, workspaceID, spelled) {
		return nil
	}
	rights, err := h.repo.LiveRights(ctx, workspaceID, []LiveSession{v.session}, nil, nil)
	if err != nil {
		h.Unsubscribe(v, workspaceID)
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	switch _, follows := v.workspaces[workspaceID]; {
	case !follows: // A change ended it meanwhile and told so.
	case len(rights.Live) == 0:
		h.end(v)
	case len(rights.Members) == 0:
		delete(v.workspaces, workspaceID)
		v.listener.Notify(refused)
	default:
		v.listener.Notify(subscribed)
	}
	return nil
}

// follow adds the workspace to those of v and reports whether the right to it is still to be
// checked. If not, it has answered.
func (h *LiveHub) follow(v *LiveViewer, workspaceID, spelled string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	_, follows := v.workspaces[workspaceID]
	if !follows && len(v.workspaces) >= maxLiveWorkspaces {
		v.listener.Notify(LiveEvent{Kind: LiveRefused, WorkspaceID: spelled})
		return false
	}
	// Before the check, so that a change after it finds the subscription.
	v.workspaces[workspaceID] = spelled
	if follows {
		// Every change since then was checked, so there is nothing to ask.
		v.listener.Notify(LiveEvent{Kind: LiveSubscribed, WorkspaceID: spelled})
	}
	return !follows
}

// Unsubscribe ends what Subscribe began, whichever form the ID has.
func (h *LiveHub) Unsubscribe(v *LiveViewer, spelled string) {
	id, err := uuid.Parse(spelled)
	if err != nil {
		return // Nobody follows that.
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(v.workspaces, id.String())
}

// Announce hands over a change that was committed anywhere. It does not wait for the
// delivery, and several changes can be delivered as one.
func (h *LiveHub) Announce(c LiveChange) {
	h.mu.Lock()
	h.ended = h.ended.merge(c.Sessions)
	followed := map[string]bool{}
	for v := range h.viewers {
		for id := range v.workspaces {
			followed[id] = true
		}
	}
	for id := range followed {
		if change, changed := c.Workspaces[id]; c.Everything {
			h.pending[id] = WorkspaceChange{Wide: true}
		} else if changed {
			h.pending[id] = h.pending[id].merge(change)
		}
	}
	h.mu.Unlock()
	h.signal()
}

// Resync checks every connection and has every viewer read again. Call it once changes
// arrive again after some can have been missed.
func (h *LiveHub) Resync() {
	h.Announce(LiveChange{Everything: true, Sessions: SessionChange{All: true}})
}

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
	var running sync.WaitGroup
	defer running.Wait()
	readers := make(chan struct{}, liveReaders)
	for {
		select {
		case <-ctx.Done():
			return
		case <-sweep.C:
			h.Announce(LiveChange{Sessions: SessionChange{All: true}})
		case <-h.wake:
			h.begin(ctx, &running, readers)
		}
	}
}

// begin starts a goroutine for each workspace with a change, and one for the sessions, unless
// there is one already. readers limits how many read a workspace. The sessions do not wait for it.
func (h *LiveHub) begin(ctx context.Context, running *sync.WaitGroup, readers chan struct{}) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.checking && !h.ended.IsEmpty() {
		h.checking = true
		running.Go(func() { h.checkSessions(ctx) })
	}
	for id := range h.pending {
		if h.delivering[id] {
			continue
		}
		h.delivering[id] = true
		running.Go(func() {
			readers <- struct{}{}
			defer func() { <-readers }()
			h.deliver(ctx, id)
		})
	}
}

// deliver tells those who follow the workspace about everything that waits there. What it cannot
// decide, because the database does not answer, it sends to nobody and tries again as a
// refresh.
func (h *LiveHub) deliver(ctx context.Context, workspaceID string) {
	h.mu.Lock()
	change := h.pending[workspaceID]
	delete(h.pending, workspaceID)
	h.mu.Unlock()
	err := h.tell(ctx, workspaceID, change)
	if err != nil {
		h.logger.WarnContext(ctx, "live change not delivered", "workspace_id", workspaceID, "error", err)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.delivering, workspaceID)
	if err != nil {
		h.pending[workspaceID] = WorkspaceChange{Wide: true}
	}
	_, waits := h.pending[workspaceID]
	h.continueAfter(err, waits)
}

// continueAfter has Run begin again when something waits, and only a moment later after err.
func (h *LiveHub) continueAfter(err error, waits bool) {
	switch {
	case err != nil:
		time.AfterFunc(liveRetryDelay, h.signal)
	case waits:
		h.signal()
	}
}

// checkSessions ends the connections whose session does not permit them any more.
func (h *LiveHub) checkSessions(ctx context.Context) {
	h.mu.Lock()
	change := h.ended
	h.ended = SessionChange{}
	h.mu.Unlock()
	err := h.endSessions(ctx, change)
	if err != nil {
		h.logger.WarnContext(ctx, "live sessions not checked", "error", err)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.checking = false
	if err != nil {
		h.ended = change.merge(h.ended)
	}
	h.continueAfter(err, !h.ended.IsEmpty())
}

func (h *LiveHub) endSessions(ctx context.Context, change SessionChange) error {
	named := setOf(change.IDs)
	viewers := h.viewersWhere(func(v *LiveViewer) bool { return change.All || named[v.session.ID] })
	if len(viewers) == 0 {
		return nil // Mostly somebody else refreshed a token.
	}
	ctx, cancel := context.WithTimeout(ctx, liveReadTimeout)
	defer cancel()
	sessions, err := h.repo.LiveSessions(ctx, sessionsOf(viewers))
	if err != nil {
		return err
	}
	live := setOf(sessions)
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, v := range viewers {
		if !live[v.session] {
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

// tell sends those who follow the workspace what a change in it means to them. The rights of
// all of them, and who may view its work items, come from one read after the change.
func (h *LiveHub) tell(ctx context.Context, workspaceID string, c WorkspaceChange) error {
	viewers := h.viewersWhere(func(v *LiveViewer) bool {
		_, follows := v.workspaces[workspaceID]
		return follows && c.concerns(v.session.UserID)
	})
	if len(viewers) == 0 {
		return nil
	}
	itemIDs := make([]string, len(c.Items))
	for i, item := range c.Items {
		itemIDs[i] = item.ID
	}
	itemIDs = slices.Concat(itemIDs, c.Discussions, c.Runs, c.Approvals)
	pageIDs := make([]string, len(c.Pages))
	for i, page := range c.Pages {
		pageIDs[i] = page.ID
	}
	pageIDs = append(pageIDs, c.PageDiscussions...)
	for _, s := range c.Subscriptions {
		if s.PageID != "" {
			pageIDs = append(pageIDs, s.PageID)
		} else {
			itemIDs = append(itemIDs, s.ItemID)
		}
	}
	ctx, cancel := context.WithTimeout(ctx, liveReadTimeout)
	defer cancel()
	rights, err := h.repo.LiveRights(ctx, workspaceID, sessionsOf(viewers), itemIDs, pageIDs)
	if err != nil {
		return err
	}
	live, members := setOf(rights.Live), setOf(rights.Members)
	// Tabs of one user have the same answer.
	events := map[string][]LiveEvent{}
	for s := range members {
		if _, known := events[s.UserID]; !known {
			events[s.UserID] = liveEvents(rights.State, rights.Items, rights.Pages, s.UserID, c)
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, v := range viewers {
		spelled, follows := v.workspaces[workspaceID]
		switch {
		case !live[v.session]:
			h.end(v)
		case !follows: // It ended meanwhile.
		case !members[v.session]:
			delete(v.workspaces, workspaceID)
			v.listener.Notify(LiveEvent{Kind: LiveRefused, WorkspaceID: spelled})
		default:
			for _, e := range events[v.session.UserID] {
				e.WorkspaceID = spelled
				v.listener.Notify(e)
			}
		}
	}
	return nil
}

func (h *LiveHub) viewersWhere(holds func(v *LiveViewer) bool) []*LiveViewer {
	h.mu.Lock()
	defer h.mu.Unlock()
	var viewers []*LiveViewer
	for v := range h.viewers {
		if holds(v) {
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

func setOf[T comparable](values []T) map[T]bool {
	set := make(map[T]bool, len(values))
	for _, v := range values {
		set[v] = true
	}
	return set
}
