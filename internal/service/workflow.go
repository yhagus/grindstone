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
	// Roles holds the grants of the transitions.
	Roles biz.WorkspaceRoleUsecase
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
	out := &v1.WorkflowView{Id: wf.ID, Name: wf.Name, Description: wf.Description, Statuses: statusViews(wf),
		CreatedAt: timestamppb.New(wf.CreatedAt), UpdatedAt: timestamppb.New(wf.UpdatedAt)}
	for _, t := range wf.Transitions {
		out.Transitions = append(out.Transitions, &v1.WorkflowView_Transition{Id: t.ID, FromStatusId: t.FromStatusID, ToStatusId: t.ToStatusID})
	}
	return out
}

func statusViews(wf biz.Workflow) []*v1.WorkflowView_Status {
	views := make([]*v1.WorkflowView_Status, len(wf.Statuses))
	for i, s := range wf.Statuses {
		views[i] = &v1.WorkflowView_Status{Id: s.ID, Name: s.Name, Color: s.Color, CategoryId: s.CategoryID, Effect: string(s.Effect)}
	}
	return views
}

// listWorkflowView shows the workflow of a list with the grants that the caller has
// there.
func listWorkflowView(effective biz.EffectiveWorkflow) *v1.ListWorkflowView {
	out := &v1.ListWorkflowView{Source: string(effective.Source)}
	if effective.Source == biz.NoWorkflow {
		return out
	}
	wf := effective.Workflow
	out.Workflow = &v1.ListWorkflowView_Workflow{Id: wf.ID, Name: wf.Name, Description: wf.Description, Statuses: statusViews(wf),
		CreatedAt: timestamppb.New(wf.CreatedAt), UpdatedAt: timestamppb.New(wf.UpdatedAt)}
	for _, t := range wf.Transitions {
		out.Workflow.Transitions = append(out.Workflow.Transitions, &v1.ListWorkflowView_Workflow_Transition{
			Id: t.ID, FromStatusId: t.FromStatusID, ToStatusId: t.ToStatusID, Conditions: conditionNames(effective.Granted[t.ID])})
	}
	return out
}

func (s *WorkflowService) AddWorkflowTransition(ctx context.Context, in *v1.AddWorkflowTransitionRequest) (*v1.WorkflowView, error) {
	return workflowReply(s.Workflows.AddTransition(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkflowId, in.UpdatedAt.AsTime(), in.FromStatusId, in.ToStatusId))
}

func (s *WorkflowService) DeleteWorkflowTransition(ctx context.Context, in *v1.DeleteWorkflowTransitionRequest) (*v1.DeleteWorkflowTransitionResponse, error) {
	if err := s.Workflows.DeleteTransition(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkflowId, in.TransitionId); err != nil {
		return nil, err
	}
	return &v1.DeleteWorkflowTransitionResponse{}, nil
}

func (s *WorkflowService) GetTransitionGrants(ctx context.Context, in *v1.GetTransitionGrantsRequest) (*v1.TransitionGrantsView, error) {
	return transitionGrantsReply(s.Roles.TransitionGrants(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkflowId))
}

func (s *WorkflowService) UpdateTransitionGrants(ctx context.Context, in *v1.UpdateTransitionGrantsRequest) (*v1.TransitionGrantsView, error) {
	changes := make([]biz.TransitionGrantChange, len(in.Changes))
	for i, c := range in.Changes {
		changes[i] = biz.TransitionGrantChange{RoleID: c.RoleId, TransitionID: c.TransitionId,
			Conditions: grantConditions(c.Conditions), Expected: grantConditions(c.ExpectedConditions)}
	}
	return transitionGrantsReply(s.Roles.ChangeTransitionGrants(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkflowId, changes))
}

func grantConditions(in *v1.GrantConditions) []biz.GrantCondition {
	conditions := make([]biz.GrantCondition, len(in.GetValues()))
	for i, c := range in.GetValues() {
		conditions[i] = biz.GrantCondition(c)
	}
	return conditions
}

func conditionNames(conditions []biz.GrantCondition) []string {
	names := make([]string, len(conditions))
	for i, c := range conditions {
		names[i] = string(c)
	}
	return names
}

func transitionGrantsReply(found biz.TransitionGrants, err error) (*v1.TransitionGrantsView, error) {
	if err != nil {
		return nil, err
	}
	out := &v1.TransitionGrantsView{}
	for _, r := range found.Roles {
		out.Roles = append(out.Roles, &v1.TransitionGrantsView_Role{Id: r.ID, Name: r.Name, Preset: string(r.Preset)})
	}
	for _, g := range found.Grants {
		out.Grants = append(out.Grants, &v1.TransitionGrantsView_Grant{RoleId: g.RoleID, TransitionId: g.TransitionID, Conditions: conditionNames(g.Conditions)})
	}
	return out, nil
}
