package biz

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"time"
)

// FlowItem describes a visible item's history up to the observation time.
type FlowItem struct {
	ItemReference
	CreatedAt time.Time
	History   []FlowStatus
	Assignees []NamedReference
}

type FlowStatus struct {
	DeliveryStatus
	Name string
}

// Project reports default to the last 30 local days including the selected last day.
func (q AnalyticsQuery) projectDays(now time.Time) ([]LocalDay, error) {
	if q.CycleID != "" {
		return nil, UnexpectedReportCycle
	}
	to := cmp.Or(q.To, now.Format(time.DateOnly))
	last, err := time.Parse(time.DateOnly, to)
	if err != nil {
		return nil, InvalidPeriodEnd
	}
	from := cmp.Or(q.From, last.AddDate(0, 0, -29).Format(time.DateOnly))
	return (TimesheetPeriod{From: from, To: to, TimeZone: q.TimeZone}).days()
}

func flowAnalytics(ctx context.Context, r AnalyticsReader, actor Actor, workspaceID string, q AnalyticsQuery, resolved ResolvedQuery, now time.Time) (AnalyticsResult, error) {
	days, err := q.projectDays(now)
	if err != nil {
		return AnalyticsResult{}, err
	}
	first, last := days[0], days[len(days)-1]
	report := AnalyticsResult{Measure: q.Measure, Unit: "seconds", From: first.Date, To: last.Date}
	workload := q.Measure == WorkloadMeasure
	if workload {
		report.Unit = "assignments"
	}
	end := last.End
	if end.After(now) {
		end = now
	}
	if !end.After(first.Start) {
		return report, nil
	}
	items, err := r.FlowItems(ctx, actor, workspaceID, resolved, end, workload)
	if err != nil {
		return AnalyticsResult{}, err
	}
	if workload {
		report.addWorkload(items, first.Start)
		return report, nil
	}
	for _, item := range items {
		if len(item.History) == 0 {
			continue
		}
		final := item.History[len(item.History)-1]
		switch final.Effect {
		case EffectCompleted:
			item.addCompletion(&report, first.Start)
		case EffectNotStarted, EffectInProgress:
			switch q.Measure {
			case AgingMeasure:
				label := item.CreatedAt.In(now.Location()).Format(time.DateOnly)
				report.Rows = append(report.Rows, item.duration(label, end, final.Effect, end.Sub(item.CreatedAt)))
			case BottlenecksMeasure:
				item.addBottlenecks(&report, first.Start, end)
			}
		}
	}
	report.sumRows()
	return report, nil
}

func (i FlowItem) duration(label string, at time.Time, effect CategoryEffect, elapsed time.Duration) AnalyticsRow {
	return AnalyticsRow{ItemReference: i.ItemReference, Label: label, At: at.UTC().Format(time.RFC3339Nano), Effect: effect, Value: float64(elapsed / time.Second)}
}

// A switch between two completed statuses does not count as another delivery.
func (i FlowItem) milestones() (started, completed time.Time) {
	for _, change := range i.History {
		if change.Effect == EffectInProgress && started.IsZero() {
			started = change.At
		}
		if change.Effect != EffectCompleted {
			completed = time.Time{}
		} else if completed.IsZero() {
			completed = change.At
		}
	}
	return started, completed
}

func (i FlowItem) addCompletion(report *AnalyticsResult, from time.Time) {
	if report.Measure != LeadTimeMeasure && report.Measure != CycleTimeMeasure {
		return
	}
	started, completed := i.milestones()
	if report.Measure == LeadTimeMeasure {
		started = i.CreatedAt
	}
	if started.IsZero() || completed.Before(from) {
		return
	}
	label := completed.In(from.Location()).Format(time.DateOnly)
	report.Rows = append(report.Rows, i.duration(label, completed, EffectCompleted, completed.Sub(started)))
}

// Count each visit to an open status, combining repeated visits into one detail row.
func (i FlowItem) addBottlenecks(report *AnalyticsResult, from, end time.Time) {
	spent := map[string]time.Duration{}
	status := map[string]FlowStatus{}
	for n, change := range i.History {
		if change.Effect != EffectNotStarted && change.Effect != EffectInProgress {
			continue
		}
		until := end
		if n+1 < len(i.History) {
			until = i.History[n+1].At
		}
		at := change.At
		if at.Before(from) {
			at = from
		}
		if until.After(at) {
			spent[change.Name] += until.Sub(at)
			status[change.Name] = change
		}
	}
	for _, name := range slices.Sorted(maps.Keys(spent)) {
		visit := status[name]
		report.Rows = append(report.Rows, i.duration(name, visit.At, visit.Effect, spent[name]))
	}
}

// sumRows builds additive measures from exactly the contributions shown in the detail view.
func (r *AnalyticsResult) sumRows() {
	totals := map[string]float64{}
	for _, row := range r.Rows {
		totals[row.Label] += row.Value
		r.Total += row.Value
	}
	for _, label := range slices.Sorted(maps.Keys(totals)) {
		r.Points = append(r.Points, AnalyticsPoint{Label: label, Value: totals[label]})
	}
}
