package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// RelationshipKindService serves the kinds of relationships of a workspace.
type RelationshipKindService struct {
	v1.UnimplementedRelationshipKindServiceServer
	Kinds biz.RelationshipKindUsecase
}

func (s *RelationshipKindService) ListRelationshipKinds(ctx context.Context, in *v1.ListRelationshipKindsRequest) (*v1.RelationshipKinds, error) {
	kinds, err := s.Kinds.Kinds(ctx, CurrentActor(ctx), in.WorkspaceId)
	if err != nil {
		return nil, err
	}
	out := &v1.RelationshipKinds{}
	for _, k := range kinds {
		out.Items = append(out.Items, relationshipKindView(k))
	}
	return out, nil
}

func (s *RelationshipKindService) CreateRelationshipKind(ctx context.Context, in *v1.CreateRelationshipKindRequest) (*v1.RelationshipKindView, error) {
	k, err := s.Kinds.Create(ctx, CurrentActor(ctx), in.WorkspaceId,
		biz.RelationshipKind{Name: in.Name, InverseName: in.GetInverseName(), Directional: in.GetIsDirectional()})
	if err != nil {
		return nil, err
	}
	return relationshipKindView(k), nil
}

func (s *RelationshipKindService) UpdateRelationshipKind(ctx context.Context, in *v1.UpdateRelationshipKindRequest) (*v1.RelationshipKindView, error) {
	k, err := s.Kinds.Rename(ctx, CurrentActor(ctx), in.WorkspaceId, in.KindId,
		biz.RelationshipKindPatch{From: in.UpdatedAt.AsTime(), Name: in.Name, InverseName: in.InverseName})
	if err != nil {
		return nil, err
	}
	return relationshipKindView(k), nil
}

func (s *RelationshipKindService) DeleteRelationshipKind(ctx context.Context, in *v1.DeleteRelationshipKindRequest) (*v1.DeleteRelationshipKindResponse, error) {
	if err := s.Kinds.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.KindId); err != nil {
		return nil, err
	}
	return &v1.DeleteRelationshipKindResponse{}, nil
}

func relationshipKindView(k biz.RelationshipKind) *v1.RelationshipKindView {
	return &v1.RelationshipKindView{Id: k.ID, Name: k.Name, InverseName: k.InverseName, IsDirectional: k.Directional, OutwardKey: k.OutwardKey, InwardKey: k.InwardKey,
		CreatedAt: timestamppb.New(k.CreatedAt), UpdatedAt: timestamppb.New(k.UpdatedAt)}
}
