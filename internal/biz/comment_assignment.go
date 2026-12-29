package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
)

// CommentAssignment asks somebody to follow a comment up. It is independent of the thread, of the
// notification about it and of the work items created from the comment.
type CommentAssignment struct {
	Assignee NamedReference
	// AssignedBy is empty once the account is deleted.
	AssignedBy NamedReference
	AssignedAt time.Time
	// CompletedAt is nil while the follow-up is open.
	CompletedAt *time.Time
}

// assignmentWriter changes the assignments of comments.
type assignmentWriter interface {
	// SaveCommentAssignment stores a as the only assignment of c, and makes the assignee follow the
	// work item or page unless they stopped before.
	SaveCommentAssignment(ctx context.Context, c Comment, a CommentAssignment) error
	// CompleteCommentAssignment stores since when the assignment of c is done, nil for an open one.
	CompleteCommentAssignment(ctx context.Context, c Comment, at *time.Time) error
	// DeleteCommentAssignment ends the assignment of c, if there is one.
	DeleteCommentAssignment(ctx context.Context, c Comment) error
}

// followsUp reports whether the actor may complete the assignment of c and create work items
// from c: whoever may comment, and the assignee also without that.
func (d discussion) followsUp(c Comment) bool {
	return d.creates || c.Assignment != nil && c.Assignment.Assignee.ID == d.actor.UserID
}

// Assign makes the user with assigneeID the one who follows up the comment with id, instead of
// whoever it was before. Repeating it changes nothing, also a completed assignment. It needs
// CreateComment. It returns CommentAssigneeIneligible for anybody but a member with an
// enabled Staff identity who may view the subject, without telling why.
func (uc CommentUsecase) Assign(ctx context.Context, actor Actor, workspaceID string, on Subject, id, assigneeID string) (ReachedComment, error) {
	assigneeID = strings.ToLower(assigneeID)
	return uc.changeAssignment(ctx, actor, workspaceID, on, id, named(assigneeID), func(w WorkItemWriter, d discussion, c Comment) error {
		if err := d.require(ctx, w, d.creates); err != nil {
			return err
		}
		eligible, err := mentionable(ctx, w, d.about, []string{assigneeID})
		if err != nil {
			return err
		}
		if len(eligible) == 0 {
			return CommentAssigneeIneligible
		}
		if c.Assignment != nil && c.Assignment.Assignee.ID == assigneeID {
			return nil
		}
		a := CommentAssignment{Assignee: eligible[0], AssignedBy: NamedReference{ID: actor.UserID}, AssignedAt: time.Now().UTC()}
		if err := w.SaveCommentAssignment(ctx, c, a); err != nil {
			return err
		}
		event := d.event(c)
		event.AssigneeID = assigneeID
		if err := uc.announce(ctx, w, CommentAssignedEvent, event); err != nil {
			return err
		}
		return uc.tellHistory(ctx, w, CommentAssigned, d)
	})
}

// Unassign ends the assignment of the comment with id. Without one it changes nothing. It needs
// CreateComment.
func (uc CommentUsecase) Unassign(ctx context.Context, actor Actor, workspaceID string, on Subject, id string) (ReachedComment, error) {
	return uc.changeAssignment(ctx, actor, workspaceID, on, id, nil, func(w WorkItemWriter, d discussion, c Comment) error {
		if err := d.require(ctx, w, d.creates); err != nil || c.Assignment == nil {
			return err
		}
		if err := w.DeleteCommentAssignment(ctx, c); err != nil {
			return err
		}
		return uc.tellHistory(ctx, w, CommentUnassigned, d)
	})
}

// CompleteAssignment marks the assignment of the comment with id as done, or as open again.
// Repeating either changes nothing. It needs CreateComment or to be the assignee, and returns
// NotFound for a comment that nobody is assigned to.
func (uc CommentUsecase) CompleteAssignment(ctx context.Context, actor Actor, workspaceID string, on Subject, id string, completed bool) (ReachedComment, error) {
	return uc.changeAssignment(ctx, actor, workspaceID, on, id, nil, func(w WorkItemWriter, d discussion, c Comment) error {
		if err := d.require(ctx, w, d.followsUp(c)); err != nil {
			return err
		}
		if c.Assignment == nil {
			return NotFound
		}
		if completed == (c.Assignment.CompletedAt != nil) {
			return nil
		}
		var at *time.Time
		kind := CommentAssignmentReopened
		if completed {
			at, kind = new(time.Now().UTC()), CommentAssignmentCompleted
		}
		if err := w.CompleteCommentAssignment(ctx, c, at); err != nil {
			return err
		}
		return uc.tellHistory(ctx, w, kind, d)
	})
}

// changeAssignment has change work on the comment with id, with the actor and the other users
// locked, and returns the comment as it is then.
func (uc CommentUsecase) changeAssignment(ctx context.Context, actor Actor, workspaceID string, on Subject, id string, others []string, change func(w WorkItemWriter, d discussion, c Comment) error) (saved ReachedComment, err error) {
	err = uc.change(ctx, actor, newCommentAttempt(AuditCommentAssign, workspaceID, on, id), on, others, func(w WorkItemWriter, d discussion) error {
		c, err := d.comment(ctx, w, id, false)
		if err != nil {
			return err
		}
		if err := change(w, d, c); err != nil {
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

// commentAssigned tells the assignee, unless the assignment changed or ended meanwhile.
func (n Notifier) commentAssigned(ctx context.Context, eventID string, about CommentEvent) error {
	var c Comment
	err := n.Repo.WithNotificationSnapshot(ctx, func(r NotificationReader) (err error) {
		c, err = r.Comment(ctx, about.WorkspaceID, about.subject(), about.CommentID)
		return err
	})
	if err != nil || c.Assignment == nil || c.Assignment.Assignee.ID != about.AssigneeID || c.Assignment.CompletedAt != nil {
		return err
	}
	return n.Notify(ctx, about.source(CommentAssigned), eventID, claimsOf(AssignedCommentNotification, []string{about.AssigneeID}))
}

// SourceComment is the comment from which a work item was created. The comment may be deleted
// while its place in the thread is there. It is on the work item Item or the page Page, and the
// other one is empty.
type SourceComment struct {
	ID, ThreadID string
	Item         ItemReference
	Page         NamedReference
}

// ConvertedItem is a work item that was created from a comment.
type ConvertedItem struct{ CommentID, ItemID string }

// conversionReader reads which work items were created from comments.
type conversionReader interface {
	// ConvertedItems returns the work items created from the comments, the oldest conversion
	// first. It does not ask whether anybody may view them.
	ConvertedItems(ctx context.Context, commentIDs []string) ([]ConvertedItem, error)
	// CommentSource returns the comment from which the work item with id was created, or nil. Of its
	// work item or page it only tells the ID.
	CommentSource(ctx context.Context, workspaceID, id string) (*SourceComment, error)
}

// conversionWriter stores which work items were created from comments.
type conversionWriter interface {
	conversionReader
	// Conversion returns the ID of the work item that was created from c with the key. It returns
	// NotFound without one, and an empty ID once the work item is purged.
	Conversion(ctx context.Context, c Comment, key string) (itemID string, err error)
	InsertConversion(ctx context.Context, c Comment, key, itemID string) error
}

// convertedItems returns the work items that were created from the comments and that the actor
// may view now, by the ID of the comment.
func (d discussion) convertedItems(ctx context.Context, r discussionReader, commentIDs []string) (map[string][]ItemReference, error) {
	converted, err := r.ConvertedItems(ctx, commentIDs)
	if err != nil || len(converted) == 0 {
		return nil, err
	}
	ids := make([]string, len(converted))
	for n, c := range converted {
		ids[n] = c.ItemID
	}
	visible, err := r.ItemReferences(ctx, d.actor, d.about.within(), canonicalIDs(ids))
	if err != nil {
		return nil, err
	}
	found := map[string][]ItemReference{}
	for _, c := range converted {
		if n := slices.IndexFunc(visible, func(i ItemReference) bool { return i.ID == c.ItemID }); n >= 0 {
			found[c.CommentID] = append(found[c.CommentID], visible[n])
		}
	}
	return found, nil
}

// sourceComment returns the comment from which i was created, or nil without one or when the
// actor may not view its work item or page now.
func (i ReachedWorkItem) sourceComment(ctx context.Context, r itemDetailReader, actor Actor) (*SourceComment, error) {
	source, err := r.CommentSource(ctx, i.WorkspaceID, i.ID)
	if err != nil || source == nil {
		return nil, err
	}
	if source.Page.ID != "" {
		pages, err := visiblePages(ctx, r, actor, i.WorkspaceID, []string{source.Page.ID})
		if err != nil || len(pages) == 0 {
			return nil, err
		}
		source.Page.Name = pages[0].Title
		return source, nil
	}
	visible, err := r.ItemReferences(ctx, actor, i.WorkspaceID, []string{source.Item.ID})
	if err != nil || len(visible) == 0 {
		return nil, err
	}
	source.Item = visible[0]
	return source, nil
}

// Convert creates the work item that n describes from the comment with id, as
// WorkItemUsecase.Create does and with every failure of it, and links the two. Without a
// description it takes the body of the comment. References that lead nowhere at the new work
// item become words.
//
// The key belongs to one conversion of the comment: a repeated call with it creates nothing and
// returns the work item of the first one, whatever n says, or NotFound when the actor may not
// view that any more. Another key creates another work item. Convert needs a view of the
// comment and CreateComment, or to be the assignee, besides what the creation needs. It leaves
// the assignment, the thread and every notification as they are, and changes nothing at all
// when it fails.
func (uc CommentUsecase) Convert(ctx context.Context, actor Actor, workspaceID string, on Subject, id, key string, n NewWorkItem) (converted ReachedWorkItem, err error) {
	n, key = n.canonicalized(), strings.ToLower(key)
	n.losesReferences = true
	attempt := newCommentAttempt(AuditCommentConvert, workspaceID, on, id)
	attempt.Details["list_id"] = n.ListID
	defer func() { uc.Items.auditRefusal(ctx, attempt.AuditEvent, err) }()
	if err := requireBounded(n.CustomFields); err != nil {
		return ReachedWorkItem{}, err
	}
	err = uc.Items.Repo.WithWorkItemTransaction(ctx, func(w WorkItemWriter) error {
		workspace, err := lockAround(ctx, w, actor, workspaceID, n.ListID, n.people()...)
		if err != nil {
			return err
		}
		d, err := uc.open(ctx, w, actor, workspace.ID, on)
		if err != nil {
			return err
		}
		c, err := d.comment(ctx, w, id, false)
		if err != nil {
			return err
		}
		// The lock of the workspace is held, so a concurrent call with the key is over.
		former, err := w.Conversion(ctx, c, key)
		switch {
		case err == nil:
			converted, err = reachConverted(ctx, w, actor, workspace.ID, former)
			return err
		case !errors.Is(err, NotFound):
			return err
		}
		if err := d.require(ctx, w, d.followsUp(c)); err != nil {
			return err
		}
		if n.Description == nil {
			n.Description = &c.Body
		}
		created, err := uc.Items.create(ctx, w, actor, workspace.ID, n)
		if err != nil {
			return err
		}
		if err := w.InsertConversion(ctx, c, key, created.ID); err != nil {
			return err
		}
		if err := uc.tellHistory(ctx, w, CommentConverted, d); err != nil {
			return err
		}
		converted, err = created.detailed(ctx, w, actor)
		return err
	})
	if err != nil {
		return ReachedWorkItem{}, err
	}
	return converted, nil
}

// reachConverted returns the work item of a former conversion, or NotFound when it is purged or
// the actor may not view it.
func reachConverted(ctx context.Context, w WorkItemWriter, actor Actor, workspaceID, id string) (ReachedWorkItem, error) {
	if id == "" {
		return ReachedWorkItem{}, NotFound
	}
	i, err := w.WorkItem(ctx, workspaceID, id)
	if err != nil {
		return ReachedWorkItem{}, err
	}
	reached, err := reachWorkItem(ctx, w, actor, i)
	if err != nil {
		return ReachedWorkItem{}, err
	}
	return reached.detailed(ctx, w, actor)
}
