package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// AttachmentService serves the files of the work items of a workspace.
type AttachmentService struct {
	v1.UnimplementedAttachmentServiceServer
	Attachments biz.AttachmentUsecase
}

func (s *AttachmentService) ListAttachments(ctx context.Context, in *v1.ListAttachmentsRequest) (*v1.Attachments, error) {
	read, err := s.Attachments.Attachments(ctx, CurrentActor(ctx), in.WorkspaceId, itemFiles(in.ItemId))
	if err != nil {
		return nil, err
	}
	return attachmentsView(read), nil
}

func itemFiles(id string) biz.AttachmentOwner {
	return biz.AttachmentOwner{Kind: biz.ItemAttachment, ID: id}
}

func attachmentsView(read biz.OwnedAttachments) *v1.Attachments {
	out := &v1.Attachments{CanAdd: read.Addable}
	for _, a := range read.Files {
		out.Items = append(out.Items, attachmentView(a))
	}
	if l := read.Limits; l != nil {
		out.Limits = &v1.Attachments_Limits{MaxFileBytes: float64(l.MaxFileBytes), AllowedTypes: l.AllowedTypes, AvailableBytes: float64(l.AvailableBytes)}
	}
	return out
}

func (s *AttachmentService) CreateAttachment(ctx context.Context, in *v1.CreateAttachmentRequest) (*v1.AttachmentUpload, error) {
	upload, err := s.Attachments.Reserve(ctx, CurrentActor(ctx), in.WorkspaceId, itemFiles(in.ItemId),
		biz.NewAttachment{Name: in.Name, Content: biz.FileContent{Type: in.ContentType, Size: in.SizeBytes}})
	if err != nil {
		return nil, err
	}
	return attachmentUpload(upload), nil
}

func (s *AttachmentService) ConfirmAttachment(ctx context.Context, in *v1.ConfirmAttachmentRequest) (*v1.AttachmentView, error) {
	a, err := s.Attachments.Confirm(ctx, CurrentActor(ctx), in.WorkspaceId, itemFiles(in.ItemId), in.AttachmentId)
	if err != nil {
		return nil, err
	}
	return attachmentView(a), nil
}

func (s *AttachmentService) RenewUploadLink(ctx context.Context, in *v1.RenewUploadLinkRequest) (*v1.AttachmentUpload, error) {
	upload, err := s.Attachments.Relink(ctx, CurrentActor(ctx), in.WorkspaceId, itemFiles(in.ItemId), in.AttachmentId)
	if err != nil {
		return nil, err
	}
	return attachmentUpload(upload), nil
}

func (s *AttachmentService) CancelUpload(ctx context.Context, in *v1.CancelUploadRequest) (*v1.CancelUploadResponse, error) {
	if err := s.Attachments.Cancel(ctx, CurrentActor(ctx), in.WorkspaceId, itemFiles(in.ItemId), in.AttachmentId); err != nil {
		return nil, err
	}
	return &v1.CancelUploadResponse{}, nil
}

func (s *AttachmentService) CreateDownloadLink(ctx context.Context, in *v1.CreateDownloadLinkRequest) (*v1.AttachmentDownload, error) {
	link, err := s.Attachments.Download(ctx, CurrentActor(ctx), in.WorkspaceId, itemFiles(in.ItemId), in.AttachmentId)
	if err != nil {
		return nil, err
	}
	return attachmentDownload(link), nil
}

func attachmentDownload(link biz.AttachmentDownload) *v1.AttachmentDownload {
	return &v1.AttachmentDownload{Url: link.URL, ExpiresAt: timestamppb.New(link.ExpiresAt)}
}

// attachmentView shows a complete file.
func attachmentView(a biz.Attachment) *v1.AttachmentView {
	view := &v1.AttachmentView{Id: a.ID, Name: a.Name, ContentType: a.File.Content.Type, SizeBytes: float64(a.File.Content.Size), CreatedAt: timestamppb.New(*a.File.CompletedAt)}
	if a.CreatedBy.ID != "" {
		view.CreatedBy = &v1.AttachmentView_Person{Id: a.CreatedBy.ID, Name: a.CreatedBy.Name}
	}
	return view
}

func attachmentUpload(u biz.AttachmentUpload) *v1.AttachmentUpload {
	return &v1.AttachmentUpload{Id: u.ID, Url: u.URL, Headers: map[string]string{"Content-Type": u.File.Content.Type},
		LinkExpiresAt: timestamppb.New(u.LinkExpiresAt), ExpiresAt: timestamppb.New(u.File.ExpiresAt)}
}
