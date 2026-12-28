package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// CycleService serves the cycles of projects.
type CycleService struct {
	v1.UnimplementedCycleServiceServer
	Cycles biz.CycleUsecase
}

func (s *CycleService) ListCycles(ctx context.Context, in *v1.ListCyclesRequest) (*v1.Cycles, error) {
	found, err := s.Cycles.Cycles(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId)
	if err != nil {
		return nil, err
	}
	out := &v1.Cycles{}
	for _, c := range found {
		out.Items = append(out.Items, cycleView(c))
	}
	return out, nil
}

func (s *CycleService) CreateCycle(ctx context.Context, in *v1.CreateCycleRequest) (*v1.CycleView, error) {
	return cycleReply(s.Cycles.Create(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId,
		biz.NewCycle{Name: in.Name, Description: in.GetDescription(), OwnerID: in.OwnerId, StartDate: in.StartDate, EndDate: in.EndDate}))
}

func (s *CycleService) GetCycle(ctx context.Context, in *v1.GetCycleRequest) (*v1.CycleView, error) {
	return cycleReply(s.Cycles.Cycle(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.CycleId))
}

func (s *CycleService) UpdateCycle(ctx context.Context, in *v1.UpdateCycleRequest) (*v1.CycleView, error) {
	return cycleReply(s.Cycles.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.CycleId, biz.CyclePatch{From: in.UpdatedAt.AsTime(),
		Name: in.Name, Description: in.Description, OwnerID: in.OwnerId, StartDate: in.StartDate, EndDate: in.EndDate}))
}

func (s *CycleService) DeleteCycle(ctx context.Context, in *v1.DeleteCycleRequest) (*v1.DeleteCycleResponse, error) {
	if err := s.Cycles.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.CycleId); err != nil {
		return nil, err
	}
	return &v1.DeleteCycleResponse{}, nil
}

func (s *CycleService) StartCycle(ctx context.Context, in *v1.StartCycleRequest) (*v1.CycleView, error) {
	return cycleReply(s.Cycles.Start(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.CycleId))
}

func (s *CycleService) CloseCycle(ctx context.Context, in *v1.CloseCycleRequest) (*v1.CycleClosure, error) {
	return cycleClosureReply(s.Cycles.Close(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.CycleId, in.GetDestinationId()))
}

func (s *CycleService) TransferCycle(ctx context.Context, in *v1.TransferCycleRequest) (*v1.CycleClosure, error) {
	return cycleClosureReply(s.Cycles.Transfer(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.CycleId, in.DestinationId))
}

func (s *CycleService) ListCycleItems(ctx context.Context, in *v1.ListCycleItemsRequest) (*v1.ListCycleItemsResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	items, total, err := s.Cycles.Items(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.CycleId, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	return &v1.ListCycleItemsResponse{Items: listedWorkItems(items), Page: page, Limit: limit, Total: int32(total)}, nil
}

func (s *CycleService) AddCycleItems(ctx context.Context, in *v1.AddCycleItemsRequest) (*v1.CycleView, error) {
	return cycleReply(s.Cycles.AddItems(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.CycleId, in.ItemIds))
}

func (s *CycleService) RemoveCycleItem(ctx context.Context, in *v1.RemoveCycleItemRequest) (*v1.RemoveCycleItemResponse, error) {
	if err := s.Cycles.RemoveItem(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.CycleId, in.ItemId); err != nil {
		return nil, err
	}
	return &v1.RemoveCycleItemResponse{}, nil
}

func (s *CycleService) GetCycleSettings(ctx context.Context, in *v1.GetCycleSettingsRequest) (*v1.CycleSettings, error) {
	return cycleSettingsReply(s.Cycles.Settings(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId))
}

func (s *CycleService) UpdateCycleSettings(ctx context.Context, in *v1.UpdateCycleSettingsRequest) (*v1.CycleSettings, error) {
	return cycleSettingsReply(s.Cycles.AllowParallel(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.UpdatedAt.AsTime(), in.GetAllowsParallelCycles()))
}

func cycleSettingsReply(settings biz.CycleSettings, err error) (*v1.CycleSettings, error) {
	if err != nil {
		return nil, err
	}
	return &v1.CycleSettings{AllowsParallelCycles: settings.AllowsParallel, UpdatedAt: timestamppb.New(settings.ProjectUpdatedAt)}, nil
}

func cycleReply(c biz.ReachedCycle, err error) (*v1.CycleView, error) {
	if err != nil {
		return nil, err
	}
	return cycleView(c), nil
}

func cycleView(c biz.ReachedCycle) *v1.CycleView {
	view := &v1.CycleView{Id: c.ID, Name: c.Name, StartDate: c.StartDate, EndDate: c.EndDate, State: string(c.State), IsLimited: c.Limited,
		Progress: itemProgressView(c.Progress), CreatedAt: timestamppb.New(c.CreatedAt), UpdatedAt: timestamppb.New(c.UpdatedAt)}
	if !c.Limited {
		view.Description = &c.Description
	}
	if c.Owner.ID != "" {
		view.Owner = personView(c.Owner)
	}
	if c.StartedAt != nil {
		view.StartedAt = timestamppb.New(*c.StartedAt)
	}
	if c.Snapshot != nil {
		view.ClosedAt = timestamppb.New(c.Snapshot.ClosedAt)
	}
	if to := c.TransferredTo; to.ID != "" {
		view.TransferredTo = &v1.CycleView_Destination{Id: to.ID, Name: to.Name}
	}
	return view
}

func personView(p biz.NamedReference) *v1.WorkItemView_Person {
	return &v1.WorkItemView_Person{Id: p.ID, Name: p.Name}
}
