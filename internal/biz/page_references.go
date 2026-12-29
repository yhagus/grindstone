package biz

import (
	"context"
	"maps"
	"slices"
)

// PageReferenceKind tells what a node of a page refers to.
type PageReferenceKind string

const (
	UserReference       PageReferenceKind = "user"
	PageLink            PageReferenceKind = "page"
	WorkItemLink        PageReferenceKind = "work_item"
	AttachmentReference PageReferenceKind = "attachment"
)

// PageReference is something to which a content refers by its ID. Somebody wrote it, so there can be
// nothing with the ID.
type PageReference struct {
	Kind PageReferenceKind
	ID   string
}

// reference returns what n itself refers to, if it does.
func (n PageNode) reference() (_ PageReference, refers bool) {
	kind, attribute := PageReferenceKind(""), referenceAttribute
	switch n.Type {
	case mentionNode:
		kind = UserReference
	case pageReferenceNode:
		kind = PageLink
	case workItemReferenceNode:
		kind = WorkItemLink
	case imageNode, videoNode, fileNode:
		kind, attribute = AttachmentReference, attachmentAttribute
	}
	id, _ := n.Attrs[attribute].(string)
	return PageReference{kind, id}, kind != "" && id != ""
}

// References returns what n and everything in it refers to, each once, in the order of the content.
func (n PageNode) References() []PageReference {
	var found []PageReference
	seen := map[PageReference]bool{}
	var walk func(PageNode)
	walk = func(n PageNode) {
		if ref, refers := n.reference(); refers && !seen[ref] {
			seen[ref] = true
			found = append(found, ref)
		}
		for _, child := range n.Content {
			walk(child)
		}
	}
	walk(n)
	return found
}

// withAttachments returns a copy of n that refers to other attachments, by the ID of the former. What
// renamed lacks stays.
func (n PageNode) withAttachments(renamed map[string]string) PageNode {
	if ref, refers := n.reference(); refers && ref.Kind == AttachmentReference && renamed[ref.ID] != "" {
		n.Attrs = maps.Clone(n.Attrs)
		n.Attrs[attachmentAttribute] = renamed[ref.ID]
	}
	n.Content = slices.Clone(n.Content)
	for i, child := range n.Content {
		n.Content[i] = child.withAttachments(renamed)
	}
	return n
}

// ResolvedPageReference is a PageReference as one reader may know it now.
type ResolvedPageReference struct {
	PageReference
	// Available reports whether the reader may see what it leads to. Otherwise the rest is empty, and
	// tells them no more than about an ID that nothing has.
	Available bool
	// Name is the present name or title.
	Name string
	// Key is empty for anything but a work item.
	Key string
	// File is nil for anything but an attachment.
	File *FileContent
	// objectKey names the bytes of an available attachment. It stays inside the application.
	objectKey string
}

// visiblePageReader reads pages and what decides whether an actor may view them.
type visiblePageReader interface {
	navigationReader
	// PagesByID returns those of the pages with ids that are not in the Trash. It does not ask whether
	// anybody may see them.
	PagesByID(ctx context.Context, workspaceID string, ids []string) ([]Page, error)
}

// visiblePages returns those of the pages with ids that the actor may view now.
func visiblePages(ctx context.Context, r visiblePageReader, actor Actor, workspaceID string, ids []string) ([]Page, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	pages, err := r.PagesByID(ctx, workspaceID, ids)
	if err != nil || len(pages) == 0 {
		return nil, err
	}
	state, err := r.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(pages, func(p Page) bool { return !state.DecideOnPage(actor.UserID, p.PageAccess).Allows(ViewPage) }), nil
}

// PageReferenceReader reads what references lead to, and what decides who may see it.
type PageReferenceReader interface {
	PageAccessReader
	workspaceAccessReader
	visiblePageReader
	itemReferenceReader
	// StaffNames is that of textReferenceReader.
	StaffNames(ctx context.Context, workspaceID string, ids []string) ([]NamedReference, error)
	// Attachments is that of attachmentReader.
	Attachments(ctx context.Context, workspaceID string, owner AttachmentOwner) ([]Attachment, error)
}

// resolvePageReferences returns refs, in their order, as the actor may know them now. They are those of a
// content whose files belong to owner. The actor may view the owner already. Nothing about a reference
// gives access: a page and a work item need a view of their own, a file has to belong to the owner,
// and a mention names a member of the workspace. When the content is that of a page, pass it as on:
// then the member has to be able to open it, as in the texts of work items. on is nil for a template.
func resolvePageReferences(ctx context.Context, r PageReferenceReader, actor Actor, workspaceID string, owner AttachmentOwner, on *Page, refs []PageReference) ([]ResolvedPageReference, error) {
	ids := map[PageReferenceKind][]string{}
	for _, ref := range refs {
		ids[ref.Kind] = append(ids[ref.Kind], ref.ID)
	}
	found := map[PageReference]ResolvedPageReference{}
	add := func(kind PageReferenceKind, id string, known ResolvedPageReference) {
		known.PageReference, known.Available = PageReference{kind, id}, true
		found[known.PageReference] = known
	}
	if mentioned := ids[UserReference]; len(mentioned) > 0 {
		people, err := r.StaffNames(ctx, workspaceID, mentioned)
		if err != nil {
			return nil, err
		}
		if on != nil && len(people) > 0 {
			state, err := r.WorkspaceAccess(ctx, workspaceID)
			if err != nil {
				return nil, err
			}
			people = slices.DeleteFunc(people, func(p NamedReference) bool { return !state.DecideOnPage(p.ID, on.PageAccess).Allows(ViewPage) })
		}
		for _, p := range people {
			add(UserReference, p.ID, ResolvedPageReference{Name: p.Name})
		}
	}
	if linked := ids[PageLink]; len(linked) > 0 {
		pages, err := visiblePages(ctx, r, actor, workspaceID, linked)
		if err != nil {
			return nil, err
		}
		for _, p := range pages {
			add(PageLink, p.ID, ResolvedPageReference{Name: p.Title})
		}
	}
	if linked := ids[WorkItemLink]; len(linked) > 0 {
		items, err := r.ItemReferences(ctx, actor, workspaceID, linked)
		if err != nil {
			return nil, err
		}
		for _, i := range items {
			add(WorkItemLink, i.ID, ResolvedPageReference{Name: i.Title, Key: i.Key})
		}
	}
	if len(ids[AttachmentReference]) > 0 {
		files, err := r.Attachments(ctx, workspaceID, owner)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			add(AttachmentReference, f.ID, ResolvedPageReference{Name: f.Name, File: &f.File.Content, objectKey: f.File.ObjectKey})
		}
	}
	resolved := make([]ResolvedPageReference, len(refs))
	for i, ref := range refs {
		resolved[i] = ResolvedPageReference{PageReference: ref}
		if known, available := found[ref]; available {
			resolved[i] = known
		}
	}
	return resolved, nil
}
