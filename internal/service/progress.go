package service

import (
	"context"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// ProgressService serves how far the work of a workspace is.
type ProgressService struct {
	v1.UnimplementedProgressServiceServer
	Progress biz.ProgressUsecase
}

func (s *ProgressService) GetProjectProgress(ctx context.Context, in *v1.GetProjectProgressRequest) (*v1.ItemProgress, error) {
	progress, err := s.Progress.Project(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId)
	if err != nil {
		return nil, err
	}
	return itemProgressView(progress), nil
}

func itemProgressView(p biz.ItemProgress) *v1.ItemProgress {
	view := &v1.ItemProgress{Total: int32(p.Total()), NotStarted: int32(p.NotStarted), InProgress: int32(p.InProgress),
		Completed: int32(p.Completed), Cancelled: int32(p.Cancelled)}
	if e := p.Estimates; e != nil {
		view.Estimates = &v1.ItemProgress_Estimates{Unit: optional(string(e.Unit)), Total: optional(e.Total), Completed: optional(e.Completed),
			UnestimatedCount: int32(e.Unestimated)}
	}
	return view
}
