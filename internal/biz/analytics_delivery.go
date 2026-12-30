package biz

import (
	"cmp"
	"context"
	"time"
)

// DeliveryItem holds the facts of a work item under one cycle's reporting rules.
type DeliveryItem struct {
	ItemReference
	Effect      CategoryEffect
	Carried     bool
	History     []DeliveryStatus
	Memberships []DeliveryMembership
}

type DeliveryStatus struct {
	At     time.Time
	Effect CategoryEffect
}

type DeliveryMembership struct {
	Added   time.Time
	Removed *time.Time
}

func deliveryAnalytics(ctx context.Context, r AnalyticsReader, actor Actor, workspaceID string, q AnalyticsQuery, resolved ResolvedQuery, now time.Time) (AnalyticsResult, error) {
	if q.ProjectID == "" {
		return AnalyticsResult{}, ReportProjectRequired
	}
	if q.CycleID == "" {
		return AnalyticsResult{}, ReportCycleRequired
	}
	_, c, err := reachCycle(ctx, r, actor, workspaceID, q.ProjectID, q.CycleID)
	if err != nil {
		return AnalyticsResult{}, err
	}
	if c.StartedAt == nil {
		return AnalyticsResult{}, CycleNotActive
	}
	if c.Snapshot != nil {
		now = c.Snapshot.ClosedAt.In(now.Location())
	}
	from := c.StartedAt.In(now.Location())
	if earliest := now.AddDate(0, 0, 1-maxTimesheetDays); from.Before(earliest) {
		from = earliest
	}
	period := TimesheetPeriod{From: cmp.Or(q.From, from.Format(time.DateOnly)), To: cmp.Or(q.To, now.Format(time.DateOnly)), TimeZone: q.TimeZone}
	// Do not add fictitious zeroes after the last observation.
	if last := now.Format(time.DateOnly); isDate(period.To) && period.From <= last && period.To > last {
		period.To = last
	}
	days, err := period.days()
	if err != nil {
		return AnalyticsResult{}, err
	}
	items, err := r.DeliveryItems(ctx, actor, c, resolved)
	if err != nil {
		return AnalyticsResult{}, err
	}
	report := AnalyticsResult{Measure: q.Measure, Unit: "items", From: period.From, To: period.To, Closed: c.Snapshot != nil}
	start := *c.StartedAt
	end := days[len(days)-1].End
	if q.Measure == VelocityMeasure {
		report.Points = []AnalyticsPoint{{Label: c.Name}}
		for _, item := range items {
			status, ok := item.statusBefore(end, now)
			if ok && status.Effect == EffectCompleted && end.After(start) && !days[0].Start.After(now) {
				report.addDelivery(item, status, c.Name, "")
			}
		}
		report.Total = report.Points[0].Value
		return report, nil
	}
	for _, day := range days {
		if q.Measure == ScopeChangesMeasure {
			report.scopeChanges(items, day, start)
			continue
		}
		report.Points = append(report.Points, AnalyticsPoint{Label: day.Date})
		if day.End.After(start) && !day.Start.After(now) {
			for _, item := range items {
				at := day.End
				if q.Measure == ThroughputMeasure {
					at = end
				}
				status, ok := item.statusBefore(at, now)
				if !ok {
					continue
				}
				switch q.Measure {
				case BurndownMeasure:
					if status.Effect != EffectInProgress && status.Effect != EffectNotStarted {
						continue
					}
				case BurnupMeasure:
					if status.Effect != EffectCompleted {
						continue
					}
				case ThroughputMeasure:
					if status.Effect != EffectCompleted || status.At.Before(start) || !day.contains(status.At) {
						continue
					}
				}
				report.addDelivery(item, status, day.Date, "")
			}
		}
		latest := report.Points[len(report.Points)-1].Value
		if q.Measure == ThroughputMeasure {
			report.Total += latest
		} else {
			report.Total = latest
		}
	}
	return report, nil
}

func (d LocalDay) contains(at time.Time) bool { return !at.Before(d.Start) && at.Before(d.End) }

// statusBefore gives the start of the last uninterrupted effect while in scope.
// A day ends just before local midnight. The final snapshot also covers older closures
// for which there was no dated record, on their day of closure alone.
func (i DeliveryItem) statusBefore(end, observed time.Time) (DeliveryStatus, bool) {
	for _, m := range i.Memberships {
		if !m.Added.Before(end) || m.Removed != nil && m.Removed.Before(end) {
			continue
		}
		var status DeliveryStatus
		for _, change := range i.History {
			if !change.At.Before(end) {
				break
			}
			if change.Effect != status.Effect {
				status = change
			}
		}
		if end.After(observed) && status.Effect != i.Effect {
			status = DeliveryStatus{observed, i.Effect}
		}
		if status.Effect == "" {
			return DeliveryStatus{}, false
		}
		return status, true
	}
	return DeliveryStatus{}, false
}

func (r *AnalyticsResult) addDelivery(item DeliveryItem, status DeliveryStatus, label, segment string) {
	r.Points[len(r.Points)-1].Value++
	r.Rows = append(r.Rows, AnalyticsRow{ItemReference: item.ItemReference, Label: label, Segment: segment, Value: 1, Carried: item.Carried, At: status.At.UTC().Format(time.RFC3339Nano), Effect: status.Effect})
}

// Count every arrival and departure, including a return. A transfer after closure
// adds a membership to another cycle and never removes one from this one.
func (r *AnalyticsResult) scopeChanges(items []DeliveryItem, day LocalDay, start time.Time) {
	for _, segment := range []string{"added", "removed"} {
		first := true
		for _, item := range items {
			for _, membership := range item.Memberships {
				at := &membership.Added
				if segment == "removed" {
					at = membership.Removed
				}
				if at == nil || !at.After(start) || !day.contains(*at) {
					continue
				}
				if first {
					r.Points = append(r.Points, AnalyticsPoint{Label: day.Date, Segment: segment})
					first = false
				}
				r.addDelivery(item, DeliveryStatus{At: *at}, day.Date, segment)
				r.Total++
			}
		}
	}
}
