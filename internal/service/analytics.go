package service

import (
	"context"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

type AnalyticsService struct {
	v1.UnimplementedAnalyticsServiceServer
	Analytics biz.AnalyticsUsecase
}

func (s *AnalyticsService) RunAnalytics(ctx context.Context, in *v1.RunAnalyticsRequest) (*v1.AnalyticsResult, error) {
	q := biz.AnalyticsQuery{Measure: in.Measure, ProjectID: in.GetProjectId(), CycleID: in.GetCycleId(), From: in.GetFrom(), To: in.GetTo(), TimeZone: in.GetTimeZone()}
	if in.Filter != nil {
		q.Filter = new(workItemExpression(in.Filter))
	}
	result, err := s.Analytics.Run(ctx, CurrentActor(ctx), in.WorkspaceId, q)
	if err != nil {
		return nil, err
	}
	return analyticsView(result), nil
}

func analyticsView(result biz.AnalyticsResult) *v1.AnalyticsResult {
	out := &v1.AnalyticsResult{Measure: result.Measure, Unit: result.Unit, From: result.From, To: result.To, Closed: result.Closed, Total: result.Total, FilterFields: result.FilterFields, GroupFields: result.GroupFields}
	for _, p := range result.Points {
		out.Points = append(out.Points, &v1.AnalyticsResult_Point{Label: p.Label, Segment: p.Segment, Value: p.Value})
	}
	for _, r := range result.Rows {
		out.Rows = append(out.Rows, &v1.AnalyticsResult_Row{ItemId: r.ID, Key: r.Key, Title: r.Title, Label: r.Label, Segment: r.Segment, Value: r.Value, At: r.At, Effect: string(r.Effect), Carried: r.Carried})
	}
	return out
}
