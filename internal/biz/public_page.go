package biz

import (
	"context"
	"maps"
	"slices"
	"strings"
)

// PublicPage is a published page for a reader without an account. It holds nothing else of the workspace.
type PublicPage struct {
	Title string
	// Content is what is on the page now, see PageNode.forPublic.
	Content PageNode
	// Files are those that the content shows.
	Files []Attachment
}

// PublicPageSnapshot reads published pages at one moment.
type PublicPageSnapshot interface {
	publicReader
	PageUpdateReader
	// Page is that of PageAccessReader.
	Page(ctx context.Context, workspaceID, id string) (Page, error)
	// Attachments is that of attachmentReader.
	Attachments(ctx context.Context, workspaceID string, owner AttachmentOwner) ([]Attachment, error)
}

// PublicPageRepo reads published pages.
type PublicPageRepo interface {
	WithPublicPageSnapshot(context.Context, func(PublicPageSnapshot) error) error
}

// PublicPageUsecase shows published pages to readers without an account. It returns NotFound for every token that
// does not lead to a page now, as requirePublic describes.
type PublicPageUsecase struct {
	Repo        PublicPageRepo
	Contents    PageContents
	Attachments AttachmentUsecase
}

// Page returns the page to which the token leads.
func (uc PublicPageUsecase) Page(ctx context.Context, token string) (shown PublicPage, err error) {
	err = uc.Repo.WithPublicPageSnapshot(ctx, func(r PublicPageSnapshot) (err error) {
		shown, err = uc.read(ctx, r, token)
		return err
	})
	if err != nil {
		return PublicPage{}, err
	}
	return shown, nil
}

func (uc PublicPageUsecase) read(ctx context.Context, r PublicPageSnapshot, token string) (PublicPage, error) {
	publication, err := requirePublic(ctx, r, PagePublication, token)
	if err != nil {
		return PublicPage{}, err
	}
	page, err := r.Page(ctx, publication.WorkspaceID, publication.Of.ID)
	if err != nil {
		return PublicPage{}, err
	}
	content, err := uc.Contents.Read(ctx, r, page.ID)
	if err != nil {
		return PublicPage{}, err
	}
	files, err := r.Attachments(ctx, page.WorkspaceID, page.attachmentOwner())
	if err != nil {
		return PublicPage{}, err
	}
	// Others were added for the discussion, or are gone from the text.
	refs := content.Content.References()
	files = slices.DeleteFunc(files, func(f Attachment) bool { return !slices.Contains(refs, PageReference{AttachmentReference, f.ID}) })
	return PublicPage{Title: page.Title, Content: content.Content.forPublic(files), Files: files}, nil
}

// Download returns a new link for the bytes of a file that the content of the page shows now. It returns NotFound
// for any other file, and fails as AttachmentUsecase.Download does.
func (uc PublicPageUsecase) Download(ctx context.Context, token, attachmentID string) (AttachmentDownload, error) {
	page, err := uc.Page(ctx, token)
	if err != nil {
		return AttachmentDownload{}, err
	}
	i := slices.IndexFunc(page.Files, func(f Attachment) bool { return f.ID == strings.ToLower(attachmentID) })
	if i < 0 {
		return AttachmentDownload{}, NotFound
	}
	if uc.Attachments.Files == nil {
		return AttachmentDownload{}, Unavailable
	}
	return uc.Attachments.signDownload(ctx, page.Files[i])
}

// forPublic returns a copy of n for readers without an account. A node that refers to one of files keeps the ID.
// Every other reference loses it, whether something is there or not: a reader could open none of them, and an ID that
// appears on two public pages would tell that both mean the same.
func (n PageNode) forPublic(files []Attachment) PageNode {
	if ref, refers := n.reference(); refers && !(ref.Kind == AttachmentReference && slices.ContainsFunc(files, func(f Attachment) bool { return f.ID == ref.ID })) {
		n.Attrs = maps.Clone(n.Attrs)
		delete(n.Attrs, referenceAttribute)
		delete(n.Attrs, attachmentAttribute)
	}
	n.Content = slices.Clone(n.Content)
	for i, child := range n.Content {
		n.Content[i] = child.forPublic(files)
	}
	return n
}
