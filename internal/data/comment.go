package data

import (
	"context"
	"errors"
	"slices"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

// workItemComment is a row of work_item_comments, which holds the comments on pages too. RootID is
// NULL for the start of a thread, and one of ItemID and PageID always is.
type workItemComment struct {
	ID, WorkspaceID                 string
	ItemID, PageID                  *string
	RootID, AuthorID                *string
	Body                            string
	CreatedAt, UpdatedAt            time.Time
	DeletedAt, PinnedAt, ResolvedAt *time.Time
	ResolvedBy                      *string
	AutomationRunID                 *string
}

// commentsOn is SQL for the comments on a subject, with the workspace and its ID as parameters.
func commentsOn(on biz.Subject) string {
	if on.PageID != "" {
		return "comment.workspace_id = ? AND comment.page_id = ?"
	}
	return "comment.workspace_id = ? AND comment.item_id = ?"
}

type commentReaction struct{ CommentID, UserID, Reaction string }

// readComment is a comment with the names of its people and the number of its replies.
type readComment struct {
	Comment                  workItemComment `gorm:"embedded"`
	AuthorName, ResolverName *string
	Source                   automationSource `gorm:"embedded"`
	ReplyCount               int
	// The assignment has no AssigneeID without one.
	AssigneeID, AssigneeName, AssignedBy, AssignerName *string
	AssignedAt, CompletedAt                            *time.Time
}

func (row readComment) entity() biz.Comment {
	c := row.Comment
	threadID := c.ID
	if c.RootID != nil {
		threadID = *c.RootID
	}
	var assignment *biz.CommentAssignment
	if row.AssigneeID != nil {
		assignment = &biz.CommentAssignment{Assignee: biz.NamedReference{ID: *row.AssigneeID, Name: valueOf(row.AssigneeName)},
			AssignedBy: biz.NamedReference{ID: valueOf(row.AssignedBy), Name: valueOf(row.AssignerName)}, AssignedAt: *row.AssignedAt, CompletedAt: row.CompletedAt}
	}
	return biz.Comment{ID: c.ID, WorkspaceID: c.WorkspaceID, Subject: biz.Subject{ItemID: valueOf(c.ItemID), PageID: valueOf(c.PageID)}, ThreadID: threadID, Author: biz.NamedReference{ID: valueOf(c.AuthorID), Name: valueOf(row.AuthorName)},
		Automation: row.Source.of(c.AutomationRunID), Body: c.Body, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt, DeletedAt: c.DeletedAt, ReplyCount: row.ReplyCount, Assignment: assignment,
		CommentThreadState: biz.CommentThreadState{PinnedAt: c.PinnedAt, ResolvedAt: c.ResolvedAt, ResolvedBy: biz.NamedReference{ID: valueOf(c.ResolvedBy), Name: valueOf(row.ResolverName)}}}
}

// comments selects comments as "comment".
func comments(db *gorm.DB) *gorm.DB {
	return db.Table("work_item_comments AS comment").
		Select(`comment.*, author.name AS author_name, resolver.name AS resolver_name, ` + sourceColumns + `,
			assignment.assignee_id, assignee.name AS assignee_name, assignment.assigned_by, assigner.name AS assigner_name, assignment.assigned_at, assignment.completed_at,
			(SELECT count(*) FROM work_item_comments AS reply WHERE reply.root_id = comment.id) AS reply_count`).
		Joins("LEFT JOIN users AS author ON author.id = comment.author_id").
		Joins(sourceJoins("comment")).
		Joins("LEFT JOIN users AS resolver ON resolver.id = comment.resolved_by").
		Joins("LEFT JOIN comment_assignments AS assignment ON assignment.comment_id = comment.id").
		Joins("LEFT JOIN users AS assignee ON assignee.id = assignment.assignee_id").
		Joins("LEFT JOIN users AS assigner ON assigner.id = assignment.assigned_by")
}

func findComments(query *gorm.DB) ([]biz.Comment, error) {
	var rows []readComment
	err := query.Scan(&rows).Error
	found := make([]biz.Comment, len(rows))
	for n, row := range rows {
		found[n] = row.entity()
	}
	return found, err
}

// Comment implements biz.WorkItemSnapshot.
func (s *Store) Comment(ctx context.Context, workspaceID string, on biz.Subject, id string) (biz.Comment, error) {
	var row readComment
	err := comments(s.db.WithContext(ctx)).Where(commentsOn(on)+" AND comment.id = ?", workspaceID, on.SubjectID(), id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.Comment{}, biz.NotFound
	}
	return row.entity(), err
}

// CommentThreads implements biz.WorkItemSnapshot.
func (s *Store) CommentThreads(ctx context.Context, workspaceID string, on biz.Subject, after *biz.ThreadPosition, limit int) ([]biz.Comment, error) {
	query := comments(s.db.WithContext(ctx)).Where(commentsOn(on)+" AND comment.root_id IS NULL", workspaceID, on.SubjectID())
	if after != nil {
		query = query.Where("(comment.pinned_at IS NOT NULL, comment.created_at, comment.id) < (?::boolean, ?::timestamptz, ?::uuid)", after.Pinned, after.At, after.ID)
	}
	return findComments(query.Order("(comment.pinned_at IS NOT NULL) DESC, comment.created_at DESC, comment.id DESC").Limit(limit))
}

// RepliesAfter implements biz.WorkItemSnapshot.
func (s *Store) RepliesAfter(ctx context.Context, threadID string, after *biz.CommentPosition, limit int) ([]biz.Comment, error) {
	query := comments(s.db.WithContext(ctx)).Where("comment.root_id = ?", threadID)
	if after != nil {
		query = query.Where("(comment.created_at, comment.id) > (?::timestamptz, ?::uuid)", after.At, after.ID)
	}
	return findComments(query.Order("comment.created_at, comment.id").Limit(limit))
}

// RepliesBefore implements biz.WorkItemSnapshot.
func (s *Store) RepliesBefore(ctx context.Context, threadID string, before biz.CommentPosition, limit int) ([]biz.Comment, error) {
	found, err := findComments(comments(s.db.WithContext(ctx)).Where("comment.root_id = ?", threadID).
		Where("(comment.created_at, comment.id) < (?::timestamptz, ?::uuid)", before.At, before.ID).Order("comment.created_at DESC, comment.id DESC").Limit(limit))
	slices.Reverse(found)
	return found, err
}

// LatestReplies implements biz.WorkItemSnapshot.
func (s *Store) LatestReplies(ctx context.Context, threadIDs []string, limit int) ([]biz.Comment, error) {
	return findComments(comments(s.db.WithContext(ctx)).
		Joins(`JOIN LATERAL (SELECT id FROM work_item_comments WHERE root_id = comment.root_id ORDER BY created_at DESC, id DESC LIMIT ?) AS latest ON latest.id = comment.id`, limit).
		Where("comment.root_id = ANY(?::uuid[])", anyOf(threadIDs)).Order("comment.created_at, comment.id"))
}

// CommentReactions implements biz.WorkItemSnapshot.
func (s *Store) CommentReactions(ctx context.Context, userID string, commentIDs []string) (map[string][]biz.CommentReaction, error) {
	var rows []struct {
		CommentID, Reaction string
		Count               int
		Mine                bool
	}
	err := s.db.WithContext(ctx).Table("comment_reactions").Select("comment_id, reaction, count(*) AS count, bool_or(user_id = ?) AS mine", userID).
		Where("comment_id = ANY(?::uuid[])", anyOf(commentIDs)).Group("comment_id, reaction").Scan(&rows).Error
	found := map[string][]biz.CommentReaction{}
	for _, row := range rows {
		found[row.CommentID] = append(found[row.CommentID], biz.CommentReaction{Reaction: row.Reaction, Count: row.Count, Mine: row.Mine})
	}
	for _, reactions := range found {
		slices.SortFunc(reactions, func(a, b biz.CommentReaction) int {
			return slices.Index(biz.CommentReactionKinds, a.Reaction) - slices.Index(biz.CommentReactionKinds, b.Reaction)
		})
	}
	return found, err
}

// PeopleAroundComment implements biz.WorkItemSnapshot.
func (s *Store) PeopleAroundComment(ctx context.Context, workspaceID, id string) ([]string, error) {
	var ids []string
	err := s.db.WithContext(ctx).Raw(`WITH around AS (
			SELECT whole.id, whole.author_id, whole.resolved_by FROM work_item_comments AS named
			JOIN work_item_comments AS whole ON whole.id IN (named.id, named.root_id)
			WHERE named.workspace_id = ? AND named.id = ?
		)
		SELECT author_id FROM around WHERE author_id IS NOT NULL
		UNION SELECT resolved_by FROM around WHERE resolved_by IS NOT NULL
		UNION SELECT user_id FROM comment_reactions WHERE comment_id IN (SELECT id FROM around)
		UNION SELECT user_id FROM reminders WHERE comment_id IN (SELECT id FROM around)
		UNION SELECT assignee_id FROM comment_assignments WHERE comment_id IN (SELECT id FROM around)
		UNION SELECT assigned_by FROM comment_assignments WHERE comment_id IN (SELECT id FROM around) AND assigned_by IS NOT NULL
		UNION SELECT user_id FROM notifications WHERE comment_id IN (SELECT id FROM around)
		UNION SELECT actor_id FROM notifications WHERE comment_id IN (SELECT id FROM around) AND actor_id IS NOT NULL`, workspaceID, id).Scan(&ids).Error
	return ids, err
}

func (w workspaceWriter) Comment(ctx context.Context, workspaceID string, on biz.Subject, id string) (biz.Comment, error) {
	return (&Store{db: w.tx}).Comment(ctx, workspaceID, on, id)
}

func (w workspaceWriter) CommentThreads(ctx context.Context, workspaceID string, on biz.Subject, after *biz.ThreadPosition, limit int) ([]biz.Comment, error) {
	return (&Store{db: w.tx}).CommentThreads(ctx, workspaceID, on, after, limit)
}

func (w workspaceWriter) RepliesAfter(ctx context.Context, threadID string, after *biz.CommentPosition, limit int) ([]biz.Comment, error) {
	return (&Store{db: w.tx}).RepliesAfter(ctx, threadID, after, limit)
}

func (w workspaceWriter) RepliesBefore(ctx context.Context, threadID string, before biz.CommentPosition, limit int) ([]biz.Comment, error) {
	return (&Store{db: w.tx}).RepliesBefore(ctx, threadID, before, limit)
}

func (w workspaceWriter) LatestReplies(ctx context.Context, threadIDs []string, limit int) ([]biz.Comment, error) {
	return (&Store{db: w.tx}).LatestReplies(ctx, threadIDs, limit)
}

func (w workspaceWriter) CommentReactions(ctx context.Context, userID string, commentIDs []string) (map[string][]biz.CommentReaction, error) {
	return (&Store{db: w.tx}).CommentReactions(ctx, userID, commentIDs)
}

func (w workspaceWriter) PeopleAroundComment(ctx context.Context, workspaceID, id string) ([]string, error) {
	return (&Store{db: w.tx}).PeopleAroundComment(ctx, workspaceID, id)
}

func (w workspaceWriter) InsertComment(ctx context.Context, c biz.Comment) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: c.WorkspaceID, EventGroup: "comment", ResourceID: c.ID, Action: "created", ItemID: c.ItemID, PageID: c.PageID})
	tx := w.tx.WithContext(ctx)
	recordOf(tx).noteDiscussion(c.Subject)
	row := workItemComment{ID: c.ID, WorkspaceID: c.WorkspaceID, ItemID: nullable(c.ItemID), PageID: nullable(c.PageID), AuthorID: nullable(c.Author.ID), AutomationRunID: nullable(c.Automation.RunID), Body: c.Body, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt}
	if c.ThreadID != c.ID {
		row.RootID = &c.ThreadID
	}
	if err := tx.Create(&row).Error; err != nil {
		return err
	}
	if c.Author.ID == "" {
		return nil
	}
	return follow(tx, c.WorkspaceID, c.Subject, c.Author.ID)
}

// updateComment stores changes of the columns of c.
func (w workspaceWriter) updateComment(ctx context.Context, c biz.Comment, changes map[string]any) error {
	tx := w.tx.WithContext(ctx)
	recordOf(tx).noteDiscussion(c.Subject)
	return tx.Model(&workItemComment{}).Where("workspace_id = ? AND id = ?", c.WorkspaceID, c.ID).UpdateColumns(changes).Error
}

func (w workspaceWriter) UpdateCommentBody(ctx context.Context, c biz.Comment) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: c.WorkspaceID, EventGroup: "comment", ResourceID: c.ID, Action: "updated", ItemID: c.ItemID, PageID: c.PageID})
	return w.updateComment(ctx, c, map[string]any{"body": c.Body, "updated_at": nextUpdate()})
}

func (w workspaceWriter) UpdateCommentThread(ctx context.Context, c biz.Comment) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: c.WorkspaceID, EventGroup: "comment", ResourceID: c.ID, Action: "thread_updated", ItemID: c.ItemID, PageID: c.PageID})
	return w.updateComment(ctx, c, map[string]any{"pinned_at": c.PinnedAt, "resolved_at": c.ResolvedAt, "resolved_by": nullable(c.ResolvedBy.ID)})
}

func (w workspaceWriter) EmptyComment(ctx context.Context, c biz.Comment) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: c.WorkspaceID, EventGroup: "comment", ResourceID: c.ID, Action: "deleted", ItemID: c.ItemID, PageID: c.PageID})
	if err := w.tx.WithContext(ctx).Where("comment_id = ?", c.ID).Delete(&commentReaction{}).Error; err != nil {
		return err
	}
	if err := w.DeleteCommentAssignment(ctx, c); err != nil {
		return err
	}
	if err := w.dropNotifications(ctx, c); err != nil {
		return err
	}
	return w.updateComment(ctx, c, map[string]any{"body": "", "author_id": nil, "automation_run_id": nil, "pinned_at": nil, "deleted_at": c.DeletedAt, "updated_at": nextUpdate()})
}

// dropNotifications deletes the notifications about c and tells their recipients.
func (w workspaceWriter) dropNotifications(ctx context.Context, c biz.Comment) error {
	tx := w.tx.WithContext(ctx)
	var recipients []string
	if err := tx.Raw("DELETE FROM notifications WHERE comment_id = ? RETURNING user_id", c.ID).Scan(&recipients).Error; err != nil {
		return err
	}
	recordOf(tx).noteInboxes(recipients...)
	return nil
}

func (w workspaceWriter) DeleteComment(ctx context.Context, c biz.Comment, requestedID string) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: c.WorkspaceID, EventGroup: "comment", ResourceID: requestedID, Action: "deleted", ItemID: c.ItemID, PageID: c.PageID})
	if err := w.dropNotifications(ctx, c); err != nil {
		return err
	}
	tx := w.tx.WithContext(ctx)
	recordOf(tx).noteDiscussion(c.Subject)
	return tx.Where("workspace_id = ? AND id = ?", c.WorkspaceID, c.ID).Delete(&workItemComment{}).Error
}

func (w workspaceWriter) SaveReaction(ctx context.Context, c biz.Comment, userID, reaction string, chosen bool) error {
	tx, row := w.tx.WithContext(ctx), commentReaction{c.ID, userID, reaction}
	recordOf(tx).noteDiscussion(c.Subject)
	if chosen {
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error
	}
	return tx.Where("comment_id = ? AND user_id = ? AND reaction = ?", c.ID, userID, reaction).Delete(&commentReaction{}).Error
}
