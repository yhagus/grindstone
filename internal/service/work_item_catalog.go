package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// WorkItemTypeService serves the work item types of a workspace.
type WorkItemTypeService struct {
	v1.UnimplementedWorkItemTypeServiceServer
	Types biz.WorkItemChoiceUsecase
}

func (s *WorkItemTypeService) ListWorkItemTypes(ctx context.Context, in *v1.ListWorkItemTypesRequest) (*v1.WorkItemTypes, error) {
	types, err := s.Types.Choices(ctx, CurrentActor(ctx), in.WorkspaceId)
	if err != nil {
		return nil, err
	}
	return workItemTypeViews(types), nil
}

func (s *WorkItemTypeService) CreateWorkItemType(ctx context.Context, in *v1.CreateWorkItemTypeRequest) (*v1.WorkItemTypeView, error) {
	c, err := s.Types.Create(ctx, CurrentActor(ctx), in.WorkspaceId,
		biz.WorkItemChoice{Name: in.Name, Icon: in.GetIcon(), Color: in.Color, Description: in.GetDescription()})
	if err != nil {
		return nil, err
	}
	return workItemTypeView(c), nil
}

func (s *WorkItemTypeService) UpdateWorkItemType(ctx context.Context, in *v1.UpdateWorkItemTypeRequest) (*v1.WorkItemTypeView, error) {
	c, err := s.Types.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.TypeId,
		biz.WorkItemChoicePatch{From: in.UpdatedAt.AsTime(), Name: in.Name, Icon: in.Icon, Color: in.Color, Description: in.Description})
	if err != nil {
		return nil, err
	}
	return workItemTypeView(c), nil
}

func (s *WorkItemTypeService) ArrangeWorkItemTypes(ctx context.Context, in *v1.ArrangeWorkItemTypesRequest) (*v1.WorkItemTypes, error) {
	types, err := s.Types.Arrange(ctx, CurrentActor(ctx), in.WorkspaceId, in.Ids.Values, in.ExpectedIds.Values)
	if err != nil {
		return nil, err
	}
	return workItemTypeViews(types), nil
}

func (s *WorkItemTypeService) DeleteWorkItemType(ctx context.Context, in *v1.DeleteWorkItemTypeRequest) (*v1.DeleteWorkItemTypeResponse, error) {
	if err := s.Types.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.TypeId); err != nil {
		return nil, err
	}
	return &v1.DeleteWorkItemTypeResponse{}, nil
}

func workItemTypeView(c biz.WorkItemChoice) *v1.WorkItemTypeView {
	return &v1.WorkItemTypeView{Id: c.ID, Name: c.Name, Icon: c.Icon, Color: c.Color, Description: c.Description,
		CreatedAt: timestamppb.New(c.CreatedAt), UpdatedAt: timestamppb.New(c.UpdatedAt)}
}

func workItemTypeViews(types []biz.WorkItemChoice) *v1.WorkItemTypes {
	out := &v1.WorkItemTypes{}
	for _, c := range types {
		out.Items = append(out.Items, workItemTypeView(c))
	}
	return out
}

// WorkItemPriorityService serves the priorities of a workspace.
type WorkItemPriorityService struct {
	v1.UnimplementedWorkItemPriorityServiceServer
	Priorities biz.WorkItemChoiceUsecase
}

func (s *WorkItemPriorityService) ListWorkItemPriorities(ctx context.Context, in *v1.ListWorkItemPrioritiesRequest) (*v1.WorkItemPriorities, error) {
	priorities, err := s.Priorities.Choices(ctx, CurrentActor(ctx), in.WorkspaceId)
	if err != nil {
		return nil, err
	}
	return &v1.WorkItemPriorities{Items: priorityViews(priorities)}, nil
}

func (s *WorkItemPriorityService) CreateWorkItemPriority(ctx context.Context, in *v1.CreateWorkItemPriorityRequest) (*v1.WorkItemPriorityView, error) {
	c, err := s.Priorities.Create(ctx, CurrentActor(ctx), in.WorkspaceId, biz.WorkItemChoice{Name: in.Name, Icon: in.GetIcon(), Color: in.Color})
	if err != nil {
		return nil, err
	}
	return priorityView(c), nil
}

func (s *WorkItemPriorityService) UpdateWorkItemPriority(ctx context.Context, in *v1.UpdateWorkItemPriorityRequest) (*v1.WorkItemPriorityView, error) {
	c, err := s.Priorities.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.PriorityId,
		biz.WorkItemChoicePatch{From: in.UpdatedAt.AsTime(), Name: in.Name, Icon: in.Icon, Color: in.Color})
	if err != nil {
		return nil, err
	}
	return priorityView(c), nil
}

func (s *WorkItemPriorityService) ArrangeWorkItemPriorities(ctx context.Context, in *v1.ArrangeWorkItemPrioritiesRequest) (*v1.WorkItemPriorities, error) {
	priorities, err := s.Priorities.Arrange(ctx, CurrentActor(ctx), in.WorkspaceId, in.Ids.Values, in.ExpectedIds.Values)
	if err != nil {
		return nil, err
	}
	return &v1.WorkItemPriorities{Items: priorityViews(priorities)}, nil
}

func (s *WorkItemPriorityService) DeleteWorkItemPriority(ctx context.Context, in *v1.DeleteWorkItemPriorityRequest) (*v1.DeleteWorkItemPriorityResponse, error) {
	if err := s.Priorities.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.PriorityId); err != nil {
		return nil, err
	}
	return &v1.DeleteWorkItemPriorityResponse{}, nil
}

func priorityView(c biz.WorkItemChoice) *v1.WorkItemPriorityView {
	return &v1.WorkItemPriorityView{Id: c.ID, Name: c.Name, Icon: c.Icon, Color: c.Color,
		CreatedAt: timestamppb.New(c.CreatedAt), UpdatedAt: timestamppb.New(c.UpdatedAt)}
}

func priorityViews(priorities []biz.WorkItemChoice) []*v1.WorkItemPriorityView {
	views := make([]*v1.WorkItemPriorityView, len(priorities))
	for i, c := range priorities {
		views[i] = priorityView(c)
	}
	return views
}
