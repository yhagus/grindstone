package biz

import (
	"cmp"
	"context"
	"slices"
)

// AnalyticsGroup keeps identity separate from a display name. Distinct assignees
// can have the same name. The empty key is a genuinely empty visible value.
type AnalyticsGroup struct {
	GroupKey, Group, BreakdownKey, Breakdown string
}

type AnalyticsDimensions struct {
	Group, Segment QueryField
	ReachedScopes  []string
	ClosedCycleID  string
}

func (v queryViewer) dimensions(q AnalyticsQuery) (AnalyticsDimensions, error) {
	d := AnalyticsDimensions{Group: v.fields[q.GroupBy], Segment: v.fields[q.SegmentBy]}
	if q.GroupBy != "" && !d.Group.groupable {
		return d, RefusedQuery{{Part: GroupByPart, Failure: UnknownQueryField}}
	}
	if q.SegmentBy != "" && (!d.Segment.groupable || q.SegmentBy == q.GroupBy) {
		return d, RefusedQuery{{Part: "segmentBy", Failure: UnknownQueryField}}
	}
	d.ReachedScopes = v.access.reachedScopes(v.userID)
	return d, nil
}

func (r *AnalyticsResult) grouped(ctx context.Context, reader AnalyticsReader, actor Actor, workspaceID string, q AnalyticsQuery, d AnalyticsDimensions) error {
	r.GroupBy, r.SegmentBy = q.GroupBy, q.SegmentBy
	if r.Closed {
		d.ClosedCycleID = q.CycleID
	}
	var ids []string
	for _, row := range r.Rows {
		ids = append(ids, row.ID)
	}
	groups, err := reader.AnalyticsGroups(ctx, actor, workspaceID, canonicalIDs(ids), d)
	if err != nil {
		return err
	}
	// Retain intrinsic series (days, decisions, actual versus estimated) and
	// split each by the chosen fields. Only permitted contributions survive.
	var rows []AnalyticsRow
	for _, row := range r.Rows {
		for _, g := range groups[row.ID] {
			if r.Measure == WorkloadMeasure && (q.GroupBy == AssigneesField && row.Segment != g.GroupKey || q.SegmentBy == AssigneesField && row.Segment != g.BreakdownKey) {
				continue
			}
			row.AnalyticsGroup = g
			rows = append(rows, row)
		}
	}
	slices.SortStableFunc(rows, func(a, b AnalyticsRow) int {
		return cmp.Or(cmp.Compare(a.Group, b.Group), cmp.Compare(a.GroupKey, b.GroupKey), cmp.Compare(a.Breakdown, b.Breakdown), cmp.Compare(a.BreakdownKey, b.BreakdownKey), cmp.Compare(a.Label, b.Label), cmp.Compare(a.Segment, b.Segment))
	})
	var points []AnalyticsPoint
	r.Rows, r.Total = rows, 0
	for _, row := range rows {
		n := len(points)
		if n == 0 || points[n-1].AnalyticsGroup != row.AnalyticsGroup || points[n-1].Label != row.Label || points[n-1].Segment != row.Segment {
			points = append(points, AnalyticsPoint{AnalyticsGroup: row.AnalyticsGroup, Label: row.Label, Segment: row.Segment})
		}
		points[len(points)-1].Value += row.Value
		if (r.Measure == BurndownMeasure || r.Measure == BurnupMeasure) && row.Label != r.To || r.Measure == EffortMeasure && row.Segment == "estimated" {
			continue
		}
		r.Total += row.Value
	}
	if r.Measure == EffortMeasure {
		for _, point := range r.Points {
			if point.Value == 0 && (point.Segment == "incompatible" || point.Segment == "estimation_disabled" || point.Segment == "tracking_disabled") {
				points = append(points, point)
			}
		}
	}
	r.Points = points
	return nil
}
