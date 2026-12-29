package service

import (
	"context"
	"encoding/json"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// PageTemplateService serves what new pages can start with.
type PageTemplateService struct {
	v1.UnimplementedPageTemplateServiceServer
	Templates biz.PageTemplateUsecase
}

func (s *PageTemplateService) ListPageTemplates(ctx context.Context, in *v1.ListPageTemplatesRequest) (*v1.ListPageTemplatesResponse, error) {
	templates, err := s.Templates.Templates(ctx, CurrentActor(ctx), in.WorkspaceId, startingPlace(in))
	if err != nil {
		return nil, err
	}
	out := &v1.ListPageTemplatesResponse{}
	for _, t := range templates {
		out.Items = append(out.Items, pageTemplateView(t))
	}
	return out, nil
}

func (s *PageTemplateService) CreatePageTemplate(ctx context.Context, in *v1.CreatePageTemplateRequest) (*v1.PageTemplateView, error) {
	t := biz.PageTemplate{ProjectID: in.GetProjectId(), Name: in.Name, Description: in.GetDescription()}
	return pageTemplateReply(s.Templates.Create(ctx, CurrentActor(ctx), in.WorkspaceId, t, in.GetPageId()))
}

func (s *PageTemplateService) GetPageTemplateContent(ctx context.Context, in *v1.GetPageTemplateContentRequest) (*v1.PageTemplateContentView, error) {
	found, err := s.Templates.Content(ctx, CurrentActor(ctx), in.WorkspaceId, in.TemplateId, startingPlace(in))
	if err != nil {
		return nil, err
	}
	content, err := pageNodeView(found.Content)
	if err != nil {
		return nil, err
	}
	return &v1.PageTemplateContentView{UpdatedAt: timestamppb.New(found.Template.UpdatedAt), Content: content, References: pageReferences(found.References)}, nil
}

func (s *PageTemplateService) UpdatePageTemplate(ctx context.Context, in *v1.UpdatePageTemplateRequest) (*v1.PageTemplateView, error) {
	patch := biz.PageTemplatePatch{From: in.UpdatedAt.AsTime(), Name: in.Name, Description: in.Description, PageID: in.PageId}
	if in.Content != nil {
		content := pageNode(in.Content)
		patch.Content = &content
	}
	return pageTemplateReply(s.Templates.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.TemplateId, patch))
}

// pageNode reads a content in the JSON form of the editor. Anything else becomes a node that
// PageNode.Validate refuses.
func pageNode(content *structpb.Struct) biz.PageNode {
	encoded, err := protojson.Marshal(content)
	if err != nil {
		return biz.PageNode{}
	}
	var n biz.PageNode
	if err := json.Unmarshal(encoded, &n); err != nil {
		return biz.PageNode{}
	}
	return n
}

func (s *PageTemplateService) DeletePageTemplate(ctx context.Context, in *v1.DeletePageTemplateRequest) (*v1.DeletePageTemplateResponse, error) {
	if err := s.Templates.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.TemplateId); err != nil {
		return nil, err
	}
	return &v1.DeletePageTemplateResponse{}, nil
}

func (s *PageTemplateService) CreatePageTemplateDownloadLink(ctx context.Context, in *v1.CreatePageTemplateDownloadLinkRequest) (*v1.AttachmentDownload, error) {
	link, err := s.Templates.Download(ctx, CurrentActor(ctx), in.WorkspaceId, in.TemplateId, in.AttachmentId, startingPlace(in))
	if err != nil {
		return nil, err
	}
	return attachmentDownload(link), nil
}

// startingPlace returns where the request wants to start a page, nil when it names no place.
func startingPlace(in interface {
	GetParentKind() string
	GetParentId() string
}) *biz.PagePlace {
	if in.GetParentKind() == "" && in.GetParentId() == "" {
		return nil
	}
	place := pagePlace(in.GetParentKind(), in.GetParentId())
	return &place
}

func pageTemplateReply(t biz.PageTemplate, err error) (*v1.PageTemplateView, error) {
	if err != nil {
		return nil, err
	}
	return pageTemplateView(t), nil
}

func pageTemplateView(t biz.PageTemplate) *v1.PageTemplateView {
	return &v1.PageTemplateView{Id: t.ID, ProjectId: t.ProjectID, Name: t.Name, Description: t.Description, UpdatedAt: timestamppb.New(t.UpdatedAt)}
}
