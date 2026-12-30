package biz

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strconv"
	"time"
)

// Each assignee gets a share of one, including on joint work. A person’s ID
// distinguishes namesakes. Only a visible, empty list means unassigned.
func (r *AnalyticsResult) addWorkload(items []FlowItem, from time.Time) {
	byPerson := map[NamedReference][]AnalyticsRow{}
	for _, item := range items {
		if len(item.History) == 0 {
			continue
		}
		final := item.History[len(item.History)-1]
		_, completed := item.milestones()
		if final.Effect == EffectCancelled || final.Effect == EffectCompleted && completed.Before(from) {
			continue
		}
		people := item.Assignees
		if len(people) == 0 {
			people = []NamedReference{{}}
		}
		for _, p := range people {
			byPerson[p] = append(byPerson[p], AnalyticsRow{
				ItemReference: item.ItemReference, Label: p.Name, Segment: p.ID, Effect: final.Effect, Value: 1,
			})
		}
	}
	ordered := slices.SortedFunc(maps.Keys(byPerson), func(a, b NamedReference) int {
		if a.ID == "" || b.ID == "" {
			return cmp.Compare(b.ID, a.ID)
		}
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	for _, p := range ordered {
		rows := byPerson[p]
		r.Points = append(r.Points, AnalyticsPoint{Label: p.Name, Segment: p.ID, Value: float64(len(rows))})
		r.Rows = append(r.Rows, rows...)
	}
	r.Total = float64(len(r.Rows))
}

// EffortItem holds recorded time in the period and the current estimate. A project
// can still have recorded time after tracking is switched off.
type EffortItem struct {
	ItemReference
	Project                 string
	Tracking, ShowsEstimate bool
	Scale                   EstimationKind
	Seconds                 int64
	Estimate                *ItemEstimate
}

func teamAnalytics(ctx context.Context, r AnalyticsReader, actor Actor, workspaceID string, q AnalyticsQuery, resolved ResolvedQuery, now time.Time) (AnalyticsResult, error) {
	days, err := q.projectDays(now)
	if err != nil {
		return AnalyticsResult{}, err
	}
	first, last := days[0], days[len(days)-1]
	report := AnalyticsResult{Measure: q.Measure, Unit: "seconds", From: first.Date, To: last.Date}
	if q.Measure == ApprovalDurationMeasure {
		steps, err := r.DecidedSteps(ctx, actor, workspaceID, resolved, first.Start, last.End)
		if err != nil {
			return AnalyticsResult{}, err
		}
		report.addApprovals(steps)
		return report, nil
	}
	items, err := r.EffortItems(ctx, actor, workspaceID, resolved, first.Start, last.End)
	if err != nil {
		return AnalyticsResult{}, err
	}
	report.addEffort(items)
	return report, nil
}

// Keep the comparison separate from the total. Estimates apply once per item
// with visible work in the period, however many people or entries it has.
func (r *AnalyticsResult) addEffort(items []EffortItem) {
	byProject := map[string][]EffortItem{}
	for _, item := range items {
		byProject[item.Project] = append(byProject[item.Project], item)
	}
	for _, project := range slices.Sorted(maps.Keys(byProject)) {
		group := byProject[project]
		actual := AnalyticsPoint{Label: project, Segment: "actual"}
		if !group[0].Tracking {
			actual.Segment = "tracking_disabled"
		}
		estimate := AnalyticsPoint{Label: project}
		for _, item := range group {
			if item.ShowsEstimate {
				switch item.Scale {
				case "":
					estimate.Segment = "estimation_disabled"
				case "HOURS", "DAYS":
					if item.Estimate != nil && item.Estimate.Comparable {
						estimate.Segment = "estimated"
					}
				default:
					estimate.Segment = "incompatible"
				}
			}
			if item.ID == "" {
				continue
			}
			row := AnalyticsRow{ItemReference: item.ItemReference, Label: project, Segment: actual.Segment, Value: float64(item.Seconds)}
			r.Rows = append(r.Rows, row)
			actual.Value += row.Value
			if item.Estimate != nil && item.Estimate.Comparable {
				row.Segment, row.Value = estimate.Segment, float64(item.Estimate.Seconds)
				r.Rows = append(r.Rows, row)
				estimate.Value += row.Value
			}
		}
		r.Total += actual.Value
		if actual.Value > 0 || !group[0].Tracking {
			r.Points = append(r.Points, actual)
		}
		if estimate.Segment != "" {
			r.Points = append(r.Points, estimate)
		}
	}
}

// DecidedStep spans submission or the preceding step's decision to the
// decisive vote. Position is zero based within a submission.
type DecidedStep struct {
	ItemReference
	Position           int
	Rejected           bool
	StartedAt, EndedAt time.Time
}

func (r *AnalyticsResult) addApprovals(steps []DecidedStep) {
	for _, step := range steps {
		label := strconv.Itoa(step.Position + 1)
		segment := string(Approve)
		if step.Rejected {
			segment = string(Reject)
		}
		seconds := float64(step.EndedAt.Sub(step.StartedAt) / time.Second)
		r.Rows = append(r.Rows, AnalyticsRow{
			ItemReference: step.ItemReference, Label: label, Segment: segment, At: step.EndedAt.UTC().Format(time.RFC3339Nano), Value: seconds,
		})
		n := len(r.Points)
		if n == 0 || r.Points[n-1].Label != label || r.Points[n-1].Segment != segment {
			r.Points = append(r.Points, AnalyticsPoint{Label: label, Segment: segment})
		}
		r.Points[len(r.Points)-1].Value += seconds
		r.Total += seconds
	}
}
