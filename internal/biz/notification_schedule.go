package biz

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"
)

const (
	// dueLead is how many days before the due date its notification comes, at the start of that
	// day for the assignee.
	dueLead = 1
	// scheduleBatch is how many records a round reads at once.
	scheduleBatch = 500
)

// ApproachingDueDate is an open work item with a due date about which an assignee has no
// notification yet.
type ApproachingDueDate struct {
	WorkspaceID, ItemID, UserID string
	// DueDate is YYYY-MM-DD.
	DueDate string
	// TimeZone is that of the assignee, or of the project while nobody knows it.
	TimeZone string
}

// WaitingDigest is a member for whom notifications wait that are later than their latest digest.
type WaitingDigest struct {
	WorkspaceID, UserID string
	Settings            NotificationSettings
	// Oldest is when the first of the notifications came.
	Oldest time.Time
	// LastDay is the local day of the latest digest as YYYY-MM-DD, and empty before the first.
	// Since is the moment up to which that one reached.
	LastDay string
	Since   time.Time
}

// NotificationScheduleRepo finds the notifications that time brings about.
type NotificationScheduleRepo interface {
	// ApproachingDueDates returns up to limit due dates from the day from to the day to, by work
	// item and assignee, that come after the given one, which is nil at first. It leaves out
	// members without an enabled Staff identity and those who muted DueDateEvents.
	ApproachingDueDates(ctx context.Context, from, to string, after *ApproachingDueDate, limit int) ([]ApproachingDueDate, error)
	// WaitingDigests returns up to limit members after the given one, which is nil at first.
	WaitingDigests(ctx context.Context, after *WaitingDigest, limit int) ([]WaitingDigest, error)
	// RecordDigest stores that the digest of the day reaches up to the moment until, together
	// with the event that sends it. It does nothing when the member has one for that day
	// already, or a later one.
	RecordDigest(ctx context.Context, workspaceID, userID, day string, until time.Time, event OutboxRecord) error
	// PurgePushSubscriptions removes those whose session expired.
	PurgePushSubscriptions(ctx context.Context) error
}

// NotificationScheduler creates what time brings about: notifications of approaching due dates
// and the daily digests. Any number of them can run at once and stop at any point, because each
// result is stored under a key of its own.
type NotificationScheduler struct {
	Repo     NotificationScheduleRepo
	Notifier Notifier
	Interval time.Duration
	Logger   *slog.Logger
}

// Run looks for work every Interval until ctx is done, then returns nil.
func (s *NotificationScheduler) Run(ctx context.Context) error {
	ticker := time.NewTicker(s.Interval)
	defer ticker.Stop()
	for {
		now := time.Now()
		if err := errors.Join(s.notifyDue(ctx, now), s.recordDigests(ctx, now), s.Repo.PurgePushSubscriptions(ctx)); err != nil && ctx.Err() == nil {
			s.Logger.Warn("notification round failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

// notifyDue tells the assignees of open work items about due dates that are at most dueLead days
// away in their time zone and not over.
func (s *NotificationScheduler) notifyDue(ctx context.Context, now time.Time) error {
	// The local day of somebody is at most one away from that in UTC.
	today := now.UTC()
	from, to := today.AddDate(0, 0, -1).Format(time.DateOnly), today.AddDate(0, 0, dueLead+1).Format(time.DateOnly)
	var after *ApproachingDueDate
	for {
		found, err := s.Repo.ApproachingDueDates(ctx, from, to, after, scheduleBatch)
		if err != nil {
			return err
		}
		for _, due := range found {
			local := now.In(zoneOf(due.TimeZone))
			if due.DueDate < local.Format(time.DateOnly) || due.DueDate > local.AddDate(0, 0, dueLead).Format(time.DateOnly) {
				continue
			}
			source := NotificationSource{WorkspaceID: due.WorkspaceID, ItemID: due.ItemID, DueDate: due.DueDate}
			if err := s.Notifier.Notify(ctx, source, due.eventKey(), claimsOf(DueNotification, []string{due.UserID}, DueDateField)); err != nil {
				if ctx.Err() != nil {
					return err
				}
				// It waits for the next round and holds up no other.
				s.Logger.Warn("due date not notified", "work_item_id", due.ItemID, "error", err)
			}
		}
		if len(found) < scheduleBatch {
			return nil
		}
		after = &found[len(found)-1]
	}
}

// eventKey makes the notification one of its kind for each due date. NotificationScheduleRepo
// knows the key as well.
func (d ApproachingDueDate) eventKey() string { return "due:" + d.ItemID + ":" + d.DueDate }

// recordDigests makes the digest of each member whose hour came and for whom something waits.
// The digest has what arrived until that hour, however late the round is.
func (s *NotificationScheduler) recordDigests(ctx context.Context, now time.Time) error {
	if !s.Notifier.Channels.Email {
		return nil
	}
	var after *WaitingDigest
	for {
		waiting, err := s.Repo.WaitingDigests(ctx, after, scheduleBatch)
		if err != nil {
			return err
		}
		for _, w := range waiting {
			day, until := w.Settings.latestDigest(now)
			if day <= w.LastDay || w.Oldest.After(until) {
				continue
			}
			payload, err := json.Marshal(digestEventPayload{WorkspaceID: w.WorkspaceID, UserID: w.UserID, Since: w.Since, Until: until})
			if err != nil {
				return err
			}
			event, err := s.Notifier.Outbox.record(OutboxMessage{Kind: NotificationDigestEvent, Payload: payload})
			if err != nil {
				return err
			}
			if err := s.Repo.RecordDigest(ctx, w.WorkspaceID, w.UserID, day, until, event); err != nil {
				return err
			}
		}
		if len(waiting) < scheduleBatch {
			return nil
		}
		after = &waiting[len(waiting)-1]
	}
}
