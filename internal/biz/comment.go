package biz

import (
	"context"
	"slices"
	"time"
)

// Comment is a part of the discussion of a work item or a page. One that is no reply starts a thread.
type Comment struct {
	ID, WorkspaceID string
	Subject
	// ThreadID is the ID of the comment that started the thread, which is this one unless it is a
	// reply. There are no replies to a reply.
	ThreadID string
	// Author is empty once the account or the comment is deleted, and for one that a rule wrote.
	Author NamedReference
	// Automation is empty unless a rule wrote the comment, and once that is deleted.
	Automation AutomationSource
	// Body is Markdown, and empty once the comment is deleted.
	Body      string
	CreatedAt time.Time
	// UpdatedAt changes with the body alone, so it tells two texts apart.
	UpdatedAt time.Time
	// DeletedAt is only set while the replies of the thread keep the place of the comment.
	DeletedAt *time.Time
	CommentThreadState
	// Assignment is nil unless somebody has to follow the comment up.
	Assignment *CommentAssignment
	// ReplyCount is 0 for a reply.
	ReplyCount int
}

// CommentThreadState is what a thread is besides its comments. A reply has none.
type CommentThreadState struct {
	PinnedAt, ResolvedAt *time.Time
	// ResolvedBy is empty for an open thread, and once the account is deleted.
	ResolvedBy NamedReference
}

func (c Comment) startsThread() bool { return c.ID == c.ThreadID }

func (c Comment) deleted() bool { return c.DeletedAt != nil }

func (c Comment) position() CommentPosition { return CommentPosition{c.CreatedAt, c.ID} }

// CommentReactionKinds are the reactions that a comment can get, in the order in which people see
// them.
var CommentReactionKinds = []string{"thumbs_up", "thumbs_down", "smile", "celebrate", "confused", "heart", "rocket", "eyes"}

// CommentReaction is how many people chose a reaction to a comment.
type CommentReaction struct {
	Reaction string
	Count    int
	// Mine is set when the user who asked is one of them.
	Mine bool
}

// CommentPosition is where a comment is among others in the order of their creation.
type CommentPosition struct {
	At time.Time
	ID string
}

// ThreadPosition is where a thread is among those of its work item or page.
type ThreadPosition struct {
	Pinned bool
	CommentPosition
}

// commentReader reads the discussions of work items and pages.
type commentReader interface {
	conversionReader
	// Comment returns the comment on the subject with id, or NotFound.
	Comment(ctx context.Context, workspaceID string, on Subject, id string) (Comment, error)
	// CommentThreads returns limit of the comments that started a thread on the subject, after
	// the position unless it is nil: the pinned ones first, and otherwise the newest first.
	CommentThreads(ctx context.Context, workspaceID string, on Subject, after *ThreadPosition, limit int) ([]Comment, error)
	// RepliesAfter returns the first limit replies of the thread after the position, or from
	// the oldest one when it is nil, the oldest first.
	RepliesAfter(ctx context.Context, threadID string, after *CommentPosition, limit int) ([]Comment, error)
	// RepliesBefore returns the last limit replies of the thread before the position, the oldest
	// first.
	RepliesBefore(ctx context.Context, threadID string, before CommentPosition, limit int) ([]Comment, error)
	// LatestReplies returns the last limit replies of each of the threads, the oldest first.
	LatestReplies(ctx context.Context, threadIDs []string, limit int) ([]Comment, error)
	// CommentReactions returns the reactions to each of the comments by its ID, as the user sees
	// them, in the order of CommentReactionKinds.
	CommentReactions(ctx context.Context, userID string, commentIDs []string) (map[string][]CommentReaction, error)
	// PeopleAroundComment returns the users in the records of the comment with id and its thread:
	// authors, those who reacted, who resolved the thread, the people of an assignment and whom a
	// notification tells about it. The deletion of one of them changes
	// the same records, so lock them as for PeopleAround before a comment goes.
	PeopleAroundComment(ctx context.Context, workspaceID, id string) ([]string, error)
}

// commentWriter changes the discussions of work items and pages.
type commentWriter interface {
	commentReader
	assignmentWriter
	conversionWriter
	InsertComment(ctx context.Context, c Comment) error
	// UpdateCommentBody stores the body of c and makes UpdatedAt later.
	UpdateCommentBody(ctx context.Context, c Comment) error
	// UpdateCommentThread stores the CommentThreadState of c.
	UpdateCommentThread(ctx context.Context, c Comment) error
	// EmptyComment takes the body, the author, the reactions, the pin and the assignment of c
	// away, as of DeletedAt. The work items created from c still lead to its place.
	EmptyComment(ctx context.Context, c Comment) error
	// DeleteComment removes c with its replies. requestedID identifies the comment the member deleted.
	DeleteComment(ctx context.Context, c Comment, requestedID string) error
	// SaveReaction gives the reaction of the user to c, or takes it away. Repeating that changes
	// nothing.
	SaveReaction(ctx context.Context, c Comment, userID, reaction string, chosen bool) error
}

// ReachedComment is a comment as one user sees it, with what they may do with it now.
type ReachedComment struct {
	Comment
	// Mentions are those whom the body mentions and who may view the subject now, by name.
	Mentions []NamedReference
	// Attachments are the files of the subject to which the body refers.
	Attachments []NamedReference
	Reactions   []CommentReaction
	// ConvertedItems are the work items that were created from the comment and that the user may
	// view now, the oldest conversion first.
	ConvertedItems                 []ItemReference
	Editable, Deletable, Reactable bool
	// Assignable is about a new assignment and the end of one, Completable about the present
	// one, and Convertible about a work item wherever the user may create one.
	Assignable, Completable, Convertible bool
}

// Edited reports whether the comment has another body than at first.
func (c ReachedComment) Edited() bool { return !c.deleted() && c.UpdatedAt.After(c.CreatedAt) }

// Deleted reports whether only the place of the comment is left.
func (c ReachedComment) Deleted() bool { return c.deleted() }

// CommentReplies are successive replies of a thread, the oldest first.
type CommentReplies struct {
	Items []ReachedComment
	// Previous and Next are cursors that lead to the replies before and after Items. They are
	// empty without any, and in the direction from which the reader came.
	Previous, Next string
}

// ReachedThread is a thread as one user sees it. Its comment holds the state of the thread.
type ReachedThread struct {
	ReachedComment
	// Passage is the text of the page that the thread is about, and nil for one about the whole page
	// and on a work item.
	Passage              *ReachedPassage
	Replies              CommentReplies
	Pinnable, Resolvable bool
}

// commentCursor is what a cursor of threads or replies holds. It names no comment that has to be
// there still, so a deletion between two pages does not matter.
type commentCursor struct {
	// Of is the work item, the page or the thread to which the cursor belongs.
	Of string `json:"of"`
	// Backwards leads to what comes before the position.
	Backwards bool      `json:"backwards,omitempty"`
	Pinned    bool      `json:"pinned,omitempty"`
	At        time.Time `json:"at"`
	ID        string    `json:"id"`
}

func (c commentCursor) position() CommentPosition { return CommentPosition{c.At, c.ID} }

func (c commentCursor) place() (time.Time, string) { return c.At, c.ID }

// readCommentCursor returns the cursor for the work item, page or thread, or UnknownCursor.
func readCommentCursor(cursor, of string) (commentCursor, error) {
	c, err := readPlaceCursor[commentCursor](cursor)
	if err != nil {
		return commentCursor{}, err
	}
	if c.Of != of {
		return commentCursor{}, UnknownCursor
	}
	return c, nil
}

// repliesBefore returns the cursor for what comes before the first of comments, and
// repliesAfter that for what comes after the last one.
func repliesBefore(comments []Comment) string {
	first := comments[0]
	return writePlaceCursor(commentCursor{Of: first.ThreadID, Backwards: true, At: first.CreatedAt, ID: first.ID})
}

func repliesAfter(comments []Comment) string {
	last := comments[len(comments)-1]
	return writePlaceCursor(commentCursor{Of: last.ThreadID, At: last.CreatedAt, ID: last.ID})
}

// discussion is a work item or a page that the actor may view, for what they do with its comments.
type discussion struct {
	about placeOfTexts
	actor Actor
	// creates reports whether the actor may take part, whatever is archived, and moderates whether they
	// may change what others wrote and pin threads.
	creates, moderates bool
	// changeable is false while the work item or the project is archived.
	changeable bool
	// contents finds the passages of a page.
	contents PageContents
}

// changes reports whether the actor may edit and delete c, and resolve the thread that it
// started.
func (d discussion) changes(c Comment) bool {
	return d.moderates || d.creates && c.Author.ID == d.actor.UserID
}

// reached returns comments of the discussion as the actor sees them.
func (d discussion) reached(ctx context.Context, r discussionReader, comments []Comment) ([]ReachedComment, error) {
	if len(comments) == 0 {
		return nil, nil
	}
	comments = slices.Clone(comments)
	sources := make([]*AutomationSource, len(comments))
	for n := range comments {
		sources[n] = &comments[n].Automation
	}
	if err := hideRules(ctx, r, d.actor, d.about.within(), sources...); err != nil {
		return nil, err
	}
	ids, refs := make([]string, len(comments)), make([]textReferences, len(comments))
	var all textReferences
	for n, c := range comments {
		ids[n], refs[n] = c.ID, referencesIn(c.Body)
		all = textReferences{slices.Concat(all.mentions, refs[n].mentions), slices.Concat(all.attachments, refs[n].attachments)}
	}
	resolved, err := all.resolve(ctx, r, d.about)
	if err != nil {
		return nil, err
	}
	reactions, err := r.CommentReactions(ctx, d.actor.UserID, ids)
	if err != nil {
		return nil, err
	}
	converted, err := d.convertedItems(ctx, r, ids)
	if err != nil {
		return nil, err
	}
	reached := make([]ReachedComment, len(comments))
	for n, c := range comments {
		own, open := resolved.among(refs[n]), d.changeable && !c.deleted()
		reached[n] = ReachedComment{Comment: c, Mentions: own.mentions, Attachments: own.attachments, Reactions: reactions[c.ID], ConvertedItems: converted[c.ID],
			Editable: open && d.changes(c), Deletable: open && d.changes(c), Reactable: open && d.creates,
			Assignable: open && d.creates, Completable: open && c.Assignment != nil && d.followsUp(c), Convertible: open && d.followsUp(c)}
	}
	return reached, nil
}

// replies returns page as the actor sees it, with cursors where more is set.
func (d discussion) replies(ctx context.Context, r discussionReader, page []Comment, moreBefore, moreAfter bool) (CommentReplies, error) {
	items, err := d.reached(ctx, r, page)
	if err != nil {
		return CommentReplies{}, err
	}
	replies := CommentReplies{Items: items}
	if moreBefore {
		replies.Previous = repliesBefore(page)
	}
	if moreAfter {
		replies.Next = repliesAfter(page)
	}
	return replies, nil
}

// latestReplies is how many replies a thread shows without being asked, and nearReplies how many
// it shows on each side of the reply that somebody asked for.
const (
	latestReplies = 5
	nearReplies   = 10
)

// threads returns the threads that starts began, each with its latest replies.
func (d discussion) threads(ctx context.Context, r discussionReader, starts []Comment) ([]ReachedThread, error) {
	ids := make([]string, len(starts))
	for n, c := range starts {
		ids[n] = c.ID
	}
	latest, err := r.LatestReplies(ctx, ids, latestReplies)
	if err != nil {
		return nil, err
	}
	reached, err := d.reached(ctx, r, slices.Concat(starts, latest))
	if err != nil {
		return nil, err
	}
	threads := make([]ReachedThread, len(starts))
	for n, start := range starts {
		threads[n] = d.thread(reached[n])
		var page []Comment
		for _, reply := range reached[len(starts):] {
			if reply.ThreadID == start.ID {
				threads[n].Replies.Items, page = append(threads[n].Replies.Items, reply), append(page, reply.Comment)
			}
		}
		if len(page) < start.ReplyCount {
			threads[n].Replies.Previous = repliesBefore(page)
		}
	}
	return threads, d.findPassages(ctx, r, threads)
}

// findPassages gives each of the threads the passage of the page that it is about, if there is one.
func (d discussion) findPassages(ctx context.Context, r discussionReader, threads []ReachedThread) error {
	if d.about.subject().PageID == "" || len(threads) == 0 {
		return nil
	}
	ids := make([]string, len(threads))
	for n, t := range threads {
		ids[n] = t.ID
	}
	passages, err := r.CommentPassages(ctx, ids)
	if err != nil || len(passages) == 0 {
		return err
	}
	page, err := d.contents.openText(ctx, r, d.about.subject().PageID)
	if err != nil {
		return err
	}
	for n := range threads {
		passage, anchored := passages[threads[n].ID]
		if !anchored {
			continue
		}
		reached, err := page.reach(passage)
		if err != nil {
			return err
		}
		threads[n].Passage = &reached
	}
	return nil
}

// thread returns the thread that start began, without its replies.
func (d discussion) thread(start ReachedComment) ReachedThread {
	return ReachedThread{ReachedComment: start, Pinnable: d.changeable && !start.deleted() && d.moderates, Resolvable: d.changeable && d.changes(start.Comment)}
}

// around returns the thread with the replies around one of them.
func (d discussion) around(ctx context.Context, r discussionReader, start, reply Comment) (ReachedThread, error) {
	before, err := r.RepliesBefore(ctx, start.ID, reply.position(), nearReplies+1)
	if err != nil {
		return ReachedThread{}, err
	}
	at := reply.position()
	after, err := r.RepliesAfter(ctx, start.ID, &at, nearReplies+1)
	if err != nil {
		return ReachedThread{}, err
	}
	moreBefore, moreAfter := len(before) > nearReplies, len(after) > nearReplies
	if moreBefore {
		before = before[1:]
	}
	if moreAfter {
		after = after[:nearReplies]
	}
	reached, err := d.reached(ctx, r, []Comment{start})
	if err != nil {
		return ReachedThread{}, err
	}
	thread := d.thread(reached[0])
	if thread.Replies, err = d.replies(ctx, r, slices.Concat(before, []Comment{reply}, after), moreBefore, moreAfter); err != nil {
		return ReachedThread{}, err
	}
	threads := []ReachedThread{thread}
	err = d.findPassages(ctx, r, threads)
	return threads[0], err
}

// discussionReader reads the comments of a work item or a page and what they refer to.
type discussionReader interface {
	commentReader
	passageReader
	PageUpdateReader
	textReferenceReader
	itemReferenceReader
	navigationReader
}

// Kinds of outbox events about comments. The payload of each is a CommentEvent. None of them
// holds text: read it under the rights of whoever is to see it.
const (
	CommentCreatedEvent = "comment.created"
	// CommentEditedEvent is about another body.
	CommentEditedEvent   = "comment.edited"
	CommentDeletedEvent  = "comment.deleted"
	CommentResolvedEvent = "comment.resolved"
	CommentAssignedEvent = "comment.assigned"
)

// CommentEvent is what the consumers of the outbox learn about a comment.
type CommentEvent struct {
	WorkspaceID string `json:"workspaceId"`
	// One of ItemID and PageID is empty.
	ItemID    string `json:"itemId,omitempty"`
	PageID    string `json:"pageId,omitempty"`
	CommentID string `json:"commentId"`
	// ThreadID is that of the comment that started the thread. The thread can be gone.
	ThreadID string `json:"threadId"`
	// ActorID is empty for a rule, whose run is RunID then.
	ActorID string `json:"actorId"`
	RunID   string `json:"runId,omitempty"`
	// MentionedIDs are the users whom the new body mentions and the former one did not.
	MentionedIDs []string `json:"mentionedIds,omitempty"`
	// AssigneeID is the new assignee, for a CommentAssignedEvent.
	AssigneeID string `json:"assigneeId,omitempty"`
}
