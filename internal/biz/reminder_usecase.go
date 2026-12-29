package biz

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ReminderRepo stores the reminders of members until their membership ends.
type ReminderRepo interface {
	WithInboxSnapshot(context.Context, func(InboxSnapshot) error) error
	WithReminderTransaction(context.Context, func(ReminderWriter) error) error
}

// ReminderWriter changes reminders inside one transaction, after LockForChange for their owner.
// That lock also lets a change and the delivery of a reminder happen only one after the other.
type ReminderWriter interface {
	workspaceLocker
	// WorkItem returns the work item with id, or NotFound.
	WorkItem(ctx context.Context, workspaceID, id string) (WorkItem, error)
	PageAccessReader
	// Comment is that of commentReader.
	Comment(ctx context.Context, workspaceID string, on Subject, id string) (Comment, error)
	// Reminder returns the reminder with id that the user has in the workspace, or NotFound.
	Reminder(ctx context.Context, workspaceID, userID, id string) (Reminder, error)
	InsertReminder(ctx context.Context, r Reminder) error
	// UpdateReminder stores the note, the time and the source of r.
	UpdateReminder(ctx context.Context, r Reminder) error
	DeleteReminder(ctx context.Context, r Reminder) error
	// IsDue reports whether the moment of r is there. Every worker asks the same clock.
	IsDue(ctx context.Context, r Reminder) (bool, error)
	// MarkDelivered says that r is in the inbox.
	MarkDelivered(ctx context.Context, r Reminder) error
	// Notifications stores notifications in the same transaction.
	Notifications() NotificationRepo
}

// ReminderUsecase keeps the reminders of the actor. Its operations return NotFound to anyone who
// is not a member and for a reminder of somebody else. A reminder is personal and secret, so
// neither the audit trail nor the history of its source records it.
type ReminderUsecase struct {
	Repo ReminderRepo
}

// ReminderTarget names the source of a reminder, and nothing when it is empty. A comment
// needs its work item or page.
type ReminderTarget struct {
	Subject
	CommentID string
}

// ReminderPatch holds the changes of a reminder. Nil leaves a part as it is.
type ReminderPatch struct {
	Note                *string
	LocalTime, TimeZone *string
	Source              *ReminderTarget
}

// Pending returns limit reminders of the actor that did not arrive yet after the cursor, or the
// first ones when that is empty, and the cursor of the next page, empty on the last one. It
// returns UnknownCursor.
func (uc ReminderUsecase) Pending(ctx context.Context, actor Actor, workspaceID, cursor string, limit int) (reminders []ShownReminder, next string, err error) {
	var after *ReminderPosition
	if cursor != "" {
		c, err := readPlaceCursor[reminderCursor](cursor)
		if err != nil {
			return nil, "", err
		}
		after = new(ReminderPosition(c))
	}
	err = uc.Repo.WithInboxSnapshot(ctx, func(r InboxSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		found, err := r.PendingReminders(ctx, workspace.ID, actor.UserID, after, limit+1)
		if err != nil {
			return err
		}
		if len(found) > limit {
			found = found[:limit]
			next = writePlaceCursor(reminderCursor(found[limit-1].position()))
		}
		reminders, err = showReminders(ctx, r, actor, workspace.ID, found)
		return err
	})
	if err != nil {
		return nil, "", err
	}
	return reminders, next, nil
}

// Create sets a reminder. It returns UnknownTimeZone, InvalidReminderTime for a moment that is
// over, and UnknownReminderSource for what the actor may not view.
func (uc ReminderUsecase) Create(ctx context.Context, actor Actor, workspaceID string, patch ReminderPatch) (ShownReminder, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return ShownReminder{}, err
	}
	r := Reminder{ID: id.String(), UserID: actor.UserID, CreatedAt: time.Now().UTC()}
	return uc.save(ctx, actor, workspaceID, r.ID, func(w ReminderWriter, workspaceID string) error {
		r.WorkspaceID = workspaceID
		if err := patch.apply(ctx, w, actor, &r); err != nil {
			return err
		}
		return w.InsertReminder(ctx, r)
	})
}

// Update changes a reminder that did not arrive yet. It returns ReminderDelivered for any other,
// and fails as Create does.
func (uc ReminderUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch ReminderPatch) (ShownReminder, error) {
	return uc.save(ctx, actor, workspaceID, id, func(w ReminderWriter, workspaceID string) error {
		r, err := pendingReminder(ctx, w, actor, workspaceID, id)
		if err != nil {
			return err
		}
		if err := patch.apply(ctx, w, actor, &r); err != nil {
			return err
		}
		return w.UpdateReminder(ctx, r)
	})
}

// Cancel removes a reminder, so it never arrives. It returns ReminderDelivered when it did.
func (uc ReminderUsecase) Cancel(ctx context.Context, actor Actor, workspaceID, id string) error {
	return uc.change(ctx, actor, workspaceID, func(w ReminderWriter, workspaceID string) error {
		r, err := pendingReminder(ctx, w, actor, workspaceID, id)
		if err != nil {
			return err
		}
		return w.DeleteReminder(ctx, r)
	})
}

// change runs fn in a transaction for a member.
func (uc ReminderUsecase) change(ctx context.Context, actor Actor, workspaceID string, fn func(w ReminderWriter, workspaceID string) error) error {
	return uc.Repo.WithReminderTransaction(ctx, func(w ReminderWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		return fn(w, workspace.ID)
	})
}

// save is change for the reminder with id, which it returns as it is after that.
func (uc ReminderUsecase) save(ctx context.Context, actor Actor, workspaceID, id string, fn func(w ReminderWriter, workspaceID string) error) (saved ShownReminder, err error) {
	if err := uc.change(ctx, actor, workspaceID, fn); err != nil {
		return ShownReminder{}, err
	}
	err = uc.Repo.WithInboxSnapshot(ctx, func(r InboxSnapshot) error {
		found, err := r.Reminders(ctx, workspaceID, actor.UserID, []string{id})
		if err != nil {
			return err
		}
		if len(found) == 0 {
			return NotFound
		}
		shown, err := showReminders(ctx, r, actor, found[0].WorkspaceID, found)
		if err != nil {
			return err
		}
		saved = shown[0]
		return nil
	})
	return saved, err
}

// pendingReminder returns the reminder with id of the actor. It returns NotFound, and
// ReminderDelivered when it is in the inbox.
func pendingReminder(ctx context.Context, w ReminderWriter, actor Actor, workspaceID, id string) (Reminder, error) {
	r, err := w.Reminder(ctx, workspaceID, actor.UserID, id)
	if err != nil {
		return Reminder{}, err
	}
	if r.DeliveredAt != nil {
		return Reminder{}, ReminderDelivered
	}
	return r, nil
}

// apply changes r after it checked each part that patch names.
func (patch ReminderPatch) apply(ctx context.Context, w ReminderWriter, actor Actor, r *Reminder) error {
	if patch.Note != nil {
		r.Note = strings.TrimSpace(*patch.Note)
	}
	if patch.LocalTime != nil || patch.TimeZone != nil {
		replace(&r.LocalTime, patch.LocalTime)
		replace(&r.TimeZone, patch.TimeZone)
		moment, err := momentOf(r.LocalTime, r.TimeZone)
		if err != nil {
			return err
		}
		if !moment.After(time.Now()) {
			return InvalidReminderTime
		}
		r.DueAt = moment
	}
	if patch.Source == nil {
		return nil
	}
	source := *patch.Source
	if err := requireReminderSource(ctx, w, actor, r.WorkspaceID, source); err != nil {
		return err
	}
	r.Subject, r.CommentID = source.Subject, source.CommentID
	switch {
	case source.CommentID != "":
		r.SourceKind = CommentReminder
	case source.ItemID != "":
		r.SourceKind = ItemReminder
	case source.PageID != "":
		r.SourceKind = PageReminder
	default:
		r.SourceKind = ""
	}
	return nil
}

// requireReminderSource returns UnknownReminderSource unless the actor may view what target
// names, if it names something.
func requireReminderSource(ctx context.Context, w ReminderWriter, actor Actor, workspaceID string, target ReminderTarget) error {
	if target.Subject == (Subject{}) {
		return nil
	}
	var err error
	if target.PageID != "" {
		_, _, err = RequirePage(ctx, w, actor, workspaceID, target.PageID)
	} else {
		var i WorkItem
		if i, err = w.WorkItem(ctx, workspaceID, target.ItemID); err == nil {
			_, err = reachWorkItem(ctx, w, actor, i)
		}
	}
	if err == nil && target.CommentID != "" {
		var c Comment
		if c, err = w.Comment(ctx, workspaceID, target.Subject, target.CommentID); err == nil && c.deleted() {
			err = NotFound
		}
	}
	if errors.Is(err, NotFound) {
		return UnknownReminderSource
	}
	return err
}
