package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// ProjectWorkItemService serves what the work items of a project can be.
type ProjectWorkItemService struct {
	v1.UnimplementedProjectWorkItemServiceServer
	Settings biz.WorkItemSettingsUsecase
}

func (s *ProjectWorkItemService) GetWorkItemSettings(ctx context.Context, in *v1.GetWorkItemSettingsRequest) (*v1.WorkItemSettings, error) {
	settings, err := s.Settings.Settings(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId)
	if err != nil {
		return nil, err
	}
	return workItemSettingsView(settings), nil
}

func (s *ProjectWorkItemService) SelectWorkItemTypes(ctx context.Context, in *v1.SelectWorkItemTypesRequest) (*v1.WorkItemSettings, error) {
	settings, err := s.Settings.SelectTypes(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.UpdatedAt.AsTime(),
		biz.TypeSelection{Restricted: in.GetRestricted(), TypeIDs: in.GetTypeIds().GetValues()})
	if err != nil {
		return nil, err
	}
	return workItemSettingsView(settings), nil
}

func (s *ProjectWorkItemService) SelectEstimationScale(ctx context.Context, in *v1.SelectEstimationScaleRequest) (*v1.WorkItemSettings, error) {
	settings, err := s.Settings.SelectScale(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.UpdatedAt.AsTime(), in.GetScaleId())
	if err != nil {
		return nil, err
	}
	return workItemSettingsView(settings), nil
}

func (s *ProjectWorkItemService) CreateLabel(ctx context.Context, in *v1.CreateLabelRequest) (*v1.LabelView, error) {
	l, err := s.Settings.CreateLabel(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, biz.Label{Name: in.Name, Color: in.Color})
	if err != nil {
		return nil, err
	}
	return labelView(l), nil
}

func (s *ProjectWorkItemService) UpdateLabel(ctx context.Context, in *v1.UpdateLabelRequest) (*v1.LabelView, error) {
	l, err := s.Settings.UpdateLabel(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.LabelId,
		biz.LabelPatch{From: in.UpdatedAt.AsTime(), Name: in.Name, Color: in.Color})
	if err != nil {
		return nil, err
	}
	return labelView(l), nil
}

func (s *ProjectWorkItemService) DeleteLabel(ctx context.Context, in *v1.DeleteLabelRequest) (*v1.DeleteLabelResponse, error) {
	if err := s.Settings.DeleteLabel(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.LabelId); err != nil {
		return nil, err
	}
	return &v1.DeleteLabelResponse{}, nil
}

func workItemSettingsView(settings biz.WorkItemSettings) *v1.WorkItemSettings {
	view := &v1.WorkItemSettings{Restricted: settings.Selection.Restricted, Priorities: priorityViews(settings.Priorities),
		EstimationScale: estimationScaleView(settings.Scale), UpdatedAt: timestamppb.New(settings.ProjectUpdatedAt)}
	for _, c := range settings.Types {
		view.Types = append(view.Types, &v1.WorkItemSettings_Type{Id: c.ID, Name: c.Name, Icon: c.Icon, Color: c.Color, Description: c.Description,
			CreatedAt: timestamppb.New(c.CreatedAt), UpdatedAt: timestamppb.New(c.UpdatedAt), IsAvailable: settings.Selection.Offers(c.ID)})
	}
	for _, l := range settings.Labels {
		view.Labels = append(view.Labels, labelView(l))
	}
	return view
}

func labelView(l biz.Label) *v1.LabelView {
	return &v1.LabelView{Id: l.ID, Name: l.Name, Color: l.Color, CreatedAt: timestamppb.New(l.CreatedAt), UpdatedAt: timestamppb.New(l.UpdatedAt)}
}
