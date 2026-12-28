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
	ProjectReader
	navigationReader
	estimationScaleReader
	// Cycles returns all cycles of the project by their dates.
	Cycles(ctx context.Context, workspaceID, projectID string) ([]Cycle, error)
	// Cycle returns the cycle with id of the project, or NotFound.
	Cycle(ctx context.Context, workspaceID, projectID, id string) (Cycle, error)
	// VisibleCycles returns the IDs of the cycles of the project that have a work item of
	// which the actor may view the cycles, also an archived one.
	VisibleCycles(ctx context.Context, actor Actor, workspaceID, projectID string) ([]string, error)
	// TallyCycles adds up, by the ID of the cycle, the work items of which the actor may view
	// the cycles, without the archived ones.
	TallyCycles(ctx context.Context, actor Actor, workspaceID, projectID string) (map[string]ItemTally, error)
	// CountVisibleWorkItems returns how many work items of the project the actor may view,
	// without the archived ones.
	CountVisibleWorkItems(ctx context.Context, actor Actor, workspaceID, projectID string) (int, error)
}

// CycleReader reads the cycles of a project with their work items at one moment.
type CycleReader interface {
	memberWorkspaceReader
	cycleReader
	itemListReader
	// VisibleCycleItems returns limit of the work items that the cycle has and of which the
	// actor may view the cycles, without the archived ones, after offset, the newest first,
	// and how many there are.
	VisibleCycleItems(ctx context.Context, actor Actor, c Cycle, offset, limit int) ([]WorkItem, int, error)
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

// cycleViewer is what decides how one user finds the cycles of a project.
type cycleViewer struct {
	actor   Actor
	project Project
	// limited is set when the user reaches only a part of the project. visible has then the
	// IDs of the cycles that they find, and is nil otherwise.
	limited bool
	visible []string
}

// reachCycles returns how the actor finds the cycles of the project: all of them when they
// reach the project, and otherwise those with a work item that they may view. It returns
// NotFound unless they reach something in the project.
func reachCycles(ctx context.Context, r cycleReader, actor Actor, workspaceID, projectID string) (cycleViewer, error) {
	p, err := r.Project(ctx, workspaceID, projectID)
	if err != nil {
		return cycleViewer{}, err
	}
	state, err := r.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return cycleViewer{}, err
	}
	viewer := cycleViewer{actor: actor, project: p}
	if state.Decide(actor.UserID, p.ID).Reaches() {
		return viewer, nil
	}
	viewer.limited = true
	if viewer.visible, err = r.VisibleCycles(ctx, actor, workspaceID, p.ID); err != nil {
		return cycleViewer{}, err
	}
	leads := func(s NavigationScope) bool { return s.ID == p.ID }
	if len(viewer.visible) > 0 || slices.ContainsFunc(state.navigation(actor.UserID, nil), leads) {
		return viewer, nil
	}
	items, err := r.CountVisibleWorkItems(ctx, actor, workspaceID, p.ID)
	if err != nil {
		return cycleViewer{}, err
	}
	if items == 0 {
		return cycleViewer{}, NotFound
	}
	return viewer, nil
}

func (v cycleViewer) finds(c Cycle) bool { return !v.limited || slices.Contains(v.visible, c.ID) }

// cycle returns the cycle with id, or NotFound unless the user finds it.
func (v cycleViewer) cycle(ctx context.Context, r cycleReader, id string) (Cycle, error) {
	c, err := r.Cycle(ctx, v.project.WorkspaceID, v.project.ID, id)
	if err != nil {
		return Cycle{}, err
	}
	if !v.finds(c) {
		return Cycle{}, NotFound
	}
	return c, nil
}

// reached returns those of cycles that the user finds, with how far each is for them.
func (v cycleViewer) reached(ctx context.Context, r cycleReader, cycles ...Cycle) ([]ReachedCycle, error) {
	scale, err := projectScale(ctx, r, v.project)
	if err != nil {
		return nil, err
	}
	tallies, err := r.TallyCycles(ctx, v.actor, v.project.WorkspaceID, v.project.ID)
	if err != nil {
		return nil, err
	}
	var found []ReachedCycle
	for _, c := range cycles {
		if v.finds(c) {
			found = append(found, ReachedCycle{Cycle: c, Limited: v.limited, Progress: tallies[c.ID].Progress(scale)})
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
	c, err := viewer.cycle(ctx, r, id)
	if err != nil {
		return ReachedCycle{}, err
	}
	reached, err := viewer.reached(ctx, r, c)
	if err != nil {
		return ReachedCycle{}, err
	}
	return reached[0], nil
}
