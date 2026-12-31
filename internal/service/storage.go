package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/storage/v1"
	"grindstone/internal/biz"
)

// StorageService tells Administrators how the object storage is doing.
type StorageService struct {
	v1.UnimplementedStorageServiceServer
	Diagnostics biz.StorageDiagnosticsUsecase
	Controls    biz.StorageControls
}

func (s *StorageService) GetDiagnostics(ctx context.Context, _ *v1.GetDiagnosticsRequest) (*v1.GetDiagnosticsResponse, error) {
	found, err := s.Diagnostics.Diagnose(ctx)
	if err != nil {
		return nil, err
	}
	reply := &v1.GetDiagnosticsResponse{Status: string(found.Status), CheckedAt: timestamppb.New(found.CheckedAt),
		Usage: &v1.GetDiagnosticsResponse_Usage{Complete: fileTotal(found.Usage.Complete), Pending: fileTotal(found.Usage.Pending),
			Failed: fileTotal(found.Usage.Failed), Abandoned: fileTotal(found.Usage.Abandoned),
			ExpiredExports: float64(found.Usage.ExpiredExports), Reclaimable: fileTotal(found.Usage.Reclaimable)}}
	if found.Limits != nil {
		reply.Limits = &v1.GetDiagnosticsResponse_StorageLimits{AllowedTypes: found.Limits.AllowedTypes,
			MaxFileBytes: float64(found.Limits.MaxFileBytes), WorkspaceQuotaBytes: float64(found.Limits.WorkspaceQuotaBytes)}
	}
	for _, p := range found.Usage.Projects {
		reply.Projects = append(reply.Projects, &v1.GetDiagnosticsResponse_ProjectUsage{WorkspaceId: p.WorkspaceID, WorkspaceName: p.WorkspaceName,
			Identifier: p.Identifier, UsedBytes: float64(p.UsedBytes)})
	}
	for _, w := range found.Usage.Workspaces {
		reply.Workspaces = append(reply.Workspaces, &v1.GetDiagnosticsResponse_WorkspaceUsage{Id: w.ID, Name: w.Name, UsedBytes: float64(w.UsedBytes)})
	}
	return reply, nil
}

func fileTotal(t biz.FileTotal) *v1.GetDiagnosticsResponse_Files {
	return &v1.GetDiagnosticsResponse_Files{Files: float64(t.Files), Bytes: float64(t.Bytes)}
}

func (s *StorageService) UpdateStoragePolicy(ctx context.Context, in *v1.UpdateStoragePolicyRequest) (*v1.UpdateStoragePolicyResponse, error) {
	limits := biz.FileLimits{MaxFileBytes: int64(in.MaxFileMb) << 20, WorkspaceQuotaBytes: int64(in.WorkspaceQuotaMb) << 20, AllowedTypes: in.AllowedTypes}
	if err := s.Controls.Update(ctx, limits); err != nil {
		return nil, err
	}
	return &v1.UpdateStoragePolicyResponse{Saved: true}, nil
}

func (s *StorageService) QueueStorageCleanup(ctx context.Context, _ *v1.QueueStorageCleanupRequest) (*v1.QueueStorageCleanupResponse, error) {
	if err := s.Controls.QueueCleanup(ctx); err != nil {
		return nil, err
	}
	return &v1.QueueStorageCleanupResponse{Queued: true}, nil
}
