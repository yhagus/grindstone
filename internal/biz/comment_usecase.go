package biz

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// CommentUsecase holds the discussions of work items. Everything needs a view of the work item
// where it is now: without one it is NotFound, like a comment that does not exist. A change
// returns Forbidden without the right for it, and ProjectArchived and WorkItemArchived while the
// work item is set aside.
//
// CreateComment covers the comments, reactions and threads of the actor and the assignments of all
// comments, and ModerateComments the comments and threads of everybody. No change here gives the work item another UpdatedAt.
//
// The history of the work item tells who wrote, deleted, assigned and converted comments and who
// resolved threads.
// The audit trail records refused changes, and those of what somebody else wrote.
type CommentUsecase struct {
	Items WorkItemUsecase
}

// openDiscussion returns the work item with itemID, or NotFound unless the actor may view it.
func openDiscussion(ctx context.Context, r uploadChecker, actor Actor, workspaceID, itemID string) (discussion, error) {
	i, err := r.WorkItem(ctx, workspaceID, strings.ToLower(itemID))
	if err != nil {
		return discussion{}, err
	}
	reached, err := reachWorkItem(ctx, r, actor, i)
	if err != nil {
		return discussion{}, err
	}
	d := discussion{item: i, actor: actor, rights: reached.rights}
	err = requireChangeable(ctx, r, i)
	if errors.Is(err, ProjectArchived) || errors.Is(err, WorkItemArchived) {
		return d, nil
	}
	d.changeable = err == nil
	return d, err
}

// read opens the discussion in a snapshot, for a member of the workspace.
func (uc CommentUsecase) read(ctx context.Context, actor Actor, workspaceID, itemID string, take func(r WorkItemSnapshot, d discussion) error) error {
	return uc.Items.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		d, err := openDiscussion(ctx, r, actor, workspace.ID, itemID)
		if err != nil {
			return err
		}
		return take(r, d)
	})
}

// comment returns the comment with id. One that is deleted is NotFound unless its place is
// enough.
func (d discussion) comment(ctx context.Context, r commentReader, id string, placeIsEnough bool) (Comment, error) {
	c, err := r.Comment(ctx, d.item.WorkspaceID, d.item.ID, strings.ToLower(id))
	if err == nil && c.deleted() && !placeIsEnough {
		return Comment{}, NotFound
	}
	return c, err
}

// start returns the comment with id if it started a thread, and otherwise fails as comment does.
func (d discussion) start(ctx context.Context, r commentReader, id string, placeIsEnough bool) (Comment, error) {
	c, err := d.comment(ctx, r, id, placeIsEnough)
	if err == nil && !c.startsThread() {
		return Comment{}, NotFound
	}
	return c, err
}

// CommentThreads is a page of the discussion of a work item.
type CommentThreads struct {
	Items []ReachedThread
	// Next is the cursor of the next page, empty on the last one.
	Next string
	// Commentable reports whether the actor may write a comment now.
	Commentable bool
}

// Threads returns limit threads after the cursor, or the first ones when that is empty: the
// pinned ones first, and otherwise the newest first. Each has its latest replies. It returns
// UnknownCursor for a cursor of something else.
func (uc CommentUsecase) Threads(ctx context.Context, actor Actor, workspaceID, itemID, cursor string, limit int) (page CommentThreads, err error) {
	err = uc.read(ctx, actor, workspaceID, itemID, func(r WorkItemSnapshot, d discussion) error {
		var after *ThreadPosition
		if cursor != "" {
			c, err := readCommentCursor(cursor, d.item.ID)
			if err != nil {
				return err
			}
			after = &ThreadPosition{c.Pinned, c.position()}
		}
		starts, err := r.CommentThreads(ctx, d.item.WorkspaceID, d.item.ID, after, limit+1)
		if err != nil {
			return err
		}
		page.Commentable = d.changeable && d.creates()
		if len(starts) > limit {
			starts = starts[:limit]
			last := starts[limit-1]
			page.Next = writePlaceCursor(commentCursor{Of: d.item.ID, Pinned: last.PinnedAt != nil, At: last.CreatedAt, ID: last.ID})
		}
		page.Items, err = d.threads(ctx, r, starts)
		return err
	})
	if err != nil {
		return CommentThreads{}, err
	}
	return page, nil
}

// Thread returns the thread to which the comment with id belongs, with the replies around that,
// or with the latest ones when it started the thread.
func (uc CommentUsecase) Thread(ctx context.Context, actor Actor, workspaceID, itemID, id string) (thread ReachedThread, err error) {
	err = uc.read(ctx, actor, workspaceID, itemID, func(r WorkItemSnapshot, d discussion) error {
		c, err := d.comment(ctx, r, id, true)
		if err != nil {
			return err
		}
		if c.startsThread() {
			thread, err = d.latestThread(ctx, r, c)
			return err
		}
		start, err := d.start(ctx, r, c.ThreadID, true)
		if err != nil {
			return err
		}
		thread, err = d.around(ctx, r, start, c)
		return err
	})
	if err != nil {
		return ReachedThread{}, err
	}
	return thread, nil
}

// latestThread returns the thread that start began with its latest replies.
func (d discussion) latestThread(ctx context.Context, r discussionReader, start Comment) (ReachedThread, error) {
	threads, err := d.threads(ctx, r, []Comment{start})
	if err != nil {
		return ReachedThread{}, err
	}
	return threads[0], nil
}

// Replies returns limit replies of the thread with id in the direction of the cursor, or the
// oldest ones when that is empty. It returns UnknownCursor for a cursor of something else.
func (uc CommentUsecase) Replies(ctx context.Context, actor Actor, workspaceID, itemID, id, cursor string, limit int) (page CommentReplies, err error) {
	err = uc.read(ctx, actor, workspaceID, itemID, func(r WorkItemSnapshot, d discussion) error {
		start, err := d.start(ctx, r, id, true)
		if err != nil {
			return err
		}
		var from commentCursor
		var after *CommentPosition
		if cursor != "" {
			if from, err = readCommentCursor(cursor, start.ID); err != nil {
				return err
			}
			after = new(from.position())
		}
		if from.Backwards {
			replies, err := r.RepliesBefore(ctx, start.ID, from.position(), limit+1)
			if err != nil {
				return err
			}
			more := len(replies) > limit
			page, err = d.replies(ctx, r, replies[max(len(replies)-limit, 0):], more, false)
			return err
		}
		replies, err := r.RepliesAfter(ctx, start.ID, after, limit+1)
		if err != nil {
			return err
		}
		more := len(replies) > limit
		page, err = d.replies(ctx, r, replies[:min(len(replies), limit)], false, more)
		return err
	})
	if err != nil {
		return CommentReplies{}, err
	}
	return page, nil
}

// commentAttempt is what somebody tries to do with a comment, for the audit trail.
type commentAttempt struct {
	AuditEvent
	// moderated is set once the comment turns out to be that of somebody else.
	moderated bool
}

func newCommentAttempt(action AuditAction, workspaceID, itemID, id string) *commentAttempt {
	details := map[string]any{"item_id": strings.ToLower(itemID)}
	if id != "" {
		details["comment_id"] = strings.ToLower(id)
	}
	return &commentAttempt{AuditEvent: AuditEvent{Action: action, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}}
}

// change opens the discussion for a change of it, with the actor and the other users locked. The
// attempt goes to the audit trail when it is refused, or a success with what somebody else wrote.
func (uc CommentUsecase) change(ctx context.Context, actor Actor, attempt *commentAttempt, itemID string, others []string, make func(w WorkItemWriter, d discussion) error) error {
	err := uc.Items.Repo.WithWorkItemTransaction(ctx, func(w WorkItemWriter) error {
		workspace, err := LockForChange(ctx, w, actor, attempt.TargetID, others...)
		if err != nil {
			return err
		}
		d, err := openDiscussion(ctx, w, actor, workspace.ID, itemID)
		if err != nil {
			return err
		}
		return make(w, d)
	})
	if err == nil && attempt.moderated {
		uc.Items.Audit.Result(ctx, attempt.AuditEvent, nil)
	}
	uc.Items.auditRefusal(ctx, attempt.AuditEvent, err)
	return err
}

// require returns Forbidden unless the change is permitted, and then ProjectArchived or
// WorkItemArchived.
func (d discussion) require(ctx context.Context, r ProjectReader, permitted bool) error {
	if !permitted {
		return Forbidden
	}
	return requireChangeable(ctx, r, d.item)
}

// view returns the comment with id as it is now.
func (d discussion) view(ctx context.Context, r discussionReader, id string) (ReachedComment, error) {
	c, err := d.comment(ctx, r, id, true)
	if err != nil {
		return ReachedComment{}, err
	}
	reached, err := d.reached(ctx, r, []Comment{c})
	if err != nil {
		return ReachedComment{}, err
	}
	return reached[0], nil
}

// NewComment describes a comment to write.
type NewComment struct {
	Body string
	// ThreadID is the thread to reply in, or empty for a new one.
	ThreadID string
}

// Create writes a comment. It needs CreateComment, and tells the history of the work item. It
// returns UnknownThread, also for a reply, and RefusedReferences about the body.
func (uc CommentUsecase) Create(ctx context.Context, actor Actor, workspaceID, itemID string, n NewComment) (saved ReachedComment, err error) {
	err = uc.change(ctx, actor, newCommentAttempt(AuditCommentCreate, workspaceID, itemID, ""), itemID, nil, func(w WorkItemWriter, d discussion) error {
		saved, err = uc.write(ctx, w, d, n)
		return err
	})
	if err != nil {
		return ReachedComment{}, err
	}
	return saved, nil
}

// write is Create in an open discussion.
func (uc CommentUsecase) write(ctx context.Context, w WorkItemWriter, d discussion, n NewComment) (ReachedComment, error) {
	if err := d.require(ctx, w, d.creates()); err != nil {
		return ReachedComment{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return ReachedComment{}, err
	}
	// The wait for the lock is over, so later comments get a later time.
	now := time.Now().UTC().Truncate(time.Microsecond)
	c := Comment{ID: id.String(), WorkspaceID: d.item.WorkspaceID, ItemID: d.item.ID, ThreadID: id.String(), Author: NamedReference{ID: d.actor.person()},
		Automation: AutomationSource{RunID: d.actor.RunID}, Body: n.Body, CreatedAt: now, UpdatedAt: now}
	if n.ThreadID != "" {
		start, err := d.start(ctx, w, n.ThreadID, true)
		if errors.Is(err, NotFound) {
			return ReachedComment{}, UnknownThread
		}
		if err != nil {
			return ReachedComment{}, err
		}
		c.ThreadID = start.ID
	}
	refs := referencesIn(c.Body)
	if err := refs.require(ctx, w, d.item, "body"); err != nil {
		return ReachedComment{}, err
	}
	if err := w.InsertComment(ctx, c); err != nil {
		return ReachedComment{}, err
	}
	event := d.event(c)
	event.MentionedIDs = refs.mentions
	if err := uc.announce(ctx, w, CommentCreatedEvent, event); err != nil {
		return ReachedComment{}, err
	}
	if err := uc.Items.recordItemActivity(ctx, w, ItemCommented, d.item, d.actor, nil); err != nil {
		return ReachedComment{}, err
	}
	return d.view(ctx, w, c.ID)
}

// event returns what an outbox event tells about c.
func (d discussion) event(c Comment) CommentEvent {
	return CommentEvent{WorkspaceID: c.WorkspaceID, ItemID: c.ItemID, CommentID: c.ID, ThreadID: c.ThreadID, ActorID: d.actor.person(), RunID: d.actor.RunID}
}

// announce records an outbox event of the kind.
func (uc CommentUsecase) announce(ctx context.Context, w OutboxWriter, kind string, about CommentEvent) error {
	payload, err := json.Marshal(about)
	if err != nil {
		return err
	}
	return uc.Items.Outbox.RecordAll(ctx, w, []OutboxMessage{{Kind: kind, Payload: payload}})
}

// Edit gives the comment with id another body. The author needs CreateComment, and anybody else
// ModerateComments. It returns CommentChanged when the body is no longer the one of the moment
// from, and RefusedReferences for what the former body did not refer to.
func (uc CommentUsecase) Edit(ctx context.Context, actor Actor, workspaceID, itemID, id string, from time.Time, body string) (saved ReachedComment, err error) {
	attempt := newCommentAttempt(AuditCommentUpdate, workspaceID, itemID, id)
	err = uc.change(ctx, actor, attempt, itemID, nil, func(w WorkItemWriter, d discussion) error {
		c, err := d.comment(ctx, w, id, false)
		if err != nil {
			return err
		}
		if err := d.require(ctx, w, d.changes(c)); err != nil {
			return err
		}
		if !sameRevision(from, c.UpdatedAt) {
			return CommentChanged
		}
		if body != c.Body {
			added := addedReferences(c.Body, body)
			if err := added.require(ctx, w, d.item, "body"); err != nil {
				return err
			}
			c.Body = body
			if err := w.UpdateCommentBody(ctx, c); err != nil {
				return err
			}
			event := d.event(c)
			event.MentionedIDs = added.mentions
			if err := uc.announce(ctx, w, CommentEditedEvent, event); err != nil {
				return err
			}
			attempt.moderated = c.Author.ID != actor.UserID
		}
		saved, err = d.view(ctx, w, c.ID)
		return err
	})
	if err != nil {
		return ReachedComment{}, err
	}
	return saved, nil
}

// Delete takes the comment with id away, with its text and reactions, and tells the history of
// the work item. It needs what Edit needs. The replies of others stay: a comment that started a
// thread with replies leaves its place, which goes with the last of them.
func (uc CommentUsecase) Delete(ctx context.Context, actor Actor, workspaceID, itemID, id string) error {
	attempt := newCommentAttempt(AuditCommentDelete, workspaceID, itemID, id)
	var others []string
	err := uc.read(ctx, actor, workspaceID, itemID, func(r WorkItemSnapshot, d discussion) error {
		c, err := d.comment(ctx, r, id, false)
		if err != nil {
			return err
		}
		others, err = r.PeopleAroundComment(ctx, d.item.WorkspaceID, c.ID)
		return err
	})
	if err != nil {
		return err
	}
	return uc.change(ctx, actor, attempt, itemID, others, func(w WorkItemWriter, d discussion) error {
		c, err := d.comment(ctx, w, id, false)
		if err != nil {
			return err
		}
		if err := d.require(ctx, w, d.changes(c)); err != nil {
			return err
		}
		attempt.moderated = c.Author.ID != actor.UserID
		if err := d.remove(ctx, w, c); err != nil {
			return err
		}
		if err := uc.announce(ctx, w, CommentDeletedEvent, d.event(c)); err != nil {
			return err
		}
		return uc.Items.recordItemActivity(ctx, w, CommentDeleted, d.item, actor, nil)
	})
}

// remove deletes c, or everything but its place while its thread has replies. The last reply
// takes a place without a comment along.
func (d discussion) remove(ctx context.Context, w commentWriter, c Comment) error {
	if c.ReplyCount > 0 {
		c.DeletedAt = new(time.Now().UTC())
		return w.EmptyComment(ctx, c)
	}
	if !c.startsThread() {
		start, err := d.start(ctx, w, c.ThreadID, true)
		if err != nil {
			return err
		}
		if start.deleted() && start.ReplyCount == 1 {
			c = start
		}
	}
	return w.DeleteComment(ctx, c)
}

// React gives the reaction of the actor to the comment with id, or takes it away. Repeating
// either changes nothing. It needs CreateComment.
func (uc CommentUsecase) React(ctx context.Context, actor Actor, workspaceID, itemID, id, reaction string, chosen bool) (saved ReachedComment, err error) {
	err = uc.change(ctx, actor, newCommentAttempt(AuditCommentReact, workspaceID, itemID, id), itemID, nil, func(w WorkItemWriter, d discussion) error {
		c, err := d.comment(ctx, w, id, false)
		if err != nil {
			return err
		}
		if err := d.require(ctx, w, d.creates()); err != nil {
			return err
		}
		if err := w.SaveReaction(ctx, c, actor.UserID, reaction, chosen); err != nil {
			return err
		}
		saved, err = d.view(ctx, w, c.ID)
		return err
	})
	if err != nil {
		return ReachedComment{}, err
	}
	return saved, nil
}

// Pin puts the thread with id before the others, or back. Repeating either changes nothing. It
// needs ModerateComments.
func (uc CommentUsecase) Pin(ctx context.Context, actor Actor, workspaceID, itemID, id string, pinned bool) (ReachedThread, error) {
	attempt := newCommentAttempt(AuditCommentPin, workspaceID, itemID, id)
	return uc.changeThread(ctx, actor, attempt, itemID, id, func(w WorkItemWriter, d discussion, c *Comment) (bool, error) {
		if c.deleted() {
			return false, NotFound
		}
		if err := d.require(ctx, w, d.moderates()); err != nil || pinned == (c.PinnedAt != nil) {
			return false, err
		}
		c.PinnedAt = nil
		if pinned {
			c.PinnedAt = new(time.Now().UTC())
		}
		return true, nil
	})
}

// Resolve marks the thread with id as done, or as open again, and tells the history of the work
// item. Repeating either changes nothing. Whoever started the thread needs CreateComment, and
// anybody else ModerateComments.
func (uc CommentUsecase) Resolve(ctx context.Context, actor Actor, workspaceID, itemID, id string, resolved bool) (ReachedThread, error) {
	attempt := newCommentAttempt(AuditCommentResolve, workspaceID, itemID, id)
	return uc.changeThread(ctx, actor, attempt, itemID, id, func(w WorkItemWriter, d discussion, c *Comment) (bool, error) {
		if err := d.require(ctx, w, d.changes(*c)); err != nil || resolved == (c.ResolvedAt != nil) {
			return false, err
		}
		if !resolved {
			c.ResolvedAt, c.ResolvedBy = nil, NamedReference{}
			return true, uc.Items.recordItemActivity(ctx, w, ThreadReopened, d.item, actor, nil)
		}
		c.ResolvedAt, c.ResolvedBy.ID = new(time.Now().UTC()), actor.UserID
		if err := uc.announce(ctx, w, CommentResolvedEvent, d.event(*c)); err != nil {
			return false, err
		}
		return true, uc.Items.recordItemActivity(ctx, w, ThreadResolved, d.item, actor, nil)
	})
}

// changeThread stores the state that edit gives the comment that started the thread with id, if
// it reports a change, and returns the thread with its latest replies.
func (uc CommentUsecase) changeThread(ctx context.Context, actor Actor, attempt *commentAttempt, itemID, id string, edit func(w WorkItemWriter, d discussion, c *Comment) (bool, error)) (saved ReachedThread, err error) {
	err = uc.change(ctx, actor, attempt, itemID, nil, func(w WorkItemWriter, d discussion) error {
		c, err := d.start(ctx, w, id, true)
		if err != nil {
			return err
		}
		changed, err := edit(w, d, &c)
		if err != nil {
			return err
		}
		if changed {
			if err := w.UpdateCommentThread(ctx, c); err != nil {
				return err
			}
			if c, err = d.start(ctx, w, c.ID, true); err != nil {
				return err
			}
		}
		saved, err = d.latestThread(ctx, w, c)
		return err
	})
	if err != nil {
		return ReachedThread{}, err
	}
	return saved, nil
}
