package biz

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// PageVersionPolicy says when a page with new edits gets an automatic version: when the oldest edit that no
// version has is older than After, or before when there are AfterEdits of them.
type PageVersionPolicy struct {
	After      time.Duration
	AfterEdits int
}

// UnversionedPage is how far the versions of a page go.
type UnversionedPage struct {
	WorkspaceID string
	// Edits is how many no version has. Since is when the first of them was stored, and nil without one.
	Edits int64
	Since *time.Time
}

// due reports whether the page needs a version at now.
func (p PageVersionPolicy) due(u UnversionedPage, now time.Time) bool {
	return u.Since != nil && (!now.Before(u.Since.Add(p.After)) || u.Edits >= int64(p.AfterEdits))
}

// PageVersionUpkeepWriter keeps the versions of one page up to date inside a transaction, in nobody's name.
type PageVersionUpkeepWriter interface {
	PageVersionKeeperWriter
	// LockUnversionedPage locks the document of the page, without locking the workspace. It returns NotFound
	// when there is none.
	LockUnversionedPage(ctx context.Context, pageID string) (UnversionedPage, error)
	// DeleteExpiredPageVersions removes the versions of the page whose retention is over at now, and returns
	// how many. It also removes each PageReplacement that is older than the retention.
	DeleteExpiredPageVersions(ctx context.Context, pageID string, now time.Time) (int, error)
	// AnnouncePageVersions tells those who have the page open that its versions changed. The writer cannot
	// know the workspace by itself, because nobody locked it.
	AnnouncePageVersions(ctx context.Context, workspaceID, pageID string)
}

// PageVersionUpkeepRepo stores what the PageVersionKeeper does.
type PageVersionUpkeepRepo interface {
	// PagesForVersions returns up to limit IDs of pages that need a version by the policy at now or have expired
	// ones, in order and after the ID after, which is empty at first.
	PagesForVersions(ctx context.Context, policy PageVersionPolicy, now time.Time, after string, limit int) ([]string, error)
	WithPageVersionUpkeep(context.Context, func(PageVersionUpkeepWriter) error) error
}

// PageVersionQueue hands the ID of a page to background workers.
type PageVersionQueue interface {
	EnqueuePageVersions(ctx context.Context, pageID string) error
}

// PageVersionDispatcher hands the pages to the queue that need a version or have expired ones. Like
// TrashCleaner it keeps no record of that.
type PageVersionDispatcher struct {
	Repo     PageVersionUpkeepRepo
	Queue    PageVersionQueue
	Policy   PageVersionPolicy
	Interval time.Duration
	Logger   *slog.Logger
}

// Run looks for such pages every Interval until ctx is done, then returns nil.
func (d *PageVersionDispatcher) Run(ctx context.Context) error {
	ticker := time.NewTicker(d.Interval)
	defer ticker.Stop()
	for {
		if err := d.enqueue(ctx, time.Now().UTC()); err != nil && ctx.Err() == nil {
			d.Logger.Warn("upkeep of page versions failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (d *PageVersionDispatcher) enqueue(ctx context.Context, now time.Time) error {
	after := ""
	for {
		ids, err := d.Repo.PagesForVersions(ctx, d.Policy, now, after, unsettledBatch)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if err := d.Queue.EnqueuePageVersions(ctx, id); err != nil {
				return err
			}
		}
		if len(ids) < unsettledBatch {
			return nil
		}
		after = ids[len(ids)-1]
	}
}

// PageVersionJob names the work of PageVersionKeeper for a JobRecorder. Its outcomes are kept (a new
// version, perhaps with expired ones removed), expired, skipped (nothing to do) and error.
const PageVersionJob = "page_versions"

// PageVersionKeeper makes automatic versions of pages and removes those whose retention is over. It never
// changes what is on a page.
type PageVersionKeeper struct {
	Repo     PageVersionUpkeepRepo
	Contents PageContents
	Policy   PageVersionPolicy
	Logger   *slog.Logger
	Jobs     JobRecorder // Optional.
}

// Keep does so for the page. It looks again what there is to do, so it can run any number of times and at
// once with other workers, while people write on the page.
func (k *PageVersionKeeper) Keep(ctx context.Context, pageID string) error {
	started, outcome := time.Now(), "error"
	if k.Jobs != nil {
		defer func() { k.Jobs.RecordJob(ctx, PageVersionJob, outcome, time.Since(started)) }()
	}
	kept, expired := false, 0
	err := k.Repo.WithPageVersionUpkeep(ctx, func(w PageVersionUpkeepWriter) error {
		page, err := w.LockUnversionedPage(ctx, pageID)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		if k.Policy.due(page, now) {
			current, err := k.Contents.Read(ctx, w, pageID)
			if err != nil {
				return err
			}
			if _, kept, err = keepPageVersion(ctx, w, pageID, current, ""); err != nil {
				return err
			}
		}
		if expired, err = w.DeleteExpiredPageVersions(ctx, pageID, now); err != nil {
			return err
		}
		if kept || expired > 0 {
			w.AnnouncePageVersions(ctx, page.WorkspaceID, pageID)
		}
		return nil
	})
	if err != nil && !errors.Is(err, NotFound) { // The page was purged meanwhile.
		return err
	}
	outcome = "skipped"
	if expired > 0 {
		outcome = "expired"
		k.Logger.InfoContext(ctx, "expired page versions removed", "page_id", pageID, "versions", expired)
	}
	if kept {
		outcome = "kept"
	}
	return nil
}
