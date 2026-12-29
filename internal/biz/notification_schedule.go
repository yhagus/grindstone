package biz

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"slices"
	"time"
)

const (
	// dueLead is how many days before the due date its notification comes, at the start of that
	// day for the assignee.
	dueLead = 1
	// dueRetryRounds is how many rounds after an attempt an assignee who got nothing, because they
	// may not view the due date, is looked at again.
	dueRetryRounds = 10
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
	// EventKey makes the notification one of its kind for each work item and due date.
	EventKey string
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
// result is stored under a key of its own. Run is for one goroutine.
type NotificationScheduler struct {
	Repo     NotificationScheduleRepo
	Notifier Notifier
	Interval time.Duration
	Logger   *slog.Logger

	// round counts the rounds, and tried has the one in which an assignee was last told of a due
	// date. Whoever is found again without a notification may not view it.
	round int
	tried map[ApproachingDueDate]int
}

// Run looks for work every Interval until ctx is done, then returns nil.
func (s *NotificationScheduler) Run(ctx context.Context) error {
	s.tried = map[ApproachingDueDate]int{}
	repeat(ctx, s.Interval, s.Logger, "notification round failed", func(ctx context.Context) error {
		now := time.Now()
		return errors.Join(s.notifyDue(ctx, now), s.recordDigests(ctx, now), s.Repo.PurgePushSubscriptions(ctx))
	})
	return nil
}

// notifyDue tells the assignees of open work items about due dates that are at most dueLead days
// away in their time zone and not over.
func (s *NotificationScheduler) notifyDue(ctx context.Context, now time.Time) error {
	s.round++
	maps.DeleteFunc(s.tried, func(_ ApproachingDueDate, round int) bool { return s.round-round >= dueRetryRounds })
	// The local day of somebody is at most one away from that in UTC.
	today := now.UTC()
	from, to := today.AddDate(0, 0, -1).Format(time.DateOnly), today.AddDate(0, 0, dueLead+1).Format(time.DateOnly)
	var after *ApproachingDueDate
	for {
		found, err := s.Repo.ApproachingDueDates(ctx, from, to, after, scheduleBatch)
		if err != nil {
			return err
		}
		if len(found) > 0 {
			after = new(found[len(found)-1])
		}
		more := len(found) == scheduleBatch
		due := slices.DeleteFunc(found, func(d ApproachingDueDate) bool {
			_, tried := s.tried[d]
			local := now.In(zoneOf(d.TimeZone))
			return tried || d.DueDate < local.Format(time.DateOnly) || d.DueDate > local.AddDate(0, 0, dueLead).Format(time.DateOnly)
		})
		for len(due) > 0 {
			// The assignees of a work item follow each other, and one call tells them all.
			n := slices.IndexFunc(due, func(d ApproachingDueDate) bool { return d.EventKey != due[0].EventKey })
			if n < 0 {
				n = len(due)
			}
			if err := s.notifyAssignees(ctx, due[:n]); err != nil {
				if ctx.Err() != nil {
					return err
				}
				// They wait for the next round and hold up no other.
				s.Logger.Warn("due date not notified", "work_item_id", due[0].ItemID, "error", err)
			}
			due = due[n:]
		}
		if !more {
			return nil
		}
	}
}

// notifyAssignees tells the assignees of one work item about its due date.
func (s *NotificationScheduler) notifyAssignees(ctx context.Context, due []ApproachingDueDate) error {
	assignees := make([]string, len(due))
	for i, d := range due {
		assignees[i] = d.UserID
	}
	source := NotificationSource{WorkspaceID: due[0].WorkspaceID, Subject: Subject{ItemID: due[0].ItemID}, DueDate: due[0].DueDate}
	if err := s.Notifier.Notify(ctx, source, due[0].EventKey, claimsOf(DueNotification, assignees, DueDateField)); err != nil {
		return err
	}
	for _, d := range due {
		s.tried[d] = s.round
	}
	return nil
}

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
