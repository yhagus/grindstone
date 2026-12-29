package service

import (
	"context"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// PageAttachmentService serves the files of the pages of a workspace.
type PageAttachmentService struct {
	v1.UnimplementedPageAttachmentServiceServer
	Attachments biz.AttachmentUsecase
}

func pageFiles(id string) biz.AttachmentOwner {
	return biz.AttachmentOwner{Kind: biz.PageAttachment, ID: id}
}

func (s *PageAttachmentService) ListPageAttachments(ctx context.Context, in *v1.ListPageAttachmentsRequest) (*v1.Attachments, error) {
	read, err := s.Attachments.Attachments(ctx, CurrentActor(ctx), in.WorkspaceId, pageFiles(in.PageId))
	if err != nil {
		return nil, err
	}
	return attachmentsView(read), nil
}

func (s *PageAttachmentService) CreatePageAttachment(ctx context.Context, in *v1.CreatePageAttachmentRequest) (*v1.AttachmentUpload, error) {
	upload, err := s.Attachments.Reserve(ctx, CurrentActor(ctx), in.WorkspaceId, pageFiles(in.PageId),
		biz.NewAttachment{Name: in.Name, Content: biz.FileContent{Type: in.ContentType, Size: in.SizeBytes}})
	if err != nil {
		return nil, err
	}
	return attachmentUpload(upload), nil
}

func (s *PageAttachmentService) ConfirmPageAttachment(ctx context.Context, in *v1.ConfirmPageAttachmentRequest) (*v1.AttachmentView, error) {
	a, err := s.Attachments.Confirm(ctx, CurrentActor(ctx), in.WorkspaceId, pageFiles(in.PageId), in.AttachmentId)
	if err != nil {
		return nil, err
	}
	return attachmentView(a), nil
}

func (s *PageAttachmentService) RenewPageUploadLink(ctx context.Context, in *v1.RenewPageUploadLinkRequest) (*v1.AttachmentUpload, error) {
	upload, err := s.Attachments.Relink(ctx, CurrentActor(ctx), in.WorkspaceId, pageFiles(in.PageId), in.AttachmentId)
	if err != nil {
		return nil, err
	}
	return attachmentUpload(upload), nil
}

func (s *PageAttachmentService) CancelPageUpload(ctx context.Context, in *v1.CancelPageUploadRequest) (*v1.CancelPageUploadResponse, error) {
	if err := s.Attachments.Cancel(ctx, CurrentActor(ctx), in.WorkspaceId, pageFiles(in.PageId), in.AttachmentId); err != nil {
		return nil, err
	}
	return &v1.CancelPageUploadResponse{}, nil
}

func (s *PageAttachmentService) CreatePageDownloadLink(ctx context.Context, in *v1.CreatePageDownloadLinkRequest) (*v1.AttachmentDownload, error) {
	link, err := s.Attachments.Download(ctx, CurrentActor(ctx), in.WorkspaceId, pageFiles(in.PageId), in.AttachmentId)
	if err != nil {
		return nil, err
	}
	return attachmentDownload(link), nil
}
