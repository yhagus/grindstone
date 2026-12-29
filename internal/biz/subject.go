package biz

import (
	"context"
	"strings"
)

// Subject names what people discuss, follow and hear about: a work item or a page. The ID of the
// other one is empty.
type Subject struct{ ItemID, PageID string }

// SubjectID returns the ID of the work item or of the page.
func (s Subject) SubjectID() string { return s.ItemID + s.PageID }

func (s Subject) canonicalized() Subject {
	return Subject{ItemID: strings.ToLower(s.ItemID), PageID: strings.ToLower(s.PageID)}
}

// auditDetails names s in the audit trail.
func (s Subject) auditDetails() map[string]any {
	if s.PageID != "" {
		return map[string]any{"page_id": s.PageID}
	}
	return map[string]any{"item_id": s.ItemID}
}

// placeOfTexts is a work item or a page as the place of texts that refer to people and files, such as its
// comments.
type placeOfTexts interface {
	subject() Subject
	within() (workspaceID string)
	attachmentOwner() AttachmentOwner
	// viewableBy reports whether the user, a member, may view it.
	viewableBy(state AccessState, userID string) bool
	// requireOpen returns ProjectArchived or WorkItemArchived while it is set aside.
	requireOpen(ctx context.Context, r ProjectReader) error
}

func (i WorkItem) subject() Subject { return Subject{ItemID: i.ID} }
func (i WorkItem) within() string   { return i.WorkspaceID }
func (i WorkItem) viewableBy(state AccessState, userID string) bool {
	return state.DecideOn(userID, i.resource()).Allows(ViewWorkItem)
}
func (i WorkItem) requireOpen(ctx context.Context, r ProjectReader) error {
	return requireChangeable(ctx, r, i)
}

func (p Page) subject() Subject { return Subject{PageID: p.ID} }
func (p Page) within() string   { return p.WorkspaceID }
func (p Page) viewableBy(state AccessState, userID string) bool {
	return state.DecideOnPage(userID, p.PageAccess).Allows(ViewPage)
}
func (p Page) requireOpen(ctx context.Context, r ProjectReader) error {
	return requireActiveProject(ctx, r, p.WorkspaceID, p.ProjectID)
}
