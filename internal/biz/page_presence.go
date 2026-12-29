package biz

import (
	"encoding/json"
	"hash/fnv"
	"time"
)

const (
	// maxSeatClients is how many client IDs one connection can use. An editor needs one.
	maxSeatClients = 4
	// participantTimeout is how long a participant of another replica stays without a sign of
	// life. Editors give one every 15 seconds, and take others for gone after 30 themselves.
	participantTimeout = 30 * time.Second
)

// PageParticipant is somebody who has a page open, as the others see them.
type PageParticipant struct {
	// ClientID names their replica of the document, and Clock orders what it says.
	ClientID uint64 `json:"clientId"`
	Clock    uint64 `json:"clock"`
	UserID   string `json:"userId"`
	// State is a JSON object with the user and the cursor. It is empty for one who left.
	State json.RawMessage `json:"state,omitempty"`
}

func (p PageParticipant) left() bool { return len(p.State) == 0 }

// PagePresence is what an API replica tells the others about a page. Nothing repeats a lost one: the
// participants give a sign of life anyway.
type PagePresence struct {
	// Replica is the one that says this.
	Replica     string `json:"replica"`
	WorkspaceID string `json:"workspaceId"`
	PageID      string `json:"pageId"`
	// Ask is set by a replica that wants to know who is there.
	Ask          bool              `json:"ask,omitempty"`
	Participants []PageParticipant `json:"participants,omitempty"`
}

// participantColors are dark enough for white text.
var participantColors = []string{"#b42318", "#b54708", "#4d7c0f", "#027a48", "#0e7490", "#175cd3", "#5925dc", "#c11574"}

// colorOf returns the color of the user, which is the same on every page.
func colorOf(userID string) string {
	sum := fnv.New32a()
	sum.Write([]byte(userID))
	return participantColors[sum.Sum32()%uint32(len(participantColors))]
}

// presentedUser is who a participant is. It comes from the session, so nobody can pose as another.
type presentedUser struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// presentedAs returns the state of p with the user of the seat. Of what the client says only the cursor
// stays. It reports false for a state that is no JSON object.
func (s *PageSeat) presentedAs(p PageParticipant) (PageParticipant, bool) {
	p.UserID = s.session.UserID
	if p.left() {
		return p, true
	}
	var said *struct {
		Cursor json.RawMessage `json:"cursor,omitempty"`
	}
	if json.Unmarshal(p.State, &said) != nil {
		return p, false
	}
	if said == nil { // null, which is how a client says that it leaves.
		p.State = nil
		return p, true
	}
	state, err := json.Marshal(struct {
		User   presentedUser   `json:"user"`
		Cursor json.RawMessage `json:"cursor,omitempty"`
	}{presentedUser{ID: s.session.UserID, Name: s.name, Color: colorOf(s.session.UserID)}, said.Cursor})
	p.State = state
	return p, err == nil
}

// present is a participant that a room knows.
type present struct {
	PageParticipant
	// seat is the connection of the participant, nil when they are on another replica.
	seat *PageSeat
	// heard is when they last gave a sign of life.
	heard time.Time
}

// participantsWhere returns those for whom holds is true, for a client or another replica.
func (r *pageRoom) participantsWhere(holds func(present) bool) []PageParticipant {
	var found []PageParticipant
	for _, p := range r.participants {
		if holds(p) {
			found = append(found, p.PageParticipant)
		}
	}
	return found
}

// remove takes the participants away for whom holds is true, and returns that they left. Their clock
// stays, because a client that returns continues with the next one.
func (r *pageRoom) remove(holds func(present) bool) []PageParticipant {
	gone := r.participantsWhere(holds)
	for i := range gone {
		gone[i].State = nil
		delete(r.participants, gone[i].ClientID)
	}
	return gone
}

// share tells everybody on this replica but except, and the other replicas, about participants.
func (r *pageRoom) share(participants []PageParticipant, except *PageSeat) {
	if len(participants) == 0 {
		return
	}
	r.showParticipants(participants, except)
	r.tell(PagePresence{Participants: participants})
}

func (r *pageRoom) showParticipants(participants []PageParticipant, except *PageSeat) {
	for s := range r.seats {
		if s != except && s.admitted {
			s.listener.Participants(participants)
		}
	}
}

// tell sends the message to the other replicas.
func (r *pageRoom) tell(m PagePresence) {
	m.Replica, m.WorkspaceID, m.PageID = r.rooms.replica, r.key.workspaceID, r.key.pageID
	r.rooms.presence.Tell(m)
}

// tellOwn tells the other replicas who is connected to this one.
func (r *pageRoom) tellOwn() {
	if own := r.participantsWhere(func(p present) bool { return p.seat != nil }); len(own) > 0 {
		r.tell(PagePresence{Participants: own})
	}
}

// hear takes in what another replica said.
func (r *pageRoom) hear(m PagePresence) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if m.Ask {
		r.tellOwn()
	}
	var news []PageParticipant
	for _, p := range m.Participants {
		known, exists := r.participants[p.ClientID]
		switch {
		case exists && known.Clock > p.Clock, exists && known.seat != nil && (p.left() || p.Clock == known.Clock || p.UserID != known.UserID):
			continue // This is late. A client that is here moved only when it goes on elsewhere.
		case !p.left():
			r.participants[p.ClientID] = present{PageParticipant: p, heard: time.Now()}
		case !exists:
			continue
		default:
			delete(r.participants, p.ClientID)
		}
		news = append(news, p)
	}
	if len(news) > 0 {
		r.showParticipants(news, nil)
	}
}

// sweep removes participants of replicas that ended without a word.
func (r *pageRoom) sweep() {
	r.mu.Lock()
	defer r.mu.Unlock()
	gone := r.remove(func(p present) bool { return p.seat == nil && time.Since(p.heard) > participantTimeout })
	if len(gone) > 0 {
		r.showParticipants(gone, nil)
	}
}
