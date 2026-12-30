package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/public/v1"
	"grindstone/internal/biz"
)

// PublicPageService serves published pages to readers without an account.
type PublicPageService struct {
	v1.UnimplementedPublicPageServiceServer
	Pages biz.PublicPageUsecase
}

func (s *PublicPageService) ReadPublicPage(ctx context.Context, in *v1.ReadPublicPageRequest) (*v1.ReadPublicPageResponse, error) {
	page, err := s.Pages.Page(ctx, in.Token)
	if err != nil {
		return nil, err
	}
	content, err := pageNodeView(page.Content)
	if err != nil {
		return nil, err
	}
	out := &v1.ReadPublicPageResponse{Title: page.Title, Content: content}
	for _, f := range page.Files {
		out.Attachments = append(out.Attachments, &v1.ReadPublicPageResponse_Attachment{Id: f.ID, Name: f.Name,
			ContentType: f.File.Content.Type, SizeBytes: float64(f.File.Content.Size)})
	}
	return out, nil
}

func (s *PublicPageService) CreatePublicPageDownloadLink(ctx context.Context, in *v1.CreatePublicPageDownloadLinkRequest) (*v1.CreatePublicPageDownloadLinkResponse, error) {
	link, err := s.Pages.Download(ctx, in.Token, in.AttachmentId)
	if err != nil {
		return nil, err
	}
	return &v1.CreatePublicPageDownloadLinkResponse{Url: link.URL, ExpiresAt: timestamppb.New(link.ExpiresAt)}, nil
}
