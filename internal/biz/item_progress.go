package biz

import "context"

// ItemProgress is how far a set of work items is, counted by the effect of their status. It
// leaves out archived work items and those that the actor may not view.
type ItemProgress struct {
	NotStarted, InProgress, Completed, Cancelled int
	// Estimates is nil while the project does not estimate, and when the actor may view the
	// estimate of none of the work items.
	Estimates *EstimateProgress
}

// Total returns how many work items there are.
func (p ItemProgress) Total() int { return p.NotStarted + p.InProgress + p.Completed + p.Cancelled }

// EstimateProgress sums the estimates in the present scale of the project. It is about the
// work items whose estimate the actor may view, without the cancelled ones.
type EstimateProgress struct {
	Unit EstimationUnit
	// Total and Completed are decimal strings. They are empty for a scale without amounts,
	// whose values have no sum.
	Total, Completed string
	// Unestimated is how many work items have no estimate.
	Unestimated int
}

// EstimateMeasure is how the estimates of an EstimationScale add up.
type EstimateMeasure struct {
	ScaleName string
	Unit      EstimationUnit
	// HasAmounts is unset for a scale whose values have no sum.
	HasAmounts bool
}

// measure returns how the estimates of s add up, or nil without a scale.
func (s *EstimationScale) measure() *EstimateMeasure {
	if s == nil {
		return nil
	}
	return &EstimateMeasure{ScaleName: s.Name, Unit: s.Kind.Unit(), HasAmounts: s.hasAmounts()}
}

// ItemTally is what a set of work items adds up to, whatever the scale is.
type ItemTally struct {
	NotStarted, InProgress, Completed, Cancelled int
	// Estimable is how many of them, also cancelled ones, have an estimate field that the
	// actor may view.
	Estimable int
	// Unestimated, EstimateTotal and EstimateCompleted are as in EstimateProgress. A value
	// without an amount counts as nothing in the sums.
	Unestimated                      int
	EstimateTotal, EstimateCompleted string
}

// Progress returns what t says about work items whose estimates add up as m tells. m is nil
// for a project that does not estimate.
func (t ItemTally) Progress(m *EstimateMeasure) ItemProgress {
	p := ItemProgress{NotStarted: t.NotStarted, InProgress: t.InProgress, Completed: t.Completed, Cancelled: t.Cancelled}
	if m == nil || t.Estimable == 0 {
		return p
	}
	p.Estimates = &EstimateProgress{Unestimated: t.Unestimated}
	if m.HasAmounts {
		p.Estimates.Unit, p.Estimates.Total, p.Estimates.Completed = m.Unit, t.EstimateTotal, t.EstimateCompleted
	}
	return p
}

// ProgressSnapshot reads the progress of work and what decides access to it at one moment.
type ProgressSnapshot interface {
	memberWorkspaceReader
	ProjectReader
	estimationScaleReader
	// TallyProject adds up the work items of the project that the actor may view, without the
	// archived ones.
	TallyProject(ctx context.Context, actor Actor, workspaceID, projectID string) (ItemTally, error)
}

// ProgressRepo reads the progress of work.
type ProgressRepo interface {
	WithProgressSnapshot(context.Context, func(ProgressSnapshot) error) error
}

// ProgressUsecase shows how far work is. A total never tells of a work item or an estimate
// that the actor may not view.
type ProgressUsecase struct {
	Repo ProgressRepo
}

// Project returns the progress of the project with id. It returns NotFound unless the actor
// reaches the project.
func (uc ProgressUsecase) Project(ctx context.Context, actor Actor, workspaceID, id string) (progress ItemProgress, err error) {
	err = uc.Repo.WithProgressSnapshot(ctx, func(r ProgressSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		p, err := r.Project(ctx, workspace.ID, id)
		if err != nil {
			return err
		}
		if _, err := requireReached(ctx, r, actor, workspace.ID, p.ID); err != nil {
			return err
		}
		scale, err := projectScale(ctx, r, p)
		if err != nil {
			return err
		}
		tally, err := r.TallyProject(ctx, actor, workspace.ID, p.ID)
		progress = tally.Progress(scale.measure())
		return err
	})
	if err != nil {
		return ItemProgress{}, err
	}
	return progress, nil
}
