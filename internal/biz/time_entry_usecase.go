package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// TimeEntryUsecase holds the time that people spend on work items. Everything needs a view of
// the work item where it is now, and ViewOthersTime for the entries of others: without these it
// is NotFound, like an entry that does not exist. A change returns Forbidden without the right
// for it, and ProjectArchived and WorkItemArchived while the work item is set aside.
//
// TrackTime covers the time of the actor, and EditOthersTime the entries of others together with
// ViewOthersTime. Only the person of a timer runs it, but others can stop it.
//
// The history of the work item tells nothing about time, because that would tell of hours that
// its reader may not view. The audit trail records refused changes, and those of the entries of
// somebody else.
type TimeEntryUsecase struct {
	Items WorkItemUsecase
}

// TimeEntries is a page of the time spent on a work item.
type TimeEntries struct {
	Items []ReachedTimeEntry
	// Next is the cursor of the next page, empty on the last one.
	Next string
	RecordedTime
	// Tracking reports whether the project tracks time, and Trackable whether the actor may
	// record time now.
	Tracking, Trackable bool
}

// Entries returns limit entries of the work item that the actor may view after the cursor, or
// the first ones when that is empty, the newest first. It returns UnknownCursor for a cursor of
// something else.
func (uc TimeEntryUsecase) Entries(ctx context.Context, actor Actor, workspaceID, itemID, cursor string, limit int) (page TimeEntries, err error) {
	err = uc.Items.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		i, err := openTimedItem(ctx, r, actor, workspace.ID, itemID)
		if err != nil {
			return err
		}
		after, err := readTimeEntryCursor(cursor, i.item.ID)
		if err != nil {
			return err
		}
		entries, err := r.VisibleTimeEntries(ctx, actor, workspace.ID, i.item.ID, after, limit+1)
		if err != nil {
			return err
		}
		if len(entries) > limit {
			entries = entries[:limit]
			last := entries[limit-1]
			page.Next = writePlaceCursor(timeEntryCursor{Of: i.item.ID, At: last.CreatedAt, ID: last.ID})
		}
		for _, e := range entries {
			page.Items = append(page.Items, i.reached(e))
		}
		page.Tracking, page.Trackable = i.tracks, i.tracks && i.changeable && i.records()
		page.RecordedTime, err = r.RecordedTime(ctx, actor, workspace.ID, i.item.ID)
		return err
	})
	if err != nil {
		return TimeEntries{}, err
	}
	return page, nil
}

// OpenTimers returns the running and paused timers of the actor in the workspace, the running
// one first. One on a work item that they may no longer view is missing.
func (uc TimeEntryUsecase) OpenTimers(ctx context.Context, actor Actor, workspaceID string) (timers []ReachedTimer, err error) {
	err = uc.Items.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		open, err := r.OpenTimers(ctx, workspace.ID, actor.UserID)
		if err != nil {
			return err
		}
		for _, e := range open {
			i, err := openTimedItem(ctx, r, actor, workspace.ID, e.ItemID)
			if errors.Is(err, NotFound) {
				continue
			}
			if err != nil {
				return err
			}
			timers = append(timers, ReachedTimer{i.reached(e), ItemReference{ID: i.item.ID, Key: i.item.Key, Title: i.item.Title}})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return timers, nil
}

// timeEntryAttempt is what somebody tries to do with the time of a work item, for the audit
// trail.
type timeEntryAttempt struct {
	AuditEvent
	// ofOthers is set once the change is one of the entry of somebody else.
	ofOthers bool
}

func newTimeEntryAttempt(action AuditAction, workspaceID, itemID, id string) *timeEntryAttempt {
	details := map[string]any{"item_id": strings.ToLower(itemID)}
	if id != "" {
		details["time_entry_id"] = strings.ToLower(id)
	}
	return &timeEntryAttempt{AuditEvent: AuditEvent{Action: action, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}}
}

// change opens the work item for a change of the time spent on it, with the actor locked. The
// attempt goes to the audit trail when it is refused, or a success with the entry of somebody
// else.
func (uc TimeEntryUsecase) change(ctx context.Context, actor Actor, attempt *timeEntryAttempt, itemID string, make func(w WorkItemWriter, i timedItem) error) error {
	err := uc.Items.Repo.WithWorkItemTransaction(ctx, func(w WorkItemWriter) error {
		workspace, err := LockForChange(ctx, w, actor, attempt.TargetID)
		if err != nil {
			return err
		}
		i, err := openTimedItem(ctx, w, actor, workspace.ID, itemID)
		if err != nil {
			return err
		}
		return make(w, i)
	})
	if err == nil && attempt.ofOthers {
		uc.Items.Audit.Result(ctx, attempt.AuditEvent, nil)
	}
	uc.Items.auditRefusal(ctx, attempt.AuditEvent, err)
	return err
}

// add stores an entry of the actor on the work item, which prepare completes. It needs TrackTime
// and returns TimeTrackingDisabled while the project does not track time.
func (uc TimeEntryUsecase) add(ctx context.Context, actor Actor, action AuditAction, workspaceID, itemID string, e TimeEntry, prepare func(w WorkItemWriter, i timedItem, e *TimeEntry) error) (saved ReachedTimeEntry, err error) {
	id, err := uuid.NewV7()
	if err != nil {
		return ReachedTimeEntry{}, err
	}
	err = uc.change(ctx, actor, newTimeEntryAttempt(action, workspaceID, itemID, ""), itemID, func(w WorkItemWriter, i timedItem) error {
		if err := i.requireTracking(ctx, w); err != nil {
			return err
		}
		e.ID, e.WorkspaceID, e.ItemID, e.Person.ID = id.String(), i.item.WorkspaceID, i.item.ID, actor.UserID
		e.CreatedAt, e.UpdatedAt = i.now, i.now
		if err := prepare(w, i, &e); err != nil {
			return err
		}
		if err := w.InsertTimeEntry(ctx, e); err != nil {
			return err
		}
		saved, err = i.view(ctx, w, e.ID)
		return err
	})
	if err != nil {
		return ReachedTimeEntry{}, err
	}
	return saved, nil
}

// view returns the entry with id as it is now.
func (i timedItem) view(ctx context.Context, r timeEntryReader, id string) (ReachedTimeEntry, error) {
	e, err := i.entry(ctx, r, id)
	return i.reached(e), err
}

// Create records time that the actor worked. It fails as add does, and with InvalidTimeSpans.
func (uc TimeEntryUsecase) Create(ctx context.Context, actor Actor, workspaceID, itemID, description string, spans []TimeSpan) (ReachedTimeEntry, error) {
	e := TimeEntry{Description: description, Source: EnteredTime, State: TimeRecorded}
	return uc.add(ctx, actor, AuditTimeEntryCreate, workspaceID, itemID, e, func(_ WorkItemWriter, i timedItem, e *TimeEntry) (err error) {
		e.Intervals, err = workedIntervals(spans, i.now)
		return err
	})
}

// Start runs a new timer of the actor. It fails as add does, and with TimerAlreadyOpen while
// they have a running or paused one on the work item and TimerAlreadyRunning while another one
// runs in the workspace.
func (uc TimeEntryUsecase) Start(ctx context.Context, actor Actor, workspaceID, itemID, description string) (ReachedTimeEntry, error) {
	e := TimeEntry{Description: description, Source: TimerTime}
	return uc.add(ctx, actor, AuditTimerStart, workspaceID, itemID, e, func(w WorkItemWriter, i timedItem, e *TimeEntry) error {
		open, err := w.OpenTimers(ctx, i.item.WorkspaceID, actor.UserID)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(open, func(t TimeEntry) bool { return t.ItemID == i.item.ID }) {
			return TimerAlreadyOpen
		}
		e.run(i.now)
		return i.requireNoOther(ctx, w, open)
	})
}

// requireNoOther returns TimerAlreadyRunning while one of the open timers of the actor runs. One
// on a work item that they may no longer view pauses instead, because they could not do it.
func (i timedItem) requireNoOther(ctx context.Context, w WorkItemWriter, open []TimeEntry) error {
	for _, t := range open {
		if t.State != TimerRunning {
			continue
		}
		_, err := openDiscussion(ctx, w, i.actor, t.WorkspaceID, t.ItemID)
		if err == nil {
			return TimerAlreadyRunning
		}
		if !errors.Is(err, NotFound) {
			return err
		}
		t.halt(i.now, TimerPaused)
		if err := w.UpdateTimeEntry(ctx, t); err != nil {
			return err
		}
	}
	return nil
}

// alter stores what edit makes of the entry with id, if it reports a change, and returns the
// entry.
func (uc TimeEntryUsecase) alter(ctx context.Context, actor Actor, action AuditAction, workspaceID, itemID, id string, edit func(w WorkItemWriter, i timedItem, e *TimeEntry) (bool, error)) (saved ReachedTimeEntry, err error) {
	attempt := newTimeEntryAttempt(action, workspaceID, itemID, id)
	err = uc.change(ctx, actor, attempt, itemID, func(w WorkItemWriter, i timedItem) error {
		e, err := i.entry(ctx, w, id)
		if err != nil {
			return err
		}
		changed, err := edit(w, i, &e)
		if err != nil {
			return err
		}
		if changed {
			if err := w.UpdateTimeEntry(ctx, e); err != nil {
				return err
			}
			attempt.about(i, e)
		}
		saved, err = i.view(ctx, w, e.ID)
		return err
	})
	if err != nil {
		return ReachedTimeEntry{}, err
	}
	return saved, nil
}

// about notes whose entry a change concerns, when it is not that of the actor.
func (a *timeEntryAttempt) about(i timedItem, e TimeEntry) {
	if i.owns(e) {
		return
	}
	a.ofOthers = true
	if e.Person.ID != "" {
		a.Details["person_id"] = e.Person.ID
	}
}

// Pause sets the running timer with id aside, as its person last saw it at from. It returns
// TimerNotRunning for any other entry and TimeEntryChanged.
func (uc TimeEntryUsecase) Pause(ctx context.Context, actor Actor, workspaceID, itemID, id string, from time.Time) (ReachedTimeEntry, error) {
	return uc.alter(ctx, actor, AuditTimerPause, workspaceID, itemID, id, func(w WorkItemWriter, i timedItem, e *TimeEntry) (bool, error) {
		if err := i.require(ctx, w, i.owns(*e)); err != nil {
			return false, err
		}
		if e.State != TimerRunning {
			return false, TimerNotRunning
		}
		if !sameRevision(from, e.UpdatedAt) {
			return false, TimeEntryChanged
		}
		e.halt(i.now, TimerPaused)
		return true, nil
	})
}

// Resume runs the paused timer with id again, as its person last saw it at from. It needs what
// Start needs, and returns TimerNotPaused for any other entry, TimeEntryChanged and
// TimerAlreadyRunning.
func (uc TimeEntryUsecase) Resume(ctx context.Context, actor Actor, workspaceID, itemID, id string, from time.Time) (ReachedTimeEntry, error) {
	return uc.alter(ctx, actor, AuditTimerResume, workspaceID, itemID, id, func(w WorkItemWriter, i timedItem, e *TimeEntry) (bool, error) {
		if !i.owns(*e) {
			return false, Forbidden
		}
		if err := i.requireTracking(ctx, w); err != nil {
			return false, err
		}
		if e.State != TimerPaused {
			return false, TimerNotPaused
		}
		if !sameRevision(from, e.UpdatedAt) {
			return false, TimeEntryChanged
		}
		open, err := w.OpenTimers(ctx, i.item.WorkspaceID, actor.UserID)
		if err != nil {
			return false, err
		}
		if err := i.requireNoOther(ctx, w, open); err != nil {
			return false, err
		}
		e.run(i.now)
		return true, nil
	})
}

// Stop records the time of the open timer with id, as the actor last saw it at from, with
// another description unless that is nil. It returns an entry that is recorded already as it is,
// whatever from is, so that repeating it adds no time. Otherwise it returns TimeEntryChanged.
func (uc TimeEntryUsecase) Stop(ctx context.Context, actor Actor, workspaceID, itemID, id string, from time.Time, description *string) (ReachedTimeEntry, error) {
	return uc.alter(ctx, actor, AuditTimerStop, workspaceID, itemID, id, func(w WorkItemWriter, i timedItem, e *TimeEntry) (bool, error) {
		if err := i.require(ctx, w, i.ends(*e)); err != nil || !e.open() {
			return false, err
		}
		if !sameRevision(from, e.UpdatedAt) {
			return false, TimeEntryChanged
		}
		e.halt(i.now, TimeRecorded)
		replace(&e.Description, description)
		return true, nil
	})
}

// TimeEntryPatch is a correction of a time entry. Nil leaves a field as it is.
type TimeEntryPatch struct {
	// From is the UpdatedAt of the state that the correction started from.
	From        time.Time
	Description *string
	// Spans replace all intervals.
	Spans *[]TimeSpan
}

// Correct applies patch to the entry with id. The person needs TrackTime, and anybody else
// ViewOthersTime and EditOthersTime. It returns TimeEntryChanged, TimerNotStopped for the times
// of an open timer, and InvalidTimeSpans. It works in a project that no longer tracks time too.
func (uc TimeEntryUsecase) Correct(ctx context.Context, actor Actor, workspaceID, itemID, id string, patch TimeEntryPatch) (ReachedTimeEntry, error) {
	return uc.alter(ctx, actor, AuditTimeEntryUpdate, workspaceID, itemID, id, func(w WorkItemWriter, i timedItem, e *TimeEntry) (bool, error) {
		if err := i.require(ctx, w, i.corrects(*e)); err != nil {
			return false, err
		}
		if !sameRevision(patch.From, e.UpdatedAt) {
			return false, TimeEntryChanged
		}
		before := *e
		replace(&e.Description, patch.Description)
		if patch.Spans == nil {
			return e.Description != before.Description, nil
		}
		if e.open() {
			return false, TimerNotStopped
		}
		intervals, err := workedIntervals(*patch.Spans, i.now)
		if err != nil {
			return false, err
		}
		e.Intervals = intervals
		return e.Description != before.Description || !sameIntervals(e.Intervals, before.Intervals), nil
	})
}

// Delete takes the entry with id away, an open timer too. It needs what Correct needs.
func (uc TimeEntryUsecase) Delete(ctx context.Context, actor Actor, workspaceID, itemID, id string) error {
	attempt := newTimeEntryAttempt(AuditTimeEntryDelete, workspaceID, itemID, id)
	return uc.change(ctx, actor, attempt, itemID, func(w WorkItemWriter, i timedItem) error {
		e, err := i.entry(ctx, w, id)
		if err != nil {
			return err
		}
		if err := i.require(ctx, w, i.corrects(e)); err != nil {
			return err
		}
		attempt.about(i, e)
		return w.DeleteTimeEntry(ctx, e)
	})
}
