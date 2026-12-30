package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// SavedViewService serves the tabs over the work items of a workspace.
type SavedViewService struct {
	v1.UnimplementedSavedViewServiceServer
	Views biz.SavedViewUsecase
}

// The values of the visibility of a saved view.
const (
	personalView = "personal"
	sharedView   = "shared"
)

func (s *SavedViewService) ListSavedViews(ctx context.Context, in *v1.ListSavedViewsRequest) (*v1.ListSavedViewsResponse, error) {
	return savedViewReplies(s.Views.Views(ctx, CurrentActor(ctx), in.WorkspaceId, viewPlace(in)))
}

func (s *SavedViewService) CreateSavedView(ctx context.Context, in *v1.CreateSavedViewRequest) (*v1.SavedView, error) {
	v := biz.SavedView{Place: viewPlace(in), Name: in.Name, Shared: in.GetVisibility() == sharedView, Layout: biz.ViewLayout(in.Layout)}
	if in.Definition != nil {
		v.Definition = savedViewDefinition(in.Definition)
	}
	return savedViewReply(s.Views.Create(ctx, CurrentActor(ctx), in.WorkspaceId, v))
}

func (s *SavedViewService) ReplaceSavedViewOrder(ctx context.Context, in *v1.ReplaceSavedViewOrderRequest) (*v1.ListSavedViewsResponse, error) {
	return savedViewReplies(s.Views.Arrange(ctx, CurrentActor(ctx), in.WorkspaceId, viewPlace(in), in.Ids))
}

func (s *SavedViewService) GetSavedView(ctx context.Context, in *v1.GetSavedViewRequest) (*v1.SavedView, error) {
	return savedViewReply(s.Views.View(ctx, CurrentActor(ctx), in.WorkspaceId, in.ViewId))
}

func (s *SavedViewService) UpdateSavedView(ctx context.Context, in *v1.UpdateSavedViewRequest) (*v1.SavedView, error) {
	patch := biz.SavedViewPatch{From: in.UpdatedAt.AsTime(), Name: in.Name}
	if in.Visibility != nil {
		patch.Shared = new(*in.Visibility == sharedView)
	}
	if in.Layout != nil {
		patch.Layout = new(biz.ViewLayout(*in.Layout))
	}
	if in.Definition != nil {
		patch.Definition = new(savedViewDefinition(in.Definition))
	}
	return savedViewReply(s.Views.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.ViewId, patch))
}

func (s *SavedViewService) DuplicateSavedView(ctx context.Context, in *v1.DuplicateSavedViewRequest) (*v1.SavedView, error) {
	return savedViewReply(s.Views.Duplicate(ctx, CurrentActor(ctx), in.WorkspaceId, in.ViewId, in.GetName()))
}

func (s *SavedViewService) DeleteSavedView(ctx context.Context, in *v1.DeleteSavedViewRequest) (*v1.DeleteSavedViewResponse, error) {
	if err := s.Views.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.ViewId); err != nil {
		return nil, err
	}
	return &v1.DeleteSavedViewResponse{}, nil
}

func (s *SavedViewService) PublishSavedView(ctx context.Context, in *v1.PublishSavedViewRequest) (*v1.SavedView, error) {
	return savedViewReply(s.Views.Publish(ctx, CurrentActor(ctx), in.WorkspaceId, in.ViewId))
}

func (s *SavedViewService) WithdrawSavedView(ctx context.Context, in *v1.WithdrawSavedViewRequest) (*v1.SavedView, error) {
	return savedViewReply(s.Views.Withdraw(ctx, CurrentActor(ctx), in.WorkspaceId, in.ViewId))
}

func (s *SavedViewService) ListSavedViewPublications(ctx context.Context, in *v1.ListSavedViewPublicationsRequest) (*v1.ListSavedViewPublicationsResponse, error) {
	history, err := s.Views.Publications(ctx, CurrentActor(ctx), in.WorkspaceId, in.ViewId)
	if err != nil {
		return nil, err
	}
	return &v1.ListSavedViewPublicationsResponse{Items: publicationEntries(history)}, nil
}

// viewPlace returns the place that a request names.
func viewPlace(in interface {
	GetProjectId() string
	GetFolderId() string
	GetListId() string
	GetInMyWork() bool
}) biz.ViewPlace {
	return biz.ViewPlace{ProjectID: in.GetProjectId(), FolderID: in.GetFolderId(), ListID: in.GetListId(), MyWork: in.GetInMyWork()}
}

func savedViewDefinition(in *v1.SavedViewDefinition) biz.SavedViewDefinition {
	out := biz.SavedViewDefinition{Query: in.Query, Archived: in.Archived, Sorts: workItemSorts(in.Sorts), GroupBy: in.GroupBy, MyWork: biz.MyWorkGroup(in.GetMyWork())}
	if in.Filter != nil {
		out.Filter = new(workItemExpression(in.Filter))
	}
	if in.Properties != nil {
		// An empty choice is one too.
		out.Properties = append([]string{}, in.Properties.Values...)
	}
	if in.Options != nil {
		out.Options = new(viewOptions(in.Options))
	}
	return out
}

func savedViewDefinitionView(d biz.SavedViewDefinition) *v1.SavedViewDefinition {
	out := &v1.SavedViewDefinition{Query: d.Query, Archived: d.Archived, GroupBy: d.GroupBy, MyWork: optional(string(d.MyWork))}
	if d.Filter != nil {
		out.Filter = workItemExpressionView(*d.Filter)
	}
	for _, sort := range d.Sorts {
		out.Sorts = append(out.Sorts, &v1.QueryWorkItemsRequest_Sort{Field: sort.Field, Descending: sort.Descending})
	}
	if d.Properties != nil {
		out.Properties = &v1.PropertyKeys{Values: d.Properties}
	}
	if d.Options != nil {
		out.Options = viewOptionsView(*d.Options)
	}
	return out
}

func viewOptions(in *v1.SavedViewOptions) biz.ViewOptions {
	var out biz.ViewOptions
	if in.Spreadsheet != nil {
		out.Spreadsheet = &biz.SpreadsheetOptions{ColumnWidths: map[string]int{}}
		for key, width := range in.Spreadsheet.ColumnWidths {
			out.Spreadsheet.ColumnWidths[key] = int(width)
		}
	}
	if in.Calendar != nil {
		out.Calendar = &biz.CalendarOptions{Scale: biz.ViewScale(in.Calendar.GetScale())}
	}
	if in.Gantt != nil {
		out.Gantt = &biz.GanttOptions{Scale: biz.ViewScale(in.Gantt.GetScale())}
		if in.Gantt.Links != nil {
			// An empty choice is one too.
			out.Gantt.Links = []biz.DrawnKind{}
			for _, drawn := range in.Gantt.Links.Values {
				out.Gantt.Links = append(out.Gantt.Links, biz.DrawnKind{KindID: drawn.KindId, First: biz.RelationshipDirection(drawn.First)})
			}
		}
	}
	if in.Timeline != nil {
		out.Timeline = &biz.TimelineOptions{Scale: biz.ViewScale(in.Timeline.GetScale())}
	}
	return out
}

func viewOptionsView(o biz.ViewOptions) *v1.SavedViewOptions {
	out := &v1.SavedViewOptions{}
	if o.Spreadsheet != nil {
		out.Spreadsheet = &v1.SavedViewOptions_Spreadsheet{ColumnWidths: map[string]int32{}}
		for key, width := range o.Spreadsheet.ColumnWidths {
			out.Spreadsheet.ColumnWidths[key] = int32(width)
		}
	}
	if o.Calendar != nil {
		out.Calendar = &v1.SavedViewOptions_Calendar{Scale: optional(string(o.Calendar.Scale))}
	}
	if o.Gantt != nil {
		out.Gantt = &v1.SavedViewOptions_Gantt{Scale: optional(string(o.Gantt.Scale))}
		if o.Gantt.Links != nil {
			out.Gantt.Links = &v1.SavedViewOptions_DrawnLinks{}
			for _, drawn := range o.Gantt.Links {
				out.Gantt.Links.Values = append(out.Gantt.Links.Values, &v1.SavedViewOptions_DrawnLink{KindId: drawn.KindID, First: string(drawn.First)})
			}
		}
	}
	if o.Timeline != nil {
		out.Timeline = &v1.SavedViewOptions_Timeline{Scale: optional(string(o.Timeline.Scale))}
	}
	return out
}

func savedViewReply(v biz.ReachedView, err error) (*v1.SavedView, error) {
	if err != nil {
		return nil, err
	}
	return savedViewView(v), nil
}

func savedViewReplies(views []biz.ReachedView, err error) (*v1.ListSavedViewsResponse, error) {
	if err != nil {
		return nil, err
	}
	out := &v1.ListSavedViewsResponse{}
	for _, v := range views {
		out.Items = append(out.Items, savedViewView(v))
	}
	return out, nil
}

func savedViewView(v biz.ReachedView) *v1.SavedView {
	out := &v1.SavedView{Id: v.ID, Name: v.Name, Visibility: personalView, ProjectId: v.Place.ProjectID, FolderId: v.Place.FolderID, ListId: v.Place.ListID, InMyWork: v.Place.MyWork,
		Layout: string(v.Layout), Definition: savedViewDefinitionView(v.Definition), CanEdit: v.Editable, UpdatedAt: timestamppb.New(v.UpdatedAt),
		Publication: publicationState(v.Publication), PublicationProblems: v.PublicProblems, PublicColumns: v.PublicColumns}
	if v.Shared {
		out.Visibility = sharedView
	}
	if v.OwnerID != "" {
		out.Owner = &v1.WorkItemView_Person{Id: v.OwnerID, Name: v.OwnerName}
	}
	for _, p := range v.Problems {
		out.Problems = append(out.Problems, "definition."+p.Position())
	}
	return out
}
