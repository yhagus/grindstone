package biz

import (
	"context"
	"errors"
)

// PageDocument is one replica of the content of a page that several people edit at the same time.
// Replicas exchange updates, and those with the same updates have the same content. It is not
// safe for concurrent use. After an error from Load, Apply or Replace it may hold a part of
// what was refused: discard it.
type PageDocument interface {
	// Load adds an update that is stored.
	Load(update []byte) error
	// Apply adds an update from outside. It returns an error that wraps ErrMalformedUpdate for
	// anything else, and ErrMissingUpdates when the update builds on others that the document
	// lacks. It does not check the content.
	Apply(update []byte) (PageEdit, error)
	// Replace changes the content to a valid one. It leaves the blocks at the top alone that stay
	// the same, so that cursors and concurrent edits there survive.
	Replace(content PageNode) (PageEdit, error)
	// Vector tells another replica which updates the document has, and Missing returns what a
	// replica with that vector lacks. Missing wraps ErrMalformedUpdate for any other bytes.
	Vector() []byte
	Missing(vector []byte) ([]byte, error)
	// State returns the whole document as one update, without what was deleted.
	State() []byte
	// Content returns what an editor shows. The error wraps ErrInvalidPageContent when that is
	// not even a tree of nodes. PageNode.Validate checks the rest.
	Content() (PageNode, error)
	// Anchors returns what follows everything between two positions, one for each piece of text and
	// each node without content there. Positions count as in PageSpan.
	Anchors(from, to int) ([]PageAnchor, error)
	// Spans returns where the anchors are now, without those whose block is gone or that the document
	// does not know. One whose text alone is gone has an empty span.
	Spans(anchors []PageAnchor) []PageSpan
	// Mentions returns the nodes that mention somebody.
	Mentions() []PageMention
}

// PageEdit is what a change added to a PageDocument.
type PageEdit struct {
	// Update brings another replica to the same state. It is nil when nothing changed.
	Update []byte
	// Clients are the IDs of the replicas that wrote the new content. A deletion names none.
	Clients []uint64
	// Buried is set by PageDocument.Apply when a part of the new content is gone at once: somebody had
	// deleted its place, or the edit deletes it itself.
	Buried bool
	// Removed is set by PageDocument.Replace when blocks went away, with what others write in them later.
	Removed bool
}

var (
	// ErrMalformedUpdate is wrapped by the error for bytes that are no update.
	ErrMalformedUpdate = errors.New("malformed page update")
	// ErrMissingUpdates is returned for an update that builds on others.
	ErrMissingUpdates = errors.New("page update builds on missing updates")
	// ErrPageTooLarge is returned for a change that makes a page larger than PageContents.MaxBytes.
	ErrPageTooLarge = errors.New("page too large")
	// errForeignClient is returned for an edit under the client ID of somebody else.
	errForeignClient = errors.New("client ID of another author")
)

// PageUpdate is a stored update that brings a document from any earlier revision to Revision.
type PageUpdate struct {
	Revision int64
	Body     []byte
	// AuthorID is the user who made it, and empty for the application. Only
	// PageUpdateWriter.AddPageUpdate cares: the next version of the page names them.
	AuthorID string
}

// PageUpdateReader reads the stored documents of pages.
type PageUpdateReader interface {
	// PageUpdates returns what the document of the page got after the revision, in order. The
	// first can be a snapshot of everything up to its revision. Nothing is stored for a page
	// that nobody wrote on.
	PageUpdates(ctx context.Context, pageID string, after int64) ([]PageUpdate, error)
}

// PageUpdateWriter changes the stored document of a page inside one transaction.
type PageUpdateWriter interface {
	PageUpdateReader
	// LockPageDocument returns the revision of the document, 0 when nobody wrote on the page.
	// Nobody else changes it until the transaction ends. Lock the workspace first.
	LockPageDocument(ctx context.Context, page Page) (revision int64, err error)
	// ClaimPageClients reserves the client IDs on the page for the user for good, or for the
	// application when userID is empty. It reports false when one belongs to somebody else. Call
	// it with the document locked.
	ClaimPageClients(ctx context.Context, pageID, userID string, clients []uint64) (bool, error)
	// AddPageUpdate stores the next update and announces it to every replica of the API once
	// the transaction is committed. Call it with the document locked.
	AddPageUpdate(ctx context.Context, pageID string, u PageUpdate) error
	// AddPageReplacement stores what PageRecoverer needs. Call it with the document locked.
	AddPageReplacement(ctx context.Context, pageID string, r PageReplacement) error
}

// PageContentSnapshot reads the content of pages and what decides access to it at one moment.
type PageContentSnapshot interface {
	PageReferenceReader
	ProjectReader
	PageUpdateReader
	// ViewsPage reports whether the actor may view the page, in one query that is the same for a
	// page that they may not view and for one that does not exist.
	ViewsPage(ctx context.Context, actor Actor, workspaceID, pageID string) (bool, error)
	// LiveSessions is that of LiveRepo.
	LiveSessions(ctx context.Context, sessions []LiveSession) ([]LiveSession, error)
	// Preferences returns what the user chose, or the defaults.
	Preferences(ctx context.Context, userID string) (Preferences, error)
	// PageClients returns to whom those of the client IDs belong that somebody claimed on the
	// page. The user is empty for the application and for a deleted account.
	PageClients(ctx context.Context, pageID string, clients []uint64) (map[uint64]string, error)
}

// PageContentWriter changes the content of a page inside one transaction.
type PageContentWriter interface {
	workspaceLocker
	PageAccessReader
	ProjectReader
	PageUpdateWriter
	PageRecoverer
	// LockAuthor is LockStaff for somebody who edits a page. Two edits of one user wait for each
	// other, so that these cannot put off the end of the session or of the account by overlapping.
	LockAuthor(ctx context.Context, id string) (eligible bool, err error)
	// ShareSession reports whether the session can go on under its identity, and keeps it from
	// ending until the transaction ends. Call it after LockAuthor.
	ShareSession(ctx context.Context, session LiveSession) (bool, error)
	// ShareWorkspace keeps the workspace as LockWorkspace found it, without keeping others from
	// doing the same. It waits for whoever called LockWorkspace before. A transaction must not call
	// LockWorkspace afterwards.
	ShareWorkspace(ctx context.Context, id string) error
}

// PageContentRepo stores the content of pages.
type PageContentRepo interface {
	WithPageContentSnapshot(context.Context, func(PageContentSnapshot) error) error
	WithPageContentTransaction(context.Context, func(PageContentWriter) error) error
}

// PageContent is the content of a page at one revision. Every stored change adds one to the
// revision, and a page that nobody wrote on has revision 0.
type PageContent struct {
	Revision int64
	Content  PageNode
}

// PageContents is how the application reads and writes what is on a page, besides the people who
// have it open.
type PageContents struct {
	// Open returns an empty document.
	Open func() PageDocument
	// Recover returns what was lost of an update that arrived after the replacement, and nothing when the
	// replacement took nothing of it away. earlier returns the other updates since the replacement, on which
	// the late one can build.
	Recover func(r PageReplacement, late PageUpdate, earlier func() ([]PageUpdate, error)) (PageRecovery, error)
	// MaxBytes limits PageDocument.State.
	MaxBytes int
}

// load returns the stored document of the page and its revision.
func (c PageContents) load(ctx context.Context, r PageUpdateReader, pageID string) (PageDocument, int64, error) {
	updates, err := r.PageUpdates(ctx, pageID, 0)
	if err != nil {
		return nil, 0, err
	}
	doc, revision := c.Open(), int64(0)
	for _, u := range updates {
		if err := doc.Load(u.Body); err != nil {
			return nil, 0, err
		}
		revision = u.Revision
	}
	return doc, revision, nil
}

// Read returns the current content of the page. Call it after RequirePage, in the same snapshot
// or transaction. It includes everything that an editor was told is stored.
func (c PageContents) Read(ctx context.Context, r PageUpdateReader, pageID string) (PageContent, error) {
	doc, revision, err := c.load(ctx, r, pageID)
	if err != nil {
		return PageContent{}, err
	}
	content, err := doc.Content()
	return PageContent{Revision: revision, Content: content}, err
}

// Write makes content that of the page, as one more change after those that are stored. Everybody
// who has the page open receives it once the transaction is committed, and it is merged with what
// they write meanwhile. What they write in a block that the change removes becomes a version of
// its own, see PageRecovery. Content that the page has already changes nothing.
//
// Call Write in a transaction after LockForChange and after RequirePage returned page. It
// returns an error that wraps ErrInvalidPageContent for content that no editor shows, and
// ErrPageTooLarge.
func (c PageContents) Write(ctx context.Context, w PageUpdateWriter, page Page, content PageNode) (PageContent, error) {
	if err := content.Validate(); err != nil {
		return PageContent{}, err
	}
	if _, err := w.LockPageDocument(ctx, page); err != nil {
		return PageContent{}, err
	}
	doc, revision, err := c.load(ctx, w, page.ID)
	if err != nil {
		return PageContent{}, err
	}
	before := doc.State()
	edit, err := doc.Replace(content)
	if err != nil {
		return PageContent{}, err
	}
	if edit.Update != nil {
		if len(doc.State()) > c.MaxBytes {
			return PageContent{}, ErrPageTooLarge
		}
		if unused, err := w.ClaimPageClients(ctx, page.ID, "", edit.Clients); err != nil {
			return PageContent{}, err
		} else if !unused {
			// Drawn at random, so only by the rarest accident. The caller can try again.
			return PageContent{}, errForeignClient
		}
		revision++
		if err := w.AddPageUpdate(ctx, page.ID, PageUpdate{Revision: revision, Body: edit.Update}); err != nil {
			return PageContent{}, err
		}
		if edit.Removed {
			if err := w.AddPageReplacement(ctx, page.ID, PageReplacement{Revision: revision, Before: before, Change: edit.Update}); err != nil {
				return PageContent{}, err
			}
		}
	}
	saved, err := doc.Content()
	return PageContent{Revision: revision, Content: saved}, err
}

// PageContentUsecase shows what is on a page to those who may view it.
type PageContentUsecase struct {
	Repo     PageContentRepo
	Contents PageContents
}

// Content returns the current content of the page with id. It fails as RequirePage does.
func (uc PageContentUsecase) Content(ctx context.Context, actor Actor, workspaceID, id string) (content PageContent, err error) {
	err = uc.Repo.WithPageContentSnapshot(ctx, func(r PageContentSnapshot) error {
		page, _, err := RequirePage(ctx, r, actor, workspaceID, id)
		if err != nil {
			return err
		}
		content, err = uc.Contents.Read(ctx, r, page.ID)
		return err
	})
	return content, err
}

// References returns what the current content of the page with id refers to, as the actor may know it
// now, with the revision of the content. It fails as RequirePage does.
func (uc PageContentUsecase) References(ctx context.Context, actor Actor, workspaceID, id string) (references []ResolvedPageReference, revision int64, err error) {
	err = uc.Repo.WithPageContentSnapshot(ctx, func(r PageContentSnapshot) error {
		page, _, err := RequirePage(ctx, r, actor, workspaceID, id)
		if err != nil {
			return err
		}
		content, err := uc.Contents.Read(ctx, r, page.ID)
		if err != nil {
			return err
		}
		revision = content.Revision
		references, err = resolvePageReferences(ctx, r, actor, page.WorkspaceID, page.attachmentOwner(), &page, content.Content.References())
		return err
	})
	return references, revision, err
}
