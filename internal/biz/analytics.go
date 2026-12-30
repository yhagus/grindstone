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

// AnalyticsMeasure identifies the calculation in a report and its saved definition.
type AnalyticsMeasure string

const (
	CountMeasure            AnalyticsMeasure = "count"
	VelocityMeasure         AnalyticsMeasure = "velocity"
	ThroughputMeasure       AnalyticsMeasure = "throughput"
	BurndownMeasure         AnalyticsMeasure = "burndown"
	BurnupMeasure           AnalyticsMeasure = "burnup"
	ScopeChangesMeasure     AnalyticsMeasure = "scope_changes"
	LeadTimeMeasure         AnalyticsMeasure = "lead_time"
	CycleTimeMeasure        AnalyticsMeasure = "cycle_time"
	AgingMeasure            AnalyticsMeasure = "aging"
	BottlenecksMeasure      AnalyticsMeasure = "bottlenecks"
	WorkloadMeasure         AnalyticsMeasure = "workload"
	EffortMeasure           AnalyticsMeasure = "effort"
	ApprovalDurationMeasure AnalyticsMeasure = "approval_duration"
)

// AnalyticsQuery is a measure with the caller's choice of records and inclusive local dates.
type AnalyticsQuery struct {
	Measure                                AnalyticsMeasure
	ProjectID, CycleID, From, To, TimeZone string
	GroupBy, SegmentBy                     string
	Filter                                 *WorkItemExpression
}

// AnalyticsResult keeps each point and its contributions together.
type AnalyticsResult struct {
	Measure                   AnalyticsMeasure
	Unit, From, To            string
	GroupBy, SegmentBy        string
	Closed                    bool
	Total                     float64
	Points                    []AnalyticsPoint
	Rows                      []AnalyticsRow
	FilterFields, GroupFields []string
}

type AnalyticsPoint struct {
	AnalyticsGroup
	Label, Segment string
	Value          float64
}

type AnalyticsRow struct {
	AnalyticsGroup
	ItemReference
	Label, Segment, At string
	Effect             CategoryEffect
	Carried            bool
	Value              float64
}

type AnalyticsReader interface {
	dashboardReader
	SavedReport(ctx context.Context, workspaceID, ownerID, id string) (SavedReport, error)
	SavedReports(ctx context.Context, workspaceID, ownerID string) ([]SavedReport, error)
	WorkItemSnapshot
	cycleReader
	AnalyticsPlaces(ctx context.Context, actor Actor, workspaceID, projectID, cycleID string) ([]AnalyticsPlace, error)
	AnalyticsGroups(ctx context.Context, actor Actor, workspaceID string, ids []string, dimensions AnalyticsDimensions) (map[string][]AnalyticsGroup, error)
	CreatedItems(ctx context.Context, actor Actor, workspaceID string, query ResolvedQuery, from, before time.Time) ([]ItemReference, error)
	FlowItems(ctx context.Context, actor Actor, workspaceID string, query ResolvedQuery, before time.Time, withAssignees bool) ([]FlowItem, error)
	DecidedSteps(ctx context.Context, actor Actor, workspaceID string, query ResolvedQuery, from, before time.Time) ([]DecidedStep, error)
	EffortItems(ctx context.Context, actor Actor, workspaceID string, query ResolvedQuery, from, before time.Time) ([]EffortItem, error)
	DeliveryItems(ctx context.Context, actor Actor, cycle Cycle, query ResolvedQuery) ([]DeliveryItem, error)
}

type AnalyticsRepo interface {
	WithReportTransaction(ctx context.Context, ownerID string, fn func(ReportWriter) error) error
	WithAnalyticsReader(context.Context, func(AnalyticsReader) error) error
}

type AnalyticsUsecase struct {
	Repo  AnalyticsRepo
	Audit *Auditor
}

// Run resolves filter fields, relative dates and access in the same snapshot as the measure.
func (uc AnalyticsUsecase) Run(ctx context.Context, actor Actor, workspaceID string, q AnalyticsQuery) (AnalyticsResult, error) {
	var result AnalyticsResult
	err := uc.Repo.WithAnalyticsReader(ctx, func(r AnalyticsReader) error {
		var err error
		result, err = EvaluateReport(ctx, r, actor, workspaceID, q)
		return err
	})
	return result, err
}

// EvaluateReport runs a definition within its caller's snapshot. Dashboards and
// exports pass the person viewing the data, independently of who saved it.
func EvaluateReport(ctx context.Context, r AnalyticsReader, actor Actor, workspaceID string, q AnalyticsQuery) (AnalyticsResult, error) {
	return evaluateReportAt(ctx, r, actor, workspaceID, q, time.Now())
}

// A download uses the generation clock for relative filters, local dates and
// elapsed times. The reader still supplies today's access and visible data.
func evaluateReportAt(ctx context.Context, r AnalyticsReader, actor Actor, workspaceID string, q AnalyticsQuery, at time.Time) (AnalyticsResult, error) {
	workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return AnalyticsResult{}, err
	}
	viewer, err := readQueryViewer(ctx, r, actor, workspace.ID, q.TimeZone, at)
	if err != nil {
		return AnalyticsResult{}, err
	}
	if err := viewer.analyticsFields(ctx, r, actor, workspace.ID, q); err != nil {
		return AnalyticsResult{}, err
	}
	resolved, err := viewer.resolveQuery(WorkItemQuery{WorkItemFilter: WorkItemFilter{ProjectID: q.ProjectID}, Expression: q.Filter})
	if err != nil {
		return AnalyticsResult{}, err
	}
	var dimensions AnalyticsDimensions
	grouping := q.GroupBy != "" || q.SegmentBy != ""
	if grouping {
		dimensions, err = viewer.dimensions(q)
		if err != nil {
			return AnalyticsResult{}, err
		}
		for _, field := range []QueryField{dimensions.Group, dimensions.Segment} {
			if field.Key != "" {
				resolved.RequiredFields = append(resolved.RequiredFields, field)
			}
		}
	}
	var result AnalyticsResult
	q.TimeZone = viewer.now.Location().String()
	switch q.Measure {
	case CountMeasure:
		result, err = countAnalytics(ctx, r, actor, workspace.ID, q, resolved, viewer.now)
	case VelocityMeasure, ThroughputMeasure, BurndownMeasure, BurnupMeasure, ScopeChangesMeasure:
		result, err = deliveryAnalytics(ctx, r, actor, workspace.ID, q, resolved, viewer.now)
	case LeadTimeMeasure, CycleTimeMeasure, AgingMeasure, BottlenecksMeasure, WorkloadMeasure:
		result, err = flowAnalytics(ctx, r, actor, workspace.ID, q, resolved, viewer.now)
	case EffortMeasure, ApprovalDurationMeasure:
		result, err = teamAnalytics(ctx, r, actor, workspace.ID, q, resolved, viewer.now)
	default:
		return AnalyticsResult{}, UnknownMeasure
	}
	if err != nil {
		return AnalyticsResult{}, err
	}
	if grouping {
		if err := result.grouped(ctx, r, actor, workspace.ID, q, dimensions); err != nil {
			return AnalyticsResult{}, err
		}
	}
	result.FilterFields = slices.Sorted(maps.Keys(viewer.fields))
	for _, key := range result.FilterFields {
		if viewer.fields[key].groupable {
			result.GroupFields = append(result.GroupFields, key)
		}
	}
	return result, nil
}
