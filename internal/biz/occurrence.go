package biz

import (
	"context"
	"errors"
	"maps"
	"slices"
	"time"
)

// OccurrenceFailure says why a schedule could not create a work item. Clients show it in their
// own language.
type OccurrenceFailure string

const (
	// ResponsibleDeleted is a schedule whose responsible person has no account any more.
	ResponsibleDeleted OccurrenceFailure = "RESPONSIBLE_DELETED"
	// ResponsibleNotMember is a responsible person outside the workspace, or without an enabled
	// Staff identity.
	ResponsibleNotMember OccurrenceFailure = "RESPONSIBLE_NOT_MEMBER"
	// PermissionLost is a responsible person who may no longer manage schedules in the list or
	// create the work item there with each of its values.
	PermissionLost OccurrenceFailure = "PERMISSION_LOST"
	// ListUnavailable is a list in the Trash.
	ListUnavailable OccurrenceFailure = "LIST_UNAVAILABLE"
	// ListInArchivedProject is a list of an archived project.
	ListInArchivedProject OccurrenceFailure = "PROJECT_ARCHIVED"
	// ListLacksWorkflow is a list without any workflow.
	ListLacksWorkflow OccurrenceFailure = "LIST_WITHOUT_WORKFLOW"
	// OccurrenceValuesRefused is about the values of the schedule, which Occurrence.Refused names.
	OccurrenceValuesRefused OccurrenceFailure = "VALUES_REFUSED"
)

// Occurrence is what became of one date on which a schedule was due: a work item or a Failure. A
// schedule has one for each date, however often that is tried.
type Occurrence struct {
	ID, WorkspaceID, ScheduleID string
	// At is the date, and TimeZone that of the schedule when it was due.
	At       time.Time
	TimeZone string
	// ItemID is empty for a failure and once the work item is purged.
	ItemID string
	// Failure is empty when there is, or was, a work item.
	Failure OccurrenceFailure
	// Refused are the fields that OccurrenceValuesRefused is about.
	Refused     []RefusedField
	AttemptedAt time.Time
}

// RefusedField is a field with which a schedule could not create a work item.
type RefusedField struct {
	// Key is empty for a field that the responsible person may not view.
	Key string `json:"key"`
	// FieldID is that of a custom field, and empty for any other one and for one that was gone
	// already. A later field can have the same key.
	FieldID string `json:"fieldId,omitempty"`
	// Missing is set for a required field without a value, and not for a value that is impossible.
	Missing bool `json:"missing,omitempty"`
}

// ReachedOccurrence is an occurrence as one user may read it.
type ReachedOccurrence struct {
	// Occurrence lacks the fields that the user may not view.
	Occurrence
	// LocalAt is At in TimeZone.
	LocalAt time.Time
	// Item is nil without a work item that the user may view.
	Item *ItemReference
	// FieldNames are the names of the custom fields in Refused that exist, by key.
	FieldNames map[string]string
	// HidesFields is set when Refused lacks some.
	HidesFields bool
}

// SourceSchedule is the schedule that created a work item. The name and the date are those of
// that time.
type SourceSchedule struct {
	// ID is empty once the schedule is deleted, and for a user who does not manage it. ScopeID
	// is that of its present list.
	ID, ScopeID string
	Name        string
	// At is in the time zone that the schedule had.
	At time.Time
}

// OccurrencePosition is where an occurrence is among those of its schedule, the latest first.
type OccurrencePosition struct {
	At time.Time
	ID string
}

// DueSchedule names a schedule of which a date is there.
type DueSchedule struct {
	ID, WorkspaceID string
	At              time.Time
}

// scheduleSourceReader reads from which schedules work items came.
type scheduleSourceReader interface {
	accessReader
	// ScheduleSource returns the schedule that created the work item with id, or nil. It does not
	// ask whether anybody may know of it.
	ScheduleSource(ctx context.Context, workspaceID, id string) (*SourceSchedule, error)
}

// occurrenceReader reads what became of the dates of schedules. It does not ask whether anybody
// may see that.
type occurrenceReader interface {
	// Occurrences returns up to limit occurrences of the schedule after the position, or the
	// first ones when that is nil, the latest first.
	Occurrences(ctx context.Context, workspaceID, scheduleID string, after *OccurrencePosition, limit int) ([]Occurrence, error)
}

// OccurrenceSnapshot reads occurrences and what decides about them at one moment.
type OccurrenceSnapshot interface {
	memberWorkspaceReader
	recurringPlaceReader
	itemReferenceReader
	occurrenceReader
}

// OccurrenceWriter creates the work items of schedules inside one transaction.
type OccurrenceWriter interface {
	WorkItemWriter
	recurringItemReader
	// LockWorkspaceForCleanup locks the workspace as LockWorkspace does, in nobody's name.
	LockWorkspaceForCleanup(ctx context.Context, id string) error
	// Occurrence returns the occurrence of the schedule with id, or NotFound.
	Occurrence(ctx context.Context, workspaceID, scheduleID, id string) (Occurrence, error)
	// HasOccurrence reports whether the schedule has one for the date.
	HasOccurrence(ctx context.Context, i RecurringWorkItem, at time.Time) (bool, error)
	// SaveOccurrence stores a new occurrence, or the result of another attempt.
	SaveOccurrence(ctx context.Context, o Occurrence) error
	// InsertScheduleSource stores that the work item of o came from i as it is now.
	InsertScheduleSource(ctx context.Context, i RecurringWorkItem, o Occurrence) error
	// PlanNextOccurrence stores NextAt of i. This is no change of the schedule by anybody, so
	// UpdatedAt stays.
	PlanNextOccurrence(ctx context.Context, i RecurringWorkItem) error
}

// OccurrenceRepo stores what became of the dates of schedules.
type OccurrenceRepo interface {
	WithOccurrenceSnapshot(context.Context, func(OccurrenceSnapshot) error) error
	WithOccurrenceTransaction(context.Context, func(OccurrenceWriter) error) error
	// DueSchedules returns up to limit schedules after the given one, which is nil at first, that
	// are due, in the order of their dates.
	DueSchedules(ctx context.Context, after *DueSchedule, limit int) ([]DueSchedule, error)
}

// valueFailureFields are the fields of a work item that failures of its values are about.
var valueFailureFields = []struct {
	failure Failure
	key     string
}{
	{InvalidInitialStatus, StatusItemField},
	{UnavailableType, TypeItemField},
	{UnknownPriority, PriorityItemField},
	{UnknownEstimate, EstimateField},
	{UnknownLabel, LabelsField},
	{ItemLabelLimit, LabelsField},
	{AssigneeIneligible, AssigneesField},
	{AssigneeLimit, AssigneesField},
	{UnassignedPrimary, PrimaryField},
	{InvalidStartDate, StartDateField},
	{InvalidDueDate, DueDateField},
	{InvalidReviewLink, ReviewLinkItemField},
}

// refusedFields returns the fields that err, a failure of the creation of a work item, is about.
// It is empty for every other error. defined are the custom fields of the workspace.
func refusedFields(err error, defined []CustomField) []RefusedField {
	var refused []RefusedField
	add := func(f RefusedField) {
		if !slices.Contains(refused, f) {
			refused = append(refused, f)
		}
	}
	for _, f := range valueFailureFields {
		if errors.Is(err, f.failure) {
			add(RefusedField{Key: f.key})
		}
	}
	if text, ok := errors.AsType[RefusedReferences](err); ok {
		add(RefusedField{Key: text.Field})
	}
	custom, _ := errors.AsType[RefusedValues](err)
	for _, key := range slices.Sorted(maps.Keys(custom)) {
		f := RefusedField{Key: key, Missing: custom[key] == FieldValueRequired}
		if n := slices.IndexFunc(defined, func(c CustomField) bool { return c.Key == key }); n >= 0 {
			f.FieldID = defined[n].ID
		}
		add(f)
	}
	return refused
}

// refusal returns the failure of an occurrence for which the creation of its work item returned
// err, or an empty one when err is not about the schedule and its place.
func refusal(err error, defined []CustomField) (OccurrenceFailure, []RefusedField) {
	switch {
	case errors.Is(err, NotFound), errors.Is(err, Forbidden):
		return PermissionLost, nil
	case errors.Is(err, ProjectArchived):
		return ListInArchivedProject, nil
	case errors.Is(err, ListWithoutWorkflow):
		return ListLacksWorkflow, nil
	}
	if fields := refusedFields(err, defined); len(fields) > 0 {
		return OccurrenceValuesRefused, fields
	}
	return "", nil
}

// readOccurrence returns o as the user may read it, without its Item. They have to manage the
// schedule i, and s has to hold the scope of its list.
func (s AccessState) readOccurrence(userID string, defined []CustomField, i RecurringWorkItem, o Occurrence) (ReachedOccurrence, error) {
	zone, err := time.LoadLocation(o.TimeZone)
	if err != nil {
		return ReachedOccurrence{}, err
	}
	reached := ReachedOccurrence{Occurrence: o, LocalAt: o.At.In(zone), FieldNames: map[string]string{}}
	on := newItemResource(Actor{UserID: userID}, i.List)
	views, history := s.savedValueViewer(userID, on, defined), s.DecideOn(userID, on).activityView(defined)
	reached.Refused = nil
	for _, f := range o.Refused {
		at := slices.IndexFunc(defined, func(c CustomField) bool { return c.ID == f.FieldID })
		// A deleted custom field shows as in the history: only to whoever may view every field.
		visible := f.Key != "" && history.shows(FieldChange{Field: f.Key, FieldID: f.FieldID}) || at >= 0 && views(f.Key)
		if !visible {
			reached.HidesFields = true
			continue
		}
		reached.Refused = append(reached.Refused, f)
		if at >= 0 {
			reached.FieldNames[f.Key] = defined[at].Name
		}
	}
	return reached, nil
}

// addItems gives each of occurrences its work item, if the actor may view it now.
func addItems(ctx context.Context, r itemReferenceReader, actor Actor, workspaceID string, occurrences []ReachedOccurrence) error {
	var ids []string
	for _, o := range occurrences {
		ids = append(ids, named(o.ItemID)...)
	}
	if len(ids) == 0 {
		return nil
	}
	visible, err := r.ItemReferences(ctx, actor, workspaceID, ids)
	if err != nil {
		return err
	}
	for n, o := range occurrences {
		if at := slices.IndexFunc(visible, func(i ItemReference) bool { return i.ID == o.ItemID }); at >= 0 {
			occurrences[n].Item = &visible[at]
		}
	}
	return nil
}

// sourceSchedule returns the schedule that created i, or nil without one. Whoever may view i sees
// the name and the date, and only who manages the schedule its ID.
func (i ReachedWorkItem) sourceSchedule(ctx context.Context, r scheduleSourceReader, actor Actor) (*SourceSchedule, error) {
	source, err := r.ScheduleSource(ctx, i.WorkspaceID, i.ID)
	if err != nil || source == nil || source.ID == "" {
		return source, err
	}
	_, err = requireReached(ctx, r, actor, i.WorkspaceID, source.ScopeID, ManageRecurringItems)
	if errors.Is(err, NotFound) || errors.Is(err, Forbidden) {
		source.ID, err = "", nil
	}
	return source, err
}

// occurrenceCursor is what a cursor of occurrences holds.
type occurrenceCursor struct {
	// Of is the schedule.
	Of string    `json:"of"`
	At time.Time `json:"at"`
	ID string    `json:"id"`
}

func (c occurrenceCursor) place() (time.Time, string) { return c.At, c.ID }

// readOccurrenceCursor returns the position in the cursor, nil for an empty one, or UnknownCursor
// for one of another schedule.
func readOccurrenceCursor(cursor, scheduleID string) (*OccurrencePosition, error) {
	if cursor == "" {
		return nil, nil
	}
	c, err := readPlaceCursor[occurrenceCursor](cursor)
	if err == nil && c.Of != scheduleID {
		err = UnknownCursor
	}
	return &OccurrencePosition{At: c.At, ID: c.ID}, err
}
