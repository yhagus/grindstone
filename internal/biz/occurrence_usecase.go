package biz

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
)

// OccurrenceUsecase creates the work items of schedules. Each is created with the access of the
// responsible person at that moment, whoever asks for it, and under all rules of an ordinary
// creation. The work item, its first activity and the occurrence that names it are stored
// together or not at all.
type OccurrenceUsecase struct {
	Repo  OccurrenceRepo
	Items WorkItemUsecase
	Audit *Auditor
}

// Occurrences is a page of what became of the dates of a schedule.
type Occurrences struct {
	Items []ReachedOccurrence
	// Next is the cursor of the next page, empty on the last one.
	Next string
}

// List returns limit occurrences of the schedule after the cursor, or the first ones when that is
// empty, the latest first. The actor needs ManageRecurringItems at the list of the schedule, and
// otherwise List fails as RecurringItemUsecase does. It returns UnknownCursor for a cursor of
// something else.
func (uc OccurrenceUsecase) List(ctx context.Context, actor Actor, workspaceID, scheduleID, cursor string, limit int) (page Occurrences, err error) {
	err = uc.Repo.WithOccurrenceSnapshot(ctx, func(r OccurrenceSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		i, state, defined, err := findManaged(ctx, r, actor, workspace.ID, strings.ToLower(scheduleID))
		if err != nil {
			return err
		}
		after, err := readOccurrenceCursor(cursor, i.ID)
		if err != nil {
			return err
		}
		found, err := r.Occurrences(ctx, workspace.ID, i.ID, after, limit+1)
		if err != nil {
			return err
		}
		if len(found) > limit {
			found = found[:limit]
			last := found[limit-1]
			page.Next = writePlaceCursor(occurrenceCursor{Of: i.ID, At: last.At, ID: last.ID})
		}
		for _, o := range found {
			reached, err := state.readOccurrence(actor.UserID, defined, i, o)
			if err != nil {
				return err
			}
			page.Items = append(page.Items, reached)
		}
		return addItems(ctx, r, actor, workspace.ID, page.Items)
	})
	if err != nil {
		return Occurrences{}, err
	}
	return page, nil
}

// Retry tries again to create the work item of the failed occurrence with id, as the schedule is
// now, and returns what became of it: the attempt can fail too. An occurrence with a work item
// stays as it is, also when that is deleted. The actor needs ManageRecurringItems at the list of
// the schedule and becomes responsible for nothing. Retry returns RecurringItemPaused, and
// RecurringItemChanged when somebody changes the schedule at the same moment.
func (uc OccurrenceUsecase) Retry(ctx context.Context, actor Actor, workspaceID, scheduleID, id string) (saved ReachedOccurrence, err error) {
	scheduleID, id = strings.ToLower(scheduleID), strings.ToLower(id)
	event := recurringEvent(AuditRecurringItemRetry, workspaceID, scheduleID)
	event.Details["occurrence_id"] = id
	defer func() { uc.Audit.Result(ctx, event, err) }()
	err = uc.Repo.WithOccurrenceTransaction(ctx, func(w OccurrenceWriter) error {
		before, err := w.RecurringWorkItem(ctx, workspaceID, scheduleID)
		if err != nil && !errors.Is(err, NotFound) {
			return err
		}
		// Whether there is no such schedule shows only below, after the rights of the actor.
		var people []string
		if err == nil {
			if people, err = peopleOf(ctx, w, before); err != nil {
				return err
			}
		}
		workspace, err := LockForChange(ctx, w, actor, workspaceID, people...)
		if err != nil {
			return err
		}
		i, state, defined, err := findManaged(ctx, w, actor, workspace.ID, scheduleID)
		if err != nil {
			return err
		}
		o, err := w.Occurrence(ctx, workspace.ID, i.ID, id)
		if err != nil {
			return err
		}
		if o.Failure != "" {
			if !i.UpdatedAt.Equal(before.UpdatedAt) {
				return RecurringItemChanged
			}
			if i.Paused {
				return RecurringItemPaused
			}
			if o, err = uc.attempt(ctx, w, i, o); err != nil {
				return err
			}
			event.Details["outcome"] = "created"
			if o.Failure != "" {
				event.Details["outcome"] = o.Failure
			}
		}
		reached, err := state.readOccurrence(actor.UserID, defined, i, o)
		if err != nil {
			return err
		}
		page := []ReachedOccurrence{reached}
		err = addItems(ctx, w, actor, workspace.ID, page)
		saved = page[0]
		return err
	})
	if err != nil {
		return ReachedOccurrence{}, err
	}
	return saved, nil
}

// peopleOf returns whom to lock before the workspace when i creates a work item.
func peopleOf(ctx context.Context, w OccurrenceWriter, i RecurringWorkItem) ([]string, error) {
	people, err := w.PeopleAround(ctx, i.WorkspaceID, i.List.ID)
	if err != nil {
		return nil, err
	}
	return append(append(people, named(i.Responsible.ID)...), i.newWorkItem().people()...), nil
}

// attempt creates the work item of o, or finds out why i cannot, and stores which. Call it with
// the workspace and those locked whom peopleOf returns. Every error leaves the transaction
// unusable.
func (uc OccurrenceUsecase) attempt(ctx context.Context, w OccurrenceWriter, i RecurringWorkItem, o Occurrence) (Occurrence, error) {
	var err error
	if o.AttemptedAt, err = w.Now(ctx); err != nil {
		return Occurrence{}, err
	}
	if o.ItemID, o.Failure, o.Refused, err = uc.createItem(ctx, w, i); err != nil {
		return Occurrence{}, err
	}
	if err := w.SaveOccurrence(ctx, o); err != nil {
		return Occurrence{}, err
	}
	if o.Failure != "" {
		return o, nil
	}
	return o, w.InsertScheduleSource(ctx, i, o)
}

// createItem creates a work item of i with the access of the responsible person and returns its
// ID, or why there is none. It has written nothing in that case, because a creation looks for
// everything that is wrong before it stores anything. The error is about the attempt itself.
func (uc OccurrenceUsecase) createItem(ctx context.Context, w OccurrenceWriter, i RecurringWorkItem) (string, OccurrenceFailure, []RefusedField, error) {
	if i.Responsible.ID == "" {
		return "", ResponsibleDeleted, nil, nil
	}
	responsible := Actor{UserID: i.Responsible.ID, Identity: StaffIdentity}
	// Nobody else is locked with them here, because everybody already is.
	if _, err := LockForChange(ctx, w, responsible, i.WorkspaceID); errors.Is(err, Forbidden) || errors.Is(err, NotFound) {
		return "", ResponsibleNotMember, nil, nil
	} else if err != nil {
		return "", "", nil, err
	}
	list, err := w.Node(ctx, i.WorkspaceID, ListNode, i.List.ID)
	if errors.Is(err, NotFound) {
		return "", ListUnavailable, nil, nil
	}
	if err != nil {
		return "", "", nil, err
	}
	defined, err := w.CustomFields(ctx, i.WorkspaceID)
	if err != nil {
		return "", "", nil, err
	}
	var created ReachedWorkItem
	if _, err = requireReached(ctx, w, responsible, i.WorkspaceID, list.ScopeID(), ManageRecurringItems); err == nil {
		n := i.newWorkItem()
		n.created = ItemCreatedBySchedule
		created, err = uc.Items.create(ctx, w, responsible, i.WorkspaceID, n)
	}
	if err != nil {
		if failure, fields := refusal(err, defined); failure != "" {
			return "", failure, fields, nil
		}
		return "", "", nil, err
	}
	return created.ID, "", nil, nil
}

// createDue does what the schedule is due for: the work item of its next date, or the failure of
// that, and then the date after it. It reports whether another date can be due.
//
// Any number of callers can run at once and stop at any point. Everything is in one transaction
// with the workspace locked, and the schedule goes on only with the occurrence of the date.
func (uc OccurrenceUsecase) createDue(ctx context.Context, due DueSchedule) (made *Occurrence, more bool, err error) {
	err = uc.Repo.WithOccurrenceTransaction(ctx, func(w OccurrenceWriter) error {
		before, err := w.RecurringWorkItem(ctx, due.WorkspaceID, due.ID)
		if err != nil {
			return err
		}
		people, err := peopleOf(ctx, w, before)
		if err != nil {
			return err
		}
		if err := w.LockUsers(ctx, people...); err != nil {
			return err
		}
		if err := w.LockWorkspaceForCleanup(ctx, due.WorkspaceID); err != nil {
			return err
		}
		i, err := w.RecurringWorkItem(ctx, due.WorkspaceID, due.ID)
		if err != nil {
			return err
		}
		if !i.UpdatedAt.Equal(before.UpdatedAt) {
			// It can name other people now, who are not locked.
			more = true
			return nil
		}
		now, err := w.Now(ctx)
		if err != nil || i.Paused || i.NextAt == nil || i.NextAt.After(now) {
			return err
		}
		at := *i.NextAt
		done, err := w.HasOccurrence(ctx, i, at)
		if err != nil {
			return err
		}
		if !done {
			id, err := uuid.NewV7()
			if err != nil {
				return err
			}
			o, err := uc.attempt(ctx, w, i, Occurrence{ID: id.String(), WorkspaceID: i.WorkspaceID, ScheduleID: i.ID, At: at, TimeZone: i.TimeZone})
			if err != nil {
				return err
			}
			made = &o
		}
		if i.NextAt, err = i.next(at); err != nil {
			return err
		}
		more = i.NextAt != nil && !i.NextAt.After(now)
		return w.PlanNextOccurrence(ctx, i)
	})
	if errors.Is(err, NotFound) {
		// Somebody deleted it meanwhile.
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return made, more, nil
}

// OccurrenceDispatcher creates the work items of schedules when they are due. After a pause of
// the installation each date that passed gets its own, the oldest first.
type OccurrenceDispatcher struct {
	Occurrences OccurrenceUsecase
	Interval    time.Duration
	Logger      *slog.Logger
}

// Run looks for due schedules every Interval until ctx is done, then returns nil.
func (d *OccurrenceDispatcher) Run(ctx context.Context) error {
	repeat(ctx, d.Interval, d.Logger, "recurring work items failed", d.createAllDue)
	return nil
}

// createAllDue creates what is due. A schedule for which an attempt breaks off waits for the next
// round and holds up no other.
func (d *OccurrenceDispatcher) createAllDue(ctx context.Context) error {
	var after *DueSchedule
	for {
		due, err := d.Occurrences.Repo.DueSchedules(ctx, after, dueBatch)
		if err != nil {
			return err
		}
		for _, s := range due {
			if err := d.catchUp(ctx, s); err != nil {
				if ctx.Err() != nil {
					return err
				}
				d.Logger.Warn("recurring work item not created", "schedule_id", s.ID, "error", err)
			}
		}
		if len(due) < dueBatch {
			return nil
		}
		after = &due[len(due)-1]
	}
}

// catchUp creates the work items of every date of the schedule that is there.
func (d *OccurrenceDispatcher) catchUp(ctx context.Context, s DueSchedule) error {
	for {
		made, more, err := d.Occurrences.createDue(ctx, s)
		if err != nil {
			return err
		}
		if made != nil && made.Failure != "" {
			d.Logger.Info("recurring work item refused", "schedule_id", s.ID, "occurrence_id", made.ID, "reason", made.Failure)
		}
		if !more {
			return nil
		}
	}
}
