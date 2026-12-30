package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// IntakeRequestService takes requests through the forms of projects and shows them for review.
type IntakeRequestService struct {
	v1.UnimplementedIntakeRequestServiceServer
	Requests biz.IntakeRequestUsecase
}

func (s *IntakeRequestService) CreateIntakeRequest(ctx context.Context, in *v1.CreateIntakeRequestRequest) (*v1.IntakeRequestView, error) {
	return intakeRequestReply(s.Requests.Create(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.FormId,
		biz.NewIntakeRequest{Key: in.RequestKey, Title: in.Title, Answers: fieldValues(in.Answers), WithAttachments: in.GetWithAttachments()}))
}

func (s *IntakeRequestService) SubmitIntakeRequest(ctx context.Context, in *v1.SubmitIntakeRequestRequest) (*v1.IntakeRequestView, error) {
	return intakeRequestReply(s.Requests.Submit(ctx, CurrentActor(ctx), in.WorkspaceId, in.RequestId))
}

func (s *IntakeRequestService) ListIntakeRequests(ctx context.Context, in *v1.ListIntakeRequestsRequest) (*v1.ListIntakeRequestsResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	found, total, err := s.Requests.Requests(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.GetMine(),
		biz.IntakeRequestQuery{FormID: in.GetFormId(), Offset: int(page-1) * int(limit), Limit: int(limit)})
	if err != nil {
		return nil, err
	}
	out := &v1.ListIntakeRequestsResponse{Items: make([]*v1.IntakeRequestSummary, len(found)), Page: page, Limit: limit, Total: int32(total)}
	for i, q := range found {
		out.Items[i] = intakeRequestSummary(q)
	}
	return out, nil
}

func (s *IntakeRequestService) GetIntakeRequest(ctx context.Context, in *v1.GetIntakeRequestRequest) (*v1.IntakeRequestView, error) {
	return intakeRequestReply(s.Requests.Request(ctx, CurrentActor(ctx), in.WorkspaceId, in.RequestId))
}

func intakeRequestSummary(q biz.IntakeRequest) *v1.IntakeRequestSummary {
	view := &v1.IntakeRequestSummary{Id: q.ID, ProjectId: q.ProjectID, Title: q.Title, Form: &v1.IntakeRequestSummary_Form{Id: q.Form.ID, Name: q.Form.Name},
		Destination: intakeDestination(q.Destination)}
	if q.SubmittedBy.ID != "" {
		view.SubmittedBy = &v1.IntakeRequestSummary_Person{Id: q.SubmittedBy.ID, Name: q.SubmittedBy.Name}
	}
	if q.SubmittedAt != nil {
		view.SubmittedAt = timestamppb.New(*q.SubmittedAt)
	}
	return view
}

func intakeRequestReply(q biz.IntakeRequest, err error) (*v1.IntakeRequestView, error) {
	if err != nil {
		return nil, err
	}
	summary := intakeRequestSummary(q)
	view := &v1.IntakeRequestView{Id: summary.Id, ProjectId: summary.ProjectId, Title: summary.Title, Form: summary.Form, Destination: summary.Destination,
		SubmittedBy: summary.SubmittedBy, SubmittedAt: summary.SubmittedAt, Answers: make([]*v1.IntakeRequestView_Answer, len(q.Answers)), Attachments: string(q.Attachments)}
	for i, a := range q.Answers {
		value, err := fieldValueView(a.Value)
		if err != nil {
			return nil, err
		}
		view.Answers[i] = &v1.IntakeRequestView_Answer{QuestionId: a.Question.ID, FieldId: optional(a.Question.FieldID), Type: string(a.Question.Type),
			Config: fieldConfigView(a.Question.Config), Label: a.Question.Label, Help: a.Question.Help, IsRequired: a.Question.Required, Value: value}
	}
	return view, nil
}
