package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// WorkflowService serves the workflows of a workspace.
type WorkflowService struct {
	v1.UnimplementedWorkflowServiceServer
	Workflows biz.WorkflowUsecase
}

func (s *WorkflowService) ListWorkflows(ctx context.Context, in *v1.ListWorkflowsRequest) (*v1.ListWorkflowsResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	items, total, err := s.Workflows.Workflows(ctx, CurrentActor(ctx), in.WorkspaceId, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListWorkflowsResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, wf := range items {
		out.Items = append(out.Items, workflowView(wf))
	}
	return out, nil
}

func (s *WorkflowService) GetWorkflow(ctx context.Context, in *v1.GetWorkflowRequest) (*v1.WorkflowView, error) {
	return workflowReply(s.Workflows.Workflow(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkflowId))
}

func (s *WorkflowService) CreateWorkflow(ctx context.Context, in *v1.CreateWorkflowRequest) (*v1.WorkflowView, error) {
	wf := biz.Workflow{Name: in.Name, Description: in.GetDescription()}
	for _, status := range in.Statuses {
		wf.Statuses = append(wf.Statuses, biz.WorkflowStatus{Name: status.Name, Color: status.Color, CategoryID: status.CategoryId})
	}
	return workflowReply(s.Workflows.Create(ctx, CurrentActor(ctx), in.WorkspaceId, wf))
}

func (s *WorkflowService) UpdateWorkflow(ctx context.Context, in *v1.UpdateWorkflowRequest) (*v1.WorkflowView, error) {
	return workflowReply(s.Workflows.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkflowId,
		biz.WorkflowPatch{From: in.UpdatedAt.AsTime(), Name: in.Name, Description: in.Description}))
}

func (s *WorkflowService) DeleteWorkflow(ctx context.Context, in *v1.DeleteWorkflowRequest) (*v1.DeleteWorkflowResponse, error) {
	if err := s.Workflows.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkflowId); err != nil {
		return nil, err
	}
	return &v1.DeleteWorkflowResponse{}, nil
}

func (s *WorkflowService) AddWorkflowStatus(ctx context.Context, in *v1.AddWorkflowStatusRequest) (*v1.WorkflowView, error) {
	return workflowReply(s.Workflows.AddStatus(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkflowId, in.UpdatedAt.AsTime(),
		biz.WorkflowStatus{Name: in.Name, Color: in.Color, CategoryID: in.CategoryId}))
}

func (s *WorkflowService) UpdateWorkflowStatus(ctx context.Context, in *v1.UpdateWorkflowStatusRequest) (*v1.WorkflowView, error) {
	return workflowReply(s.Workflows.UpdateStatus(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkflowId, in.StatusId,
		biz.StatusPatch{From: in.UpdatedAt.AsTime(), Name: in.Name, Color: in.Color, CategoryID: in.CategoryId}))
}

func (s *WorkflowService) ArrangeWorkflowStatuses(ctx context.Context, in *v1.ArrangeWorkflowStatusesRequest) (*v1.WorkflowView, error) {
	return workflowReply(s.Workflows.ArrangeStatuses(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkflowId, in.UpdatedAt.AsTime(), in.Ids.Values))
}

func workflowReply(wf biz.Workflow, err error) (*v1.WorkflowView, error) {
	if err != nil {
		return nil, err
	}
	return workflowView(wf), nil
}

func workflowView(wf biz.Workflow) *v1.WorkflowView {
	out := &v1.WorkflowView{Id: wf.ID, Name: wf.Name, Description: wf.Description,
		CreatedAt: timestamppb.New(wf.CreatedAt), UpdatedAt: timestamppb.New(wf.UpdatedAt)}
	for _, s := range wf.Statuses {
		out.Statuses = append(out.Statuses, &v1.WorkflowView_Status{Id: s.ID, Name: s.Name, Color: s.Color, CategoryId: s.CategoryID, Effect: string(s.Effect)})
	}
	return out
}
