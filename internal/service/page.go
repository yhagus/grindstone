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

// PageService serves the pages of a workspace.
type PageService struct {
	v1.UnimplementedPageServiceServer
	Pages    biz.PageUsecase
	Contents biz.PageContentUsecase
	Exports  *biz.PageExportUsecase
}

func (s *PageService) ListPages(ctx context.Context, in *v1.ListPagesRequest) (*v1.ListPagesResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	found, total, err := s.Pages.Find(ctx, CurrentActor(ctx), in.WorkspaceId, in.GetQuery(), int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListPagesResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, p := range found {
		out.Items = append(out.Items, pageView(p))
	}
	return out, nil
}

func (s *PageService) CreatePage(ctx context.Context, in *v1.CreatePageRequest) (*v1.PageView, error) {
	n := biz.NewPage{Title: in.Title, Icon: in.GetIcon(), Inside: pagePlace(in.ParentKind, in.ParentId), Visibility: biz.InheritedPage}
	if in.Visibility != nil {
		n.Visibility = biz.PageVisibility(*in.Visibility)
	}
	n.TemplateID = in.GetTemplateId()
	return pageReply(s.Pages.Create(ctx, CurrentActor(ctx), in.WorkspaceId, n))
}

func (s *PageService) GetPage(ctx context.Context, in *v1.GetPageRequest) (*v1.PageView, error) {
	return pageReply(s.Pages.Page(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId))
}

func (s *PageService) GetPageContent(ctx context.Context, in *v1.GetPageContentRequest) (*v1.PageContentView, error) {
	found, err := s.Contents.Content(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId)
	if err != nil {
		return nil, err
	}
	content, err := pageNodeView(found.Content)
	if err != nil {
		return nil, err
	}
	return &v1.PageContentView{Revision: int32(found.Revision), Content: content, Text: found.Content.PlainText()}, nil
}

// pageNodeView returns a content in the JSON form of the editor.
func pageNodeView(n biz.PageNode) (*structpb.Struct, error) {
	encoded, err := json.Marshal(n)
	if err != nil {
		return nil, err
	}
	view := &structpb.Struct{}
	return view, protojson.Unmarshal(encoded, view)
}

func (s *PageService) ListPageReferences(ctx context.Context, in *v1.ListPageReferencesRequest) (*v1.PageReferences, error) {
	found, revision, err := s.Contents.References(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId)
	if err != nil {
		return nil, err
	}
	return &v1.PageReferences{Revision: int32(revision), Items: pageReferences(found)}, nil
}

func pageReferences(found []biz.ResolvedPageReference) []*v1.PageReference {
	var out []*v1.PageReference
	for _, ref := range found {
		view := &v1.PageReference{Kind: string(ref.Kind), Id: ref.ID, Available: ref.Available}
		if ref.Available {
			view.Name = &ref.Name
		}
		if ref.Key != "" {
			view.Key = &ref.Key
		}
		if ref.File != nil {
			size := float64(ref.File.Size)
			view.ContentType, view.SizeBytes = &ref.File.Type, &size
		}
		out = append(out, view)
	}
	return out
}

func (s *PageService) ListMentionableMembers(ctx context.Context, in *v1.ListMentionableMembersRequest) (*v1.ListMentionableMembersResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	members, total, err := s.Pages.MentionableMembers(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId, in.GetQuery(), int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListMentionableMembersResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, m := range members {
		out.Items = append(out.Items, &v1.MentionableMember{Id: m.UserID, Name: m.Name, Email: m.Email})
	}
	return out, nil
}

// exportedAs is how each format is served.
var exportedAs = map[biz.PageFormat]struct{ extension, contentType string }{
	biz.MarkdownPage: {".md", "text/markdown; charset=utf-8"},
	biz.PDFPage:      {".pdf", "application/pdf"},
}

func (s *PageService) ExportPage(ctx context.Context, in *v1.ExportPageRequest) (*v1.ExportPageResponse, error) {
	format := biz.PageFormat(in.Format)
	file, err := s.Exports.Export(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId, format, requestedLanguage(ctx))
	if err != nil {
		return nil, err
	}
	served := exportedAs[format]
	return &v1.ExportPageResponse{Content: file.Content, FileName: file.Name + served.extension, ContentType: served.contentType}, nil
}

func (s *PageService) UpdatePage(ctx context.Context, in *v1.UpdatePageRequest) (*v1.PageView, error) {
	return pageReply(s.Pages.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId,
		biz.PagePatch{From: in.UpdatedAt.AsTime(), Title: in.Title, Icon: in.Icon}))
}

func (s *PageService) MovePage(ctx context.Context, in *v1.MovePageRequest) (*v1.PageView, error) {
	return pageReply(s.Pages.Move(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId,
		biz.PageMove{From: in.UpdatedAt.AsTime(), Inside: pagePlace(in.ParentKind, in.ParentId), BeforeID: in.GetBeforeId()}))
}

func (s *PageService) GetPageSharing(ctx context.Context, in *v1.GetPageSharingRequest) (*v1.PageSharing, error) {
	return sharingReply(s.Pages.Sharing(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId))
}

func (s *PageService) SharePage(ctx context.Context, in *v1.SharePageRequest) (*v1.PageSharing, error) {
	to := biz.PageShare{From: in.UpdatedAt.AsTime(), Visibility: biz.PageVisibility(in.Visibility)}
	for _, person := range in.People {
		to.People = append(to.People, biz.PagePerson{UserID: person.Id, Rights: person.Permissions})
	}
	return sharingReply(s.Pages.Share(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId, to))
}

func (s *PageService) PublishPage(ctx context.Context, in *v1.PublishPageRequest) (*v1.PageView, error) {
	return pageReply(s.Pages.Publish(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId))
}

func (s *PageService) WithdrawPage(ctx context.Context, in *v1.WithdrawPageRequest) (*v1.PageView, error) {
	return pageReply(s.Pages.Withdraw(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId))
}

func (s *PageService) ListPagePublications(ctx context.Context, in *v1.ListPagePublicationsRequest) (*v1.ListPagePublicationsResponse, error) {
	history, err := s.Pages.Publications(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId)
	if err != nil {
		return nil, err
	}
	return &v1.ListPagePublicationsResponse{Items: publicationEntries(history)}, nil
}

func (s *PageService) ListRecentPages(ctx context.Context, in *v1.ListRecentPagesRequest) (*v1.ListRecentPagesResponse, error) {
	recent, err := s.Pages.Recent(ctx, CurrentActor(ctx), in.WorkspaceId, int(in.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := &v1.ListRecentPagesResponse{}
	for _, p := range recent {
		out.Items = append(out.Items, &v1.RecentPage{Page: pageView(p.ReachedPage), OpenedAt: timestamppb.New(p.OpenedAt)})
	}
	return out, nil
}

func (s *PageService) VisitPage(ctx context.Context, in *v1.VisitPageRequest) (*v1.VisitPageResponse, error) {
	if err := s.Pages.Visit(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId); err != nil {
		return nil, err
	}
	return &v1.VisitPageResponse{}, nil
}

func pagePlace(kind, id string) biz.PagePlace {
	return biz.PagePlace{Kind: biz.ResourceKind(kind), ID: id}
}

func pageReply(p biz.ReachedPage, err error) (*v1.PageView, error) {
	if err != nil {
		return nil, err
	}
	return pageView(p), nil
}

func pageView(p biz.ReachedPage) *v1.PageView {
	inside := p.Place()
	out := &v1.PageView{Id: p.ID, ProjectId: p.ProjectID, ParentKind: string(inside.Kind), ParentId: inside.ID, Title: p.Title, Icon: p.Icon,
		Visibility: string(p.Visibility), Owner: pageOwner(p.Page), Permissions: p.Rights, Publication: publicationState(p.Publication),
		CreatedAt: timestamppb.New(p.CreatedAt), UpdatedAt: timestamppb.New(p.UpdatedAt)}
	for _, a := range p.Ancestors {
		ancestor := &v1.PageView_Ancestor{Id: a.ID, Kind: string(a.Kind), PathOnly: a.PathOnly}
		if !a.PathOnly {
			ancestor.Name = &a.Name
			if a.Kind == biz.ProjectResource {
				ancestor.Identifier = &a.Identifier
			}
		}
		out.Ancestors = append(out.Ancestors, ancestor)
	}
	return out
}

// pageOwner returns nil once the account of the owner is deleted.
func pageOwner(p biz.Page) *v1.PageOwner {
	if p.OwnerID == "" {
		return nil
	}
	return &v1.PageOwner{Id: p.OwnerID, Name: p.OwnerName}
}

func sharingReply(s biz.PageSharing, err error) (*v1.PageSharing, error) {
	if err != nil {
		return nil, err
	}
	out := &v1.PageSharing{Visibility: string(s.Page.Visibility), Owner: pageOwner(s.Page), UpdatedAt: timestamppb.New(s.Page.UpdatedAt)}
	if s.Page.Visibility == biz.InheritedPage && s.Page.Audience != nil {
		out.InheritedFrom = &s.Page.Audience.PageID
	}
	for _, person := range s.People {
		out.People = append(out.People, &v1.PageSharing_Person{Id: person.UserID, Name: person.Name, Email: person.Email, Permissions: person.Rights})
	}
	return out, nil
}
