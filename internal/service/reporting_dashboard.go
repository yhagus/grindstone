package service

import (
	"context"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

func dashboardSummary(d biz.ReportingDashboard, actor biz.Actor) *v1.DashboardSummary {
	return &v1.DashboardSummary{Id: d.ID, Name: d.Name, Scope: d.Scope, ProjectId: optional(d.ProjectID), CanEdit: d.OwnerID == actor.UserID, Revision: d.Revision}
}

func (s *AnalyticsService) ListDashboards(ctx context.Context, in *v1.ListDashboardsRequest) (*v1.ListDashboardsResponse, error) {
	actor := CurrentActor(ctx)
	dashboards, err := s.Analytics.Dashboards(ctx, actor, in.WorkspaceId)
	if err != nil {
		return nil, err
	}
	out := &v1.ListDashboardsResponse{}
	for _, d := range dashboards {
		out.Dashboards = append(out.Dashboards, dashboardSummary(d, actor))
	}
	return out, nil
}

func (s *AnalyticsService) GetDashboard(ctx context.Context, in *v1.GetDashboardRequest) (*v1.DashboardView, error) {
	actor := CurrentActor(ctx)
	d, results, err := s.Analytics.Dashboard(ctx, actor, in.WorkspaceId, in.DashboardId)
	if err != nil {
		return nil, err
	}
	out := &v1.DashboardView{Dashboard: dashboardSummary(d, actor)}
	for _, w := range d.Widgets {
		widget := &v1.DashboardWidget{Id: w.ID, Width: w.Width, Presentation: w.Presentation}
		if result, ok := results[w.ID]; ok {
			widget.Name = w.Name
			widget.Result = analyticsView(result)
		}
		out.Widgets = append(out.Widgets, widget)
	}
	return out, nil
}

func (s *AnalyticsService) saveDashboard(ctx context.Context, d biz.ReportingDashboard, layout []*v1.WidgetPlacement) (*v1.DashboardSummary, error) {
	actor := CurrentActor(ctx)
	placements := make([]biz.WidgetPlacement, len(layout))
	for i, p := range layout {
		placements[i] = biz.WidgetPlacement{WidgetID: p.GetWidgetId(), ReportID: p.GetReportId(), Width: p.GetWidth()}
	}
	saved, err := s.Analytics.SaveDashboard(ctx, actor, d, placements)
	if err != nil {
		return nil, err
	}
	return dashboardSummary(saved, actor), nil
}

func (s *AnalyticsService) CreateDashboard(ctx context.Context, in *v1.CreateDashboardRequest) (*v1.DashboardSummary, error) {
	return s.saveDashboard(ctx, biz.ReportingDashboard{WorkspaceID: in.WorkspaceId, Name: in.Name, Scope: in.Scope, ProjectID: in.GetProjectId()}, in.Widgets)
}

func (s *AnalyticsService) ReplaceDashboard(ctx context.Context, in *v1.ReplaceDashboardRequest) (*v1.DashboardSummary, error) {
	return s.saveDashboard(ctx, biz.ReportingDashboard{ID: in.DashboardId, WorkspaceID: in.WorkspaceId, Name: in.Name, Scope: in.Scope, ProjectID: in.GetProjectId(), Revision: in.Revision}, in.Widgets)
}

func (s *AnalyticsService) DeleteDashboard(ctx context.Context, in *v1.DeleteDashboardRequest) (*v1.DeleteDashboardResponse, error) {
	return &v1.DeleteDashboardResponse{}, s.Analytics.DeleteDashboard(ctx, CurrentActor(ctx), in.WorkspaceId, in.DashboardId)
}
