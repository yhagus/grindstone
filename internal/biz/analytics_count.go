package biz

import (
	"context"
	"time"
)

func countAnalytics(ctx context.Context, r AnalyticsReader, actor Actor, workspaceID string, q AnalyticsQuery, resolved ResolvedQuery, now time.Time) (AnalyticsResult, error) {
	days, err := q.projectDays(now)
	if err != nil {
		return AnalyticsResult{}, err
	}
	first, last := days[0], days[len(days)-1]
	items, err := r.CreatedItems(ctx, actor, workspaceID, resolved, first.Start, last.End)
	if err != nil {
		return AnalyticsResult{}, err
	}
	result := AnalyticsResult{Measure: q.Measure, Unit: "items", From: first.Date, To: last.Date}
	for _, item := range items {
		result.Rows = append(result.Rows, AnalyticsRow{ItemReference: item, Value: 1})
	}
	result.sumRows()
	return result, nil
}
