package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// TriageStatusService serves the triage statuses of a workspace.
type TriageStatusService struct {
	v1.UnimplementedTriageStatusServiceServer
	Statuses biz.TriageStatusUsecase
}

func (s *TriageStatusService) ListTriageStatuses(ctx context.Context, in *v1.ListTriageStatusesRequest) (*v1.TriageStatuses, error) {
	return triageStatusesReply(s.Statuses.Statuses(ctx, CurrentActor(ctx), in.WorkspaceId))
}

func (s *TriageStatusService) UpdateTriageStatus(ctx context.Context, in *v1.UpdateTriageStatusRequest) (*v1.TriageStatusView, error) {
	saved, err := s.Statuses.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.StatusId, biz.TriageStatusPatch{From: in.UpdatedAt.AsTime(), Name: in.Name, Color: in.Color})
	if err != nil {
		return nil, err
	}
	return triageStatusView(saved), nil
}

func (s *TriageStatusService) ArrangeTriageStatuses(ctx context.Context, in *v1.ArrangeTriageStatusesRequest) (*v1.TriageStatuses, error) {
	return triageStatusesReply(s.Statuses.Arrange(ctx, CurrentActor(ctx), in.WorkspaceId, in.Ids.Values, in.ExpectedIds.Values))
}

func triageStatusView(s biz.TriageStatus) *v1.TriageStatusView {
	return &v1.TriageStatusView{Id: s.ID, Kind: string(s.Kind), Name: s.Name, Color: s.Color, UpdatedAt: timestamppb.New(s.UpdatedAt)}
}

func triageStatusesReply(statuses []biz.TriageStatus, err error) (*v1.TriageStatuses, error) {
	if err != nil {
		return nil, err
	}
	out := &v1.TriageStatuses{Items: make([]*v1.TriageStatusView, len(statuses))}
	for i, s := range statuses {
		out.Items[i] = triageStatusView(s)
	}
	return out, nil
}
