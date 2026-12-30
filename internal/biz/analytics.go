package biz

import (
	"context"
	"maps"
	"slices"
	"time"
)

const (
	UnknownMeasure        Failure = "UNKNOWN_MEASURE"
	UnexpectedReportCycle Failure = "UNEXPECTED_REPORT_CYCLE"
	ReportCycleRequired   Failure = "REPORT_CYCLE_REQUIRED"
	ReportProjectRequired Failure = "REPORT_PROJECT_REQUIRED"
)

// AnalyticsQuery is a measure with the caller's choice of records and inclusive local dates.
type AnalyticsQuery struct {
	Measure, ProjectID, CycleID, From, To, TimeZone string
	Filter                                          *WorkItemExpression
}

// AnalyticsResult keeps each point and its contributions together.
type AnalyticsResult struct {
	Measure, Unit, From, To   string
	Closed                    bool
	Total                     float64
	Points                    []AnalyticsPoint
	Rows                      []AnalyticsRow
	FilterFields, GroupFields []string
}

type AnalyticsPoint struct {
	Label, Segment string
	Value          float64
}

type AnalyticsRow struct {
	ItemReference
	Label, Segment, At string
	Effect             CategoryEffect
	Carried            bool
	Value              float64
}

type AnalyticsReader interface {
	WorkItemSnapshot
	cycleReader
	AnalyticsPlaces(ctx context.Context, actor Actor, workspaceID, projectID, cycleID string) ([]AnalyticsPlace, error)
	FlowItems(ctx context.Context, actor Actor, workspaceID string, query ResolvedQuery, before time.Time, withAssignees bool) ([]FlowItem, error)
	DecidedSteps(ctx context.Context, actor Actor, workspaceID string, query ResolvedQuery, from, before time.Time) ([]DecidedStep, error)
	EffortItems(ctx context.Context, actor Actor, workspaceID string, query ResolvedQuery, from, before time.Time) ([]EffortItem, error)
	DeliveryItems(ctx context.Context, actor Actor, cycle Cycle, query ResolvedQuery) ([]DeliveryItem, error)
}

type AnalyticsRepo interface {
	WithAnalyticsReader(context.Context, func(AnalyticsReader) error) error
}

type AnalyticsUsecase struct{ Repo AnalyticsRepo }

// Run resolves filter fields, relative dates and access in the same snapshot as the measure.
func (uc AnalyticsUsecase) Run(ctx context.Context, actor Actor, workspaceID string, q AnalyticsQuery) (AnalyticsResult, error) {
	var result AnalyticsResult
	err := uc.Repo.WithAnalyticsReader(ctx, func(r AnalyticsReader) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		viewer, err := readQueryViewer(ctx, r, actor, workspace.ID, q.TimeZone, time.Now())
		if err != nil {
			return err
		}
		if err := viewer.analyticsFields(ctx, r, actor, workspace.ID, q); err != nil {
			return err
		}
		resolved, err := viewer.resolveQuery(WorkItemQuery{WorkItemFilter: WorkItemFilter{ProjectID: q.ProjectID}, Expression: q.Filter})
		if err != nil {
			return err
		}
		q.TimeZone = viewer.now.Location().String()
		switch q.Measure {
		case "velocity", "throughput", "burndown", "burnup", "scope_changes":
			result, err = deliveryAnalytics(ctx, r, actor, workspace.ID, q, resolved, viewer.now)
		case "lead_time", "cycle_time", "aging", "bottlenecks", "workload":
			result, err = flowAnalytics(ctx, r, actor, workspace.ID, q, resolved, viewer.now)
		case "effort", "approval_duration":
			result, err = teamAnalytics(ctx, r, actor, workspace.ID, q, resolved, viewer.now)
		default:
			return UnknownMeasure
		}
		result.FilterFields = slices.Sorted(maps.Keys(viewer.fields))
		for _, key := range result.FilterFields {
			if viewer.fields[key].groupable {
				result.GroupFields = append(result.GroupFields, key)
			}
		}
		return err
	})
	if err != nil {
		return AnalyticsResult{}, err
	}
	return result, nil
}
