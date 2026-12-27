package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// StatusCategoryService serves the status categories of a workspace.
type StatusCategoryService struct {
	v1.UnimplementedStatusCategoryServiceServer
	Categories biz.StatusCategoryUsecase
}

func (s *StatusCategoryService) ListStatusCategories(ctx context.Context, in *v1.ListStatusCategoriesRequest) (*v1.StatusCategories, error) {
	categories, err := s.Categories.Categories(ctx, CurrentActor(ctx), in.WorkspaceId)
	if err != nil {
		return nil, err
	}
	return statusCategoryViews(categories), nil
}

func (s *StatusCategoryService) CreateStatusCategory(ctx context.Context, in *v1.CreateStatusCategoryRequest) (*v1.StatusCategoryView, error) {
	c, err := s.Categories.Create(ctx, CurrentActor(ctx), in.WorkspaceId, biz.StatusCategory{Name: in.Name, Color: in.Color,
		IsStarted: in.GetIsStarted(), IsCompleted: in.GetIsCompleted(), IsCancelled: in.GetIsCancelled()})
	if err != nil {
		return nil, err
	}
	return statusCategoryView(c), nil
}

func (s *StatusCategoryService) UpdateStatusCategory(ctx context.Context, in *v1.UpdateStatusCategoryRequest) (*v1.StatusCategoryView, error) {
	c, err := s.Categories.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.CategoryId, biz.StatusCategoryPatch{From: in.UpdatedAt.AsTime(),
		Name: in.Name, Color: in.Color, IsStarted: in.IsStarted, IsCompleted: in.IsCompleted, IsCancelled: in.IsCancelled})
	if err != nil {
		return nil, err
	}
	return statusCategoryView(c), nil
}

func (s *StatusCategoryService) ArrangeStatusCategories(ctx context.Context, in *v1.ArrangeStatusCategoriesRequest) (*v1.StatusCategories, error) {
	categories, err := s.Categories.Arrange(ctx, CurrentActor(ctx), in.WorkspaceId, in.Ids.Values, in.ExpectedIds.Values)
	if err != nil {
		return nil, err
	}
	return statusCategoryViews(categories), nil
}

func (s *StatusCategoryService) DeleteStatusCategory(ctx context.Context, in *v1.DeleteStatusCategoryRequest) (*v1.DeleteStatusCategoryResponse, error) {
	if err := s.Categories.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.CategoryId); err != nil {
		return nil, err
	}
	return &v1.DeleteStatusCategoryResponse{}, nil
}

func statusCategoryView(c biz.StatusCategory) *v1.StatusCategoryView {
	return &v1.StatusCategoryView{Id: c.ID, Name: c.Name, Color: c.Color, IsStarted: c.IsStarted, IsCompleted: c.IsCompleted, IsCancelled: c.IsCancelled,
		Effect: string(c.Effect()), CreatedAt: timestamppb.New(c.CreatedAt), UpdatedAt: timestamppb.New(c.UpdatedAt)}
}

func statusCategoryViews(categories []biz.StatusCategory) *v1.StatusCategories {
	out := &v1.StatusCategories{}
	for _, c := range categories {
		out.Items = append(out.Items, statusCategoryView(c))
	}
	return out
}
