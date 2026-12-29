package biz

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
)

// PageMention is a node on a page that mentions somebody.
type PageMention struct {
	// UserID is what somebody wrote, and can be anything.
	UserID string
	// Client and Clock are the Yjs ID of the node, and Client also tells who wrote it. Splitting or
	// moving the block of a node gives it another ID.
	Client, Clock uint64
}

// MentionedOnPage returns whom the node n mentions, if it is a mention.
func MentionedOnPage(n PageNode) (userID string, mentions bool) {
	ref, refers := n.reference()
	return ref.ID, refers && ref.Kind == UserReference
}

// PageMentionedEvent is the kind of outbox events about new mentions in the text of a page. Its payload is
// a PageMentionEvent.
const PageMentionedEvent = "page.mentioned"

// PageMentionEvent tells whom somebody newly mentions on a page.
type PageMentionEvent struct {
	WorkspaceID string `json:"workspaceId"`
	PageID      string `json:"pageId"`
	// ActorID is empty for what the application wrote, and once the account is deleted.
	ActorID      string   `json:"actorId,omitempty"`
	MentionedIDs []string `json:"mentionedIds"`
}

// newMentions returns the authors' replicas of the mentions that present has more than former, by the
// user whom they mention: nothing for somebody whom the page mentions no more often than before. A
// mention that only moved is another node, so the number decides and not the nodes.
func newMentions(former, present []PageMention) map[string][]uint64 {
	count, known := map[string]int{}, map[PageMention]bool{}
	for _, m := range former {
		count[m.UserID]--
		known[m] = true
	}
	for _, m := range present {
		count[m.UserID]++
	}
	added := map[string][]uint64{}
	for _, m := range present {
		if count[m.UserID] > 0 && !known[m] {
			added[m.UserID] = append(added[m.UserID], m.Client)
		}
	}
	return added
}

// SettledPage is what a worker learned from the document of a page.
type SettledPage struct {
	ID       string
	Revision int64
	// Text is the PageNode.PlainText.
	Text string
}

// PageSettler changes what follows from the document of a page, inside one transaction. Nobody else
// settles the page meanwhile.
type PageSettler interface {
	OutboxWriter
	// PageMentions returns the mentions that the page had when it was last settled, by Client and Clock. known is false
	// while nobody looked for them on a page that was settled before.
	PageMentions(ctx context.Context, pageID string) (mentions []PageMention, known bool, err error)
	// ReplacePageMentions stores these as the only ones.
	ReplacePageMentions(ctx context.Context, pageID string, mentions []PageMention) error
	// PageClients is that of PageContentSnapshot.
	PageClients(ctx context.Context, pageID string, clients []uint64) (map[uint64]string, error)
	// PagePassages returns all passages of the page.
	PagePassages(ctx context.Context, pageID string) ([]PagePassage, error)
	// UpdatePassageTrace stores the PassageTrace of p, which may be gone.
	UpdatePassageTrace(ctx context.Context, p PagePassage) error
}

// announceMentions records an event for each author of new mentions. The page is settled only once for
// each revision, so each mention is told once however often the text is saved.
func (u *PageUpkeep) announceMentions(ctx context.Context, w PageSettler, workspaceID, pageID string, present []PageMention) error {
	former, known, err := w.PageMentions(ctx, pageID)
	if err != nil {
		return err
	}
	sorted := slices.SortedFunc(slices.Values(present), func(a, b PageMention) int {
		return cmp.Or(cmp.Compare(a.Client, b.Client), cmp.Compare(a.Clock, b.Clock))
	})
	if known && slices.Equal(former, sorted) {
		return nil
	}
	if err := w.ReplacePageMentions(ctx, pageID, present); err != nil || !known {
		return err
	}
	var clients []uint64
	added := newMentions(former, present)
	for _, by := range added {
		clients = append(clients, by...)
	}
	if len(clients) == 0 {
		return nil
	}
	authors, err := w.PageClients(ctx, pageID, clients)
	if err != nil {
		return err
	}
	mentioned := map[string][]string{}
	for userID, by := range added {
		// The last of several on the page for the same person stands for all of them.
		author := authors[by[len(by)-1]]
		mentioned[author] = append(mentioned[author], userID)
	}
	var messages []OutboxMessage
	for author, userIDs := range mentioned {
		payload, err := json.Marshal(PageMentionEvent{WorkspaceID: workspaceID, PageID: pageID, ActorID: author, MentionedIDs: userIDs})
		if err != nil {
			return err
		}
		messages = append(messages, OutboxMessage{Kind: PageMentionedEvent, Payload: payload})
	}
	return u.Outbox.RecordAll(ctx, w, messages)
}

// followPassages stores where the passages of the page are now, so that they are still found after more
// changes. It leaves alone those whose text is gone, because somebody can bring it back.
func followPassages(ctx context.Context, w PageSettler, page openPage, pageID string) error {
	passages, err := w.PagePassages(ctx, pageID)
	if err != nil {
		return err
	}
	for _, p := range passages {
		_, next, found, err := page.locate(p.PassageTrace)
		if err != nil {
			return err
		}
		if !found || next.equal(p.PassageTrace) {
			continue
		}
		p.PassageTrace = next
		if err := w.UpdatePassageTrace(ctx, p); err != nil {
			return err
		}
	}
	return nil
}
