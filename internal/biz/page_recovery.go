package biz

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// PageReplacement is a change with which the application removed blocks from a page, such as a restoration.
// Somebody who does not know of it yet can still write in those blocks. Yjs drops that without a word, and
// PageContents.Recover brings it back.
type PageReplacement struct {
	// Revision is the one that the change made.
	Revision int64
	// Before is the whole document just before the change, as one update, and Change is the update.
	Before, Change []byte
	// Late are the updates that were recovered so far, in order.
	Late []PageUpdate
	// VersionID is the version that gathers them. It is empty when a new one has to: there is none, or somebody
	// gave it a name or restored it, so it stays as it is.
	VersionID string
}

// PageRecovery is what a PageReplacement took away of an update that arrived after it.
type PageRecovery struct {
	// Added are the update and those before it that it needs. It is empty when nothing was taken away.
	Added []PageUpdate
	// Content is the page as it would be without the replacement: how it was before, with every
	// update that was recovered.
	Content PageNode
}

// RecoveredPageVersionEdit adds a late edit to a recovered version.
type RecoveredPageVersionEdit struct {
	// VersionID is that of PageReplacement, or a new one. Replacement is the revision of that.
	VersionID   string
	Replacement int64
	// Content is what the version has from now on, at the revision with which the edit arrived.
	Content  PageContent
	AuthorID string
	Added    []PageUpdate
	At       time.Time
}

// PageRecoverer keeps what people write in blocks that are gone. Call its methods with the document of the
// page locked.
type PageRecoverer interface {
	// PageReplacements returns those of the page that are not older than the retention of its versions, in order.
	PageReplacements(ctx context.Context, pageID string) ([]PageReplacement, error)
	// PageUpdatesSince returns the updates after the revision that no snapshot holds yet, in order.
	PageUpdatesSince(ctx context.Context, pageID string, revision int64) ([]PageUpdate, error)
	// RecoverPageEdit stores e. The retention of the version begins again.
	RecoverPageEdit(ctx context.Context, page Page, e RecoveredPageVersionEdit) error
}

// recover keeps what replacements took away of an update that is about to be stored. It returns
// ErrPageTooLarge when people wrote more into blocks of one replacement than a page can hold, and an error that
// wraps ErrInvalidPageContent for content that the page would not have taken before it either.
func (c PageContents) recover(ctx context.Context, w PageRecoverer, page Page, late PageUpdate) error {
	replacements, err := w.PageReplacements(ctx, page.ID)
	if err != nil {
		return err
	}
	for _, r := range replacements {
		found, err := c.Recover(r, late, func() ([]PageUpdate, error) { return w.PageUpdatesSince(ctx, page.ID, r.Revision) })
		if err != nil {
			return err
		}
		if len(found.Added) == 0 {
			continue
		}
		if err := found.Content.Validate(); err != nil {
			return err
		}
		size := 0
		for _, updates := range [][]PageUpdate{r.Late, found.Added} {
			for _, u := range updates {
				size += len(u.Body)
			}
		}
		if size > c.MaxBytes {
			return ErrPageTooLarge
		}
		if r.VersionID == "" {
			id, err := uuid.NewV7()
			if err != nil {
				return err
			}
			r.VersionID = id.String()
		}
		err = w.RecoverPageEdit(ctx, page, RecoveredPageVersionEdit{VersionID: r.VersionID, Replacement: r.Revision, Added: found.Added,
			Content: PageContent{Revision: late.Revision, Content: found.Content}, AuthorID: late.AuthorID, At: time.Now().UTC()})
		if err != nil {
			return err
		}
	}
	return nil
}
