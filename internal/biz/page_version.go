package biz

import (
	"context"
	"errors"
	"reflect"
	"time"

	"github.com/google/uuid"
)

// PageVersionKind says how a PageVersion came about.
type PageVersionKind string

const (
	// AutomaticPageVersion is one that nobody named.
	AutomaticPageVersion PageVersionKind = "automatic"
	// NamedPageVersion is one that has a name.
	NamedPageVersion PageVersionKind = "named"
	// RestoredPageVersion repeats an earlier one, with a name or without.
	RestoredPageVersion PageVersionKind = "restored"
	// RecoveredPageVersion holds what people wrote where a restoration had removed the block, see PageRecovery.
	RecoveredPageVersion PageVersionKind = "recovered"
)

// PageVersion is an earlier state of a page, or the present one, which people can compare and restore.
// It holds the content itself, so nothing that happens to the document changes it.
type PageVersion struct {
	ID string
	// Revision is that of the page when it had the content. A recovered version was never on the page. It
	// has the revision with which the last edit in it arrived.
	Revision  int64
	Recovered bool
	// Name is empty for a version without one, which the cleanup removes at ExpiresAt. That is nil
	// while the version is the latest.
	Name      string
	ExpiresAt *time.Time
	// Authors wrote on the page since the version before, by name, or what was recovered. Deleted
	// accounts are left out.
	Authors   []PageVersionAuthor
	CreatedAt time.Time
	// RestoredFrom is nil unless the version repeats another.
	RestoredFrom *PageVersionSource
}

// Kind returns how v came about.
func (v PageVersion) Kind() PageVersionKind {
	switch {
	case v.Recovered:
		return RecoveredPageVersion
	case v.RestoredFrom != nil:
		return RestoredPageVersion
	case v.Name != "":
		return NamedPageVersion
	}
	return AutomaticPageVersion
}

// PageVersionAuthor is somebody who wrote on a page.
type PageVersionAuthor struct{ ID, Name string }

// PageVersionSource names the version that was restored. ID is empty once that is gone.
type PageVersionSource struct {
	ID        string
	CreatedAt time.Time
}

// NewPageVersion is a version to store.
type NewPageVersion struct {
	ID, Name  string
	Content   PageContent
	CreatedAt time.Time
	// RestoredFrom is the version that it repeats, and RestoredBy the user who asked for that. They are
	// the author then. Otherwise RestoredFrom is nil and the authors are those of the edits that
	// no version has.
	RestoredFrom *PageVersion
	RestoredBy   string
}

// PageVersionReader reads the versions of pages.
type PageVersionReader interface {
	// PageVersions returns limit of the versions of the page after offset, the latest first, and
	// how many there are.
	PageVersions(ctx context.Context, pageID string, offset, limit int) ([]PageVersion, int, error)
	// PageVersion returns the version with id of the page and its content, or NotFound.
	PageVersion(ctx context.Context, pageID, id string) (PageVersion, PageNode, error)
	// PageVersionRetention returns how many days the workspace keeps versions without a name.
	PageVersionRetention(ctx context.Context, workspaceID string) (days int, err error)
}

// PageVersionKeeperWriter adds versions of one page inside a transaction. Call its methods with the
// document of the page locked.
type PageVersionKeeperWriter interface {
	PageUpdateReader
	PageVersionReader
	// LatestPageVersion returns the ID of the latest version of the page, empty without one. That is never a
	// recovered one.
	LatestPageVersion(ctx context.Context, pageID string) (id string, err error)
	// AddPageVersion stores v as the latest version of the page. The retention of the one before begins.
	AddPageVersion(ctx context.Context, pageID string, v NewPageVersion) error
	// MarkPageVersioned stores that the latest version holds what the page has at the revision.
	MarkPageVersioned(ctx context.Context, pageID string, revision int64) error
}

// PageVersionWriter changes the versions of a page inside one transaction.
type PageVersionWriter interface {
	workspaceLocker
	PageAccessReader
	ProjectReader
	PageUpdateWriter
	PageVersionKeeperWriter
	// RenamePageVersion stores the name of the version, or takes it away when name is empty. Its retention
	// begins then, unless it is the latest. Call it with the document of the page locked.
	RenamePageVersion(ctx context.Context, pageID, id, name string) error
	// DeletePageVersion removes the version. Call it with the document of the page locked.
	DeletePageVersion(ctx context.Context, pageID, id string) error
	// SetPageVersionRetention stores how many days the workspace keeps versions without a name.
	SetPageVersionRetention(ctx context.Context, workspaceID string, days int) error
}

// PageVersionSnapshot reads the versions of pages and what decides access to them at one moment.
type PageVersionSnapshot interface {
	PageReferenceReader
	PageUpdateReader
	PageVersionReader
}

// PageVersionRepo stores the versions of pages.
type PageVersionRepo interface {
	WithPageVersionSnapshot(context.Context, func(PageVersionSnapshot) error) error
	WithPageVersionTransaction(context.Context, func(PageVersionWriter) error) error
}

// PageVersionUsecase shows and changes the versions of pages. Whoever may view a page may read all of its
// versions. Naming, renaming and restoring need EditPage, and deleting DeletePage, because nothing brings a
// version back. It fails as RequirePage does, with NotFound for a version that the page does not have, and a
// change in an archived project with ProjectArchived.
type PageVersionUsecase struct {
	Repo     PageVersionRepo
	Contents PageContents
	Audit    *Auditor
}

// read runs fn for the page that the actor may view.
func (uc PageVersionUsecase) read(ctx context.Context, actor Actor, workspaceID, pageID string, fn func(PageVersionSnapshot, Page) error) error {
	return uc.Repo.WithPageVersionSnapshot(ctx, func(r PageVersionSnapshot) error {
		page, _, err := RequirePage(ctx, r, actor, workspaceID, pageID)
		if err != nil {
			return err
		}
		return fn(r, page)
	})
}

// Versions returns limit of the versions of the page after offset, the latest first, and how many
// there are.
func (uc PageVersionUsecase) Versions(ctx context.Context, actor Actor, workspaceID, pageID string, offset, limit int) (versions []PageVersion, total int, err error) {
	err = uc.read(ctx, actor, workspaceID, pageID, func(r PageVersionSnapshot, page Page) (err error) {
		versions, total, err = r.PageVersions(ctx, page.ID, offset, limit)
		return err
	})
	return versions, total, err
}

// PageVersionContent is a version with what was on the page.
type PageVersionContent struct {
	Version PageVersion
	Content PageNode
	// References are what the content refers to, as the actor may know it now.
	References []ResolvedPageReference
}

// Version returns the version with id and its content.
func (uc PageVersionUsecase) Version(ctx context.Context, actor Actor, workspaceID, pageID, id string) (found PageVersionContent, err error) {
	err = uc.read(ctx, actor, workspaceID, pageID, func(r PageVersionSnapshot, page Page) (err error) {
		if found.Version, found.Content, err = r.PageVersion(ctx, page.ID, id); err != nil {
			return err
		}
		found.References, err = resolvePageReferences(ctx, r, actor, page.WorkspaceID, page.attachmentOwner(), &page, found.Content.References())
		return err
	})
	return found, err
}

// PageVersionComparison is what changed between a version and a later state of a page.
type PageVersionComparison struct {
	From PageVersion
	// To is nil for the page as it is now.
	To *PageVersion
	// Revision is that of the later state.
	Revision int64
	// References are what either state refers to, each once, as the actor may know it now.
	References []ResolvedPageReference
	PageComparison
}

// Compare returns what changed from the version with the ID from to the one with the ID to, or to the page as
// it is now when to is empty.
func (uc PageVersionUsecase) Compare(ctx context.Context, actor Actor, workspaceID, pageID, from, to string) (PageVersionComparison, error) {
	var c PageVersionComparison
	var before, after PageNode
	err := uc.read(ctx, actor, workspaceID, pageID, func(r PageVersionSnapshot, page Page) (err error) {
		if c.From, before, err = r.PageVersion(ctx, page.ID, from); err != nil {
			return err
		}
		if to == "" {
			current, err := uc.Contents.Read(ctx, r, page.ID)
			if err != nil {
				return err
			}
			c.Revision, after = current.Revision, current.Content
		} else {
			version, content, err := r.PageVersion(ctx, page.ID, to)
			if err != nil {
				return err
			}
			c.To, c.Revision, after = &version, version.Revision, content
		}
		both := PageNode{Content: []PageNode{before, after}}
		c.References, err = resolvePageReferences(ctx, r, actor, page.WorkspaceID, page.attachmentOwner(), &page, both.References())
		return err
	})
	if err != nil {
		return PageVersionComparison{}, err
	}
	// Outside the snapshot, so that no connection waits for it.
	c.PageComparison = ComparePages(before, after)
	return c, nil
}

// change runs apply for the page with its document locked, and records it. apply returns the version that it
// is about.
func (uc PageVersionUsecase) change(ctx context.Context, actor Actor, workspaceID, pageID, permission string, action AuditAction, details map[string]any,
	apply func(PageVersionWriter, Page) (PageVersion, error),
) (version PageVersion, err error) {
	details["page_id"] = pageKeyID(pageID)
	event := AuditEvent{Action: action, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	err = uc.Repo.WithPageVersionTransaction(ctx, func(w PageVersionWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		page, _, err := RequirePage(ctx, w, actor, workspace.ID, pageID, permission)
		if err != nil {
			return err
		}
		details["project_id"] = page.ProjectID
		if err := requireActiveProject(ctx, w, workspace.ID, page.ProjectID); err != nil {
			return err
		}
		if _, err := w.LockPageDocument(ctx, page); err != nil {
			return err
		}
		version, err = apply(w, page)
		return err
	})
	if err != nil {
		return PageVersion{}, err
	}
	details["version_id"], details["revision"] = version.ID, version.Revision
	return version, nil
}

// Name gives what is on the page now the name, with every edit that was stored before. The latest version
// gets it when it holds the same, and a new one otherwise. Name returns PageVersionNamed when that version
// has another name already, and the version itself when it has this one.
func (uc PageVersionUsecase) Name(ctx context.Context, actor Actor, workspaceID, pageID, name string) (PageVersion, error) {
	return uc.change(ctx, actor, workspaceID, pageID, EditPage, AuditPageVersionCreate, map[string]any{}, func(w PageVersionWriter, page Page) (PageVersion, error) {
		current, err := uc.Contents.Read(ctx, w, page.ID)
		if err != nil {
			return PageVersion{}, err
		}
		version, _, err := keepPageVersion(ctx, w, page.ID, current, name)
		if err != nil || version.Name == name {
			return version, err
		}
		if version.Name != "" {
			return PageVersion{}, PageVersionNamed
		}
		return rename(ctx, w, page.ID, version.ID, name)
	})
}

func rename(ctx context.Context, w PageVersionWriter, pageID, id, name string) (PageVersion, error) {
	if err := w.RenamePageVersion(ctx, pageID, id, name); err != nil {
		return PageVersion{}, err
	}
	version, _, err := w.PageVersion(ctx, pageID, id)
	return version, err
}

// Rename gives the version with id another name, or none when name is empty.
func (uc PageVersionUsecase) Rename(ctx context.Context, actor Actor, workspaceID, pageID, id, name string) (PageVersion, error) {
	return uc.change(ctx, actor, workspaceID, pageID, EditPage, AuditPageVersionRename, map[string]any{"version_id": pageKeyID(id)}, func(w PageVersionWriter, page Page) (PageVersion, error) {
		version, _, err := w.PageVersion(ctx, page.ID, id)
		if err != nil || version.Name == name {
			return version, err
		}
		return rename(ctx, w, page.ID, version.ID, name)
	})
}

// Delete removes the version with id for good. The page stays as it is.
func (uc PageVersionUsecase) Delete(ctx context.Context, actor Actor, workspaceID, pageID, id string) error {
	_, err := uc.change(ctx, actor, workspaceID, pageID, DeletePage, AuditPageVersionDelete, map[string]any{"version_id": pageKeyID(id)}, func(w PageVersionWriter, page Page) (PageVersion, error) {
		version, _, err := w.PageVersion(ctx, page.ID, id)
		if err != nil {
			return PageVersion{}, err
		}
		return version, w.DeletePageVersion(ctx, page.ID, version.ID)
	})
	return err
}

// Restore makes the content of the version with id that of the page, as one more change that everybody who
// has the page open receives. It returns the new version that holds it. What was there stays as the version
// before, with every edit that was stored until then.
//
// from is the revision of the page that the actor decided on. When it is not nil and the page has another one,
// Restore returns PageChanged. A page that has the content already stays as it is, whatever from is, so a
// repeated request does nothing. Restore returns the version that the first one made then, or else the one
// with id. It returns PageVersionUnusable for content that the page cannot hold any more.
func (uc PageVersionUsecase) Restore(ctx context.Context, actor Actor, workspaceID, pageID, id string, from *int64) (PageVersion, error) {
	return uc.change(ctx, actor, workspaceID, pageID, EditPage, AuditPageVersionRestore, map[string]any{"restored_id": pageKeyID(id)}, func(w PageVersionWriter, page Page) (PageVersion, error) {
		chosen, content, err := w.PageVersion(ctx, page.ID, id)
		if err != nil {
			return PageVersion{}, err
		}
		current, err := uc.Contents.Read(ctx, w, page.ID)
		if err != nil {
			return PageVersion{}, err
		}
		if reflect.DeepEqual(current.Content, content) {
			return restored(ctx, w, page.ID, chosen)
		}
		if from != nil && *from != current.Revision {
			return PageVersion{}, PageChanged
		}
		if _, _, err := keepPageVersion(ctx, w, page.ID, current, ""); err != nil {
			return PageVersion{}, err
		}
		written, err := uc.Contents.Write(ctx, w, page, content)
		if errors.Is(err, ErrInvalidPageContent) || errors.Is(err, ErrPageTooLarge) {
			return PageVersion{}, PageVersionUnusable
		}
		if err != nil {
			return PageVersion{}, err
		}
		return addPageVersion(ctx, w, page.ID, NewPageVersion{Content: written, RestoredFrom: &chosen, RestoredBy: actor.UserID})
	})
}

// restored returns the latest version when it repeats chosen, and chosen otherwise.
func restored(ctx context.Context, w PageVersionKeeperWriter, pageID string, chosen PageVersion) (PageVersion, error) {
	id, err := w.LatestPageVersion(ctx, pageID)
	if err != nil || id == "" {
		return chosen, err
	}
	latest, _, err := w.PageVersion(ctx, pageID, id)
	if err != nil || latest.RestoredFrom == nil || latest.RestoredFrom.ID != chosen.ID {
		return chosen, err
	}
	return latest, nil
}

// keepPageVersion returns the version that holds content, which is what the page has now. When the latest one
// does not, it adds one with the name and reports so. Call it with the document of the page locked.
func keepPageVersion(ctx context.Context, w PageVersionKeeperWriter, pageID string, content PageContent, name string) (version PageVersion, added bool, err error) {
	id, err := w.LatestPageVersion(ctx, pageID)
	if err != nil {
		return PageVersion{}, false, err
	}
	if id != "" {
		latest, held, err := w.PageVersion(ctx, pageID, id)
		if err != nil {
			return PageVersion{}, false, err
		}
		if latest.Revision == content.Revision || reflect.DeepEqual(held, content.Content) {
			return latest, false, w.MarkPageVersioned(ctx, pageID, content.Revision)
		}
	}
	version, err = addPageVersion(ctx, w, pageID, NewPageVersion{Name: name, Content: content})
	return version, true, err
}

// addPageVersion stores v with a new ID and returns it.
func addPageVersion(ctx context.Context, w PageVersionKeeperWriter, pageID string, v NewPageVersion) (PageVersion, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return PageVersion{}, err
	}
	v.ID, v.CreatedAt = id.String(), time.Now().UTC()
	if err := w.AddPageVersion(ctx, pageID, v); err != nil {
		return PageVersion{}, err
	}
	if err := w.MarkPageVersioned(ctx, pageID, v.Content.Revision); err != nil {
		return PageVersion{}, err
	}
	version, _, err := w.PageVersion(ctx, pageID, v.ID)
	return version, err
}

// Retention returns to a member how many days the workspace keeps versions without a name.
func (uc PageVersionUsecase) Retention(ctx context.Context, userID, workspaceID string) (days int, err error) {
	err = uc.Repo.WithPageVersionSnapshot(ctx, func(r PageVersionSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, userID)
		if err != nil {
			return err
		}
		days, err = r.PageVersionRetention(ctx, workspace.ID)
		return err
	})
	return days, err
}

// SetRetention makes the workspace keep versions without a name for days, also those that exist. It needs
// UpdateWorkspace in the whole workspace.
func (uc PageVersionUsecase) SetRetention(ctx context.Context, actor Actor, workspaceID string, days int) (err error) {
	event := AuditEvent{Action: AuditPageVersionSettingsUpdate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"retention_days": days}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.Repo.WithPageVersionTransaction(ctx, func(w PageVersionWriter) error {
		workspace, err := lockWorkspaceFor(ctx, w, actor, workspaceID, UpdateWorkspace)
		if err != nil {
			return err
		}
		return w.SetPageVersionRetention(ctx, workspace.ID, days)
	})
}
