package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// ApprovalService serves the approval requests of the work items of a workspace.
type ApprovalService struct {
	v1.UnimplementedApprovalServiceServer
	Approvals biz.ApprovalUsecase
}

func (s *ApprovalService) ListApprovalRequests(ctx context.Context, in *v1.ListApprovalRequestsRequest) (*v1.ListApprovalRequestsResponse, error) {
	page, err := s.Approvals.Requests(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.GetCursor(), int(in.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := &v1.ListApprovalRequestsResponse{CanRequest: page.Requestable}
	for _, r := range page.Items {
		out.Items = append(out.Items, approvalView(r))
	}
	if page.More {
		out.NextCursor = new(page.Items[len(page.Items)-1].ID)
	}
	return out, nil
}

func (s *ApprovalService) GetApprovalRequest(ctx context.Context, in *v1.GetApprovalRequestRequest) (*v1.ApprovalRequestView, error) {
	return approvalReply(s.Approvals.Request(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.RequestId))
}

func (s *ApprovalService) ListApprovalSubmissions(ctx context.Context, in *v1.ListApprovalSubmissionsRequest) (*v1.ListApprovalSubmissionsResponse, error) {
	page, more, err := s.Approvals.Submissions(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.RequestId, int(in.GetCursor()), int(in.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := &v1.ListApprovalSubmissionsResponse{}
	for _, submission := range page {
		out.Items = append(out.Items, submissionView(submission))
	}
	if more {
		out.NextCursor = new(int32(page[len(page)-1].Number))
	}
	return out, nil
}

func (s *ApprovalService) ListApprovalReviewers(ctx context.Context, in *v1.ListApprovalReviewersRequest) (*v1.ListApprovalReviewersResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	offered, err := s.Approvals.Reviewers(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.GetQuery(), int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListApprovalReviewersResponse{Total: int32(offered.Total), Page: page, Limit: limit}
	for _, m := range offered.People {
		out.People = append(out.People, &v1.ListApprovalReviewersResponse_Person{Id: m.UserID, Name: m.Name, Email: m.Email})
	}
	for _, r := range offered.Roles {
		out.Roles = append(out.Roles, &v1.ListApprovalReviewersResponse_Role{Id: r.ID, Name: r.Name, PeopleCount: int32(r.People)})
	}
	return out, nil
}

func (s *ApprovalService) CreateApprovalRequest(ctx context.Context, in *v1.CreateApprovalRequestRequest) (*v1.ApprovalRequestView, error) {
	made := biz.NewApproval{FromStatusID: in.FromStatusId, ToStatusID: in.ToStatusId, Steps: approvalSteps(in.Steps)}
	return approvalReply(s.Approvals.Create(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, made))
}

func (s *ApprovalService) ResubmitApprovalRequest(ctx context.Context, in *v1.ResubmitApprovalRequestRequest) (*v1.ApprovalRequestView, error) {
	return approvalReply(s.Approvals.Resubmit(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.RequestId, int(in.Submission), approvalSteps(in.Steps)))
}

func (s *ApprovalService) DecideApprovalRequest(ctx context.Context, in *v1.DecideApprovalRequestRequest) (*v1.ApprovalRequestView, error) {
	made := biz.NewDecision{Submission: int(in.Submission), Step: int(in.GetStep()), Outcome: biz.ApprovalOutcome(in.Decision), Reason: in.GetReason()}
	return approvalReply(s.Approvals.Decide(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.RequestId, made))
}

func (s *ApprovalService) WithdrawApprovalRequest(ctx context.Context, in *v1.WithdrawApprovalRequestRequest) (*v1.ApprovalRequestView, error) {
	return approvalReply(s.Approvals.Withdraw(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.RequestId, int(in.Submission)))
}

func approvalSteps(in []*v1.ApprovalStepDefinition) []biz.ApprovalStep {
	steps := make([]biz.ApprovalStep, len(in))
	for i, step := range in {
		steps[i] = biz.NewApprovalStep(int(step.Threshold), step.UserIds, step.RoleIds)
	}
	return steps
}

func approvalReply(r biz.ReachedApproval, err error) (*v1.ApprovalRequestView, error) {
	if err != nil {
		return nil, err
	}
	return approvalView(r), nil
}

func approvalView(r biz.ReachedApproval) *v1.ApprovalRequestView {
	return &v1.ApprovalRequestView{Id: r.ID, FromStatus: &v1.ApprovalRequestView_Status{Id: r.From.ID, Name: r.From.Name}, ToStatus: &v1.ApprovalRequestView_Status{Id: r.To.ID, Name: r.To.Name},
		Requester: knownPerson(r.Requester), CreatedAt: timestamppb.New(r.CreatedAt), Submission: submissionView(r.Submission), IsCurrent: r.Current,
		CanDecide: r.Decidable, CanWithdraw: r.Withdrawable, CanResubmit: r.Resubmittable}
}

func submissionView(s biz.ReachedSubmission) *v1.ApprovalSubmission {
	view := &v1.ApprovalSubmission{Number: int32(s.Number), State: string(s.State), SubmittedBy: knownPerson(s.SubmittedBy), SubmittedAt: timestamppb.New(s.SubmittedAt), ClosedAt: optionalTime(s.ClosedAt),
		IsRequired: s.Policy != "", UsedAt: optionalTime(s.UsedAt)}
	if ended := s.Invalidation; ended != nil {
		view.Invalidation = &v1.ApprovalSubmission_Invalidation{Reason: string(ended.Reason), HiddenFieldCount: int32(ended.Hidden)}
		for _, f := range ended.Fields {
			view.Invalidation.Fields = append(view.Invalidation.Fields, &v1.ApprovalSubmission_Invalidation_MaterialChange{Key: f.Key, Name: optional(f.Name)})
		}
	}
	for _, step := range s.Steps {
		shown := &v1.ApprovalSubmission_Step{Threshold: int32(step.Threshold), State: string(step.State)}
		for _, reviewer := range step.Reviewers {
			shown.Reviewers = append(shown.Reviewers, &v1.ApprovalSubmission_Step_Reviewer{Id: reviewer.ID, Name: optional(reviewer.Name), IsEligible: reviewer.Eligible})
		}
		for _, role := range step.Roles {
			shown.Roles = append(shown.Roles, &v1.ApprovalSubmission_Step_Role{Id: role.ID, Name: optional(role.Name), IsHidden: role.Hidden})
		}
		for _, d := range step.Decisions {
			shown.Decisions = append(shown.Decisions, &v1.ApprovalSubmission_Step_Decision{Reviewer: knownPerson(d.Reviewer), Decision: string(d.Outcome), Reason: optional(d.Reason), DecidedAt: timestamppb.New(d.At)})
		}
		view.Steps = append(view.Steps, shown)
	}
	return view
}
