package biz

import "context"

// CycleReport compares the plan of a cycle with its delivery, for the work items whose cycles
// the actor may view. That of a closed cycle comes from its snapshot.
type CycleReport struct {
	// ScaleName is the estimation scale, empty when the actor may view no estimate.
	ScaleName string
	// Workload is nil when the actor may view the assignees of none of the work items.
	Workload *CycleWorkload
	// Scope is nil while the cycle is planned.
	Scope *CycleScope
}

// CycleWorkload divides work items among their assignees. One with several assignees counts
// for each of them, and one whose assignees the actor may not view for nobody.
type CycleWorkload struct {
	// People are the assignees by name.
	People     []WorkloadShare
	Unassigned ItemProgress
}

// WorkloadShare is the part of one assignee.
type WorkloadShare struct {
	Person   NamedReference
	Progress ItemProgress
}

// CycleScope tells which work items a cycle had at its start, and what came and went since
// then. What it has is Initial and Added without Removed. One that came and went counts in
// both.
type CycleScope struct {
	Initial, Added, Removed ScopeShare
}

// ScopeShare is a part of the work items of a cycle.
type ScopeShare struct {
	Count int
	// Estimate is the sum of the estimates as a decimal string, also of cancelled work items. It
	// is empty for a scale without amounts, and when the actor may view none of the estimates of
	// the cycle.
	Estimate string
	// Items are the first maxNamedItems, the oldest first. They are missing in what the cycle had
	// at its start.
	Items []ScopeItem
}

// ScopeItem is a work item that came or went.
type ScopeItem struct {
	ItemReference
	// Trashed is set when it is in the Trash now, which only one of a closed cycle can be.
	Trashed bool
}

// WorkloadTally is a WorkloadShare whatever the scale is. Person is empty for the work items
// without an assignee.
type WorkloadTally struct {
	Person NamedReference
	Tally  ItemTally
}

// CycleResult is a work item as it was when its cycle was closed.
type CycleResult struct {
	ItemReference
	Status       WorkflowStatus
	CategoryName string
	// Estimate is the label, empty for none. It is nil when the project did not estimate, and when
	// the actor may not view it now.
	Estimate *string
	// ShowsAssignees is unset when the actor may not view the Assignees now.
	ShowsAssignees bool
	Assignees      []NamedReference
	// Added is set when it came after the start, Transferred when the destination of the
	// unfinished work got it, and Trashed when it is in the Trash now.
	Added, Transferred, Trashed bool
}

// cycleReportReader reads what a report about a cycle needs. It takes the facts from the
// snapshot of a closed cycle and otherwise from the work items as they are, without the
// archived ones and those in the Trash. It leaves out the work items of which the actor may
// not view the cycles now.
type cycleReportReader interface {
	// CycleWorkload returns the tallies of the assignees by name, about the work items whose
	// assignees the actor may view.
	CycleWorkload(ctx context.Context, actor Actor, c Cycle) ([]WorkloadTally, error)
	// CycleScope returns the scope with its sums, which are empty when the actor may view none
	// of the estimates. It names at most limit work items in each part.
	CycleScope(ctx context.Context, actor Actor, c Cycle, limit int) (CycleScope, error)
	// CycleResults returns limit of the work items that the closed cycle had at its closure after
	// offset, the newest first, and how many there are.
	CycleResults(ctx context.Context, actor Actor, c Cycle, offset, limit int) ([]CycleResult, int, error)
}

// Report returns the report about the cycle with id.
func (uc CycleUsecase) Report(ctx context.Context, actor Actor, workspaceID, projectID, id string) (report CycleReport, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r CycleReader, workspaceID string) error {
		c, err := readCycle(ctx, r, actor, workspaceID, projectID, id)
		if err != nil {
			return err
		}
		measure, err := cycleMeasure(ctx, r, c.Cycle)
		if err != nil {
			return err
		}
		if c.Progress.Estimates != nil {
			report.ScaleName = measure.ScaleName
		}
		tallies, err := r.CycleWorkload(ctx, actor, c.Cycle)
		if err != nil {
			return err
		}
		report.Workload = divideWork(tallies, measure)
		if c.State == CyclePlanned {
			return nil
		}
		scope, err := r.CycleScope(ctx, actor, c.Cycle, maxNamedItems)
		if err != nil {
			return err
		}
		if measure == nil || !measure.HasAmounts {
			scope.Initial.Estimate, scope.Added.Estimate, scope.Removed.Estimate = "", "", ""
		}
		report.Scope = &scope
		return nil
	})
	if err != nil {
		return CycleReport{}, err
	}
	return report, nil
}

// cycleMeasure returns how the estimates of the cycle add up: as at the closure, or as they do
// in its project now.
func cycleMeasure(ctx context.Context, r CycleReader, c Cycle) (*EstimateMeasure, error) {
	if c.Snapshot != nil {
		return c.Snapshot.Measure, nil
	}
	p, err := r.Project(ctx, c.WorkspaceID, c.ProjectID)
	if err != nil {
		return nil, err
	}
	scale, err := projectScale(ctx, r, p)
	return scale.measure(), err
}

// divideWork returns the workload that the tallies tell, or nil without any.
func divideWork(tallies []WorkloadTally, m *EstimateMeasure) *CycleWorkload {
	if len(tallies) == 0 {
		return nil
	}
	workload := &CycleWorkload{}
	for _, t := range tallies {
		if t.Person.ID == "" {
			workload.Unassigned = t.Tally.Progress(m)
			continue
		}
		workload.People = append(workload.People, WorkloadShare{t.Person, t.Tally.Progress(m)})
	}
	return workload
}

// Results returns limit of the work items that the closed cycle with id had at its closure
// after offset, the newest first, and how many there are, for those of which the actor may
// view the cycles now. It returns CycleNotClosed.
func (uc CycleUsecase) Results(ctx context.Context, actor Actor, workspaceID, projectID, id string, offset, limit int) (page []CycleResult, total int, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r CycleReader, workspaceID string) error {
		viewer, err := reachCycles(ctx, r, actor, workspaceID, projectID)
		if err != nil {
			return err
		}
		c, err := findCycle(ctx, r, viewer, id)
		if err != nil {
			return err
		}
		if c.State != CycleEnded {
			return CycleNotClosed
		}
		page, total, err = r.CycleResults(ctx, actor, c, offset, limit)
		return err
	})
	if err != nil {
		return nil, 0, err
	}
	return page, total, nil
}
