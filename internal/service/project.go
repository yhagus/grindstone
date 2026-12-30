package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// ProjectService serves the projects of a workspace.
type ProjectService struct {
	v1.UnimplementedProjectServiceServer
	Projects biz.ProjectUsecase
}

func (s *ProjectService) ListProjects(ctx context.Context, in *v1.ListProjectsRequest) (*v1.ListProjectsResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	items, total, err := s.Projects.Projects(ctx, CurrentActor(ctx), in.WorkspaceId, in.GetArchived(), int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListProjectsResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, p := range items {
		out.Items = append(out.Items, projectView(p))
	}
	return out, nil
}

func (s *ProjectService) CreateProject(ctx context.Context, in *v1.CreateProjectRequest) (*v1.ProjectView, error) {
	p, err := s.Projects.Create(ctx, CurrentActor(ctx), in.WorkspaceId, biz.NewProject{
		Name: in.Name, Identifier: in.Identifier, Description: in.GetDescription(), Icon: in.GetIcon(), Private: in.GetVisibility() == biz.VisiblePrivately,
		LeadID: in.LeadId, DefaultAssigneeID: in.GetDefaultAssigneeId(), TimeZone: in.GetTimeZone(), ListName: in.GetListName(), WorkflowID: in.GetWorkflowId(),
	})
	if err != nil {
		return nil, err
	}
	return projectView(p), nil
}

func (s *ProjectService) GetProject(ctx context.Context, in *v1.GetProjectRequest) (*v1.ProjectView, error) {
	p, err := s.Projects.Project(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId)
	if err != nil {
		return nil, err
	}
	view := projectView(p)
	view.WorkItemCount = new(int32(p.WorkItems))
	return view, nil
}

func (s *ProjectService) FindProject(ctx context.Context, in *v1.FindProjectRequest) (*v1.ProjectView, error) {
	p, err := s.Projects.ProjectAt(ctx, CurrentActor(ctx), in.WorkspaceId, in.Identifier)
	if err != nil {
		return nil, err
	}
	view := projectView(p)
	if !p.Limited {
		view.WorkItemCount = new(int32(p.WorkItems))
	}
	return view, nil
}

func (s *ProjectService) UpdateProject(ctx context.Context, in *v1.UpdateProjectRequest) (*v1.ProjectView, error) {
	patch := biz.ProjectPatch{From: in.UpdatedAt.AsTime(), Name: in.Name, Identifier: in.Identifier, Description: in.Description, Icon: in.Icon, TimeTracking: in.TimeTracking,
		LeadID: in.LeadId, DefaultAssigneeID: in.DefaultAssigneeId, TimeZone: in.TimeZone, WorkflowID: in.WorkflowId,
		WorkflowSwitch: workflowSwitch(in.ImpactRevision, in.StatusReplacements)}
	if in.Visibility != nil {
		private := *in.Visibility == biz.VisiblePrivately
		patch.Private = &private
	}
	if in.Features != nil {
		features := []biz.FeatureSetting{}
		for _, f := range in.Features.Values {
			features = append(features, biz.FeatureSetting{Key: f.GetKey(), Enabled: f.GetEnabled()})
		}
		patch.Features = &features
	}
	p, err := s.Projects.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, patch)
	if err != nil {
		return nil, err
	}
	return projectView(p), nil
}

func (s *ProjectService) GetProjectWorkflowImpact(ctx context.Context, in *v1.GetProjectWorkflowImpactRequest) (*v1.WorkflowImpact, error) {
	return impactReply(s.Projects.WorkflowImpact(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.GetWorkflowId()))
}

func (s *ProjectService) ArchiveProject(ctx context.Context, in *v1.ArchiveProjectRequest) (*v1.ProjectView, error) {
	p, err := s.Projects.Archive(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.UpdatedAt.AsTime())
	if err != nil {
		return nil, err
	}
	return projectView(p), nil
}

func (s *ProjectService) UnarchiveProject(ctx context.Context, in *v1.UnarchiveProjectRequest) (*v1.ProjectView, error) {
	p, err := s.Projects.Unarchive(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.UpdatedAt.AsTime())
	if err != nil {
		return nil, err
	}
	return projectView(p), nil
}

func projectView(p biz.ReachedProject) *v1.ProjectView {
	out := &v1.ProjectView{Id: p.ID, Name: p.Name, Identifier: p.Identifier, Description: p.Description, Icon: p.Icon,
		Visibility: p.Visibility(), LeadId: p.LeadID, DefaultAssigneeId: p.DefaultAssigneeID, TimeZone: p.TimeZone, WorkflowId: p.WorkflowID,
		Features: featureViews(p), IsLimited: p.Limited, Permissions: p.Permissions, TimeTracking: p.TimeTracking, CreatedAt: timestamppb.New(p.CreatedAt), UpdatedAt: timestamppb.New(p.UpdatedAt)}
	if p.ArchivedAt != nil {
		out.ArchivedAt = timestamppb.New(*p.ArchivedAt)
	}
	return out
}

// featureViews leaves out what somebody does not find who may only use the intake of the project.
func featureViews(p biz.ReachedProject) []*v1.ProjectView_Feature {
	var out []*v1.ProjectView_Feature
	for _, f := range p.Features() {
		if p.Limited && f.Key != biz.IntakeFeature {
			continue
		}
		out = append(out, &v1.ProjectView_Feature{Key: f.Key, Enabled: f.Enabled, Available: f.Available})
	}
	return out
}
