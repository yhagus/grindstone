package service

import (
	"context"
	"strings"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

func reportScope(workspaceID string) biz.ExportScope {
	return biz.ExportScope{Kind: biz.ReportFiles, WorkspaceID: strings.ToLower(workspaceID)}
}

func reportSource(reportID, dashboardID, widgetID string) biz.ReportSource {
	return biz.ReportSource{ReportID: strings.ToLower(reportID), DashboardID: strings.ToLower(dashboardID), WidgetID: strings.ToLower(widgetID)}
}

func (s *FileExportService) ListReportExports(ctx context.Context, in *v1.ListReportExportsRequest) (*v1.ListFileExportsResponse, error) {
	return s.list(ctx, reportScope(in.WorkspaceId))
}

func (s *FileExportService) CreateReportExport(ctx context.Context, in *v1.CreateReportExportRequest) (*v1.FileExportView, error) {
	source := reportSource(in.GetReportId(), in.GetDashboardId(), in.GetWidgetId())
	return s.create(ctx, biz.FileExport{ExportScope: reportScope(in.WorkspaceId), Format: in.Format, Definition: biz.ExportDefinition{ReportSource: source}})
}

func (s *FileExportService) CreateReportDownloadLink(ctx context.Context, in *v1.CreateReportDownloadLinkRequest) (*v1.AttachmentDownload, error) {
	return s.link(ctx, reportScope(in.WorkspaceId), in.ExportId)
}

func scheduleView(s biz.ReportSchedule) *v1.ReportScheduleView {
	view := &v1.ReportScheduleView{
		Id: s.ID, Format: s.Format, ReportId: optional(s.ReportID), DashboardId: optional(s.DashboardID), WidgetId: optional(s.WidgetID),
		Frequency: s.Frequency, Weekday: optional(s.Weekday), TimeOfDay: s.TimeOfDay, TimeZone: s.TimeZone, Paused: s.NextAt == nil,
	}
	if s.NextAt != nil {
		view.NextAt = timestamppb.New(*s.NextAt)
	}
	return view
}

func (s *FileExportService) ListReportSchedules(ctx context.Context, in *v1.ListReportSchedulesRequest) (*v1.ListReportSchedulesResponse, error) {
	schedules, err := s.Exports.Schedules(ctx, CurrentActor(ctx), reportScope(in.WorkspaceId))
	if err != nil {
		return nil, err
	}
	out := &v1.ListReportSchedulesResponse{}
	for _, schedule := range schedules {
		out.Schedules = append(out.Schedules, scheduleView(schedule))
	}
	return out, nil
}

func (s *FileExportService) CreateReportSchedule(ctx context.Context, in *v1.CreateReportScheduleRequest) (*v1.ReportScheduleView, error) {
	schedule, err := s.Exports.Schedule(ctx, CurrentActor(ctx), biz.ReportSchedule{
		ExportScope:  reportScope(in.WorkspaceId),
		ReportSource: reportSource(in.GetReportId(), in.GetDashboardId(), in.GetWidgetId()),
		Format:       in.Format, Frequency: in.Frequency, Weekday: in.GetWeekday(), TimeOfDay: in.TimeOfDay, TimeZone: in.GetTimeZone(),
	})
	if err != nil {
		return nil, err
	}
	return scheduleView(schedule), nil
}

func (s *FileExportService) UpdateReportSchedule(ctx context.Context, in *v1.UpdateReportScheduleRequest) (*v1.ReportScheduleView, error) {
	schedule, err := s.Exports.PauseSchedule(ctx, CurrentActor(ctx), reportScope(in.WorkspaceId), in.ScheduleId, in.GetPaused())
	if err != nil {
		return nil, err
	}
	return scheduleView(schedule), nil
}

func (s *FileExportService) DeleteReportSchedule(ctx context.Context, in *v1.DeleteReportScheduleRequest) (*v1.DeleteReportScheduleResponse, error) {
	return &v1.DeleteReportScheduleResponse{}, s.Exports.DeleteSchedule(ctx, CurrentActor(ctx), reportScope(in.WorkspaceId), in.ScheduleId)
}
