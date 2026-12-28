package service

import (
	"context"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// WorkItemMoveService serves the moves of the work items of a workspace.
type WorkItemMoveService struct {
	v1.UnimplementedWorkItemMoveServiceServer
	Items biz.WorkItemUsecase
}

func (s *WorkItemMoveService) PreviewWorkItemMove(ctx context.Context, in *v1.PreviewWorkItemMoveRequest) (*v1.WorkItemMoveImpact, error) {
	move := biz.WorkItemMove{ListID: in.ListId}
	for _, id := range in.ItemIds {
		move.Items = append(move.Items, biz.MovedItem{ID: id})
	}
	impact, err := s.Items.PreviewMove(ctx, CurrentActor(ctx), in.WorkspaceId, move)
	if err != nil {
		return nil, err
	}
	out := &v1.WorkItemMoveImpact{Revision: impact.Revision, HiddenDiscarded: int32(impact.HiddenDiscarded)}
	for _, s := range impact.Statuses {
		out.Statuses = append(out.Statuses, &v1.WorkItemMoveImpact_Status{StatusId: s.ID, Name: s.Name, Items: int32(s.Items), ReplacementIds: s.ReplacementIDs})
	}
	for _, s := range impact.Types {
		out.Types = append(out.Types, &v1.WorkItemMoveImpact_Type{TypeId: s.ID, Name: s.Name, Items: int32(s.Items), ReplacementIds: s.ReplacementIDs})
	}
	for _, s := range impact.Fields {
		// The impact names only fields without which nothing moves.
		out.Fields = append(out.Fields, &v1.WorkItemMoveImpact_MissingField{Key: s.Key, Name: s.Name, IsRequired: true, Items: int32(s.Items)})
	}
	for _, s := range impact.Discarded {
		out.Discarded = append(out.Discarded, &v1.WorkItemMoveImpact_Discarded{Key: s.Key, Name: s.Name, Items: int32(s.Items)})
	}
	return out, nil
}

func (s *WorkItemMoveService) MoveWorkItems(ctx context.Context, in *v1.MoveWorkItemsRequest) (*v1.MoveWorkItemsResponse, error) {
	move := biz.WorkItemMove{Revision: in.Revision, ListID: in.ListId, FieldValues: fieldValues(in.FieldValues), AcceptsLoss: in.GetAcceptDiscarded()}
	for _, r := range in.GetStatusReplacements().GetValues() {
		move.StatusReplacements = append(move.StatusReplacements, biz.StatusReplacement{StatusID: r.StatusId, ReplacementID: r.ReplacementId})
	}
	for _, r := range in.TypeReplacements {
		move.TypeReplacements = append(move.TypeReplacements, biz.TypeReplacement{TypeID: r.TypeId, ReplacementID: r.ReplacementId})
	}
	for _, i := range in.Items {
		move.Items = append(move.Items, biz.MovedItem{ID: i.Id, From: i.UpdatedAt.AsTime()})
	}
	moved, count, err := s.Items.Move(ctx, CurrentActor(ctx), in.WorkspaceId, move)
	if err != nil {
		return nil, err
	}
	views := listedWorkItems(moved)
	for n, i := range moved {
		if !i.Viewable() {
			views[n] = blindWorkItemView(i)
		}
	}
	return &v1.MoveWorkItemsResponse{Items: views, MovedCount: int32(count)}, nil
}
