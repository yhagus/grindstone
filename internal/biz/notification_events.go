package biz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// Handlers returns the consumers of the outbox events that notify people, by kind. The ID of the
// event is the key of its notifications, so an event that arrives twice has one effect.
func (n Notifier) Handlers() map[string]OutboxHandler {
	return map[string]OutboxHandler{
		WorkItemChangedEvent: handlerOf(n.workItemChanged),
		CommentCreatedEvent:  handlerOf(n.commentCreated),
		CommentEditedEvent:   handlerOf(n.commentEdited),
		CommentResolvedEvent: handlerOf(n.commentResolved),
		CommentAssignedEvent: handlerOf(n.commentAssigned),
		// Its notifications went with the comment.
		CommentDeletedEvent: func(context.Context, OutboxEvent) error { return nil },
	}
}

// handlerOf returns a handler that reads the payload of the event for handle.
func handlerOf[P any](handle func(ctx context.Context, eventID string, about P) error) OutboxHandler {
	return func(ctx context.Context, e OutboxEvent) error {
		var about P
		if json.Unmarshal(e.Payload, &about) != nil {
			return fmt.Errorf("unreadable payload: %w", ErrUndeliverable)
		}
		err := handle(ctx, e.ID, about)
		if errors.Is(err, NotFound) {
			// What the event is about is gone or in the Trash.
			return nil
		}
		return err
	}
}

func claimsOf(kind NotificationKind, userIDs []string, fields ...string) []NotificationClaim {
	claims := make([]NotificationClaim, len(userIDs))
	for i, id := range userIDs {
		claims[i] = NotificationClaim{UserID: id, Kind: kind, Fields: fields}
	}
	return claims
}

// mentioned makes those of the users with ids who may view i follow it, and returns their
// claims.
func (n Notifier) mentioned(ctx context.Context, i WorkItem, ids []string, fields ...string) ([]NotificationClaim, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var viewers []string
	err := n.Repo.WithNotificationSnapshot(ctx, func(r NotificationReader) error {
		people, err := mentionable(ctx, r, i, ids)
		for _, p := range people {
			viewers = append(viewers, p.ID)
		}
		return err
	})
	if err != nil || len(viewers) == 0 {
		return nil, err
	}
	return claimsOf(MentionNotification, viewers, fields...), n.Repo.FollowMentioned(ctx, i.WorkspaceID, i.ID, viewers)
}

// workItemChanged tells the new assignees, those whom the description mentions now, and the
// followers about an entry in the history.
func (n Notifier) workItemChanged(ctx context.Context, eventID string, about WorkItemEvent) error {
	var i WorkItem
	var entry WorkItemActivity
	var followers []string
	err := n.Repo.WithNotificationSnapshot(ctx, func(r NotificationReader) (err error) {
		if entry, err = r.Activity(ctx, about.WorkspaceID, about.ItemID, about.ActivityID); err != nil {
			return err
		}
		if i, err = r.WorkItem(ctx, about.WorkspaceID, about.ItemID); err != nil {
			return err
		}
		followers, err = r.Followers(ctx, i.ID)
		return err
	})
	if err != nil {
		return err
	}
	switch entry.Kind {
	case ItemCommented, CommentDeleted, ThreadResolved:
		return nil // The event of the comment tells more.
	case CommentAssigned, CommentUnassigned, CommentAssignmentCompleted, CommentAssignmentReopened, CommentConverted:
		return nil // Only an assignee hears of a follow-up, by the event of the comment.
	}
	var claims []NotificationClaim
	var changed, mentions []string
	kind := SubscribedNotification
	for _, c := range entry.Changes {
		changed = append(changed, c.Identity())
		switch c.Identity() {
		case AssigneesField:
			added := without(storedReferenceIDs(c.After), storedReferenceIDs(c.Before))
			// Who lost the assignment meanwhile has nothing to do any more.
			added = slices.DeleteFunc(added, func(id string) bool { return !slices.Contains(referenceIDs(i.assigned()), id) })
			claims = append(claims, claimsOf(AssignedItemNotification, added, AssigneesField)...)
		case DescriptionField:
			before, _ := c.Before.(string)
			after, _ := c.After.(string)
			mentions = addedReferences(before, after).mentions
		case StatusItemField:
			kind = StatusNotification
		}
	}
	mentioned, err := n.mentioned(ctx, i, mentions, DescriptionField)
	if err != nil {
		return err
	}
	claims = append(claims, mentioned...)
	if entry.Kind != ItemCreated {
		// Every other kind says something without its fields.
		if entry.Kind != ItemUpdated {
			changed = nil
		}
		claims = append(claims, claimsOf(kind, followers, changed...)...)
	}
	source := NotificationSource{WorkspaceID: i.WorkspaceID, ItemID: i.ID, ActivityID: entry.ID, Change: entry.Kind, ActorID: entry.Actor.ID}
	return n.Notify(ctx, source, eventID, claims)
}

func (e CommentEvent) source(change ActivityKind) NotificationSource {
	return NotificationSource{WorkspaceID: e.WorkspaceID, ItemID: e.ItemID, CommentID: e.CommentID, ThreadID: e.ThreadID, Change: change, ActorID: e.ActorID}
}

// item returns the work item of the event and its followers.
func (e CommentEvent) item(ctx context.Context, r NotificationReader) (i WorkItem, followers []string, err error) {
	if i, err = r.WorkItem(ctx, e.WorkspaceID, e.ItemID); err != nil {
		return WorkItem{}, nil, err
	}
	followers, err = r.Followers(ctx, i.ID)
	return i, followers, err
}

// commentCreated tells those whom the comment mentions, the followers who wrote in its thread,
// and the other followers.
func (n Notifier) commentCreated(ctx context.Context, eventID string, about CommentEvent) error {
	var i WorkItem
	var followers, authors []string
	err := n.Repo.WithNotificationSnapshot(ctx, func(r NotificationReader) (err error) {
		if i, followers, err = about.item(ctx, r); err != nil || about.ThreadID == about.CommentID {
			return err
		}
		authors, err = r.ThreadAuthors(ctx, about.ThreadID)
		return err
	})
	if err != nil {
		return err
	}
	claims, err := n.mentioned(ctx, i, about.MentionedIDs)
	if err != nil {
		return err
	}
	replied := slices.DeleteFunc(authors, func(id string) bool { return !slices.Contains(followers, id) })
	claims = slices.Concat(claims, claimsOf(ReplyNotification, replied), claimsOf(SubscribedNotification, followers))
	return n.Notify(ctx, about.source(ItemCommented), eventID, claims)
}

// commentEdited tells those whom only the new text mentions.
func (n Notifier) commentEdited(ctx context.Context, eventID string, about CommentEvent) error {
	if len(about.MentionedIDs) == 0 {
		return nil
	}
	var i WorkItem
	err := n.Repo.WithNotificationSnapshot(ctx, func(r NotificationReader) (err error) {
		i, _, err = about.item(ctx, r)
		return err
	})
	if err != nil {
		return err
	}
	claims, err := n.mentioned(ctx, i, about.MentionedIDs)
	if err != nil {
		return err
	}
	return n.Notify(ctx, about.source(ItemCommented), eventID, claims)
}

// commentResolved tells the followers.
func (n Notifier) commentResolved(ctx context.Context, eventID string, about CommentEvent) error {
	var followers []string
	err := n.Repo.WithNotificationSnapshot(ctx, func(r NotificationReader) (err error) {
		_, followers, err = about.item(ctx, r)
		return err
	})
	if err != nil {
		return err
	}
	return n.Notify(ctx, about.source(ThreadResolved), eventID, claimsOf(SubscribedNotification, followers))
}
