package biz

import (
	"context"
	"errors"
)

// AttachmentOwnerKind tells what a file is attached to.
type AttachmentOwnerKind string

const (
	ItemAttachment AttachmentOwnerKind = "work_item"
	PageAttachment AttachmentOwnerKind = "page"
	// IntakeAttachment is a file of an intake request. Its author adds it before the submission.
	IntakeAttachment AttachmentOwnerKind = "intake_request"
	// TemplateAttachment is a file of a page template. Nobody sends one: a template shares the files
	// of the page from which it was made, and a page those of its template.
	TemplateAttachment AttachmentOwnerKind = "page_template"
)

// AttachmentOwner names what has files. Whoever may view it may download them.
type AttachmentOwner struct {
	Kind AttachmentOwnerKind
	ID   string
}

func (i WorkItem) attachmentOwner() AttachmentOwner { return AttachmentOwner{ItemAttachment, i.ID} }
func (p Page) attachmentOwner() AttachmentOwner     { return AttachmentOwner{PageAttachment, p.ID} }
func (q IntakeRequest) attachmentOwner() AttachmentOwner {
	return AttachmentOwner{IntakeAttachment, q.ID}
}

// auditEvent describes an attempt to do something with the files of o. attachmentID can be empty.
func (o AttachmentOwner) auditEvent(workspaceID, attachmentID string) AuditEvent {
	event := AuditEvent{Action: AuditWorkItemAttach, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"item_id": o.ID}}
	switch o.Kind {
	case PageAttachment:
		event.Action, event.Details = AuditPageAttach, map[string]any{"page_id": o.ID}
	case IntakeAttachment:
		event.Action, event.Details = AuditIntakeRequestAttach, map[string]any{"request_id": o.ID}
	}
	if attachmentID != "" {
		event.Details["attachment_id"] = attachmentID
	}
	return event
}

// attachmentPlaceReader reads what decides about the files of work items, pages and intake requests.
type attachmentPlaceReader interface {
	ProjectReader
	workItemReader
	PageAccessReader
	intakeRequestReader
	attachmentReader
}

// attachmentPlace is a work item, a page or an intake request that the actor may view, as the owner of
// files.
type attachmentPlace struct {
	AttachmentOwner
	WorkspaceID string
	// mayAdd reports whether the actor has the right to add a file, also while the place is set
	// aside.
	mayAdd bool
	// Those of item, page and request that the place is not are zero values.
	item    WorkItem
	page    Page
	request IntakeRequest
	// discusses is set for somebody who may add a file to the page only for its discussion.
	discusses bool
}

// findAttachmentPlace returns the owner of files for the actor, or NotFound unless they may view it. To
// add a file, a work item needs CreateAttachment. A page needs EditPage or, for its discussion, CommentPage, and CreateAttachment too
// when the roles decide about it. A private or restricted page has an audience instead of roles. An intake
// request takes files only from its author until they submit it, if its form asks for them, and needs SubmitIntake.
func findAttachmentPlace(ctx context.Context, r attachmentPlaceReader, actor Actor, workspaceID string, owner AttachmentOwner) (attachmentPlace, error) {
	if owner.Kind == PageAttachment {
		page, rights, err := RequirePage(ctx, r, actor, workspaceID, owner.ID)
		if err != nil {
			return attachmentPlace{}, err
		}
		place := attachmentPlace{AttachmentOwner: page.attachmentOwner(), WorkspaceID: workspaceID, page: page, mayAdd: rights.Allows(EditPage) || rights.Allows(CommentPage), discusses: !rights.Allows(EditPage)}
		if place.mayAdd && page.Audience == nil {
			state, err := r.ActorAccess(ctx, actor, workspaceID, page.ScopeID)
			if err != nil {
				return attachmentPlace{}, err
			}
			place.mayAdd = state.DecideOn(actor.UserID, Resource{Kind: PageResource, ID: page.ID, ScopeID: page.ScopeID, CreatorID: page.OwnerID}).Allows(CreateAttachment)
		}
		return place, nil
	}
	if owner.Kind == IntakeAttachment {
		q, err := reachIntakeRequest(ctx, r, actor, workspaceID, owner.ID)
		if err != nil {
			return attachmentPlace{}, err
		}
		place := attachmentPlace{AttachmentOwner: q.attachmentOwner(), WorkspaceID: workspaceID, request: q, mayAdd: !q.submitted() && q.Attachments != NoAttachments}
		if place.mayAdd {
			state, err := r.ActorAccess(ctx, actor, workspaceID, q.ProjectID)
			if err != nil {
				return attachmentPlace{}, err
			}
			place.mayAdd = state.Decide(actor.UserID, q.ProjectID).Allows(SubmitIntake)
		}
		return place, nil
	}
	item, err := r.WorkItem(ctx, workspaceID, owner.ID)
	if err != nil {
		return attachmentPlace{}, err
	}
	reached, err := reachWorkItem(ctx, r, actor, item)
	if err != nil {
		return attachmentPlace{}, err
	}
	return attachmentPlace{AttachmentOwner: item.attachmentOwner(), WorkspaceID: workspaceID, item: item, mayAdd: reached.rights.Allows(CreateAttachment)}, nil
}

// requireAttachable returns nil when the actor may add a file to p now, and otherwise Forbidden,
// ProjectArchived or WorkItemArchived.
func (p attachmentPlace) requireAttachable(ctx context.Context, r ProjectReader) error {
	switch {
	case !p.mayAdd:
		return Forbidden
	case p.Kind == PageAttachment:
		return requireActiveProject(ctx, r, p.WorkspaceID, p.page.ProjectID)
	case p.Kind == IntakeAttachment:
		return requireActiveProject(ctx, r, p.WorkspaceID, p.request.ProjectID)
	default:
		return requireChangeable(ctx, r, p.item)
	}
}

// requireSlot returns AttachmentLimit when the place takes no more files from the actor. added counts those that
// are there by the user who added them.
func (p attachmentPlace) requireSlot(ctx context.Context, r workspaceAccessReader, added map[string]int) error {
	total := 0
	for _, count := range added {
		total += count
	}
	if total >= maxAttachments || p.request.Anonymous && total >= maxPublicFiles {
		return AttachmentLimit
	}
	if !p.discusses || total < maxDiscussionFiles {
		return nil
	}
	state, err := r.WorkspaceAccess(ctx, p.WorkspaceID)
	if err != nil {
		return err
	}
	ofOthers := 0
	for userID, count := range added {
		if !state.DecideOnPage(userID, p.page.PageAccess).Allows(EditPage) {
			ofOthers += count
		}
	}
	if ofOthers >= maxDiscussionFiles {
		return AttachmentLimit
	}
	return nil
}

// addable reports whether requireAttachable returns nil.
func (p attachmentPlace) addable(ctx context.Context, r ProjectReader) (bool, error) {
	err := p.requireAttachable(ctx, r)
	if errors.Is(err, Forbidden) || errors.Is(err, ProjectArchived) || errors.Is(err, WorkItemArchived) {
		return false, nil
	}
	return err == nil, err
}

// ownUpload returns the attachment with id that the actor reserved for p, complete or not, or NotFound.
func (p attachmentPlace) ownUpload(ctx context.Context, r attachmentReader, actor Actor, id string) (Attachment, error) {
	a, err := r.Attachment(ctx, p.WorkspaceID, p.AttachmentOwner, id)
	if err != nil {
		return Attachment{}, err
	}
	if a.CreatedBy.ID != actor.UserID {
		return Attachment{}, NotFound
	}
	return a, nil
}

// findUpload returns the attachment with id that the actor reserved for p, complete or not. It returns what
// requireAttachable does, and NotFound for an attachment of another owner or user.
func (p attachmentPlace) findUpload(ctx context.Context, r attachmentPlaceReader, actor Actor, id string) (Attachment, error) {
	if err := p.requireAttachable(ctx, r); err != nil {
		return Attachment{}, err
	}
	return p.ownUpload(ctx, r, actor, id)
}

// fileSender is whoever sends a file, with the way to what they send it to. Both functions decide anew whether
// that is still there for them, and return NotFound otherwise.
type fileSender struct {
	// actor is the zero value for somebody without an account.
	actor Actor
	// find returns the place in a snapshot.
	find func(ctx context.Context, r AttachmentSnapshot) (attachmentPlace, error)
	// lock returns it in a transaction, with the workspace and everything locked that lets them send the file.
	lock func(ctx context.Context, w AttachmentWriter) (attachmentPlace, error)
}

// memberSender returns the actor as a sender of files to owner, whose ID is in lower case.
func memberSender(actor Actor, workspaceID string, owner AttachmentOwner) fileSender {
	return fileSender{
		actor: actor,
		find: func(ctx context.Context, r AttachmentSnapshot) (attachmentPlace, error) {
			workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
			if err != nil {
				return attachmentPlace{}, err
			}
			return findAttachmentPlace(ctx, r, actor, workspace.ID, owner)
		},
		lock: func(ctx context.Context, w AttachmentWriter) (attachmentPlace, error) {
			workspace, err := LockForChange(ctx, w, actor, workspaceID)
			if err != nil {
				return attachmentPlace{}, err
			}
			return findAttachmentPlace(ctx, w, actor, workspace.ID, owner)
		},
	}
}

// AttachmentSnapshot reads files and what decides access to them at one moment.
type AttachmentSnapshot interface {
	attachmentPlaceReader
	publicReader
	draftRequestReader
}

// AttachmentWriter changes files inside one transaction, with the workspace locked. A file that
// comes to a work item also changes its history.
type AttachmentWriter interface {
	WorkItemWriter
	PageAccessReader
	intakeRequestReader
	publicLocker
	draftRequestReader
}

// AttachmentRepo stores which files there are and what has them.
type AttachmentRepo interface {
	WithAttachmentSnapshot(context.Context, func(AttachmentSnapshot) error) error
	WithAttachmentTransaction(context.Context, func(AttachmentWriter) error) error
}
