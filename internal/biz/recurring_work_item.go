package biz

import (
	"context"
	"errors"
	"slices"
	"time"
)

// RecurringWorkItem is a schedule on which a list gets new work items. Each of these is a work
// item of its own, which nothing that happens to the schedule changes.
type RecurringWorkItem struct {
	ID, WorkspaceID, Name string
	// List gets the work items, also while it is in the Trash.
	List          Node
	ListIsTrashed bool
	RecurrenceSchedule
	// Values were possible in the list when they were saved. What they name can be gone.
	Values SavedItemValues
	Paused bool
	// NextAt is the moment of the next work item. It is nil while the schedule is paused and
	// after its last date.
	NextAt *time.Time
	// Responsible is who last saved or resumed the schedule. It creates work items with their
	// access, so that nobody can use the rights of somebody else. It is empty for a deleted
	// account.
	Responsible NamedReference
	// FailedOccurrences counts the dates that still have a failure instead of a work item.
	FailedOccurrences int
	CreatedAt         time.Time
	// UpdatedAt is later after every change that somebody makes, so it tells two states apart.
	UpdatedAt time.Time
}

// newWorkItem returns what each work item of s starts as.
func (s RecurringWorkItem) newWorkItem() NewWorkItem {
	return NewWorkItem{ListID: s.List.ID, StatusID: s.Values.StatusID, WorkItemValues: s.Values.WorkItemValues}
}

// ReachedRecurringItem is a schedule as one user may read it.
type ReachedRecurringItem struct {
	// RecurringWorkItem lacks the values in fields that the user may not view.
	RecurringWorkItem
	// HidesValues is set when there are such values.
	HidesValues bool
}

// LocalNext returns NextAt in the time zone of the schedule, or nil.
func (i ReachedRecurringItem) LocalNext() (*time.Time, error) {
	if i.NextAt == nil {
		return nil, nil
	}
	zone, err := time.LoadLocation(i.TimeZone)
	if err != nil {
		return nil, err
	}
	local := i.NextAt.In(zone)
	return &local, nil
}

// readRecurring returns i as the user may read it. s has to hold the scope of its list.
func (s AccessState) readRecurring(userID string, defined []CustomField, i RecurringWorkItem) ReachedRecurringItem {
	shown, hidden := s.splitValues(userID, defined, i)
	i.Values = shown
	return ReachedRecurringItem{RecurringWorkItem: i, HidesValues: !hidden.isEmpty()}
}

// splitValues returns the values of i that the user may view, and the others. Values in custom
// fields that are gone are in neither.
func (s AccessState) splitValues(userID string, defined []CustomField, i RecurringWorkItem) (shown, hidden SavedItemValues) {
	views := s.savedValueViewer(userID, newItemResource(Actor{UserID: userID}, i.List), defined)
	hidden = i.Values.keeping(func(key string) bool {
		exists := isStandardFieldKey(key) || slices.ContainsFunc(defined, func(f CustomField) bool { return f.Key == key })
		return exists && !views(key)
	})
	return i.Values.keeping(views), hidden
}

// isEmpty reports whether v has a value in no field.
func (v SavedItemValues) isEmpty() bool {
	for _, text := range v.texts() {
		if *text != nil {
			return false
		}
	}
	for _, list := range v.lists() {
		if *list != nil {
			return false
		}
	}
	return len(v.CustomFields) == 0
}

// recurringItemReader reads schedules. It does not ask whether anybody may see them.
type recurringItemReader interface {
	// RecurringWorkItem returns the schedule with id of the workspace, or NotFound.
	RecurringWorkItem(ctx context.Context, workspaceID, id string) (RecurringWorkItem, error)
	// RecurringWorkItems returns the schedules of the list, or of the whole workspace when listID
	// is empty, by name.
	RecurringWorkItems(ctx context.Context, workspaceID, listID string) ([]RecurringWorkItem, error)
}

// RecurringItemSnapshot reads schedules and what decides about them at one moment.
type RecurringItemSnapshot interface {
	memberWorkspaceReader
	navigationReader
	newItemReader
	recurringItemReader
	clockReader
}

type clockReader interface {
	// Now returns the time by the clock of the database, which measures all timers and decides
	// what is due. Read it after a lock, which can take time.
	Now(ctx context.Context) (time.Time, error)
}

// RecurringItemRepo stores schedules.
type RecurringItemRepo interface {
	WithRecurringItemSnapshot(context.Context, func(RecurringItemSnapshot) error) error
	WithRecurringItemTransaction(context.Context, func(RecurringItemWriter) error) error
}

// RecurringItemWriter changes schedules inside one transaction, with the workspace locked.
type RecurringItemWriter interface {
	workspaceLocker
	newItemReader
	recurringItemReader
	clockReader
	// CountRecurringWorkItems returns how many schedules the list has.
	CountRecurringWorkItems(ctx context.Context, workspaceID, listID string) (int, error)
	InsertRecurringWorkItem(ctx context.Context, i RecurringWorkItem) error
	// UpdateRecurringWorkItem stores everything about i that can change, and makes UpdatedAt
	// later.
	UpdateRecurringWorkItem(ctx context.Context, i RecurringWorkItem) error
	DeleteRecurringWorkItem(ctx context.Context, i RecurringWorkItem) error
}

// findRecurringPlace returns the list of i, where the actor has to hold ManageRecurringItems and to
// be able to create a work item with the values of i. Otherwise it returns NotFound, Forbidden and
// what findNewItemPlace does.
func findRecurringPlace(ctx context.Context, r newItemReader, actor Actor, i RecurringWorkItem) (newItemPlace, error) {
	list, err := r.Node(ctx, i.WorkspaceID, ListNode, i.List.ID)
	if err != nil {
		return newItemPlace{}, err
	}
	if _, err := requireReached(ctx, r, actor, i.WorkspaceID, list.ScopeID(), ManageRecurringItems, CreateWorkItem); err != nil {
		return newItemPlace{}, err
	}
	return findNewItemPlace(ctx, r, actor, i.WorkspaceID, list.ID, i.newWorkItem())
}

// requireRecurring returns nil when the actor could create what i describes in its list now, with
// the values of i and those of kept in the fields that i leaves out. kept are what the schedule has
// already and the actor may not view. Otherwise requireRecurring returns what findRecurringPlace
// does, and as RefusedTemplateValues everything that is wrong with the values: MissingItemTitle,
// ParentInTemplate and what newItemPlace.compose does. A custom field that refers to work items
// cannot have a value, because not everybody who manages the schedule could view these. When only
// kept is wrong, requireRecurring returns Forbidden, and it never tells about kept otherwise.
func requireRecurring(ctx context.Context, r newItemReader, actor Actor, i RecurringWorkItem, kept SavedItemValues) error {
	whole := i
	whole.Values = i.Values.completed(kept)
	p, err := findRecurringPlace(ctx, r, actor, whole)
	if err != nil {
		return err
	}
	refused := p.requireRecurringValues(ctx, r, actor, whole)
	if refusesValues(refused) && !kept.isEmpty() {
		if refused = p.requireRecurringValues(ctx, r, actor, i); refused == nil {
			return Forbidden
		}
	}
	if refusesValues(refused) {
		return RefusedTemplateValues{refused}
	}
	return refused
}

// requireRecurringValues returns everything that is wrong with the values of i at p.
func (p newItemPlace) requireRecurringValues(ctx context.Context, r itemValuesReader, actor Actor, i RecurringWorkItem) error {
	var refused error
	if i.Values.Title == nil || *i.Values.Title == "" {
		refused = MissingItemTitle
	}
	if i.Values.ParentID != nil {
		refused = errors.Join(refused, ParentInTemplate)
	}
	n := i.newWorkItem()
	_, err := p.compose(ctx, r, actor, n)
	if err != nil && !refusesValues(err) {
		return err
	}
	for _, f := range p.defined {
		if _, named := n.CustomFields[f.Key]; !named || f.Type != WorkItemsField {
			continue
		}
		fields, found := errors.AsType[RefusedValues](err)
		if !found {
			fields = RefusedValues{}
			err = errors.Join(err, fields)
		}
		fields[f.Key] = InvalidFieldValue
	}
	return errors.Join(refused, err)
}
