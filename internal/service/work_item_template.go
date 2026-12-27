package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// WorkItemTemplateService serves what new work items can start with.
type WorkItemTemplateService struct {
	v1.UnimplementedWorkItemTemplateServiceServer
	Templates biz.WorkItemTemplateUsecase
}

func (s *WorkItemTemplateService) ListWorkItemTemplates(ctx context.Context, in *v1.ListWorkItemTemplatesRequest) (*v1.ListWorkItemTemplatesResponse, error) {
	templates, err := s.Templates.Templates(ctx, CurrentActor(ctx), in.WorkspaceId, in.GetListId())
	if err != nil {
		return nil, err
	}
	out := &v1.ListWorkItemTemplatesResponse{}
	for _, t := range templates {
		view, err := workItemTemplateReply(t, nil)
		if err != nil {
			return nil, err
		}
		out.Items = append(out.Items, view)
	}
	return out, nil
}

func (s *WorkItemTemplateService) CreateWorkItemTemplate(ctx context.Context, in *v1.CreateWorkItemTemplateRequest) (*v1.WorkItemTemplateView, error) {
	t := biz.WorkItemTemplate{ProjectID: in.GetProjectId(), Name: in.Name, Description: in.GetDescription()}
	if values := savedValues(in.Values); values != nil {
		t.Values = *values
	}
	return workItemTemplateReply(s.Templates.Create(ctx, CurrentActor(ctx), in.WorkspaceId, t))
}

func (s *WorkItemTemplateService) UpdateWorkItemTemplate(ctx context.Context, in *v1.UpdateWorkItemTemplateRequest) (*v1.WorkItemTemplateView, error) {
	return workItemTemplateReply(s.Templates.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.TemplateId,
		biz.WorkItemTemplatePatch{From: in.UpdatedAt.AsTime(), Name: in.Name, Description: in.Description, Values: savedValues(in.Values)}))
}

func (s *WorkItemTemplateService) DeleteWorkItemTemplate(ctx context.Context, in *v1.DeleteWorkItemTemplateRequest) (*v1.DeleteWorkItemTemplateResponse, error) {
	if err := s.Templates.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.TemplateId); err != nil {
		return nil, err
	}
	return &v1.DeleteWorkItemTemplateResponse{}, nil
}

func workItemTemplateReply(t biz.WorkItemTemplate, err error) (*v1.WorkItemTemplateView, error) {
	if err != nil {
		return nil, err
	}
	values, err := savedValuesView(t.Values)
	if err != nil {
		return nil, err
	}
	return &v1.WorkItemTemplateView{Id: t.ID, ProjectId: t.ProjectID, Name: t.Name, Description: t.Description, Values: values, UpdatedAt: timestamppb.New(t.UpdatedAt)}, nil
}
