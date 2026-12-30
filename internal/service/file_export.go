package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

type FileExportService struct {
	v1.UnimplementedFileExportServiceServer
	Exports biz.FileExportUsecase
}

func fileExportView(e biz.FileExport) *v1.FileExportView {
	view := &v1.FileExportView{Id: e.ID, Format: e.Format, State: string(e.State), Failure: optional(string(e.Failure)), CreatedAt: timestamppb.New(e.CreatedAt), ExpiresAt: timestamppb.New(e.ExpiresAt)}
	if e.Kind == biz.ReportFiles {
		view.ScheduleId = optional(e.Definition.ScheduleID)
		view.ReportId, view.DashboardId, view.WidgetId = optional(e.Definition.ReportID), optional(e.Definition.DashboardID), optional(e.Definition.WidgetID)
	}
	if e.GeneratedAt != nil {
		view.SizeBytes, view.GeneratedAt = new(float64(e.Size)), timestamppb.New(*e.GeneratedAt)
	}
	return view
}

func (s *FileExportService) list(ctx context.Context, scope biz.ExportScope) (*v1.ListFileExportsResponse, error) {
	history, err := s.Exports.History(ctx, CurrentActor(ctx), scope)
	if err != nil {
		return nil, err
	}
	out := &v1.ListFileExportsResponse{}
	for _, e := range history {
		out.Items = append(out.Items, fileExportView(e))
	}
	return out, nil
}
func (s *FileExportService) create(ctx context.Context, request biz.FileExport) (*v1.FileExportView, error) {
	e, err := s.Exports.Request(ctx, CurrentActor(ctx), request)
	if err != nil {
		return nil, err
	}
	return fileExportView(e), nil
}
func (s *FileExportService) link(ctx context.Context, scope biz.ExportScope, id string) (*v1.AttachmentDownload, error) {
	d, err := s.Exports.Download(ctx, CurrentActor(ctx), scope, id)
	if err != nil {
		return nil, err
	}
	return &v1.AttachmentDownload{Url: d.URL, ExpiresAt: timestamppb.New(d.ExpiresAt)}, nil
}

func workItemExportScope(workspaceID string) biz.ExportScope {
	return biz.ExportScope{Kind: biz.WorkItemFiles, WorkspaceID: workspaceID}
}

func (s *FileExportService) ListWorkItemExports(ctx context.Context, in *v1.ListWorkItemExportsRequest) (*v1.ListFileExportsResponse, error) {
	return s.list(ctx, workItemExportScope(in.WorkspaceId))
}

func (s *FileExportService) CreateWorkItemExport(ctx context.Context, in *v1.CreateWorkItemExportRequest) (*v1.FileExportView, error) {
	q := biz.WorkItemQuery{WorkItemFilter: biz.WorkItemFilter{ProjectID: in.GetProjectId(), FolderID: in.GetFolderId(), ListID: in.GetListId(), Query: in.GetQuery(), Archived: in.GetArchived()},
		Sorts: workItemSorts(in.Sorts), TimeZone: in.GetTimeZone(), MyWork: biz.MyWorkGroup(in.GetMyWork())}
	if in.Filter != nil {
		q.Expression = new(workItemExpression(in.Filter))
	}
	return s.create(ctx, biz.FileExport{ExportScope: workItemExportScope(in.WorkspaceId), Format: in.Format, Definition: biz.ExportDefinition{Query: q}})
}

func (s *FileExportService) CreateWorkItemDownloadLink(ctx context.Context, in *v1.CreateWorkItemDownloadLinkRequest) (*v1.AttachmentDownload, error) {
	return s.link(ctx, workItemExportScope(in.WorkspaceId), in.ExportId)
}

func (s *FileExportService) ListAuditExports(ctx context.Context, _ *v1.ListAuditExportsRequest) (*v1.ListFileExportsResponse, error) {
	return s.list(ctx, biz.ExportScope{Kind: biz.AuditFiles})
}

func (s *FileExportService) CreateAuditExport(ctx context.Context, in *v1.CreateAuditExportRequest) (*v1.FileExportView, error) {
	return s.create(ctx, biz.FileExport{ExportScope: biz.ExportScope{Kind: biz.AuditFiles}, Format: in.Format,
		Definition: biz.ExportDefinition{From: in.GetFrom(), To: in.GetTo()}})
}

func (s *FileExportService) CreateAuditDownloadLink(ctx context.Context, in *v1.CreateAuditDownloadLinkRequest) (*v1.AttachmentDownload, error) {
	return s.link(ctx, biz.ExportScope{Kind: biz.AuditFiles}, in.ExportId)
}
