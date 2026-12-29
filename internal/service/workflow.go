package service

import (
	"context"
	"slices"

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
	// Tree knows which workflow a list has.
	Tree biz.TreeUsecase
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
	patch := biz.WorkflowPatch{From: in.UpdatedAt.AsTime(), Name: in.Name, Description: in.Description}
	if in.ChildrenPolicy != nil {
		policy := biz.ChildrenPolicy(*in.ChildrenPolicy)
		patch.ChildrenPolicy = &policy
	}
	return workflowReply(s.Workflows.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkflowId, patch))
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

func (s *WorkflowService) PreviewStatusRetirement(ctx context.Context, in *v1.PreviewStatusRetirementRequest) (*v1.WorkflowImpact, error) {
	return impactReply(s.Workflows.PreviewRetirement(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkflowId, in.StatusIds))
}

func (s *WorkflowService) RetireStatuses(ctx context.Context, in *v1.RetireStatusesRequest) (*v1.WorkflowView, error) {
	retired := make([]biz.StatusReplacement, len(in.Statuses))
	for i, status := range in.Statuses {
		retired[i] = biz.StatusReplacement{StatusID: status.StatusId, ReplacementID: status.GetReplacementId()}
	}
	return workflowReply(s.Workflows.Retire(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkflowId, in.UpdatedAt.AsTime(), in.ImpactRevision, retired))
}

// workflowSwitch reads how the work items follow to another workflow.
func workflowSwitch(impactRevision *string, replacements *v1.StatusReplacements) biz.WorkflowSwitch {
	found := biz.WorkflowSwitch{ImpactRevision: impactRevision}
	for _, r := range replacements.GetValues() {
		found.Replacements = append(found.Replacements, biz.StatusReplacement{StatusID: r.StatusId, ReplacementID: r.ReplacementId})
	}
	return found
}

func impactReply(impact biz.WorkflowImpact, err error) (*v1.WorkflowImpact, error) {
	if err != nil {
		return nil, err
	}
	out := &v1.WorkflowImpact{ImpactRevision: impact.Revision, HiddenProjects: int32(impact.HiddenProjects), HiddenLists: int32(impact.HiddenLists)}
	for _, p := range impact.Projects {
		out.Projects = append(out.Projects, &v1.WorkflowImpact_Place{Id: p.ID, Name: p.Name})
	}
	for _, list := range impact.Lists {
		out.Lists = append(out.Lists, &v1.WorkflowImpact_Place{Id: list.ID, Name: list.Name})
	}
	out.HiddenAutomationRules = int32(impact.HiddenRules)
	for _, r := range impact.Rules {
		out.AutomationRules = append(out.AutomationRules, &v1.WorkflowImpact_Place{Id: r.ID, Name: r.Name})
	}
	for _, s := range impact.Statuses {
		out.Statuses = append(out.Statuses, &v1.WorkflowImpact_Status{StatusId: s.StatusID, Name: s.Name, Items: int32(s.Items), ReplacementIds: s.ReplacementIDs})
	}
	for _, t := range impact.Transitions {
		out.Transitions = append(out.Transitions, &v1.WorkflowImpact_Transition{Id: t.ID, FromStatusId: t.FromStatusID, ToStatusId: t.ToStatusID, Roles: t.Roles})
	}
	return out, nil
}

func workflowReply(wf biz.Workflow, err error) (*v1.WorkflowView, error) {
	if err != nil {
		return nil, err
	}
	return workflowView(wf), nil
}

func workflowView(wf biz.Workflow) *v1.WorkflowView {
	out := &v1.WorkflowView{Id: wf.ID, Name: wf.Name, Description: wf.Description, ChildrenPolicy: string(wf.ChildrenPolicy), Statuses: statusViews(wf),
		CreatedAt: timestamppb.New(wf.CreatedAt), UpdatedAt: timestamppb.New(wf.UpdatedAt)}
	for _, t := range wf.Transitions {
		out.Transitions = append(out.Transitions, &v1.WorkflowView_Transition{Id: t.ID, FromStatusId: t.FromStatusID, ToStatusId: t.ToStatusID,
			Requirements: requirementViews(t.Requirements)})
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

// optional returns nil for an empty text, which leaves the field out of the reply.
func optional(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

func requirementViews(requirements []biz.Requirement) []*v1.TransitionRequirementView {
	views := make([]*v1.TransitionRequirementView, len(requirements))
	for i, r := range requirements {
		views[i] = &v1.TransitionRequirementView{Id: r.ID, Kind: string(r.Kind), Key: optional(r.Key), Name: optional(r.Name), IsHidden: r.Hidden, Approval: policyView(r.Approval)}
	}
	return views
}

func policyView(p *biz.ApprovalPolicy) *v1.ApprovalPolicyView {
	if p == nil {
		return nil
	}
	view := &v1.ApprovalPolicyView{}
	for _, step := range p.Steps {
		shown := &v1.ApprovalPolicyView_PolicyStep{Threshold: int32(step.Threshold)}
		for _, reviewer := range step.Reviewers {
			shown.Reviewers = append(shown.Reviewers, &v1.ApprovalPolicyView_PolicyStep_NamedReviewer{Id: reviewer.ID, Name: optional(reviewer.Name)})
		}
		for _, role := range step.Roles {
			shown.Roles = append(shown.Roles, &v1.ApprovalPolicyView_PolicyStep_ReviewingRole{Id: role.ID, Name: optional(role.Name), IsHidden: slices.Contains(step.HiddenRoleIDs, role.ID)})
		}
		view.Steps = append(view.Steps, shown)
	}
	for _, f := range p.Material {
		view.MaterialFields = append(view.MaterialFields, &v1.ApprovalPolicyView_VisibleField{Kind: string(f.Kind), Key: optional(f.Key), Name: optional(f.Name), IsHidden: f.Hidden})
	}
	return view
}

// approvalPolicy returns what the request asks for, or nil.
func approvalPolicy(in *v1.ApprovalPolicy) *biz.ApprovalPolicy {
	if in == nil {
		return nil
	}
	p := &biz.ApprovalPolicy{Steps: approvalSteps(in.Steps)}
	for _, f := range in.MaterialFields {
		p.Material = append(p.Material, biz.MaterialField{Kind: biz.RequirementKind(f.Kind), Key: f.Key})
	}
	return p
}

// listWorkflowView shows the workflow of a list with the grants that the caller has
// there.
func listWorkflowView(effective biz.EffectiveWorkflow) *v1.ListWorkflowView {
	out := &v1.ListWorkflowView{Source: string(effective.Source)}
	if effective.Source == biz.NoWorkflow {
		return out
	}
	wf := effective.Workflow
	out.Workflow = &v1.ListWorkflowView_Workflow{Id: wf.ID, Name: wf.Name, Description: wf.Description, ChildrenPolicy: string(wf.ChildrenPolicy), Statuses: statusViews(wf),
		CreatedAt: timestamppb.New(wf.CreatedAt), UpdatedAt: timestamppb.New(wf.UpdatedAt)}
	for _, t := range wf.Transitions {
		out.Workflow.Transitions = append(out.Workflow.Transitions, &v1.ListWorkflowView_Workflow_Transition{
			Id: t.ID, FromStatusId: t.FromStatusID, ToStatusId: t.ToStatusID, Conditions: conditionNames(effective.Granted[t.ID]),
			Requirements: requirementViews(t.Requirements)})
	}
	return out
}

func (s *WorkflowService) AddWorkflowTransition(ctx context.Context, in *v1.AddWorkflowTransitionRequest) (*v1.WorkflowView, error) {
	return workflowReply(s.Workflows.AddTransition(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkflowId, in.UpdatedAt.AsTime(), in.FromStatusId, in.ToStatusId))
}

func (s *WorkflowService) UpdateTransitionRequirements(ctx context.Context, in *v1.UpdateTransitionRequirementsRequest) (*v1.WorkflowView, error) {
	requirements := make([]biz.Requirement, len(in.Requirements.Values))
	for i, r := range in.Requirements.Values {
		requirements[i] = biz.Requirement{Kind: biz.RequirementKind(r.Kind), Key: r.GetKey(), Name: r.GetName(), Approval: approvalPolicy(r.Approval)}
	}
	return workflowReply(s.Workflows.SetRequirements(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkflowId, in.TransitionId, in.UpdatedAt.AsTime(), requirements))
}

func (s *WorkflowService) CheckTransition(ctx context.Context, in *v1.CheckTransitionRequest) (*v1.TransitionCheckView, error) {
	item := biz.TransitionItem{Fields: in.Item.Fields, CustomFields: in.Item.CustomFields, Relationships: in.Item.Relationships, ReviewLink: in.Item.GetReviewLink()}
	for _, child := range in.Item.Children {
		item.SubItems = append(item.SubItems, biz.SubItem{Title: child.Title, StatusID: child.StatusId})
	}
	check, err := s.Tree.CheckTransition(ctx, CurrentActor(ctx), in.WorkspaceId, biz.ProposedTransition{WorkflowID: in.WorkflowId,
		FromStatusID: in.FromStatusId, ToStatusID: in.ToStatusId, ListID: in.GetListId(), ItemID: in.GetItemId(), Item: item,
		CreatedByActor: in.Item.GetIsCreatedByMe(), AssignedToActor: in.Item.GetIsAssignedToMe(), Confirmed: in.GetConfirmed()})
	if err != nil {
		return nil, err
	}
	out := &v1.TransitionCheckView{Outcome: string(check.Outcome), HasTransition: check.HasTransition, IsGranted: check.Granted,
		ChildrenPolicy: optional(string(check.Policy))}
	for _, child := range check.Unfinished {
		out.UnfinishedChildren = append(out.UnfinishedChildren, child.Title)
	}
	for _, r := range check.Requirements {
		shown := &v1.TransitionCheckView_Requirement{Id: r.ID, Kind: string(r.Kind), Key: optional(r.Key),
			Name: optional(r.Name), IsMet: r.Met, IsHidden: r.Hidden}
		if r.Kind == biz.RequiredApproval {
			shown.ApprovalState = optional(string(check.Approval))
		}
		out.Requirements = append(out.Requirements, shown)
	}
	return out, nil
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
