package biz

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// dueBatch is how many due reminders the dispatcher reads at once.
const dueBatch = 100

// DueReminderRepo finds the reminders whose moment is there and delivers them.
type DueReminderRepo interface {
	// DueReminders returns up to limit reminders after the position, which is nil at first, that are
	// due and not delivered, in the order of their moments. It leaves out those of people without an
	// enabled Staff identity.
	DueReminders(ctx context.Context, after *ReminderPosition, limit int) ([]Reminder, error)
	WithReminderTransaction(context.Context, func(ReminderWriter) error) error
}

// ReminderDispatcher puts due reminders into the inboxes of their owners. It keeps the
// notification and the end of the reminder in one transaction, so any number of dispatchers can
// run at once and stop at any point: a reminder arrives once, and late when none ran in time.
type ReminderDispatcher struct {
	Repo     DueReminderRepo
	Interval time.Duration
	Logger   *slog.Logger
}

// Run looks for due reminders every Interval until ctx is done, then returns nil.
func (d *ReminderDispatcher) Run(ctx context.Context) error {
	ticker := time.NewTicker(d.Interval)
	defer ticker.Stop()
	for {
		if err := d.deliverDue(ctx); err != nil && ctx.Err() == nil {
			d.Logger.Warn("reminder dispatch failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

// deliverDue delivers what is due. One that fails waits for the next round and holds up no
// other.
func (d *ReminderDispatcher) deliverDue(ctx context.Context) error {
	var after *ReminderPosition
	for {
		due, err := d.Repo.DueReminders(ctx, after, dueBatch)
		if err != nil {
			return err
		}
		for _, r := range due {
			if err := d.deliver(ctx, r); err != nil {
				if ctx.Err() != nil {
					return err
				}
				d.Logger.Warn("reminder not delivered", "reminder_id", r.ID, "error", err)
			}
		}
		if len(due) < dueBatch {
			return nil
		}
		after = new(due[len(due)-1].position())
	}
}

// deliver puts the reminder into the inbox unless it was cancelled, moved or delivered since it
// was found, or its owner lost the membership or the identity.
func (d *ReminderDispatcher) deliver(ctx context.Context, found Reminder) error {
	owner := Actor{UserID: found.UserID, Identity: StaffIdentity}
	err := d.Repo.WithReminderTransaction(ctx, func(w ReminderWriter) error {
		if _, err := LockForChange(ctx, w, owner, found.WorkspaceID); err != nil {
			return err
		}
		r, err := pendingReminder(ctx, w, owner, found.WorkspaceID, found.ID)
		if err != nil {
			return err
		}
		due, err := w.IsDue(ctx, r)
		if err != nil || !due {
			return err
		}
		// The notification names only the reminder. What this is about shows at each read, under the
		// rights of that moment.
		source := NotificationSource{WorkspaceID: r.WorkspaceID, ReminderID: r.ID}
		if err := (Notifier{Repo: w.Notifications()}).Notify(ctx, source, "reminder:"+r.ID, claimsOf(ReminderNotification, []string{r.UserID})); err != nil {
			return err
		}
		return w.MarkDelivered(ctx, r)
	})
	if errors.Is(err, NotFound) || errors.Is(err, Forbidden) || errors.Is(err, ReminderDelivered) {
		return nil
	}
	return err
}
