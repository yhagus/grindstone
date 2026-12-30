package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

type WebhookService struct {
	v1.UnimplementedWebhookServiceServer
	Hooks biz.WebhookUsecase
}

func (s *WebhookService) CreateWebhook(ctx context.Context, in *v1.CreateWebhookRequest) (*v1.CreateWebhookResponse, error) {
	id, secret, err := s.Hooks.Create(ctx, CurrentActor(ctx), biz.Webhook{WorkspaceID: in.WorkspaceId, ProjectID: in.GetProjectId(), StatusID: in.GetStatusId(), Groups: in.Groups}, in.Url)
	if err != nil {
		return nil, err
	}
	return &v1.CreateWebhookResponse{Id: id, Secret: secret}, nil
}

func (s *WebhookService) ListWebhooks(ctx context.Context, in *v1.ListWebhooksRequest) (*v1.ListWebhooksResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	actor := CurrentActor(ctx)
	hooks, count, err := s.Hooks.List(ctx, actor, in.WorkspaceId, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListWebhooksResponse{Page: page, Limit: limit, Total: int32(count)}
	for _, h := range hooks {
		out.Items = append(out.Items, &v1.WebhookView{Id: h.ID, Origin: h.Origin, Owned: h.UserID == actor.UserID, Enabled: h.Enabled, Groups: h.Groups, ProjectId: h.ProjectID, StatusId: h.StatusID})
	}
	return out, nil
}

func (s *WebhookService) RotateWebhook(ctx context.Context, in *v1.RotateWebhookRequest) (*v1.RotateWebhookResponse, error) {
	secret, err := s.Hooks.Rotate(ctx, CurrentActor(ctx), in.WorkspaceId, in.Id)
	if err != nil {
		return nil, err
	}
	return &v1.RotateWebhookResponse{Id: in.Id, Secret: secret}, nil
}

func (s *WebhookService) DisableWebhook(ctx context.Context, in *v1.DisableWebhookRequest) (*v1.DisableWebhookResponse, error) {
	return &v1.DisableWebhookResponse{}, s.Hooks.Disable(ctx, CurrentActor(ctx), in.WorkspaceId, in.Id)
}

func (s *WebhookService) ListWebhookEvents(ctx context.Context, in *v1.ListWebhookEventsRequest) (*v1.ListWebhookEventsResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	rows, count, err := s.Hooks.Repo.WebhookEvents(ctx, CurrentActor(ctx), in.WorkspaceId, in.Id, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListWebhookEventsResponse{Page: page, Limit: limit, Total: int32(count)}
	for _, r := range rows {
		out.Items = append(out.Items, &v1.WebhookEventView{Id: r.ID, Group: r.EventGroup, ResourceId: r.ResourceID, ProjectId: r.ProjectID, StatusId: r.StatusID, Action: r.Action, State: r.State, CreatedAt: timestamppb.New(r.CreatedAt)})
	}
	return out, nil
}
