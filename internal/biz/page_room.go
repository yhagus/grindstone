package biz

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

const (
	// maxPageConnections is how many pages one user can have open on one replica.
	maxPageConnections = 20
	// pageCheckInterval is how often an open page is compared with the database although nothing
	// announced a change: for announcements that were lost and sessions that expired.
	pageCheckInterval = 5 * time.Second
	pageCheckTimeout  = 5 * time.Second
	// maxEditClients is how many client IDs can have written what one edit adds. A client has one, and
	// what it lacked a connection for can come from former tabs.
	maxEditClients = 100
	// maxHeard is how many messages of other replicas wait for one page.
	maxHeard = 256
)

// PageRefusal says why an edit was not stored. The connection goes on.
type PageRefusal string

const (
	// EditReadOnly refuses an edit of somebody who may not edit the page now.
	EditReadOnly PageRefusal = "READ_ONLY"
	// EditOutdated refuses an edit because the server lacks an earlier one of the same client.
	EditOutdated PageRefusal = "RESYNC"
	// EditInvalid refuses content that the editor does not know.
	EditInvalid PageRefusal = "INVALID_CONTENT"
	// EditTooLarge refuses an edit that makes the page too large.
	EditTooLarge PageRefusal = "PAGE_TOO_LARGE"
	// EditForeignClient refuses new content under the client ID of another author.
	EditForeignClient PageRefusal = "CLIENT_ID_TAKEN"
)

// PageEnd says why somebody cannot have the page open any more.
type PageEnd int

const (
	// PageSessionEnded is for a session that ended or changed its identity.
	PageSessionEnded PageEnd = iota
	// PageGone is for a page that the user may not view, or that does not exist.
	PageGone
	// PageMalformed is for a client that sent something without a meaning.
	PageMalformed
	// PageClientTaken is for a client ID that belongs to another author.
	PageClientTaken
	// PageUnavailable is for a failure that can pass.
	PageUnavailable
)

// Outcomes of an edit for a PageEditRecorder.
const (
	pageEditStored    = "stored"
	pageEditDuplicate = "duplicate"
	pageEditRefused   = "refused"
	pageEditFailed    = "error"
)

// PageEditRecorder counts the edits that people make on open pages.
type PageEditRecorder interface {
	RecordPageEdit(outcome string)
}

// PageListener is the connection of one client to a page. None of its methods may block or call
// PageRooms.
type PageListener interface {
	// Granted says that the client may view the page and whether it may edit it, at the
	// beginning, after each change of that and after PageRooms.Renew.
	Granted(editable bool)
	// Requested asks for every edit that a document with the vector lacks. The client answers
	// with PageRooms.Edit, whole.
	Requested(vector []byte)
	// Answered is what PageRooms.Sync asked for.
	Answered(update []byte)
	// Updated is a change that somebody else made.
	Updated(update []byte)
	// Participants tells who came, moved or left.
	Participants([]PageParticipant)
	// Stored says that the edit is committed, and Refused that it is not. There is one for each
	// PageRooms.Edit, in the same order, unless Ended comes first.
	Stored()
	Refused(PageRefusal)
	// Ended is the last call.
	Ended(PageEnd)
}

// PresenceTeller carries messages about participants to the other replicas.
type PresenceTeller interface {
	// Tell sends the message in the background and drops it when that is not possible.
	Tell(PagePresence)
}

// PageRooms holds the pages that are open on one API replica, and keeps the copies of everybody
// who has one open in step. An edit is stored before anybody else learns of it. Another replica
// reads it from the database when it hears that there is one.
type PageRooms struct {
	repo     PageContentRepo
	contents PageContents
	presence PresenceTeller
	edits    PageEditRecorder
	logger   *slog.Logger
	// replica tells its own messages from those of others.
	replica string

	mu    sync.Mutex
	rooms map[pageKey]*pageRoom
	// held counts the seats of each user.
	held map[string]int
	// running counts the goroutines of the rooms.
	running sync.WaitGroup
}

type pageKey struct{ workspaceID, pageID string }

// NewPageRooms returns PageRooms without an open page.
func NewPageRooms(repo PageContentRepo, contents PageContents, presence PresenceTeller, edits PageEditRecorder, logger *slog.Logger) *PageRooms {
	return &PageRooms{repo: repo, contents: contents, presence: presence, edits: edits, logger: logger, replica: uuid.NewString(),
		rooms: map[pageKey]*pageRoom{}, held: map[string]int{}}
}

// Wait returns when no page is open and all work for them has ended.
func (h *PageRooms) Wait() { h.running.Wait() }

// pageRoom is a page that somebody has open on this replica.
type pageRoom struct {
	rooms *PageRooms
	key   pageKey
	// sessions counts the seats of each session that need the room. PageRooms.mu guards it, and
	// empty is closed once there is none.
	sessions map[string]int
	empty    chan struct{}
	// wake holds a signal to compare the room with the database, and heard what other replicas
	// said.
	wake  chan struct{}
	heard chan PagePresence

	// mu is held while an edit is stored, so the edits of a page wait for each other.
	mu    sync.Mutex
	seats map[*PageSeat]bool
	// doc holds what is committed up to revision, and nothing else. It is nil before the first
	// check and after an edit that failed halfway, and is then loaded again. Everybody admitted
	// has got the updates up to revision.
	doc      PageDocument
	revision int64
	// passed is revision for PageRooms.Announce, which does not wait for mu.
	passed atomic.Int64
	// size is at least what doc takes.
	size         int
	participants map[uint64]present
}

// PageSeat is the place of one connection at an open page.
type PageSeat struct {
	room     *pageRoom
	session  LiveSession
	actor    Actor
	name     string
	listener PageListener

	// The lock of the room guards the rest.

	// admitted is set once the client may view the page, and editable while it may edit it.
	admitted, editable bool
	// outdated is set while the server can lack an edit of the client, on which later ones
	// build. Only a whole answer is stored then. ask is set until the client was asked for it.
	outdated, ask bool
	clients       map[uint64]bool
}

// Join opens the page for a caller whom AuthUsecase.Authenticate returned. The listener learns the
// rest, also when the caller may not view the page any more. Join returns NotFound when they may not
// view it, before it reads what is on the page or waits for anybody who has it open, so that the time
// tells nothing about a hidden page. It returns RateLimited when the user has too many pages open,
// and any other error when nobody can tell whether they may. Call Leave at the end unless Join fails.
func (h *PageRooms) Join(ctx context.Context, caller Identity, workspaceID, pageID string, listener PageListener) (*PageSeat, error) {
	s := &PageSeat{session: LiveSession{ID: caller.SessionID, UserID: caller.Profile.ID, Generation: caller.Generation},
		actor: Actor{UserID: caller.Profile.ID, Identity: caller.Active}, name: caller.Profile.Name, listener: listener, outdated: true, clients: map[uint64]bool{}}
	key := pageKey{pageKeyID(workspaceID), pageKeyID(pageID)}
	views := false
	err := h.repo.WithPageContentSnapshot(ctx, func(from PageContentSnapshot) (err error) {
		views, err = from.ViewsPage(ctx, s.actor, key.workspaceID, key.pageID)
		return err
	})
	if err != nil {
		return nil, err
	}
	if !views {
		return nil, NotFound
	}
	r, err := h.enter(key, s.session)
	if err != nil {
		return nil, err
	}
	s.room = r
	r.mu.Lock()
	r.seats[s] = true
	err = r.check(ctx)
	r.mu.Unlock()
	if err != nil {
		h.Leave(s)
		return nil, err
	}
	return s, nil
}

// pageKeyID returns the ID as the database writes it. What is no ID becomes one that nothing has.
func pageKeyID(id string) string {
	if id, valid := canonicalID(id); valid {
		return id
	}
	return uuid.Nil.String()
}

// enter returns the room of the page and counts the session in.
func (h *PageRooms) enter(key pageKey, session LiveSession) (*pageRoom, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.held[session.UserID] >= maxPageConnections {
		return nil, RateLimited
	}
	h.held[session.UserID]++
	r := h.rooms[key]
	if r == nil {
		r = &pageRoom{rooms: h, key: key, sessions: map[string]int{}, empty: make(chan struct{}), wake: make(chan struct{}, 1), heard: make(chan PagePresence, maxHeard),
			seats: map[*PageSeat]bool{}, participants: map[uint64]present{}}
		h.rooms[key] = r
		h.running.Go(r.run)
		r.tell(PagePresence{Ask: true})
	}
	r.sessions[session.ID]++
	return r, nil
}

// Leave gives the seat up. Call it once.
func (h *PageRooms) Leave(s *PageSeat) {
	r := s.room
	r.mu.Lock()
	r.clear(s)
	r.mu.Unlock()
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.held[s.session.UserID]--; h.held[s.session.UserID] == 0 {
		delete(h.held, s.session.UserID)
	}
	if r.sessions[s.session.ID]--; r.sessions[s.session.ID] == 0 {
		delete(r.sessions, s.session.ID)
	}
	if len(r.sessions) == 0 {
		delete(h.rooms, r.key)
		close(r.empty)
	}
}

// Continues reports whether the caller is the one who joined: the same user in the same session
// under the same identity.
func (s *PageSeat) Continues(caller Identity) bool {
	return s.session == LiveSession{ID: caller.SessionID, UserID: caller.Profile.ID, Generation: caller.Generation}
}

// Renew says again what the client may do, as the answer to a new token.
func (h *PageRooms) Renew(s *PageSeat) {
	s.room.mu.Lock()
	defer s.room.mu.Unlock()
	if s.seated() {
		s.listener.Granted(s.editable)
	}
}

// seated reports whether the seat still takes part.
func (s *PageSeat) seated() bool { return s.room.seats[s] && s.admitted }

// Announce hands over a change that was committed anywhere. It does not wait.
func (h *PageRooms) Announce(c LiveChange) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for key, r := range h.rooms {
		change := c.Workspaces[key.workspaceID]
		if c.Everything || c.Documents[key.pageID] > r.passed.Load() || r.concernedBy(c.Sessions) || change.Wide ||
			slices.ContainsFunc(change.Pages, func(p PageChange) bool { return p.ID == key.pageID }) {
			r.request()
		}
	}
}

// concernedBy reports whether c names a session that has the page open. Call it with the lock of
// PageRooms held.
func (r *pageRoom) concernedBy(c SessionChange) bool {
	return c.All || slices.ContainsFunc(c.IDs, func(id string) bool { return r.sessions[id] > 0 })
}

// Resync compares every open page with the database, and asks the other replicas who is there.
// Call it once changes arrive again after some can have been missed.
func (h *PageRooms) Resync() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, r := range h.rooms {
		r.request()
		r.tell(PagePresence{Ask: true})
	}
}

// Hear hands over what a replica said, also this one. It does not wait.
func (h *PageRooms) Hear(m PagePresence) {
	if m.Replica == h.replica {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if r := h.rooms[pageKey{m.WorkspaceID, m.PageID}]; r != nil {
		select {
		case r.heard <- m:
		default: // The participants give a sign of life again.
		}
	}
}

// request has run compare the room with the database. Several requests can become one check.
func (r *pageRoom) request() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

// run does what no message of a client starts, until the room is empty.
func (r *pageRoom) run() {
	tick := time.NewTicker(pageCheckInterval)
	defer tick.Stop()
	for {
		select {
		case <-r.empty:
			return
		case m := <-r.heard:
			r.hear(m)
		case <-r.wake:
			r.compare()
		case <-tick.C:
			r.compare()
			r.sweep()
		}
	}
}

func (r *pageRoom) compare() {
	r.mu.Lock()
	defer r.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), pageCheckTimeout)
	defer cancel()
	if err := r.check(ctx); err != nil {
		// The next check tries again. Nobody gets anything until then.
		r.rooms.logger.Warn("open page not checked", "page_id", r.key.pageID, "error", err)
	}
}

// pageStanding is what a seat may do now.
type pageStanding struct {
	ended, admitted, editable bool
}

// check reads what everybody may do and what was written meanwhile at one moment, and tells
// them. Whoever may not view the page any more gets nothing of the latter. Call it with mu
// held.
func (r *pageRoom) check(ctx context.Context) error {
	if len(r.seats) == 0 {
		return nil
	}
	var standings map[*PageSeat]pageStanding
	var updates []PageUpdate
	err := r.rooms.repo.WithPageContentSnapshot(ctx, func(s PageContentSnapshot) (err error) {
		if standings, err = r.standings(ctx, s); err != nil {
			return err
		}
		updates, err = s.PageUpdates(ctx, r.key.pageID, r.loaded())
		return err
	})
	if err != nil {
		return err
	}
	for s, now := range standings {
		switch {
		case now.ended:
			r.end(s, PageSessionEnded)
		case !now.admitted:
			r.end(s, PageGone)
		}
	}
	if err := r.load(updates); err != nil {
		return err
	}
	r.pass(updates)
	for s, now := range standings {
		if now.admitted {
			r.grant(s, now.editable)
		}
	}
	return nil
}

func (r *pageRoom) standings(ctx context.Context, from PageContentSnapshot) (map[*PageSeat]pageStanding, error) {
	sessions := make([]LiveSession, 0, len(r.seats))
	for s := range r.seats {
		sessions = append(sessions, s.session)
	}
	found, err := from.LiveSessions(ctx, sessions)
	if err != nil {
		return nil, err
	}
	live := setOf(found)
	// Tabs of one user have the same answer.
	byActor := map[Actor]pageStanding{}
	standings := make(map[*PageSeat]pageStanding, len(r.seats))
	for s := range r.seats {
		if !live[s.session] {
			standings[s] = pageStanding{ended: true}
			continue
		}
		standing, known := byActor[s.actor]
		if !known {
			if standing, err = r.standing(ctx, from, s.actor); err != nil {
				return nil, err
			}
			byActor[s.actor] = standing
		}
		standings[s] = standing
	}
	return standings, nil
}

func (r *pageRoom) standing(ctx context.Context, from PageContentSnapshot, actor Actor) (pageStanding, error) {
	page, rights, err := RequirePage(ctx, from, actor, r.key.workspaceID, r.key.pageID)
	if errors.Is(err, NotFound) || errors.Is(err, Forbidden) {
		return pageStanding{}, nil
	}
	if err != nil {
		return pageStanding{}, err
	}
	err = requireActiveProject(ctx, from, page.WorkspaceID, page.ProjectID)
	if err != nil && !errors.Is(err, ProjectArchived) {
		return pageStanding{}, err
	}
	return pageStanding{admitted: true, editable: err == nil && rights.Allows(EditPage)}, nil
}

// loaded returns the revision up to which doc has everything.
func (r *pageRoom) loaded() int64 {
	if r.doc == nil {
		return 0
	}
	return r.revision
}

// load adds updates after the revision that loaded returned to doc.
func (r *pageRoom) load(updates []PageUpdate) error {
	if r.doc == nil {
		r.doc, r.size = r.rooms.contents.Open(), 0
	}
	for _, u := range updates {
		if err := r.doc.Load(u.Body); err != nil {
			r.doc = nil
			return err
		}
		r.size += len(u.Body)
	}
	if r.size > r.rooms.contents.MaxBytes {
		r.size = len(r.doc.State())
	}
	return nil
}

// pass hands the updates on that nobody here got yet. They are committed.
func (r *pageRoom) pass(updates []PageUpdate) {
	for _, u := range updates {
		if u.Revision > r.revision {
			r.broadcast(u.Body, nil)
			r.advance(u.Revision)
		}
	}
}

func (r *pageRoom) advance(revision int64) {
	r.revision = revision
	r.passed.Store(revision)
}

func (r *pageRoom) broadcast(update []byte, except *PageSeat) {
	for s := range r.seats {
		if s != except && s.admitted {
			s.listener.Updated(update)
		}
	}
}

// grant tells the client what changed for it, and asks for its edits when the server can lack some.
func (r *pageRoom) grant(s *PageSeat, editable bool) {
	first := !s.admitted
	if first || editable != s.editable {
		s.admitted, s.editable = true, editable
		s.outdated, s.ask = true, true
		s.listener.Granted(editable)
	}
	if first {
		if others := r.participantsWhere(func(present) bool { return true }); len(others) > 0 {
			s.listener.Participants(others)
		}
	}
	if s.editable && s.ask {
		s.ask = false
		s.listener.Requested(r.doc.Vector())
	}
}

// end takes the seat from somebody who may not keep it.
func (r *pageRoom) end(s *PageSeat, why PageEnd) {
	if r.seats[s] {
		r.clear(s)
		s.listener.Ended(why)
	}
}

// clear removes the seat with its participants.
func (r *pageRoom) clear(s *PageSeat) {
	delete(r.seats, s)
	r.share(r.remove(func(p present) bool { return p.seat == s }), nil)
}

// Sync answers with everything that a client with the vector lacks.
func (h *PageRooms) Sync(ctx context.Context, s *PageSeat, vector []byte) {
	r := s.room
	r.mu.Lock()
	defer r.mu.Unlock()
	if !s.seated() {
		return
	}
	if r.doc == nil {
		if err := r.check(ctx); err != nil {
			h.logger.WarnContext(ctx, "open page not read", "page_id", r.key.pageID, "error", err)
			r.end(s, PageUnavailable)
		}
		if !s.seated() {
			return
		}
	}
	missing, err := r.doc.Missing(vector)
	if err != nil {
		r.end(s, PageMalformed)
		return
	}
	s.listener.Answered(missing)
}

// Edit stores an edit of the client and hands it on. whole is set for the answer to
// PageListener.Requested, which holds everything that the server lacks.
func (h *PageRooms) Edit(ctx context.Context, s *PageSeat, update []byte, whole bool) {
	r := s.room
	r.mu.Lock()
	defer r.mu.Unlock()
	if !s.seated() {
		return
	}
	if whole {
		s.outdated = false
	}
	switch {
	case !s.editable:
		h.refuse(ctx, s, EditReadOnly)
		return
	case s.outdated:
		h.refuse(ctx, s, EditOutdated)
		return
	}
	stored, err := r.store(ctx, s, update)
	if err == nil {
		outcome := pageEditDuplicate
		if stored {
			outcome = pageEditStored
		}
		h.edits.RecordPageEdit(outcome)
		s.listener.Stored()
		return
	}
	s.outdated = true
	switch {
	case errors.Is(err, Unauthenticated):
		r.end(s, PageSessionEnded)
	case errors.Is(err, NotFound):
		r.end(s, PageGone)
	case errors.Is(err, Forbidden), errors.Is(err, ProjectArchived):
		h.refuse(ctx, s, EditReadOnly)
		r.request() // Tells the client that it can only read.
	case errors.Is(err, ErrInvalidPageContent):
		h.refuse(ctx, s, EditInvalid)
	case errors.Is(err, ErrPageTooLarge):
		h.refuse(ctx, s, EditTooLarge)
	case errors.Is(err, errForeignClient):
		h.refuse(ctx, s, EditForeignClient)
	case errors.Is(err, ErrMissingUpdates) && !whole:
		h.refuse(ctx, s, EditOutdated)
		s.ask = true
		r.request()
	case errors.Is(err, ErrMissingUpdates), errors.Is(err, ErrMalformedUpdate):
		h.edits.RecordPageEdit(pageEditRefused)
		r.end(s, PageMalformed)
	default:
		h.edits.RecordPageEdit(pageEditFailed)
		h.logger.WarnContext(ctx, "page edit not stored", "page_id", r.key.pageID, "error", err)
		r.end(s, PageUnavailable)
	}
}

func (h *PageRooms) refuse(ctx context.Context, s *PageSeat, why PageRefusal) {
	h.edits.RecordPageEdit(pageEditRefused)
	h.logger.DebugContext(ctx, "page edit refused", "page_id", s.room.key.pageID, "user_id", s.session.UserID, "reason", string(why))
	s.listener.Refused(why)
}

// store commits the edit if its author may make it now, and hands it on. It reports false when the
// page had all of it already, which changes nothing.
func (r *pageRoom) store(ctx context.Context, s *PageSeat, update []byte) (stored bool, err error) {
	var missed []PageUpdate
	var edit PageEdit
	revision, size, touched := r.revision, r.size, false
	err = r.rooms.repo.WithPageContentTransaction(ctx, func(w PageContentWriter) error {
		page, err := r.requireEditor(ctx, w, s)
		if err != nil {
			return err
		}
		current, err := w.LockPageDocument(ctx, page)
		if err != nil {
			return err
		}
		// From here on doc can hold what is not committed.
		touched = true
		if r.doc == nil || current > r.revision {
			if missed, err = w.PageUpdates(ctx, page.ID, r.loaded()); err != nil {
				return err
			}
			if err := r.load(missed); err != nil {
				return err
			}
		}
		revision = current
		if edit, err = r.doc.Apply(update); err != nil || edit.Update == nil {
			return err
		}
		if len(edit.Clients) > maxEditClients {
			return fmt.Errorf("%w: written under %d client IDs", ErrMalformedUpdate, len(edit.Clients))
		}
		if size, err = r.requireSound(s, r.size+len(edit.Update), edit); err != nil {
			return err
		}
		own, err := w.ClaimPageClients(ctx, page.ID, s.session.UserID, edit.Clients)
		if err != nil {
			return err
		}
		if !own {
			return errForeignClient
		}
		revision++
		if edit.Buried {
			// The body is that of the client, because edit.Update has no text for what is gone.
			late := PageUpdate{Revision: revision, Body: update, AuthorID: s.session.UserID}
			if err := r.rooms.contents.recover(ctx, w, page, late); err != nil {
				return err
			}
		}
		return w.AddPageUpdate(ctx, page.ID, PageUpdate{Revision: revision, Body: edit.Update, AuthorID: s.session.UserID})
	})
	if err != nil {
		if touched {
			r.doc = nil
		}
		return false, err
	}
	r.pass(missed)
	if edit.Update == nil {
		return false, nil
	}
	r.size = size
	r.advance(revision)
	r.broadcast(edit.Update, s)
	return true, nil
}

// requireEditor returns the page when the client may edit it now. Neither the session nor the rights
// can end before the transaction does, so nothing is stored after that was committed.
func (r *pageRoom) requireEditor(ctx context.Context, w PageContentWriter, s *PageSeat) (Page, error) {
	eligible, err := w.LockAuthor(ctx, s.actor.UserID)
	if err != nil {
		return Page{}, err
	}
	live, err := w.ShareSession(ctx, s.session)
	if err != nil {
		return Page{}, err
	}
	if !eligible || !live {
		return Page{}, Unauthenticated
	}
	if err := w.ShareWorkspace(ctx, r.key.workspaceID); err != nil {
		return Page{}, err
	}
	page, _, err := RequirePage(ctx, w, s.actor, r.key.workspaceID, r.key.pageID, EditPage)
	if err != nil {
		return Page{}, err
	}
	return page, requireActiveProject(ctx, w, page.WorkspaceID, page.ProjectID)
}

// requireSound checks doc after the edit and returns its size, of which atMost is an upper bound.
func (r *pageRoom) requireSound(s *PageSeat, atMost int, edit PageEdit) (size int, err error) {
	for _, client := range edit.Clients {
		if p, known := r.participants[client]; known && p.UserID != s.session.UserID {
			return 0, errForeignClient
		}
	}
	content, err := r.doc.Content()
	if err != nil {
		return 0, err
	}
	if err := content.Validate(); err != nil {
		return 0, err
	}
	size = atMost
	if size > r.rooms.contents.MaxBytes {
		size = len(r.doc.State())
		// A page that is too large already, after the limit was lowered, can still shrink.
		if size > r.rooms.contents.MaxBytes && size >= r.size {
			return 0, ErrPageTooLarge
		}
	}
	return size, nil
}

// Present takes in what the client says about its participants.
func (h *PageRooms) Present(ctx context.Context, s *PageSeat, participants []PageParticipant) {
	r := s.room
	r.mu.Lock()
	defer r.mu.Unlock()
	if !s.seated() {
		return
	}
	var fresh []uint64
	for _, p := range participants {
		if known, exists := r.participants[p.ClientID]; exists && known.UserID != s.session.UserID {
			r.end(s, PageClientTaken)
			return
		}
		if !s.clients[p.ClientID] {
			fresh = append(fresh, p.ClientID)
		}
	}
	if len(fresh)+len(s.clients) > maxSeatClients {
		r.end(s, PageMalformed)
		return
	}
	if len(fresh) > 0 && !r.claim(ctx, s, fresh) {
		return
	}
	var accepted []PageParticipant
	for _, p := range participants {
		p, valid := s.presentedAs(p)
		if !valid {
			r.end(s, PageMalformed)
			return
		}
		if p.left() {
			delete(r.participants, p.ClientID)
		} else {
			// One of an older connection of the same client belongs to this one from now on.
			r.participants[p.ClientID] = present{PageParticipant: p, seat: s, heard: time.Now()}
		}
		accepted = append(accepted, p)
	}
	r.share(accepted, s)
}

// claim lets the client use the IDs unless one belongs to another author, whose edits would be taken
// for repeats. It ends the seat then.
func (r *pageRoom) claim(ctx context.Context, s *PageSeat, clients []uint64) bool {
	var owners map[uint64]string
	err := r.rooms.repo.WithPageContentSnapshot(ctx, func(from PageContentSnapshot) (err error) {
		owners, err = from.PageClients(ctx, r.key.pageID, clients)
		return err
	})
	if err != nil {
		r.rooms.logger.WarnContext(ctx, "participant not checked", "page_id", r.key.pageID, "error", err)
		r.end(s, PageUnavailable)
		return false
	}
	for _, client := range clients {
		if owner, claimed := owners[client]; claimed && owner != s.session.UserID {
			r.end(s, PageClientTaken)
			return false
		}
		s.clients[client] = true
	}
	return true
}
