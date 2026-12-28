package biz

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
)

// maxOpenCycles is how many cycles of a project can be planned or active.
const maxOpenCycles = 200

// CycleState is how far a cycle is. It only goes forward.
type CycleState string

const (
	CyclePlanned CycleState = "PLANNED"
	CycleActive  CycleState = "ACTIVE"
	CycleEnded   CycleState = "CLOSED"
)

// Cycle is a period for which a project plans work. IDs are written as PostgreSQL returns
// them.
type Cycle struct {
	ID, WorkspaceID, ProjectID, Name, Description string
	// Owner is a member, or empty. It gives no authority.
	Owner NamedReference
	// StartDate and EndDate are written as YYYY-MM-DD. Both days belong to the cycle.
	StartDate, EndDate string
	State              CycleState
	// StartedAt is nil while the cycle is planned.
	StartedAt *time.Time
	CreatedAt time.Time
	// UpdatedAt is later after every change of the cycle itself, so it tells two states
	// apart. Another work item is no such change.
	UpdatedAt time.Time
}

// requireDates returns InvalidStartDate or InvalidEndDate unless c has both dates in their
// order.
func (c Cycle) requireDates() error {
	if c.StartDate == "" || !isDate(c.StartDate) {
		return InvalidStartDate
	}
	// Dates in this form have the order of their texts.
	if c.EndDate == "" || !isDate(c.EndDate) || c.EndDate < c.StartDate {
		return InvalidEndDate
	}
	return nil
}

// requireOpen returns CycleClosed when nobody can change c any more.
func (c Cycle) requireOpen() error {
	if c.State == CycleEnded {
		return CycleClosed
	}
	return nil
}

// overlaps reports whether c and other share a day.
func (c Cycle) overlaps(other Cycle) bool {
	return c.StartDate <= other.EndDate && other.StartDate <= c.EndDate
}

// openCycles returns those of cycles that are not closed. Only they get in each other's way.
func openCycles(cycles []Cycle) []Cycle {
	return slices.DeleteFunc(slices.Clone(cycles), func(c Cycle) bool { return c.State == CycleEnded })
}

// clashes reports whether one of open, which c can be among, shares a day with c.
func (c Cycle) clashes(open []Cycle) bool {
	return slices.ContainsFunc(open, func(other Cycle) bool { return other.ID != c.ID && c.overlaps(other) })
}

// areParallel reports whether two of open share a day or are active.
func areParallel(open []Cycle) bool {
	active := 0
	for _, c := range open {
		if c.State == CycleActive {
			active++
		}
		if c.clashes(open) {
			return true
		}
	}
	return active > 1
}

// ReachedCycle is a cycle as one user finds it.
type ReachedCycle struct {
	Cycle
	// Limited is set for a user who reaches only a part of the project. Leave out the
	// description then.
	Limited bool
	// Progress is about the work items whose cycles the user may view.
	Progress ItemProgress
}

// CycleSettings are how a project plans its cycles.
type CycleSettings struct {
	AllowsParallel bool
	// ProjectUpdatedAt is the UpdatedAt of the project, from which a change starts.
	ProjectUpdatedAt time.Time
}

// cycleReader reads the cycles of a project and decides who finds them.
type cycleReader interface {
	itemSetReader
	// Cycles returns all cycles of the project by their dates.
	Cycles(ctx context.Context, workspaceID, projectID string) ([]Cycle, error)
	// Cycle returns the cycle with id of the project, or NotFound.
	Cycle(ctx context.Context, workspaceID, projectID, id string) (Cycle, error)
}

// CycleReader reads the cycles of a project with their work items at one moment.
type CycleReader interface {
	memberWorkspaceReader
	cycleReader
	itemSetPageReader
}

// CycleRepo stores the cycles of projects.
type CycleRepo interface {
	// WithCycleReader runs fn on one snapshot of the database.
	WithCycleReader(context.Context, func(CycleReader) error) error
	WithCycleTransaction(context.Context, func(CycleWriter) error) error
}

// CycleWriter changes cycles inside one transaction. Call its methods with the workspace
// locked.
type CycleWriter interface {
	peopleLocker
	cycleReader
	cycleItemWriter
	// InsertCycle stores c, which is planned.
	InsertCycle(ctx context.Context, c Cycle) error
	// UpdateCycle stores the name, description, owner and dates of c and makes its UpdatedAt
	// later.
	UpdateCycle(ctx context.Context, c Cycle) error
	// StartCycle makes the planned cycle active since at. None of its work items may be in
	// another active cycle.
	StartCycle(ctx context.Context, c Cycle, at time.Time) error
	// DeleteCycle removes the cycle, and nothing remains of what it had.
	DeleteCycle(ctx context.Context, c Cycle) error
	// AllowParallelCycles stores whether the project has them and gives the project a later
	// UpdatedAt.
	AllowParallelCycles(ctx context.Context, workspaceID, projectID string, allowed bool) error
}

// newCycle gives a planned cycle to store a new UUIDv7.
func newCycle(c Cycle) (Cycle, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return Cycle{}, err
	}
	c.ID, c.State = id.String(), CyclePlanned
	return c, nil
}

// reachCycles returns how the actor finds the cycles of the project, as reachItemSets does.
func reachCycles(ctx context.Context, r cycleReader, actor Actor, workspaceID, projectID string) (itemSetViewer, error) {
	return reachItemSets(ctx, r, actor, workspaceID, projectID, CyclesField)
}

// findCycle returns the cycle with id, or NotFound unless the user finds it.
func findCycle(ctx context.Context, r cycleReader, viewer itemSetViewer, id string) (Cycle, error) {
	c, err := r.Cycle(ctx, viewer.project.WorkspaceID, viewer.project.ID, id)
	if err != nil {
		return Cycle{}, err
	}
	if !viewer.finds(c.ID) {
		return Cycle{}, NotFound
	}
	return c, nil
}

// reachedCycles returns those of cycles that the user finds, with how far each is for them.
func reachedCycles(ctx context.Context, r cycleReader, viewer itemSetViewer, cycles ...Cycle) ([]ReachedCycle, error) {
	progress, err := viewer.progress(ctx, r)
	if err != nil {
		return nil, err
	}
	var found []ReachedCycle
	for _, c := range cycles {
		if viewer.finds(c.ID) {
			found = append(found, ReachedCycle{Cycle: c, Limited: viewer.limited, Progress: progress(c.ID)})
		}
	}
	return found, nil
}

// readCycle returns the cycle with id as the actor finds it, or NotFound.
func readCycle(ctx context.Context, r cycleReader, actor Actor, workspaceID, projectID, id string) (ReachedCycle, error) {
	viewer, err := reachCycles(ctx, r, actor, workspaceID, projectID)
	if err != nil {
		return ReachedCycle{}, err
	}
	c, err := findCycle(ctx, r, viewer, id)
	if err != nil {
		return ReachedCycle{}, err
	}
	reached, err := reachedCycles(ctx, r, viewer, c)
	if err != nil {
		return ReachedCycle{}, err
	}
	return reached[0], nil
}
