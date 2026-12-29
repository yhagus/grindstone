package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// TrashService serves the deletion of projects, folders, lists, work items and pages and the
// Trash of a workspace.
type TrashService struct {
	v1.UnimplementedTrashServiceServer
	Trash biz.TrashUsecase
}

func (s *TrashService) DeleteProject(ctx context.Context, in *v1.DeleteProjectRequest) (*v1.DeleteProjectResponse, error) {
	if err := s.Trash.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, biz.TrashedProject, in.ProjectId); err != nil {
		return nil, err
	}
	return &v1.DeleteProjectResponse{}, nil
}

func (s *TrashService) DeleteFolder(ctx context.Context, in *v1.DeleteFolderRequest) (*v1.DeleteFolderResponse, error) {
	if err := s.Trash.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, biz.TrashedFolder, in.FolderId); err != nil {
		return nil, err
	}
	return &v1.DeleteFolderResponse{}, nil
}

func (s *TrashService) DeleteList(ctx context.Context, in *v1.DeleteListRequest) (*v1.DeleteListResponse, error) {
	if err := s.Trash.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, biz.TrashedList, in.ListId); err != nil {
		return nil, err
	}
	return &v1.DeleteListResponse{}, nil
}

func (s *TrashService) DeleteWorkItem(ctx context.Context, in *v1.DeleteWorkItemRequest) (*v1.DeleteWorkItemResponse, error) {
	if err := s.Trash.DeleteWorkItem(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId); err != nil {
		return nil, err
	}
	return &v1.DeleteWorkItemResponse{}, nil
}

func (s *TrashService) DeletePage(ctx context.Context, in *v1.DeletePageRequest) (*v1.DeletePageResponse, error) {
	if err := s.Trash.DeletePage(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId); err != nil {
		return nil, err
	}
	return &v1.DeletePageResponse{}, nil
}

func (s *TrashService) ListTrash(ctx context.Context, in *v1.ListTrashRequest) (*v1.ListTrashResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	items, total, err := s.Trash.Items(ctx, CurrentActor(ctx), in.WorkspaceId, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListTrashResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, i := range items {
		out.Items = append(out.Items, trashItem(i))
	}
	return out, nil
}

func (s *TrashService) RestoreDeletion(ctx context.Context, in *v1.RestoreDeletionRequest) (*v1.RestoreDeletionResponse, error) {
	if err := s.Trash.Restore(ctx, CurrentActor(ctx), in.WorkspaceId, in.DeletionId, in.ParentId); err != nil {
		return nil, err
	}
	return &v1.RestoreDeletionResponse{}, nil
}

func (s *TrashService) PurgeDeletion(ctx context.Context, in *v1.PurgeDeletionRequest) (*v1.PurgeDeletionResponse, error) {
	if err := s.Trash.Purge(ctx, CurrentActor(ctx), in.WorkspaceId, in.DeletionId); err != nil {
		return nil, err
	}
	return &v1.PurgeDeletionResponse{}, nil
}

func (s *TrashService) GetTrashSettings(ctx context.Context, in *v1.GetTrashSettingsRequest) (*v1.TrashSettings, error) {
	days, err := s.Trash.Retention(ctx, Current(ctx).Profile.ID, in.WorkspaceId)
	if err != nil {
		return nil, err
	}
	return &v1.TrashSettings{RetentionDays: int32(days)}, nil
}

func (s *TrashService) UpdateTrashSettings(ctx context.Context, in *v1.UpdateTrashSettingsRequest) (*v1.TrashSettings, error) {
	if err := s.Trash.SetRetention(ctx, CurrentActor(ctx), in.WorkspaceId, int(in.GetRetentionDays())); err != nil {
		return nil, err
	}
	return &v1.TrashSettings{RetentionDays: in.GetRetentionDays()}, nil
}

func trashItem(i biz.TrashItem) *v1.TrashItem {
	out := &v1.TrashItem{Id: i.ID, Kind: string(i.Kind), ResourceId: i.ResourceID, Name: i.Name, ProjectId: i.ProjectID,
		DeletedAt: timestamppb.New(i.DeletedAt), PurgeAt: timestamppb.New(i.PurgeAt), CanRestore: i.CanRestore, CanPurge: i.CanPurge, Key: optional(i.Key)}
	if i.ProjectReached {
		out.ProjectName = &i.ProjectName
	}
	if i.DeletedBy != "" {
		out.DeletedBy = &v1.TrashItem_User{Id: i.DeletedBy, Name: i.DeletedByName}
	}
	return out
}
