package service

import (
	"context"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

type AnalyticsService struct {
	v1.UnimplementedAnalyticsServiceServer
	v1.UnimplementedReportingDashboardServiceServer
	Analytics biz.AnalyticsUsecase
}

func (s *AnalyticsService) RunAnalytics(ctx context.Context, in *v1.RunAnalyticsRequest) (*v1.AnalyticsResult, error) {
	q := analyticsQuery(in)
	result, err := s.Analytics.Run(ctx, CurrentActor(ctx), in.WorkspaceId, q)
	if err != nil {
		return nil, err
	}
	return analyticsView(result), nil
}

func analyticsView(result biz.AnalyticsResult) *v1.AnalyticsResult {
	out := &v1.AnalyticsResult{Measure: string(result.Measure), Unit: result.Unit, From: result.From, To: result.To, Closed: result.Closed, Total: result.Total, FilterFields: result.FilterFields, GroupFields: result.GroupFields, GroupBy: result.GroupBy, SegmentBy: result.SegmentBy}
	for _, p := range result.Points {
		out.Points = append(out.Points, &v1.AnalyticsResult_Point{Label: p.Label, Segment: p.Segment, Value: p.Value, Group: p.Group, GroupKey: p.GroupKey, Breakdown: p.Breakdown, BreakdownKey: p.BreakdownKey})
	}
	for _, r := range result.Rows {
		out.Rows = append(out.Rows, &v1.AnalyticsResult_Row{ItemId: r.ID, Key: r.Key, Title: r.Title, Label: r.Label, Segment: r.Segment, Value: r.Value, At: r.At, Effect: string(r.Effect), Carried: r.Carried, Group: r.Group, GroupKey: r.GroupKey, Breakdown: r.Breakdown, BreakdownKey: r.BreakdownKey})
	}
	return out
}

func analyticsQuery(in interface {
	GetMeasure() string
	GetProjectId() string
	GetCycleId() string
	GetFrom() string
	GetTo() string
	GetTimeZone() string
	GetGroupBy() string
	GetSegmentBy() string
	GetFilter() *v1.WorkItemExpression
}) biz.AnalyticsQuery {
	q := biz.AnalyticsQuery{Measure: biz.AnalyticsMeasure(in.GetMeasure()), ProjectID: in.GetProjectId(), CycleID: in.GetCycleId(), From: in.GetFrom(), To: in.GetTo(), TimeZone: in.GetTimeZone(), GroupBy: in.GetGroupBy(), SegmentBy: in.GetSegmentBy()}
	if in.GetFilter() != nil {
		q.Filter = new(workItemExpression(in.GetFilter()))
	}
	return q
}

func reportQueryView(q biz.AnalyticsQuery) *v1.ReportQuery {
	out := &v1.ReportQuery{Measure: string(q.Measure), ProjectId: optional(q.ProjectID), CycleId: optional(q.CycleID), From: optional(q.From), To: optional(q.To), TimeZone: optional(q.TimeZone), GroupBy: optional(q.GroupBy), SegmentBy: optional(q.SegmentBy)}
	if q.Filter != nil {
		out.Filter = workItemExpressionView(*q.Filter)
	}
	return out
}

func reportSummary(v biz.SavedReport) *v1.ReportSummary {
	return &v1.ReportSummary{Id: v.ID, Name: v.Name, Presentation: v.Presentation}
}

func (s *AnalyticsService) ListReports(ctx context.Context, in *v1.ListReportsRequest) (*v1.ListReportsResponse, error) {
	reports, err := s.Analytics.Reports(ctx, CurrentActor(ctx), in.WorkspaceId)
	if err != nil {
		return nil, err
	}
	out := &v1.ListReportsResponse{}
	for _, report := range reports {
		out.Reports = append(out.Reports, reportSummary(report))
	}
	return out, nil
}

func (s *AnalyticsService) CreateReport(ctx context.Context, in *v1.CreateReportRequest) (*v1.ReportSummary, error) {
	report, err := s.Analytics.Save(ctx, CurrentActor(ctx), biz.SavedReport{WorkspaceID: in.WorkspaceId, Name: in.Name, Presentation: in.Presentation, Query: analyticsQuery(in.Query)})
	if err != nil {
		return nil, err
	}
	return reportSummary(report), nil
}

func (s *AnalyticsService) GetReport(ctx context.Context, in *v1.GetReportRequest) (*v1.ReportView, error) {
	report, result, err := s.Analytics.Report(ctx, CurrentActor(ctx), in.WorkspaceId, in.ReportId)
	if err != nil {
		return nil, err
	}
	return &v1.ReportView{Report: reportSummary(report), Query: reportQueryView(report.Query), Result: analyticsView(result)}, nil
}

func (s *AnalyticsService) DeleteReport(ctx context.Context, in *v1.DeleteReportRequest) (*v1.DeleteReportResponse, error) {
	return &v1.DeleteReportResponse{}, s.Analytics.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.ReportId)
}
