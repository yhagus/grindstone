package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// WorkspaceService serves workspaces to their members and lists them for
// Administrators.
type WorkspaceService struct {
	v1.UnimplementedWorkspaceServiceServer
	Workspaces biz.WorkspaceUsecase
}

func (s *WorkspaceService) CreateWorkspace(ctx context.Context, in *v1.CreateWorkspaceRequest) (*v1.WorkspaceView, error) {
	caller := Current(ctx)
	creator := biz.WorkspaceCreator{UserID: caller.Profile.ID, Identity: caller.Active}
	w, err := s.Workspaces.Create(ctx, creator, in.Name, in.Slug, in.GetOwnerEmail())
	if err != nil {
		return nil, err
	}
	return workspaceView(w), nil
}

func (s *WorkspaceService) ListWorkspaces(ctx context.Context, in *v1.ListWorkspacesRequest) (*v1.ListWorkspacesResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	items, total, err := s.Workspaces.Repo.MemberWorkspaces(ctx, Current(ctx).Profile.ID, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListWorkspacesResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, w := range items {
		out.Items = append(out.Items, workspaceView(w))
	}
	return out, nil
}

func (s *WorkspaceService) GetWorkspace(ctx context.Context, in *v1.GetWorkspaceRequest) (*v1.WorkspaceView, error) {
	w, err := s.Workspaces.Repo.MemberWorkspace(ctx, in.WorkspaceId, Current(ctx).Profile.ID)
	if err != nil {
		return nil, err
	}
	return workspaceView(w), nil
}

func (s *WorkspaceService) UpdateWorkspace(ctx context.Context, in *v1.UpdateWorkspaceRequest) (*v1.WorkspaceView, error) {
	patch := biz.WorkspacePatch{From: in.UpdatedAt.AsTime(), Name: in.Name, Slug: in.Slug}
	w, err := s.Workspaces.Update(ctx, Current(ctx).Profile.ID, in.WorkspaceId, patch)
	if err != nil {
		return nil, err
	}
	return workspaceView(w), nil
}

func (s *WorkspaceService) TransferOwnership(ctx context.Context, in *v1.TransferOwnershipRequest) (*v1.WorkspaceView, error) {
	w, err := s.Workspaces.Transfer(ctx, Current(ctx).Profile.ID, in.WorkspaceId, in.SuccessorId)
	if err != nil {
		return nil, err
	}
	return workspaceView(w), nil
}

func (s *WorkspaceService) FindWorkspace(ctx context.Context, in *v1.FindWorkspaceRequest) (*v1.WorkspaceView, error) {
	w, err := s.Workspaces.Repo.MemberWorkspaceAt(ctx, in.Slug, Current(ctx).Profile.ID)
	if err != nil {
		return nil, err
	}
	return workspaceView(w), nil
}

func (s *WorkspaceService) ListInstallationWorkspaces(ctx context.Context, in *v1.ListInstallationWorkspacesRequest) (*v1.ListInstallationWorkspacesResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	items, total, err := s.Workspaces.Repo.InstalledWorkspaces(ctx, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListInstallationWorkspacesResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, w := range items {
		out.Items = append(out.Items, &v1.InstallationWorkspaceView{Id: w.ID, Name: w.Name, Slug: w.Slug, CreatedAt: timestamppb.New(w.CreatedAt),
			Owner: &v1.InstallationWorkspaceView_Owner{Id: w.OwnerID, Name: w.OwnerName, Email: w.OwnerEmail}})
	}
	return out, nil
}

func workspaceView(w biz.Workspace) *v1.WorkspaceView {
	return &v1.WorkspaceView{Id: w.ID, Name: w.Name, Slug: w.Slug, OwnerId: w.OwnerID,
		CreatedAt: timestamppb.New(w.CreatedAt), UpdatedAt: timestamppb.New(w.UpdatedAt)}
}
