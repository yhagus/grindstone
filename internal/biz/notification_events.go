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
		WorkItemChangedEvent:     handlerOf(n.workItemChanged),
		CommentCreatedEvent:      handlerOf(n.commentCreated),
		CommentEditedEvent:       handlerOf(n.commentEdited),
		CommentResolvedEvent:     handlerOf(n.commentResolved),
		CommentAssignedEvent:     handlerOf(n.commentAssigned),
		PageMentionedEvent:       handlerOf(n.pageMentioned),
		ApprovalOpenedEvent:      handlerOf(n.approvalOpened),
		ApprovalDecidedEvent:     handlerOf(n.approvalDecided),
		ApprovalInvalidatedEvent: handlerOf(n.approvalInvalidated),
		IntakeReviewedEvent:      handlerOf(n.intakeReviewed),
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

// mentioned makes those of the users with ids who may view the subject, and one of the fields if there are
// any, follow it, and returns their claims.
func (n Notifier) mentioned(ctx context.Context, in placeOfTexts, ids []string, fields ...string) ([]NotificationClaim, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var viewers []string
	err := n.Repo.WithNotificationSnapshot(ctx, func(r NotificationReader) error {
		people, err := mentionable(ctx, r, in, ids)
		if err != nil || len(people) == 0 {
			return err
		}
		_, permits, err := NotificationSource{WorkspaceID: in.within(), Subject: in.subject()}.permits(ctx, r)
		if err != nil {
			return err
		}
		for _, p := range people {
			if permits(NotificationClaim{UserID: p.ID, Fields: fields}) {
				viewers = append(viewers, p.ID)
			}
		}
		return nil
	})
	if err != nil || len(viewers) == 0 {
		return nil, err
	}
	return claimsOf(MentionNotification, viewers, fields...), n.Repo.FollowMentioned(ctx, in.within(), in.subject(), viewers)
}

// followingClaims tells each of the followers about entry as news of the work item. It leaves out
// the changed fields that own returns for them, about which they have a more specific claim: when
// they muted that, the field does not come back under another name.
func followingClaims(entry WorkItemActivity, followers []string, own func(userID string) []string) []NotificationClaim {
	if entry.Kind != ItemUpdated && entry.Kind != ItemTransitioned {
		// Every other kind says something without its fields.
		return claimsOf(SubscribedNotification, followers)
	}
	changed := make([]string, len(entry.Changes))
	for i, c := range entry.Changes {
		changed[i] = c.Identity()
	}
	var claims []NotificationClaim
	for _, id := range followers {
		if rest := without(changed, own(id)); len(rest) > 0 {
			// What is left of a transition is a change like any other.
			claims = append(claims, NotificationClaim{UserID: id, Kind: SubscribedNotification, Fields: rest, Change: ItemUpdated})
		}
	}
	return claims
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
		followers, err = r.Followers(ctx, i.subject())
		return err
	})
	if err != nil {
		return err
	}
	switch entry.Kind {
	case ItemCommented, CommentDeleted, ThreadResolved, ThreadReopened:
		return nil // What concerns anybody comes with the event of the comment.
	case CommentAssigned, CommentUnassigned, CommentAssignmentCompleted, CommentAssignmentReopened, CommentConverted:
		return nil // Only an assignee hears of a follow-up, by the event of the comment.
	case ApprovalRequested, ApprovalGranted, ApprovalRejected, ApprovalWithdrawn, ApprovalInvalidated:
		return nil // Reviewers and who asked hear of a review, by the event of the request.
	}
	var claims []NotificationClaim
	var assigned, mentions, moved []string
	for _, c := range entry.Changes {
		switch c.Identity() {
		case AssigneesField:
			assigned = without(storedReferenceIDs(c.After), storedReferenceIDs(c.Before))
			// Who lost the assignment meanwhile has nothing to do any more.
			current := slices.DeleteFunc(slices.Clone(assigned), func(id string) bool { return !slices.Contains(referenceIDs(i.assigned()), id) })
			claims = append(claims, claimsOf(AssignedItemNotification, current, AssigneesField)...)
		case DescriptionField:
			before, _ := c.Before.(string)
			after, _ := c.After.(string)
			mentions = canonicalIDs(addedReferences(before, after).mentions)
		case StatusItemField:
			moved = []string{StatusItemField}
		}
	}
	mentioned, err := n.mentioned(ctx, i, mentions, DescriptionField)
	if err != nil {
		return err
	}
	claims = append(claims, mentioned...)
	if entry.Kind != ItemCreated && entry.Kind != ItemCreatedBySchedule {
		if len(moved) > 0 {
			claims = append(claims, claimsOf(StatusNotification, followers)...)
		}
		claims = append(claims, followingClaims(entry, followers, func(userID string) []string {
			own := slices.Clone(moved)
			if slices.Contains(assigned, userID) {
				own = append(own, AssigneesField)
			}
			if slices.Contains(mentions, userID) {
				own = append(own, DescriptionField)
			}
			return own
		})...)
	}
	source := NotificationSource{WorkspaceID: i.WorkspaceID, Subject: i.subject(), ActivityID: entry.ID, Change: entry.Kind, ActorID: entry.Actor.ID, RunID: entry.Automation.RunID}
	return n.Notify(ctx, source, eventID, claims)
}

func (e CommentEvent) subject() Subject { return Subject{ItemID: e.ItemID, PageID: e.PageID} }

func (e CommentEvent) source(change ActivityKind) NotificationSource {
	return NotificationSource{WorkspaceID: e.WorkspaceID, Subject: e.subject(), CommentID: e.CommentID, ThreadID: e.ThreadID, Change: change, ActorID: e.ActorID, RunID: e.RunID}
}

// place returns the subject of the event and its followers.
func (e CommentEvent) place(ctx context.Context, r NotificationReader) (in placeOfTexts, followers []string, err error) {
	if e.PageID != "" {
		in, err = r.Page(ctx, e.WorkspaceID, e.PageID)
	} else {
		in, err = r.WorkItem(ctx, e.WorkspaceID, e.ItemID)
	}
	if err != nil {
		return nil, nil, err
	}
	followers, err = r.Followers(ctx, e.subject())
	return in, followers, err
}

// commentCreated tells those whom the comment mentions, the followers who wrote in its thread,
// and the other followers.
func (n Notifier) commentCreated(ctx context.Context, eventID string, about CommentEvent) error {
	var in placeOfTexts
	var followers, authors []string
	err := n.Repo.WithNotificationSnapshot(ctx, func(r NotificationReader) (err error) {
		if in, followers, err = about.place(ctx, r); err != nil || about.ThreadID == about.CommentID {
			return err
		}
		authors, err = r.ThreadAuthors(ctx, about.ThreadID)
		return err
	})
	if err != nil {
		return err
	}
	claims, err := n.mentioned(ctx, in, about.MentionedIDs)
	if err != nil {
		return err
	}
	replied := slices.DeleteFunc(authors, func(id string) bool { return !slices.Contains(followers, id) })
	// Whoever muted a mention or a reply does not get it as news of the subject instead.
	others := without(followers, slices.Concat(canonicalIDs(about.MentionedIDs), replied))
	claims = slices.Concat(claims, claimsOf(ReplyNotification, replied), claimsOf(SubscribedNotification, others))
	return n.Notify(ctx, about.source(ItemCommented), eventID, claims)
}

// commentEdited tells those whom only the new text mentions.
func (n Notifier) commentEdited(ctx context.Context, eventID string, about CommentEvent) error {
	if len(about.MentionedIDs) == 0 {
		return nil
	}
	var in placeOfTexts
	err := n.Repo.WithNotificationSnapshot(ctx, func(r NotificationReader) (err error) {
		in, _, err = about.place(ctx, r)
		return err
	})
	if err != nil {
		return err
	}
	claims, err := n.mentioned(ctx, in, about.MentionedIDs)
	if err != nil {
		return err
	}
	return n.Notify(ctx, about.source(ItemCommented), eventID, claims)
}

// commentResolved tells the followers.
func (n Notifier) commentResolved(ctx context.Context, eventID string, about CommentEvent) error {
	var followers []string
	err := n.Repo.WithNotificationSnapshot(ctx, func(r NotificationReader) (err error) {
		_, followers, err = about.place(ctx, r)
		return err
	})
	if err != nil {
		return err
	}
	return n.Notify(ctx, about.source(ThreadResolved), eventID, claimsOf(SubscribedNotification, followers))
}

// approvalOpened asks everybody who can review the step now to decide, unless it is over already.
func (n Notifier) approvalOpened(ctx context.Context, eventID string, about ApprovalEvent) error {
	var submitterID string
	var reviewers []string
	err := n.Repo.WithNotificationSnapshot(ctx, func(r NotificationReader) error {
		found, err := r.ApprovalRequests(ctx, about.WorkspaceID, ApprovalQuery{IDs: []string{about.RequestID}})
		if err != nil {
			return err
		}
		if len(found) == 0 {
			return NotFound
		}
		request := found[0]
		if latest := request.Latest; latest.State != SubmissionPending || latest.Number != about.Submission || latest.openStep() != about.Step {
			return nil
		}
		i, err := r.WorkItem(ctx, about.WorkspaceID, about.ItemID)
		if err != nil {
			return err
		}
		panel, err := readPanel(ctx, r, i, request.Requester.ID, request.Latest.SubmittedBy.ID)
		submitterID, reviewers = request.Latest.SubmittedBy.ID, panel.reviewers(request.Latest.Steps[about.Step])
		return err
	})
	if err != nil {
		return err
	}
	source := about.source(ApprovalRequested, submitterID)
	source.Step = &about.Step
	return n.Notify(ctx, source, eventID, claimsOf(ReviewNotification, reviewers))
}

// approvalDecided tells those who asked for the approval.
func (n Notifier) approvalDecided(ctx context.Context, eventID string, about ApprovalEvent) error {
	return n.Notify(ctx, about.source(about.Change, about.ActorID), eventID, claimsOf(ReviewedNotification, about.RecipientIDs))
}

// approvalInvalidated tells everybody who decided about the submission, and those who could decide in the
// step that was open. It says neither which field changed nor how: the request shows that to
// whom the field shows.
func (n Notifier) approvalInvalidated(ctx context.Context, eventID string, about ApprovalEvent) error {
	var reviewers []string
	err := n.Repo.WithNotificationSnapshot(ctx, func(r NotificationReader) error {
		i, err := r.WorkItem(ctx, about.WorkspaceID, about.ItemID)
		if err != nil {
			return err
		}
		requests, err := r.ApprovalRequests(ctx, about.WorkspaceID, ApprovalQuery{IDs: []string{about.RequestID}})
		if err != nil {
			return err
		}
		// There can be a later submission by now.
		submissions, err := r.ApprovalSubmissions(ctx, about.RequestID, about.Submission+1, 1)
		if err != nil {
			return err
		}
		if len(requests) == 0 || len(submissions) == 0 {
			return NotFound
		}
		ended := submissions[0]
		for _, d := range ended.Decisions {
			reviewers = append(reviewers, d.Reviewer.ID)
		}
		open := ended.openStep()
		if open == len(ended.Steps) {
			return nil
		}
		panel, err := readPanel(ctx, r, i, requests[0].Requester.ID, ended.SubmittedBy.ID)
		reviewers = append(reviewers, panel.reviewers(ended.Steps[open])...)
		return err
	})
	if err != nil {
		return err
	}
	return n.Notify(ctx, about.source(ApprovalInvalidated, about.ActorID), eventID, claimsOf(OutdatedNotification, canonicalIDs(reviewers)))
}

// pageMentioned tells those whom the text of a page newly mentions.
func (n Notifier) pageMentioned(ctx context.Context, eventID string, about PageMentionEvent) error {
	var page Page
	err := n.Repo.WithNotificationSnapshot(ctx, func(r NotificationReader) (err error) {
		page, err = r.Page(ctx, about.WorkspaceID, about.PageID)
		return err
	})
	if err != nil {
		return err
	}
	claims, err := n.mentioned(ctx, page, about.MentionedIDs)
	if err != nil {
		return err
	}
	return n.Notify(ctx, NotificationSource{WorkspaceID: page.WorkspaceID, Subject: page.subject(), ActorID: about.ActorID}, eventID, claims)
}

// intakeReviewed tells the author of a request what the reviewers wrote or decided, and those reviewers who
// took part before what the author wrote. The other changes of status are news only for the queue.
func (n Notifier) intakeReviewed(ctx context.Context, eventID string, about intakeReviewPayload) error {
	kind := IntakeDecidedNotification
	switch about.Kind {
	case IntakeAsked, IntakeAnswered, intakeMessaged:
		kind = IntakeMessageNotification
	case IntakeMarkedDuplicate, IntakeRejected, IntakeReopened, IntakeAccepted:
	default:
		return nil
	}
	var q IntakeRequest
	var reviewers []string
	err := n.Repo.WithNotificationSnapshot(ctx, func(r NotificationReader) (err error) {
		if q, err = r.IntakeRequest(ctx, about.WorkspaceID, about.RequestID); err != nil {
			return err
		}
		reviewers, err = r.IntakeReviewers(ctx, q.WorkspaceID, q.ID)
		return err
	})
	if err != nil {
		return err
	}
	told := named(q.SubmittedBy.ID)
	if about.ActorID == q.SubmittedBy.ID {
		told = without(reviewers, told)
	}
	return n.Notify(ctx, NotificationSource{WorkspaceID: q.WorkspaceID, RequestID: q.ID, ActorID: about.ActorID}, eventID, claimsOf(kind, told))
}
