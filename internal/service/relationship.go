package service

import (
	"context"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// RelationshipService serves the links between the work items of a workspace.
type RelationshipService struct {
	v1.UnimplementedRelationshipServiceServer
	Items biz.WorkItemUsecase
}

func (s *RelationshipService) ListRelationships(ctx context.Context, in *v1.ListRelationshipsRequest) (*v1.Relationships, error) {
	read, err := s.Items.Relationships(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkItemId)
	if err != nil {
		return nil, err
	}
	out := &v1.Relationships{CanEdit: read.Editable}
	for _, g := range read.Groups {
		view := &v1.Relationships_Group{Key: g.Key, KindId: g.KindID, Direction: string(g.Direction), Name: g.Name, HiddenCount: int32(g.Hidden)}
		for _, l := range g.Links {
			view.Relationships = append(view.Relationships, relationshipView(l))
		}
		out.Groups = append(out.Groups, view)
	}
	return out, nil
}

func (s *RelationshipService) QueryWorkItemLinks(ctx context.Context, in *v1.QueryWorkItemLinksRequest) (*v1.QueryWorkItemLinksResponse, error) {
	links, err := s.Items.Links(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemIds)
	if err != nil {
		return nil, err
	}
	out := &v1.QueryWorkItemLinksResponse{}
	for _, l := range links {
		out.Items = append(out.Items, &v1.WorkItemLinkView{Id: l.ID, KindId: l.KindID, FromId: l.FromID, ToId: l.ToID, CanDelete: l.Removable})
	}
	return out, nil
}

func (s *RelationshipService) CreateRelationship(ctx context.Context, in *v1.CreateRelationshipRequest) (*v1.RelationshipView, error) {
	linked, err := s.Items.Link(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkItemId,
		biz.NewRelationship{KindID: in.KindId, Direction: biz.RelationshipDirection(in.Direction), ItemID: in.ItemId})
	if err != nil {
		return nil, err
	}
	return relationshipView(linked), nil
}

func (s *RelationshipService) DeleteRelationship(ctx context.Context, in *v1.DeleteRelationshipRequest) (*v1.DeleteRelationshipResponse, error) {
	if err := s.Items.Unlink(ctx, CurrentActor(ctx), in.WorkspaceId, in.WorkItemId, in.RelationshipId); err != nil {
		return nil, err
	}
	return &v1.DeleteRelationshipResponse{}, nil
}

func relationshipView(l biz.LinkedWorkItem) *v1.RelationshipView {
	i := l.Item
	return &v1.RelationshipView{Id: l.ID, Key: l.Key, CanDelete: l.Removable, Item: &v1.RelationshipView_Item{Id: i.ID, Key: i.Key, Title: i.Title, ProjectId: i.ProjectID,
		Status: &v1.WorkItemView_Status{Name: i.Status.Name, Color: i.Status.Color, Effect: string(i.Status.Effect)}}}
}
