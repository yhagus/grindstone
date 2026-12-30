package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// IntakeReviewService decides about intake requests and serves their discussion.
type IntakeReviewService struct {
	v1.UnimplementedIntakeReviewServiceServer
	Reviews biz.IntakeReviewUsecase
}

func (s *IntakeReviewService) TriageIntakeRequest(ctx context.Context, in *v1.TriageIntakeRequestRequest) (*v1.IntakeRequestView, error) {
	return intakeRequestReply(s.Reviews.Triage(ctx, CurrentActor(ctx), in.WorkspaceId, in.RequestId, biz.TriageDecision{From: in.UpdatedAt.AsTime(), To: biz.TriageKind(in.Status),
		Message: in.GetMessage(), SnoozedUntil: timeOf(in.SnoozedUntil), DuplicateRequestID: in.GetDuplicateRequestId(), DuplicateItemID: in.GetDuplicateItemId()}))
}

func (s *IntakeReviewService) AcceptIntakeRequest(ctx context.Context, in *v1.AcceptIntakeRequestRequest) (*v1.AcceptIntakeRequestResponse, error) {
	accepted, created, err := s.Reviews.Accept(ctx, CurrentActor(ctx), in.WorkspaceId, in.RequestId, biz.Acceptance{From: in.UpdatedAt.AsTime(), Title: in.Title, ListID: in.GetListId(),
		StatusID: in.StatusId, Description: in.Description, CustomFields: fieldValues(in.CustomFields)})
	view, err := intakeRequestReply(accepted, err)
	if err != nil {
		return nil, err
	}
	return &v1.AcceptIntakeRequestResponse{Request: view, IsCreated: created}, nil
}

func (s *IntakeReviewService) ListIntakeMessages(ctx context.Context, in *v1.ListIntakeMessagesRequest) (*v1.ListIntakeMessagesResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	found, total, err := s.Reviews.Messages(ctx, CurrentActor(ctx), in.WorkspaceId, in.RequestId, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListIntakeMessagesResponse{Items: make([]*v1.IntakeMessageView, len(found)), Page: page, Limit: limit, Total: int32(total)}
	for i, m := range found {
		out.Items[i] = intakeMessageView(m)
	}
	return out, nil
}

func (s *IntakeReviewService) CreateIntakeMessage(ctx context.Context, in *v1.CreateIntakeMessageRequest) (*v1.IntakeMessageView, error) {
	saved, err := s.Reviews.Reply(ctx, CurrentActor(ctx), in.WorkspaceId, in.RequestId, in.Body)
	if err != nil {
		return nil, err
	}
	return intakeMessageView(saved), nil
}

func (s *IntakeReviewService) ListIntakeHistory(ctx context.Context, in *v1.ListIntakeHistoryRequest) (*v1.IntakeHistory, error) {
	found, err := s.Reviews.History(ctx, CurrentActor(ctx), in.WorkspaceId, in.RequestId)
	if err != nil {
		return nil, err
	}
	out := &v1.IntakeHistory{Items: make([]*v1.IntakeHistoryEntry, len(found))}
	for i, e := range found {
		out.Items[i] = &v1.IntakeHistoryEntry{Id: e.ID, Kind: string(e.Kind), StatusBefore: string(e.Before), StatusAfter: string(e.After), Actor: knownPerson(e.Actor),
			Message: e.Message, SnoozedUntil: optionalTime(e.SnoozedUntil), CreatedAt: timestamppb.New(e.CreatedAt)}
	}
	return out, nil
}

func intakeMessageView(m biz.IntakeMessage) *v1.IntakeMessageView {
	return &v1.IntakeMessageView{Id: m.ID, Author: knownPerson(m.Author), Body: m.Body, IsQuestion: m.Question, CreatedAt: timestamppb.New(m.CreatedAt)}
}
