package biz

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	// maxRecurringItems is how many schedules a list can have.
	maxRecurringItems = 100
	// previewedDates is how many dates a preview shows.
	previewedDates = 10
)

// RecurringItemUsecase manages the schedules on which lists get new work items. Everything needs
// ManageRecurringItems at the list. Without it a schedule is Forbidden, and NotFound for anybody
// who does not reach the list.
//
// Who saves or resumes a schedule becomes responsible for it. So they need every right for its
// work items themselves, as requireRecurring asks. Each change counts from now: what was due
// before it and did not happen is left out, and work items that are there stay as they are.
//
// A schedule names users only in its values, which are allowed to outlive them. So nothing
// about it needs the lock of anybody but the actor.
type RecurringItemUsecase struct {
	Repo  RecurringItemRepo
	Audit *Auditor
}

// List returns the schedules of the list, or of every list where the actor manages them when
// listID is empty, by name. It returns Forbidden when there is no such list.
func (uc RecurringItemUsecase) List(ctx context.Context, actor Actor, workspaceID, listID string) (found []ReachedRecurringItem, err error) {
	listID = strings.ToLower(listID)
	err = uc.Repo.WithRecurringItemSnapshot(ctx, func(r RecurringItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		state, err := r.ActorWorkspaceAccess(ctx, actor, workspace.ID)
		if err != nil {
			return err
		}
		manages := func(scopeID string) bool { return state.Decide(actor.UserID, scopeID).Allows(ManageRecurringItems) }
		allowed := false
		if listID == "" {
			for id := range state.Scopes {
				allowed = allowed || manages(id)
			}
		} else {
			list, err := r.Node(ctx, workspace.ID, ListNode, listID)
			if err != nil {
				return err
			}
			if !state.Decide(actor.UserID, list.ScopeID()).Reaches() {
				return NotFound
			}
			allowed = manages(list.ScopeID())
		}
		if !allowed {
			return Forbidden
		}
		defined, err := r.CustomFields(ctx, workspace.ID)
		if err != nil {
			return err
		}
		schedules, err := r.RecurringWorkItems(ctx, workspace.ID, listID)
		if err != nil {
			return err
		}
		for _, i := range schedules {
			if manages(i.List.ScopeID()) {
				found = append(found, state.readRecurring(actor.UserID, defined, i))
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return found, nil
}

// Schedule returns the schedule with id.
func (uc RecurringItemUsecase) Schedule(ctx context.Context, actor Actor, workspaceID, id string) (found ReachedRecurringItem, err error) {
	err = uc.Repo.WithRecurringItemSnapshot(ctx, func(r RecurringItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		found, err = readManaged(ctx, r, actor, workspace.ID, strings.ToLower(id))
		return err
	})
	if err != nil {
		return ReachedRecurringItem{}, err
	}
	return found, nil
}

// recurringPlaceReader reads schedules and what decides who manages them.
type recurringPlaceReader interface {
	accessReader
	customFieldReader
	recurringItemReader
}

// readManaged returns the schedule with id if the actor manages it, as they may read it.
func readManaged(ctx context.Context, r recurringPlaceReader, actor Actor, workspaceID, id string) (ReachedRecurringItem, error) {
	i, state, defined, err := findManaged(ctx, r, actor, workspaceID, id)
	if err != nil {
		return ReachedRecurringItem{}, err
	}
	return state.readRecurring(actor.UserID, defined, i), nil
}

// findManaged returns the schedule with id with all its values if the actor manages it, what
// decides about access at its list, and the custom fields of the workspace.
func findManaged(ctx context.Context, r recurringPlaceReader, actor Actor, workspaceID, id string) (RecurringWorkItem, AccessState, []CustomField, error) {
	i, err := r.RecurringWorkItem(ctx, workspaceID, id)
	if err != nil {
		return RecurringWorkItem{}, AccessState{}, nil, err
	}
	state, err := r.ActorAccess(ctx, actor, workspaceID, i.List.ScopeID())
	if err != nil {
		return RecurringWorkItem{}, AccessState{}, nil, err
	}
	at := state.Decide(actor.UserID, i.List.ScopeID())
	if !at.Reaches() {
		return RecurringWorkItem{}, AccessState{}, nil, NotFound
	}
	if !at.Allows(ManageRecurringItems) {
		return RecurringWorkItem{}, AccessState{}, nil, Forbidden
	}
	defined, err := r.CustomFields(ctx, workspaceID)
	return i, state, defined, err
}

// RecurrencePreview describes a schedule that nobody saved.
type RecurrencePreview struct {
	ListID string
	RecurrenceSchedule
	// Values are nil to leave them out.
	Values *SavedItemValues
}

// Preview returns the next moments of a schedule from now, in its time zone. It fails as Create
// would.
func (uc RecurringItemUsecase) Preview(ctx context.Context, actor Actor, workspaceID string, p RecurrencePreview) (dates []time.Time, err error) {
	i := RecurringWorkItem{List: Node{ID: strings.ToLower(p.ListID)}, RecurrenceSchedule: p.RecurrenceSchedule}
	i.Recurrence = i.canonical()
	if p.Values != nil {
		if i.Values, err = storableValues(*p.Values); err != nil {
			return nil, err
		}
	}
	err = uc.Repo.WithRecurringItemSnapshot(ctx, func(r RecurringItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		i.WorkspaceID = workspace.ID
		if p.Values != nil {
			err = requireRecurring(ctx, r, actor, i, SavedItemValues{})
		} else {
			_, err = findRecurringPlace(ctx, r, actor, i)
		}
		if err != nil {
			return err
		}
		if err := i.validate(); err != nil {
			return err
		}
		now, err := r.Now(ctx)
		if err != nil {
			return err
		}
		if dates, err = i.dates(now, previewedDates); err == nil && len(dates) == 0 {
			err = RecurrenceOver
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return dates, nil
}

// storableValues returns v with its IDs as PostgreSQL writes them, or UnstorableValues or
// RefusedTemplateValues when it holds more than any work item.
func storableValues(v SavedItemValues) (SavedItemValues, error) {
	v = v.canonical()
	if err := v.validate(); err != nil {
		return SavedItemValues{}, err
	}
	if err := requireBounded(v.CustomFields); err != nil {
		return SavedItemValues{}, RefusedTemplateValues{err}
	}
	return v, nil
}

// recurringEvent describes an attempt to change the schedule with id for the audit trail.
func recurringEvent(action AuditAction, workspaceID, id string) AuditEvent {
	details := map[string]any{}
	if id != "" {
		details["schedule_id"] = id
	}
	return AuditEvent{Action: action, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}
}

// Create adds i, of which the list, the name, the dates and the values count. It returns
// ChoiceLimit, UnstorableValues, RecurrenceOver, and what requireRecurring and
// RecurrenceSchedule.validate do.
func (uc RecurringItemUsecase) Create(ctx context.Context, actor Actor, workspaceID string, i RecurringWorkItem) (_ ReachedRecurringItem, err error) {
	i.List.ID, i.Recurrence = strings.ToLower(i.List.ID), i.canonical()
	event := recurringEvent(AuditRecurringItemCreate, workspaceID, "")
	event.Details["list_id"], event.Details["name"] = i.List.ID, i.Name
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if i.Values, err = storableValues(i.Values); err != nil {
		return ReachedRecurringItem{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return ReachedRecurringItem{}, err
	}
	i.ID = id.String()
	var saved ReachedRecurringItem
	err = uc.Repo.WithRecurringItemTransaction(ctx, func(w RecurringItemWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		i.WorkspaceID = workspace.ID
		if err := requireRecurring(ctx, w, actor, i, SavedItemValues{}); err != nil {
			return err
		}
		if err := requireRoom(ctx, w, i); err != nil {
			return err
		}
		if err := i.plan(ctx, w, actor); err != nil {
			return err
		}
		if i.NextAt == nil {
			return RecurrenceOver
		}
		if err := w.InsertRecurringWorkItem(ctx, i); err != nil {
			return err
		}
		saved, err = readManaged(ctx, w, actor, workspace.ID, i.ID)
		return err
	})
	if err != nil {
		return ReachedRecurringItem{}, err
	}
	event.Details["schedule_id"] = saved.ID
	return saved, nil
}

// requireRoom returns ChoiceLimit when the list of i has as many schedules as it can.
func requireRoom(ctx context.Context, w RecurringItemWriter, i RecurringWorkItem) error {
	count, err := w.CountRecurringWorkItems(ctx, i.WorkspaceID, i.List.ID)
	if err == nil && count >= maxRecurringItems {
		return ChoiceLimit
	}
	return err
}

// plan makes the actor responsible for i and finds its next date from now, also while it is
// paused. It fails as RecurrenceSchedule.validate does.
func (i *RecurringWorkItem) plan(ctx context.Context, r clockReader, actor Actor) error {
	if err := i.validate(); err != nil {
		return err
	}
	now, err := r.Now(ctx)
	if err != nil {
		return err
	}
	i.Responsible = NamedReference{ID: actor.UserID}
	i.NextAt, err = i.next(now)
	return err
}

// RecurringItemPatch holds the changes of a schedule. Nil leaves a field as it is.
type RecurringItemPatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From         time.Time
	ListID, Name *string
	// Recurrence replaces the whole former one.
	Recurrence                              *Recurrence
	TimeZone, StartDate, EndDate, TimeOfDay *string
	// Values replace all former ones, except those that the actor may not view.
	Values *SavedItemValues
}

// reschedules reports whether patch names something that decides about the dates.
func (patch RecurringItemPatch) reschedules() bool {
	return patch.Recurrence != nil || patch.TimeZone != nil || patch.StartDate != nil || patch.EndDate != nil || patch.TimeOfDay != nil
}

// describe adds the changes that patch requests to the details of an audit event.
func (patch RecurringItemPatch) describe(details map[string]any) {
	if patch.Name != nil {
		details["name"] = *patch.Name
	}
	if patch.ListID != nil {
		details["list_id"] = strings.ToLower(*patch.ListID)
	}
	if patch.reschedules() {
		details["dates_changed"] = true
	}
	if patch.Values != nil {
		details["values_changed"] = true
	}
}

// apply changes i.
func (patch RecurringItemPatch) apply(i *RecurringWorkItem) {
	replace(&i.Name, patch.Name)
	replace(&i.Recurrence, patch.Recurrence)
	i.Recurrence = i.canonical()
	replace(&i.TimeZone, patch.TimeZone)
	replace(&i.StartDate, patch.StartDate)
	replace(&i.EndDate, patch.EndDate)
	replace(&i.TimeOfDay, patch.TimeOfDay)
}

// Update applies patch to the schedule with id, which stays paused if it is. It returns
// RecurringItemChanged when the schedule is no longer as the patch started from, Forbidden for
// another list when there are values that the actor may not view, because these could become
// visible there, and otherwise what Create does. RecurrenceOver is only for new dates.
func (uc RecurringItemUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch RecurringItemPatch) (ReachedRecurringItem, error) {
	event := recurringEvent(AuditRecurringItemUpdate, workspaceID, strings.ToLower(id))
	patch.describe(event.Details)
	var values SavedItemValues
	if patch.Values != nil {
		var err error
		if values, err = storableValues(*patch.Values); err != nil {
			uc.Audit.Result(ctx, event, err)
			return ReachedRecurringItem{}, err
		}
	}
	return uc.change(ctx, actor, event, id, patch.From, func(w RecurringItemWriter, m managedSchedule) (RecurringWorkItem, error) {
		i := m.RecurringWorkItem
		patch.apply(&i)
		i.Values = m.shown
		if patch.Values != nil {
			i.Values = values
		}
		if patch.ListID != nil {
			i.List.ID = strings.ToLower(*patch.ListID)
		}
		moves := i.List.ID != m.List.ID
		if moves && !m.hidden.isEmpty() {
			return RecurringWorkItem{}, Forbidden
		}
		if err := requireRecurring(ctx, w, actor, i, m.hidden); err != nil {
			return RecurringWorkItem{}, err
		}
		i.Values = i.Values.completed(m.hidden)
		if moves {
			if err := requireRoom(ctx, w, i); err != nil {
				return RecurringWorkItem{}, err
			}
		}
		if err := i.plan(ctx, w, actor); err != nil {
			return RecurringWorkItem{}, err
		}
		if i.NextAt == nil && patch.reschedules() {
			return RecurringWorkItem{}, RecurrenceOver
		}
		if i.Paused {
			i.NextAt = nil
		}
		return i, nil
	})
}

// Pause stops the schedule with id, as the actor last saw it at from, until somebody resumes it.
// Everything else about it stays. It works in an archived project too, because the schedule
// could only fail there. A paused schedule stays as it is.
func (uc RecurringItemUsecase) Pause(ctx context.Context, actor Actor, workspaceID, id string, from time.Time) (ReachedRecurringItem, error) {
	event := recurringEvent(AuditRecurringItemPause, workspaceID, strings.ToLower(id))
	return uc.change(ctx, actor, event, id, from, func(_ RecurringItemWriter, m managedSchedule) (RecurringWorkItem, error) {
		i := m.RecurringWorkItem
		i.Paused, i.NextAt = true, nil
		return i, nil
	})
}

// Resume goes on with the paused schedule with id, as the actor last saw it at from, at its next
// date from now. A schedule that is not paused stays as it is. Resume returns RecurrenceOver and
// what requireRecurring does.
func (uc RecurringItemUsecase) Resume(ctx context.Context, actor Actor, workspaceID, id string, from time.Time) (ReachedRecurringItem, error) {
	event := recurringEvent(AuditRecurringItemResume, workspaceID, strings.ToLower(id))
	return uc.change(ctx, actor, event, id, from, func(w RecurringItemWriter, m managedSchedule) (RecurringWorkItem, error) {
		i := m.RecurringWorkItem
		if !i.Paused {
			return i, nil
		}
		i.Paused, i.Values = false, m.shown
		if err := requireRecurring(ctx, w, actor, i, m.hidden); err != nil {
			return RecurringWorkItem{}, err
		}
		i.Values = i.Values.completed(m.hidden)
		if err := i.plan(ctx, w, actor); err != nil {
			return RecurringWorkItem{}, err
		}
		if i.NextAt == nil {
			return RecurringWorkItem{}, RecurrenceOver
		}
		return i, nil
	})
}

// managedSchedule is a schedule that the actor manages, with its values apart as
// AccessState.splitValues does.
type managedSchedule struct {
	RecurringWorkItem
	shown, hidden SavedItemValues
}

// change stores what alter makes of the schedule with id. To pause a paused schedule, or to resume
// one that runs, stores nothing. change returns RecurringItemChanged when the schedule is no
// longer as it was at from.
func (uc RecurringItemUsecase) change(ctx context.Context, actor Actor, event AuditEvent, id string, from time.Time, alter func(w RecurringItemWriter, m managedSchedule) (RecurringWorkItem, error)) (saved ReachedRecurringItem, err error) {
	defer func() { uc.Audit.Result(ctx, event, err) }()
	id = strings.ToLower(id)
	err = uc.Repo.WithRecurringItemTransaction(ctx, func(w RecurringItemWriter) error {
		workspace, err := LockForChange(ctx, w, actor, event.TargetID)
		if err != nil {
			return err
		}
		i, state, defined, err := findManaged(ctx, w, actor, workspace.ID, id)
		if err != nil {
			return err
		}
		if !sameRevision(from, i.UpdatedAt) {
			return RecurringItemChanged
		}
		m := managedSchedule{RecurringWorkItem: i}
		m.shown, m.hidden = state.splitValues(actor.UserID, defined, i)
		next, err := alter(w, m)
		if err != nil {
			return err
		}
		if event.Action == AuditRecurringItemUpdate || next.Paused != i.Paused {
			if err := w.UpdateRecurringWorkItem(ctx, next); err != nil {
				return err
			}
		}
		saved, err = readManaged(ctx, w, actor, workspace.ID, id)
		return err
	})
	if err != nil {
		return ReachedRecurringItem{}, err
	}
	return saved, nil
}

// Delete removes the schedule with id. Its work items stay.
func (uc RecurringItemUsecase) Delete(ctx context.Context, actor Actor, workspaceID, id string) (err error) {
	id = strings.ToLower(id)
	event := recurringEvent(AuditRecurringItemDelete, workspaceID, id)
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.Repo.WithRecurringItemTransaction(ctx, func(w RecurringItemWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		i, _, _, err := findManaged(ctx, w, actor, workspace.ID, id)
		if err != nil {
			return err
		}
		project, err := w.Project(ctx, workspace.ID, i.List.ProjectID)
		if err != nil {
			return err
		}
		if err := project.requireActive(); err != nil {
			return err
		}
		event.Details["name"] = i.Name
		return w.DeleteRecurringWorkItem(ctx, i)
	})
}
