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
}

func (s *StorageService) GetDiagnostics(ctx context.Context, _ *v1.GetDiagnosticsRequest) (*v1.GetDiagnosticsResponse, error) {
	found, err := s.Diagnostics.Diagnose(ctx)
	if err != nil {
		return nil, err
	}
	reply := &v1.GetDiagnosticsResponse{Status: string(found.Status), CheckedAt: timestamppb.New(found.CheckedAt),
		Usage: &v1.GetDiagnosticsResponse_Usage{Complete: fileTotal(found.Usage.Complete), Pending: fileTotal(found.Usage.Pending),
			Reclaimable: fileTotal(found.Usage.Reclaimable)}}
	if found.Limits != nil {
		reply.Limits = &v1.GetDiagnosticsResponse_StorageLimits{MaxFileBytes: float64(found.Limits.MaxFileBytes), WorkspaceQuotaBytes: float64(found.Limits.WorkspaceQuotaBytes)}
	}
	for _, w := range found.Usage.Largest {
		reply.Workspaces = append(reply.Workspaces, &v1.GetDiagnosticsResponse_WorkspaceUsage{Id: w.ID, Name: w.Name, UsedBytes: float64(w.UsedBytes)})
	}
	return reply, nil
}

func fileTotal(t biz.FileTotal) *v1.GetDiagnosticsResponse_Files {
	return &v1.GetDiagnosticsResponse_Files{Files: float64(t.Files), Bytes: float64(t.Bytes)}
}
