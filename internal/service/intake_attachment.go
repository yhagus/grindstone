package service

import (
	"context"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// IntakeAttachmentService serves the files of the intake requests of a workspace.
type IntakeAttachmentService struct {
	v1.UnimplementedIntakeAttachmentServiceServer
	Attachments biz.AttachmentUsecase
}

func intakeFiles(id string) biz.AttachmentOwner {
	return biz.AttachmentOwner{Kind: biz.IntakeAttachment, ID: id}
}

func (s *IntakeAttachmentService) ListIntakeAttachments(ctx context.Context, in *v1.ListIntakeAttachmentsRequest) (*v1.Attachments, error) {
	read, err := s.Attachments.Attachments(ctx, CurrentActor(ctx), in.WorkspaceId, intakeFiles(in.RequestId))
	if err != nil {
		return nil, err
	}
	return attachmentsView(read), nil
}

func (s *IntakeAttachmentService) CreateIntakeAttachment(ctx context.Context, in *v1.CreateIntakeAttachmentRequest) (*v1.AttachmentUpload, error) {
	upload, err := s.Attachments.Reserve(ctx, CurrentActor(ctx), in.WorkspaceId, intakeFiles(in.RequestId),
		biz.NewAttachment{Name: in.Name, Content: biz.FileContent{Type: in.ContentType, Size: in.SizeBytes}})
	if err != nil {
		return nil, err
	}
	return attachmentUpload(upload), nil
}

func (s *IntakeAttachmentService) ConfirmIntakeAttachment(ctx context.Context, in *v1.ConfirmIntakeAttachmentRequest) (*v1.AttachmentView, error) {
	a, err := s.Attachments.Confirm(ctx, CurrentActor(ctx), in.WorkspaceId, intakeFiles(in.RequestId), in.AttachmentId)
	if err != nil {
		return nil, err
	}
	return attachmentView(a), nil
}

func (s *IntakeAttachmentService) RenewIntakeUploadLink(ctx context.Context, in *v1.RenewIntakeUploadLinkRequest) (*v1.AttachmentUpload, error) {
	upload, err := s.Attachments.Relink(ctx, CurrentActor(ctx), in.WorkspaceId, intakeFiles(in.RequestId), in.AttachmentId)
	if err != nil {
		return nil, err
	}
	return attachmentUpload(upload), nil
}

func (s *IntakeAttachmentService) CancelIntakeUpload(ctx context.Context, in *v1.CancelIntakeUploadRequest) (*v1.CancelIntakeUploadResponse, error) {
	if err := s.Attachments.Cancel(ctx, CurrentActor(ctx), in.WorkspaceId, intakeFiles(in.RequestId), in.AttachmentId); err != nil {
		return nil, err
	}
	return &v1.CancelIntakeUploadResponse{}, nil
}

func (s *IntakeAttachmentService) CreateIntakeDownloadLink(ctx context.Context, in *v1.CreateIntakeDownloadLinkRequest) (*v1.AttachmentDownload, error) {
	link, err := s.Attachments.Download(ctx, CurrentActor(ctx), in.WorkspaceId, intakeFiles(in.RequestId), in.AttachmentId)
	if err != nil {
		return nil, err
	}
	return attachmentDownload(link), nil
}
