package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// TimesheetService serves the reports of recorded time.
type TimesheetService struct {
	v1.UnimplementedTimesheetServiceServer
	Timesheets biz.TimesheetUsecase
}

func (s *TimesheetService) GetTimesheet(ctx context.Context, in *v1.GetTimesheetRequest) (*v1.Timesheet, error) {
	period := biz.TimesheetPeriod{From: in.From, To: in.To, ProjectID: in.GetProjectId(), PersonID: in.GetPersonId()}
	sheet, err := s.Timesheets.Report(ctx, CurrentActor(ctx), in.WorkspaceId, period, in.GetTimeZone())
	if err != nil {
		return nil, err
	}
	out := &v1.Timesheet{From: sheet.From, To: sheet.To, TimeZone: sheet.TimeZone, FirstWeekday: sheet.FirstWeekday, GeneratedAt: timestamppb.New(sheet.GeneratedAt),
		HoursPerDay: biz.HoursPerDay, Total: workedTimeView(sheet.Total), CanExport: sheet.Exportable}
	for _, row := range sheet.Rows {
		out.Rows = append(out.Rows, &v1.Timesheet_Row{Person: knownPerson(row.Person), Project: timesheetProjectView(row.Project), Time: workedTimeView(row.WorkedTime)})
	}
	for _, row := range sheet.People {
		out.People = append(out.People, &v1.Timesheet_PersonTotal{Person: knownPerson(row.Person), Time: workedTimeView(row.WorkedTime)})
	}
	for _, row := range sheet.Projects {
		out.Projects = append(out.Projects, &v1.Timesheet_ProjectTotal{Project: timesheetProjectView(row.Project), Time: workedTimeView(row.WorkedTime)})
	}
	for _, i := range sheet.Items {
		out.Items = append(out.Items, workedItemView(i))
	}
	return out, nil
}

func (s *TimesheetService) CreateTimesheetExport(ctx context.Context, in *v1.CreateTimesheetExportRequest) (*v1.TimesheetExportView, error) {
	period := biz.TimesheetPeriod{From: in.From, To: in.To, ProjectID: in.GetProjectId(), PersonID: in.GetPersonId()}
	e, err := s.Timesheets.Export(ctx, CurrentActor(ctx), in.WorkspaceId, biz.TimesheetFormat(in.Format), period, in.GetTimeZone(), requestedLanguage(ctx))
	if err != nil {
		return nil, err
	}
	return timesheetExportView(e), nil
}

func (s *TimesheetService) ListTimesheetExports(ctx context.Context, in *v1.ListTimesheetExportsRequest) (*v1.ListTimesheetExportsResponse, error) {
	exports, err := s.Timesheets.Exports(ctx, CurrentActor(ctx), in.WorkspaceId)
	if err != nil {
		return nil, err
	}
	out := &v1.ListTimesheetExportsResponse{}
	for _, e := range exports {
		out.Items = append(out.Items, timesheetExportView(e))
	}
	return out, nil
}

func (s *TimesheetService) CreateTimesheetDownloadLink(ctx context.Context, in *v1.CreateTimesheetDownloadLinkRequest) (*v1.TimesheetDownload, error) {
	link, err := s.Timesheets.Download(ctx, CurrentActor(ctx), in.WorkspaceId, in.ExportId)
	if err != nil {
		return nil, err
	}
	return &v1.TimesheetDownload{Url: link.URL, ExpiresAt: timestamppb.New(link.ExpiresAt)}, nil
}

func timesheetProjectView(p biz.NamedReference) *v1.TimesheetProject {
	return &v1.TimesheetProject{Id: p.ID, Name: p.Name}
}

func workedTimeView(t biz.WorkedTime) *v1.WorkedTime {
	view := &v1.WorkedTime{Seconds: shownSeconds(t.Seconds)}
	for _, d := range t.Days {
		view.Days = append(view.Days, &v1.WorkedTime_WorkedDay{Date: d.Date, Seconds: shownSeconds(d.Seconds)})
	}
	for _, w := range t.Weeks {
		view.Weeks = append(view.Weeks, &v1.WorkedTime_WorkedWeek{StartDate: w.Date, Seconds: shownSeconds(w.Seconds)})
	}
	return view
}

func workedItemView(i biz.WorkedItem) *v1.Timesheet_ItemTime {
	view := &v1.Timesheet_ItemTime{Id: i.ID, Key: i.Key, Title: i.Title, Project: timesheetProjectView(i.Project),
		Seconds: shownSeconds(i.Seconds), RecordedSeconds: shownSeconds(i.Recorded)}
	if e := i.Estimate; e != nil {
		view.Estimate = &v1.Timesheet_Estimate{Label: e.Label, Unit: optional(string(e.Unit))}
		if e.Comparable {
			view.Estimate.Seconds, view.Estimate.DifferenceSeconds = new(shownSeconds(e.Seconds)), new(shownSeconds(e.Difference))
		}
	}
	return view
}

func timesheetExportView(e biz.TimesheetExport) *v1.TimesheetExportView {
	view := &v1.TimesheetExportView{Id: e.ID, Format: string(e.Format), From: e.From, To: e.To, TimeZone: e.TimeZone, FirstWeekday: e.FirstWeekday,
		ProjectId: optional(e.ProjectID), PersonId: optional(e.PersonID), State: string(e.State), Failure: optional(string(e.Failure)),
		CreatedAt: timestamppb.New(e.CreatedAt), ExpiresAt: timestamppb.New(e.ExpiresAt)}
	if e.GeneratedAt != nil {
		view.SizeBytes, view.GeneratedAt = new(float64(e.Size)), timestamppb.New(*e.GeneratedAt)
	}
	return view
}
