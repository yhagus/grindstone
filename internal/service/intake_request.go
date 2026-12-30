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
	query := biz.IntakeRequestQuery{FormID: in.GetFormId(), Unsubmitted: in.GetUnsubmitted(), Title: in.GetQuery(), Offset: int(page-1) * int(limit), Limit: int(limit)}
	for _, kind := range in.Statuses {
		query.Statuses = append(query.Statuses, biz.TriageKind(kind))
	}
	found, total, err := s.Requests.Requests(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.GetMine(),
		query)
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
		Destination: intakeDestination(q.Destination),
		Status:      &v1.IntakeRequestSummary_Status{Id: q.Status.ID, Kind: string(q.Status.Kind), Name: q.Status.Name, Color: q.Status.Color}, UpdatedAt: timestamppb.New(q.UpdatedAt), SnoozedUntil: optionalTime(q.SnoozedUntil), IsAnonymous: q.Anonymous}
	if q.SubmittedBy.ID != "" {
		view.SubmittedBy = &v1.IntakeRequestSummary_Person{Id: q.SubmittedBy.ID, Name: q.SubmittedBy.Name}
	}
	if q.SubmittedAt != nil {
		view.SubmittedAt = timestamppb.New(*q.SubmittedAt)
	}
	return view
}

func intakeRequestReply(q biz.ReachedIntakeRequest, err error) (*v1.IntakeRequestView, error) {
	if err != nil {
		return nil, err
	}
	summary := intakeRequestSummary(q.IntakeRequest)
	view := &v1.IntakeRequestView{Id: summary.Id, ProjectId: summary.ProjectId, Title: summary.Title, Form: summary.Form, Destination: summary.Destination,
		SubmittedBy: summary.SubmittedBy, SubmittedAt: summary.SubmittedAt, Answers: make([]*v1.IntakeRequestView_Answer, len(q.Answers)), Attachments: string(q.Attachments),
		Status: summary.Status, UpdatedAt: summary.UpdatedAt, SnoozedUntil: summary.SnoozedUntil, WorkItem: intakeItem(q.WorkItem), NextStatuses: make([]string, len(q.Next)), CanReply: q.CanReply, IsAnonymous: summary.IsAnonymous}
	for i, kind := range q.Next {
		view.NextStatuses[i] = string(kind)
	}
	if item := intakeItem(q.DuplicateItem); item != nil {
		view.DuplicateOf = &v1.IntakeRequestView_Duplicate{Item: item}
	}
	if repeated := q.DuplicateRequest; repeated.ID != "" {
		view.DuplicateOf = &v1.IntakeRequestView_Duplicate{Request: &v1.IntakeRequestView_Duplicate_Request{Id: repeated.ID, ProjectId: repeated.ProjectID, Title: repeated.Title}}
	}
	for i, a := range q.Answers {
		value, err := fieldValueView(a.Value)
		if err != nil {
			return nil, err
		}
		view.Answers[i] = &v1.IntakeRequestView_Answer{QuestionId: a.Question.ID, FieldId: optional(a.Question.FieldID), Type: string(a.Question.Type),
			Config: fieldConfigView(a.Question.Config), Label: a.Question.Label, Help: a.Question.Help, IsRequired: a.Question.Required, Value: value}
		if rights, decides := q.AnswerRights[a.Question.FieldID]; decides {
			view.Answers[i].CanViewField, view.Answers[i].CanEditField = &rights.View, &rights.Edit
		}
	}
	return view, nil
}

// intakeItem returns nil for no work item.
func intakeItem(i biz.ItemReference) *v1.IntakeRequestView_Item {
	if i.ID == "" {
		return nil
	}
	return &v1.IntakeRequestView_Item{Id: i.ID, Key: i.Key, Title: i.Title}
}
