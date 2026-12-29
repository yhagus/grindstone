package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// maxPageTemplates is how many a workspace can have for itself, and each of its projects.
const maxPageTemplates = 100

// PageTemplate is what new pages of a project or of the workspace can start with. It gives nobody a
// right, and later changes of it leave the pages alone that came from it.
type PageTemplate struct {
	ID, WorkspaceID string
	// ProjectID is empty for a template of the whole workspace.
	ProjectID         string
	Name, Description string
	// UpdatedAt is later after every change, so it tells two states apart.
	UpdatedAt time.Time
}

func (t PageTemplate) attachmentOwner() AttachmentOwner {
	return AttachmentOwner{TemplateAttachment, t.ID}
}

// managesPageTemplate reports whether the user may change t: with UpdateWorkspace in the workspace, or
// with UpdateProject in its project if they reach that. s has to hold the scope of t.
func (s AccessState) managesPageTemplate(userID string, t PageTemplate) bool {
	if t.ProjectID == "" {
		return s.Decide(userID, t.WorkspaceID).Allows(UpdateWorkspace)
	}
	decision := s.Decide(userID, t.ProjectID)
	return decision.Reaches() && decision.Allows(UpdateProject)
}

// pageTemplateReader reads templates. It does not ask whether anybody may see them.
type pageTemplateReader interface {
	// PageTemplate returns the template with id of the workspace, or NotFound.
	PageTemplate(ctx context.Context, workspaceID, id string) (PageTemplate, error)
	// PageTemplates returns the templates of the whole workspace and those of the projects, by name.
	PageTemplates(ctx context.Context, workspaceID string, projectIDs []string) ([]PageTemplate, error)
	// PageTemplateContent returns what is on the template, which is there.
	PageTemplateContent(ctx context.Context, id string) (PageNode, error)
}

// PageTemplateSnapshot reads templates and what decides access to them at one moment.
type PageTemplateSnapshot interface {
	pageTemplateReader
	PageReferenceReader
	attachmentReader
}

// attachmentSharer gives files that are there to something else as well.
type attachmentSharer interface {
	// Attachments is that of attachmentReader.
	Attachments(ctx context.Context, workspaceID string, owner AttachmentOwner) ([]Attachment, error)
	// ShareFiles stores attachments whose complete files are there already. Read the files in the same
	// transaction, with the workspace locked. The bytes stay until the last owner is gone.
	ShareFiles(ctx context.Context, attachments []Attachment) error
}

// PageTemplateWriter changes templates inside one transaction, with the workspace locked.
type PageTemplateWriter interface {
	workspaceLocker
	ProjectReader
	PageAccessReader
	PageUpdateReader
	pageTemplateReader
	attachmentSharer
	// CountPageTemplates returns how many the project has, or the workspace for itself when
	// projectID is empty.
	CountPageTemplates(ctx context.Context, workspaceID, projectID string) (int, error)
	InsertPageTemplate(ctx context.Context, t PageTemplate, content PageNode) error
	// UpdatePageTemplate stores the name and the description of t, and content unless it is nil.
	UpdatePageTemplate(ctx context.Context, t PageTemplate, content *PageNode) error
	// KeepAttachments takes every file away from the owner except the attachments with ids.
	KeepAttachments(ctx context.Context, workspaceID string, owner AttachmentOwner, ids []string) error
	DeletePageTemplate(ctx context.Context, t PageTemplate) error
}

// PageTemplateRepo stores templates of pages.
type PageTemplateRepo interface {
	WithPageTemplateSnapshot(context.Context, func(PageTemplateSnapshot) error) error
	WithPageTemplateTransaction(context.Context, func(PageTemplateWriter) error) error
}

// copyAttachments gives to the files to which content refers and which from has. It returns the
// content for to, which refers to its own attachments, and what ShareFiles has to store once to is
// there. A reference to anything else stays and leads nowhere, as it did.
func copyAttachments(ctx context.Context, r attachmentSharer, actor Actor, workspaceID string, content PageNode, from, to AttachmentOwner) (PageNode, []Attachment, error) {
	files, err := r.Attachments(ctx, workspaceID, from)
	if err != nil {
		return PageNode{}, nil, err
	}
	refs := content.References()
	renamed := map[string]string{}
	var copied []Attachment
	for _, f := range files {
		if !slices.Contains(refs, PageReference{AttachmentReference, f.ID}) {
			continue
		}
		id, err := uuid.NewV7()
		if err != nil {
			return PageNode{}, nil, err
		}
		renamed[f.ID] = id.String()
		copied = append(copied, Attachment{ID: id.String(), Owner: to, Name: f.Name, File: f.File, CreatedBy: NamedReference{ID: actor.UserID}})
	}
	return content.withAttachments(renamed), copied, nil
}

// PageTemplateUsecase shows the templates of pages to those who can use or manage them, and lets
// the latter change them, as AccessState.managesPageTemplate decides. A change returns NotFound for a
// project that the actor does not reach, Forbidden without the permission and ProjectArchived.
type PageTemplateUsecase struct {
	Repo     PageTemplateRepo
	Contents PageContents
	// Attachments signs the links for the files of templates.
	Attachments AttachmentUsecase
	Audit       *Auditor
}

// Templates returns, by name, those that the actor can use for a page in the place, or those that they
// manage when place is nil. A place offers the templates of the workspace and of its project to
// whoever may create pages there. Templates returns UnknownPagePlace and Forbidden as the creation of
// a page does.
func (uc PageTemplateUsecase) Templates(ctx context.Context, actor Actor, workspaceID string, place *PagePlace) (templates []PageTemplate, err error) {
	err = uc.Repo.WithPageTemplateSnapshot(ctx, func(r PageTemplateSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		if place != nil {
			holder, err := requireStartingPlace(ctx, r, actor, workspace.ID, *place)
			if err != nil {
				return err
			}
			templates, err = r.PageTemplates(ctx, workspace.ID, []string{holder.ProjectID})
			return err
		}
		state, err := r.ActorWorkspaceAccess(ctx, actor, workspace.ID)
		if err != nil {
			return err
		}
		var projectIDs []string
		for id, scope := range state.Scopes {
			if scope.Kind == ProjectScope {
				projectIDs = append(projectIDs, id)
			}
		}
		if templates, err = r.PageTemplates(ctx, workspace.ID, projectIDs); err != nil {
			return err
		}
		templates = slices.DeleteFunc(templates, func(t PageTemplate) bool { return !state.managesPageTemplate(actor.UserID, t) })
		return nil
	})
	if err != nil {
		return nil, err
	}
	return templates, nil
}

// requireStartingPlace is requirePagePlace for a place of which the caller can have left out a part.
func requireStartingPlace(ctx context.Context, r PageAccessReader, actor Actor, workspaceID string, place PagePlace) (Page, error) {
	place.ID = strings.ToLower(place.ID)
	if place.Kind == "" || place.ID == "" {
		return Page{}, UnknownPagePlace
	}
	return requirePagePlace(ctx, r, actor, workspaceID, place)
}

// offers reports whether a page in the project can start with t.
func (t PageTemplate) offers(projectID string) bool {
	return t.ProjectID == "" || t.ProjectID == projectID
}

// readablePageTemplate returns the template with id if Templates returns it for the place. Otherwise it returns
// NotFound, or what Templates does.
func readablePageTemplate(ctx context.Context, r PageTemplateSnapshot, actor Actor, workspaceID, id string, place *PagePlace) (PageTemplate, error) {
	workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return PageTemplate{}, err
	}
	if place != nil {
		holder, err := requireStartingPlace(ctx, r, actor, workspace.ID, *place)
		if err != nil {
			return PageTemplate{}, err
		}
		t, err := r.PageTemplate(ctx, workspace.ID, id)
		if err == nil && !t.offers(holder.ProjectID) {
			return PageTemplate{}, NotFound
		}
		return t, err
	}
	state, err := r.ActorWorkspaceAccess(ctx, actor, workspace.ID)
	if err != nil {
		return PageTemplate{}, err
	}
	t, err := r.PageTemplate(ctx, workspace.ID, id)
	if err == nil && !state.managesPageTemplate(actor.UserID, t) {
		return PageTemplate{}, NotFound
	}
	return t, err
}

// PageTemplateContent is what pages from a template start with.
type PageTemplateContent struct {
	Template PageTemplate
	Content  PageNode
	// References are those of Content as the reader may know them now.
	References []ResolvedPageReference
}

// Content returns what is on the template with id to whoever can use it for a page in the place, or
// manages it when place is nil. It returns NotFound for any other one, and fails as Templates does.
func (uc PageTemplateUsecase) Content(ctx context.Context, actor Actor, workspaceID, id string, place *PagePlace) (found PageTemplateContent, err error) {
	err = uc.Repo.WithPageTemplateSnapshot(ctx, func(r PageTemplateSnapshot) error {
		if found.Template, err = readablePageTemplate(ctx, r, actor, workspaceID, id, place); err != nil {
			return err
		}
		t := found.Template
		if found.Content, err = r.PageTemplateContent(ctx, t.ID); err != nil {
			return err
		}
		found.References, err = resolvePageReferences(ctx, r, actor, t.WorkspaceID, t.attachmentOwner(), nil, found.Content.References())
		return err
	})
	if err != nil {
		return PageTemplateContent{}, err
	}
	return found, nil
}

// Download returns a link for the bytes of a file of the template with templateID. It fails as Content and as
// AttachmentUsecase.Download do.
func (uc PageTemplateUsecase) Download(ctx context.Context, actor Actor, workspaceID, templateID, id string, place *PagePlace) (AttachmentDownload, error) {
	if uc.Attachments.Files == nil {
		return AttachmentDownload{}, Unavailable
	}
	var a Attachment
	err := uc.Repo.WithPageTemplateSnapshot(ctx, func(r PageTemplateSnapshot) error {
		t, err := readablePageTemplate(ctx, r, actor, workspaceID, templateID, place)
		if err != nil {
			return err
		}
		a, err = completeAttachment(ctx, r, t.WorkspaceID, t.attachmentOwner(), id)
		return err
	})
	if err != nil {
		return AttachmentDownload{}, err
	}
	return uc.Attachments.signDownload(ctx, a)
}

// requireManagedPageTemplate returns nil when the actor may change t now.
func requireManagedPageTemplate(ctx context.Context, w PageTemplateWriter, actor Actor, t PageTemplate) error {
	scopeID := t.WorkspaceID
	var project Project
	if t.ProjectID != "" {
		scopeID = t.ProjectID
		var err error
		if project, err = w.Project(ctx, t.WorkspaceID, t.ProjectID); err != nil {
			return err
		}
	}
	state, err := w.ActorAccess(ctx, actor, t.WorkspaceID, scopeID)
	switch {
	case err != nil:
		return err
	case t.ProjectID != "" && !state.Decide(actor.UserID, scopeID).Reaches():
		return NotFound
	case !state.managesPageTemplate(actor.UserID, t):
		return Forbidden
	}
	// The zero Project is active.
	return project.requireActive()
}

// contentOfPage returns the present content of the page with id for the template, with what ShareFiles
// has to store. It returns UnknownTemplatePage unless the actor may view the page.
func (uc PageTemplateUsecase) contentOfPage(ctx context.Context, w PageTemplateWriter, actor Actor, t PageTemplate, id string) (PageNode, []Attachment, error) {
	page, _, err := RequirePage(ctx, w, actor, t.WorkspaceID, id)
	if errors.Is(err, NotFound) {
		return PageNode{}, nil, UnknownTemplatePage
	}
	if err != nil {
		return PageNode{}, nil, err
	}
	read, err := uc.Contents.Read(ctx, w, page.ID)
	if err != nil {
		return PageNode{}, nil, err
	}
	return copyAttachments(ctx, w, actor, t.WorkspaceID, read.Content, page.attachmentOwner(), t.attachmentOwner())
}

// Create adds t, whose ID does not count, with a copy of what is on the page with pageID, or empty
// without one. It returns ChoiceLimit, and UnknownTemplatePage for a page that the actor may not view.
func (uc PageTemplateUsecase) Create(ctx context.Context, actor Actor, workspaceID string, t PageTemplate, pageID string) (_ PageTemplate, err error) {
	t.ProjectID, pageID = strings.ToLower(t.ProjectID), strings.ToLower(pageID)
	event := AuditEvent{Action: AuditPageTemplateCreate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"name": t.Name}}
	if t.ProjectID != "" {
		event.Details["project_id"] = t.ProjectID
	}
	if pageID != "" {
		event.Details["page_id"] = pageID
	}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	id, err := uuid.NewV7()
	if err != nil {
		return PageTemplate{}, err
	}
	t.ID = id.String()
	var saved PageTemplate
	err = uc.Repo.WithPageTemplateTransaction(ctx, func(w PageTemplateWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		t.WorkspaceID = workspace.ID
		if err := requireManagedPageTemplate(ctx, w, actor, t); err != nil {
			return err
		}
		count, err := w.CountPageTemplates(ctx, workspace.ID, t.ProjectID)
		if err != nil {
			return err
		}
		if count >= maxPageTemplates {
			return ChoiceLimit
		}
		content, files := PageNode{Type: pageRoot}, []Attachment(nil)
		if pageID != "" {
			if content, files, err = uc.contentOfPage(ctx, w, actor, t, pageID); err != nil {
				return err
			}
		}
		if err := w.InsertPageTemplate(ctx, t, content); err != nil {
			return err
		}
		if err := w.ShareFiles(ctx, files); err != nil {
			return err
		}
		saved, err = w.PageTemplate(ctx, workspace.ID, t.ID)
		return err
	})
	if err != nil {
		return PageTemplate{}, err
	}
	event.Details["template_id"] = saved.ID
	return saved, nil
}

// PageTemplatePatch holds the changes of a template. Nil leaves a field as it is.
type PageTemplatePatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From              time.Time
	Name, Description *string
	// PageID names the page whose present content replaces that of the template, and Content is another
	// one. At most one of them is set. Content can only bring files that the template has.
	PageID  *string
	Content *PageNode
}

// details lists the changes that patch requests for the audit trail.
func (patch PageTemplatePatch) details(templateID string) map[string]any {
	details := map[string]any{"template_id": templateID}
	if patch.Name != nil {
		details["name"] = *patch.Name
	}
	if patch.Description != nil {
		details["description_changed"] = true
	}
	if patch.PageID != nil {
		details["page_id"] = strings.ToLower(*patch.PageID)
	}
	if patch.PageID != nil || patch.Content != nil {
		details["content_changed"] = true
	}
	return details
}

// requireTemplateContent returns UnreadableTemplateContent or OversizedTemplateContent for a content
// that no page can have.
func (uc PageTemplateUsecase) requireTemplateContent(content PageNode) error {
	if content.Validate() != nil {
		return UnreadableTemplateContent
	}
	doc := uc.Contents.Open()
	if _, err := doc.Replace(content); err != nil {
		return err
	}
	if len(doc.State()) > uc.Contents.MaxBytes {
		return OversizedTemplateContent
	}
	return nil
}

// Update applies patch to the template with id. It returns AmbiguousTemplateContent,
// PageTemplateChanged when the template is no longer as the patch started from, UnknownTemplatePage as
// Create does, UnreadableTemplateContent and OversizedTemplateContent.
func (uc PageTemplateUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch PageTemplatePatch) (_ PageTemplate, err error) {
	id = strings.ToLower(id)
	event := AuditEvent{Action: AuditPageTemplateUpdate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: patch.details(id)}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved PageTemplate
	err = uc.manage(ctx, actor, workspaceID, id, func(w PageTemplateWriter, t PageTemplate) error {
		if patch.PageID != nil && patch.Content != nil {
			return AmbiguousTemplateContent
		}
		if !sameRevision(patch.From, t.UpdatedAt) {
			return PageTemplateChanged
		}
		replace(&t.Name, patch.Name)
		replace(&t.Description, patch.Description)
		content, files := patch.Content, []Attachment(nil)
		if content != nil {
			if err := uc.requireTemplateContent(*content); err != nil {
				return err
			}
		}
		if patch.PageID != nil {
			copied, shared, err := uc.contentOfPage(ctx, w, actor, t, strings.ToLower(*patch.PageID))
			if err != nil {
				return err
			}
			content, files = &copied, shared
		}
		if err := w.UpdatePageTemplate(ctx, t, content); err != nil {
			return err
		}
		if content != nil {
			var used []string
			for _, ref := range content.References() {
				if ref.Kind == AttachmentReference {
					used = append(used, ref.ID)
				}
			}
			if err := w.KeepAttachments(ctx, t.WorkspaceID, t.attachmentOwner(), used); err != nil {
				return err
			}
			if err := w.ShareFiles(ctx, files); err != nil {
				return err
			}
		}
		saved, err = w.PageTemplate(ctx, t.WorkspaceID, t.ID)
		return err
	})
	if err != nil {
		return PageTemplate{}, err
	}
	return saved, nil
}

// Delete removes the template with id. The pages that came from it stay.
func (uc PageTemplateUsecase) Delete(ctx context.Context, actor Actor, workspaceID, id string) (err error) {
	id = strings.ToLower(id)
	event := AuditEvent{Action: AuditPageTemplateDelete, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"template_id": id}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.manage(ctx, actor, workspaceID, id, func(w PageTemplateWriter, t PageTemplate) error {
		event.Details["name"] = t.Name
		return w.DeletePageTemplate(ctx, t)
	})
}

// manage runs change on the template with id, with the workspace locked, if the actor may change it.
func (uc PageTemplateUsecase) manage(ctx context.Context, actor Actor, workspaceID, id string, change func(PageTemplateWriter, PageTemplate) error) error {
	return uc.Repo.WithPageTemplateTransaction(ctx, func(w PageTemplateWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		t, err := w.PageTemplate(ctx, workspace.ID, id)
		if err != nil {
			return err
		}
		if err := requireManagedPageTemplate(ctx, w, actor, t); err != nil {
			return err
		}
		return change(w, t)
	})
}

// pageStarter writes the content of a new page from a template.
type pageStarter interface {
	pageTemplateReader
	PageUpdateWriter
	attachmentSharer
}

// startFromTemplate gives the new page, which is stored and in a place where the actor may create pages,
// a copy of what is on the template with id. It returns UnknownPageTemplate for one that the place does not
// offer, and OversizedPageTemplate.
func (c PageContents) startFromTemplate(ctx context.Context, w pageStarter, actor Actor, page Page, id string) error {
	t, err := w.PageTemplate(ctx, page.WorkspaceID, id)
	if errors.Is(err, NotFound) || err == nil && !t.offers(page.ProjectID) {
		return UnknownPageTemplate
	}
	if err != nil {
		return err
	}
	content, err := w.PageTemplateContent(ctx, t.ID)
	if err != nil {
		return err
	}
	content, files, err := copyAttachments(ctx, w, actor, page.WorkspaceID, content, t.attachmentOwner(), page.attachmentOwner())
	if err != nil {
		return err
	}
	if err := w.ShareFiles(ctx, files); err != nil {
		return err
	}
	_, err = c.Write(ctx, w, page, content)
	if errors.Is(err, ErrPageTooLarge) {
		return OversizedPageTemplate
	}
	return err
}
