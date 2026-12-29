package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
)

// TimeEntrySource says how the time of an entry came about.
type TimeEntrySource string

const (
	EnteredTime TimeEntrySource = "manual"
	TimerTime   TimeEntrySource = "timer"
)

// TimeEntryState is where a time entry is on its way into the timesheets. A timer is open
// until somebody stops it, and only recorded time counts.
type TimeEntryState string

const (
	TimerRunning TimeEntryState = "running"
	TimerPaused  TimeEntryState = "paused"
	TimeRecorded TimeEntryState = "recorded"
)

// TimeInterval is a time in which somebody worked, in whole seconds.
type TimeInterval struct {
	Start time.Time
	// End is nil while the timer runs.
	End *time.Time
}

// TimeEntry is work of one person on one work item.
type TimeEntry struct {
	ID, WorkspaceID, ItemID string
	// Person is empty once the account is deleted.
	Person NamedReference
	// Description is empty only for a timer that nobody described.
	Description string
	Source      TimeEntrySource
	State       TimeEntryState
	// Intervals do not overlap and are in their order. Only the last one of a running timer has
	// no end.
	Intervals []TimeInterval
	CreatedAt time.Time
	// UpdatedAt is later after every change, so it tells two states apart.
	UpdatedAt time.Time
}

func (e TimeEntry) open() bool { return e.State != TimeRecorded }

// elapsed returns how many seconds the person worked until now.
func (e TimeEntry) elapsed(now time.Time) int64 {
	var seconds int64
	for _, i := range e.Intervals {
		end := now
		if i.End != nil {
			end = *i.End
		}
		seconds += max(end.Unix()-i.Start.Unix(), 0)
	}
	return seconds
}

// run lets the timer count from now on. A pause that lasted no second leaves no gap.
func (e *TimeEntry) run(now time.Time) {
	now = now.Truncate(time.Second)
	e.State = TimerRunning
	if last := len(e.Intervals) - 1; last >= 0 && !e.Intervals[last].End.Before(now) {
		e.Intervals[last].End = nil
		return
	}
	e.Intervals = append(e.Intervals, TimeInterval{Start: now})
}

// halt ends the interval that is open, if there is one, and leaves the timer in the state.
func (e *TimeEntry) halt(now time.Time, state TimeEntryState) {
	now = now.Truncate(time.Second)
	e.State = state
	if last := len(e.Intervals) - 1; last >= 0 && e.Intervals[last].End == nil {
		if start := e.Intervals[last].Start; now.Before(start) {
			now = start // The clock of the database went back.
		}
		e.Intervals[last].End = &now
	}
}

// TimeSpan is a time that somebody says they worked.
type TimeSpan struct{ Start, End time.Time }

// workedIntervals returns the spans in their order as an entry keeps them, or InvalidTimeSpans
// when one does not end after its start, two overlap or one lies in the future.
func workedIntervals(spans []TimeSpan, now time.Time) ([]TimeInterval, error) {
	intervals := make([]TimeInterval, len(spans))
	for n, s := range spans {
		start, end := s.Start.Truncate(time.Second), s.End.Truncate(time.Second)
		if !end.After(start) || end.After(now) {
			return nil, InvalidTimeSpans
		}
		intervals[n] = TimeInterval{Start: start, End: &end}
	}
	slices.SortFunc(intervals, func(a, b TimeInterval) int { return a.Start.Compare(b.Start) })
	for n := 1; n < len(intervals); n++ {
		if intervals[n].Start.Before(*intervals[n-1].End) {
			return nil, InvalidTimeSpans
		}
	}
	return intervals, nil
}

func sameIntervals(a, b []TimeInterval) bool {
	return slices.EqualFunc(a, b, func(a, b TimeInterval) bool {
		return a.Start.Equal(b.Start) && a.End != nil && b.End != nil && a.End.Equal(*b.End)
	})
}

// TimeEntryPosition is where an entry is among those of its work item, the newest first.
type TimeEntryPosition struct {
	At time.Time
	ID string
}

// RecordedTime adds up the recorded entries of a work item in seconds.
type RecordedTime struct {
	// Total is of all entries that the actor may view, and Own of theirs.
	Total, Own int64
}

// timeEntryReader reads the time that people spent on work items.
type timeEntryReader interface {
	clockReader
	// TimeEntry returns the entry with id of the work item, or NotFound. It does not ask whether
	// the caller may see it.
	TimeEntry(ctx context.Context, workspaceID, itemID, id string) (TimeEntry, error)
	// VisibleTimeEntries returns the first limit entries of the work item that the actor may
	// view after the position, unless it is nil, the newest first.
	VisibleTimeEntries(ctx context.Context, actor Actor, workspaceID, itemID string, after *TimeEntryPosition, limit int) ([]TimeEntry, error)
	// RecordedTime adds up the recorded entries of the work item that the actor may view.
	RecordedTime(ctx context.Context, actor Actor, workspaceID, itemID string) (RecordedTime, error)
	// OpenTimers returns the running and paused timers of the user in the workspace, the running
	// one first and otherwise the newest first, also on work items that they may no longer view.
	OpenTimers(ctx context.Context, workspaceID, userID string) ([]TimeEntry, error)
}

// timeEntryWriter changes the time that people spent on work items.
type timeEntryWriter interface {
	timeEntryReader
	InsertTimeEntry(ctx context.Context, e TimeEntry) error
	// UpdateTimeEntry stores the description, the state and the intervals of e and makes
	// UpdatedAt later.
	UpdateTimeEntry(ctx context.Context, e TimeEntry) error
	DeleteTimeEntry(ctx context.Context, e TimeEntry) error
}

// ReachedTimeEntry is a time entry as one user sees it, with what they may do with it now.
type ReachedTimeEntry struct {
	TimeEntry
	// ElapsedSeconds is how long the person worked until the entry was read.
	ElapsedSeconds int64
	// Editable is about a correction and the deletion.
	Editable, Pausable, Resumable, Stoppable bool
}

// ReachedTimer is an open timer of the user with its work item.
type ReachedTimer struct {
	ReachedTimeEntry
	Item ItemReference
}

// timedItem is a work item that the actor may view, for what they do with the time spent on it.
type timedItem struct {
	item   WorkItem
	actor  Actor
	rights Decision
	// changeable is false while the work item or its project is archived.
	changeable bool
	// tracks is whether the project records time.
	tracks bool
	// now is the time by the clock of the database.
	now time.Time
}

// openTimedItem returns the work item with itemID, or NotFound unless the actor may view it.
func openTimedItem(ctx context.Context, r timedItemReader, actor Actor, workspaceID, itemID string) (timedItem, error) {
	i, err := r.WorkItem(ctx, workspaceID, strings.ToLower(itemID))
	if err != nil {
		return timedItem{}, err
	}
	reached, err := reachWorkItem(ctx, r, actor, i)
	if err != nil {
		return timedItem{}, err
	}
	d := timedItem{item: i, actor: actor, rights: reached.rights}
	switch err := requireChangeable(ctx, r, i); {
	case err == nil:
		d.changeable = true
	case !errors.Is(err, ProjectArchived) && !errors.Is(err, WorkItemArchived):
		return timedItem{}, err
	}
	p, err := r.Project(ctx, workspaceID, i.ProjectID)
	if err != nil {
		return timedItem{}, err
	}
	d.tracks = p.TimeTracking
	d.now, err = r.Now(ctx)
	return d, err
}

// timedItemReader reads a work item with the time spent on it.
type timedItemReader interface {
	ProjectReader
	workItemReader
	timeEntryReader
}

// require returns Forbidden unless the change is permitted, and then ProjectArchived or
// WorkItemArchived.
func (i timedItem) require(ctx context.Context, r ProjectReader, permitted bool) error {
	if !permitted {
		return Forbidden
	}
	return requireChangeable(ctx, r, i.item)
}

func (i timedItem) owns(e TimeEntry) bool { return e.Person.ID == i.actor.UserID }

// records reports whether the actor may record time, whatever is archived or disabled.
func (i timedItem) records() bool { return i.rights.Allows(TrackTime) }

func (i timedItem) viewsOthers() bool { return i.rights.Allows(ViewOthersTime) }

func (i timedItem) editsOthers() bool { return i.viewsOthers() && i.rights.Allows(EditOthersTime) }

// corrects reports whether the actor may correct and delete e.
func (i timedItem) corrects(e TimeEntry) bool { return i.editsOthers() || i.owns(e) && i.records() }

// ends reports whether the actor may stop e. Its person always may, or it would count on after
// they lost the right to record time.
func (i timedItem) ends(e TimeEntry) bool { return i.editsOthers() || i.owns(e) }

// entry returns the time entry with id, or NotFound unless the actor may view it.
func (i timedItem) entry(ctx context.Context, r timeEntryReader, id string) (TimeEntry, error) {
	e, err := r.TimeEntry(ctx, i.item.WorkspaceID, i.item.ID, id)
	if err == nil && !i.owns(e) && !i.viewsOthers() {
		return TimeEntry{}, NotFound
	}
	return e, err
}

// reached returns e as the actor sees it.
func (i timedItem) reached(e TimeEntry) ReachedTimeEntry {
	own := i.changeable && i.owns(e)
	return ReachedTimeEntry{TimeEntry: e, ElapsedSeconds: e.elapsed(i.now), Editable: i.changeable && i.corrects(e),
		Pausable: own && e.State == TimerRunning, Resumable: own && e.State == TimerPaused && i.records() && i.tracks,
		Stoppable: i.changeable && e.open() && i.ends(e)}
}

// requireTracking returns what require does for whoever may not record time, and then
// TimeTrackingDisabled while the project does not track it.
func (i timedItem) requireTracking(ctx context.Context, r ProjectReader) error {
	if err := i.require(ctx, r, i.records()); err != nil {
		return err
	}
	if !i.tracks {
		return TimeTrackingDisabled
	}
	return nil
}

// timeEntryCursor is what a cursor of time entries holds.
type timeEntryCursor struct {
	// Of is the work item.
	Of string    `json:"of"`
	At time.Time `json:"at"`
	ID string    `json:"id"`
}

func (c timeEntryCursor) place() (time.Time, string) { return c.At, c.ID }

// readTimeEntryCursor returns the position in the cursor, nil for an empty one, or UnknownCursor
// for one of another work item.
func readTimeEntryCursor(cursor, itemID string) (*TimeEntryPosition, error) {
	if cursor == "" {
		return nil, nil
	}
	c, err := readPlaceCursor[timeEntryCursor](cursor)
	if err == nil && c.Of != itemID {
		err = UnknownCursor
	}
	return &TimeEntryPosition{At: c.At, ID: c.ID}, err
}
