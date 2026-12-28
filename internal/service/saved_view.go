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

// viewPlace returns the place that a request names.
func viewPlace(in interface {
	GetProjectId() string
	GetFolderId() string
	GetListId() string
}) biz.ViewPlace {
	return biz.ViewPlace{ProjectID: in.GetProjectId(), FolderID: in.GetFolderId(), ListID: in.GetListId()}
}

func savedViewDefinition(in *v1.SavedViewDefinition) biz.SavedViewDefinition {
	out := biz.SavedViewDefinition{Query: in.Query, Archived: in.Archived, Sorts: workItemSorts(in.Sorts), GroupBy: in.GroupBy}
	if in.Filter != nil {
		out.Filter = new(workItemExpression(in.Filter))
	}
	if in.Properties != nil {
		// An empty choice is one too.
		out.Properties = append([]string{}, in.Properties.Values...)
	}
	return out
}

func savedViewDefinitionView(d biz.SavedViewDefinition) *v1.SavedViewDefinition {
	out := &v1.SavedViewDefinition{Query: d.Query, Archived: d.Archived, GroupBy: d.GroupBy}
	if d.Filter != nil {
		out.Filter = workItemExpressionView(*d.Filter)
	}
	for _, sort := range d.Sorts {
		out.Sorts = append(out.Sorts, &v1.QueryWorkItemsRequest_Sort{Field: sort.Field, Descending: sort.Descending})
	}
	if d.Properties != nil {
		out.Properties = &v1.PropertyKeys{Values: d.Properties}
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
	out := &v1.SavedView{Id: v.ID, Name: v.Name, Visibility: personalView, ProjectId: v.Place.ProjectID, FolderId: v.Place.FolderID, ListId: v.Place.ListID,
		Layout: string(v.Layout), Definition: savedViewDefinitionView(v.Definition), CanEdit: v.Editable, UpdatedAt: timestamppb.New(v.UpdatedAt)}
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
