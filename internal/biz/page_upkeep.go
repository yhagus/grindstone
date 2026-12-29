package biz

import (
	"context"
	"errors"
	"log/slog"
	"reflect"
	"time"
)

// unsettledBatch is how many pages the PageKeeper reads at once.
const unsettledBatch = 100

// StoredPageDocument is the document of a page as it is stored.
type StoredPageDocument struct {
	// SnapshotRevision is that of the first update when it is a snapshot, and 0 without one.
	SnapshotRevision int64
	Updates          []PageUpdate
}

// PageUpkeepRepo stores what follows from the documents of pages.
type PageUpkeepRepo interface {
	// UnsettledPages returns up to limit IDs of pages with updates that SettlePage has not
	// covered, in order and after the ID after, which is empty at first.
	UnsettledPages(ctx context.Context, after string, limit int) ([]string, error)
	// StoredPageDocument returns the document at one moment, without updates for a page that is
	// gone.
	StoredPageDocument(ctx context.Context, pageID string) (StoredPageDocument, error)
	// CompactPage replaces the snapshot with the revision former and the updates up to that of
	// snapshot. It reports false, and changes nothing, when somebody else replaced that
	// snapshot meanwhile. Later updates stay as they are.
	CompactPage(ctx context.Context, pageID string, former int64, snapshot PageUpdate) (bool, error)
	// SettlePage stores the text of the page, and has follow change what else depends on the content in the same
	// transaction. It does neither when the page is gone or was settled at that revision or a later one.
	SettlePage(ctx context.Context, page SettledPage, follow func(w PageSettler, workspaceID string) error) error
}

// PageUpkeepQueue hands the ID of a page to background workers.
type PageUpkeepQueue interface {
	EnqueuePageUpkeep(ctx context.Context, pageID string) error
}

// PageKeeper hands pages with new updates to the queue. Like TrashCleaner it keeps no record of
// that: a lost task only delays the upkeep until the next round, and a repeated one is harmless.
type PageKeeper struct {
	Repo     PageUpkeepRepo
	Queue    PageUpkeepQueue
	Interval time.Duration
	Logger   *slog.Logger
}

// Run looks for such pages every Interval until ctx is done, then returns nil.
func (k *PageKeeper) Run(ctx context.Context) error {
	ticker := time.NewTicker(k.Interval)
	defer ticker.Stop()
	for {
		if err := k.enqueue(ctx); err != nil && ctx.Err() == nil {
			k.Logger.Warn("page upkeep failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (k *PageKeeper) enqueue(ctx context.Context) error {
	after := ""
	for {
		ids, err := k.Repo.UnsettledPages(ctx, after, unsettledBatch)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if err := k.Queue.EnqueuePageUpkeep(ctx, id); err != nil {
				return err
			}
		}
		if len(ids) < unsettledBatch {
			return nil
		}
		after = ids[len(ids)-1]
	}
}

// PageUpkeepJob names the work of PageUpkeep for a JobRecorder. Its outcomes are settled, compacted,
// skipped (nothing to do) and error.
const PageUpkeepJob = "page_upkeep"

// PageUpkeep brings the text for searches up to date, tells people of new mentions, follows the passages
// to which discussions refer, and joins the updates of a page once there are many.
type PageUpkeep struct {
	Repo     PageUpkeepRepo
	Contents PageContents
	// CompactAfter is how many updates a page gathers before they become a snapshot. It happens
	// before when they take more than PageContents.MaxBytes.
	CompactAfter int
	// Outbox records who is mentioned.
	Outbox *Outbox
	Logger *slog.Logger
	Jobs   JobRecorder // Optional.
}

// Settle does so for the page. It can run any number of times, at once with other workers and
// while people write on the page.
func (u *PageUpkeep) Settle(ctx context.Context, pageID string) error {
	started, outcome := time.Now(), "error"
	if u.Jobs != nil {
		defer func() { u.Jobs.RecordJob(ctx, PageUpkeepJob, outcome, time.Since(started)) }()
	}
	stored, err := u.Repo.StoredPageDocument(ctx, pageID)
	if err != nil {
		return err
	}
	if len(stored.Updates) == 0 {
		outcome = "skipped"
		return nil
	}
	doc, pending, bytes := u.Contents.Open(), 0, 0
	for _, update := range stored.Updates {
		if err := doc.Load(update.Body); err != nil {
			return err
		}
		if update.Revision > stored.SnapshotRevision {
			pending++
			bytes += len(update.Body)
		}
	}
	content, err := doc.Content()
	if err != nil {
		return err
	}
	done := "settled"
	revision := stored.Updates[len(stored.Updates)-1].Revision
	if pending >= u.CompactAfter || bytes > u.Contents.MaxBytes {
		compacted, err := u.compact(ctx, pageID, stored.SnapshotRevision, PageUpdate{Revision: revision, Body: doc.State()}, content)
		if err != nil {
			return err
		}
		if compacted {
			done = "compacted"
			u.Logger.InfoContext(ctx, "page updates compacted", "page_id", pageID, "updates", pending)
		}
	}
	mentions, open := doc.Mentions(), openPage{doc: doc, revision: revision, text: content.textWithPositions()}
	err = u.Repo.SettlePage(ctx, SettledPage{ID: pageID, Revision: revision, Text: content.PlainText()}, func(w PageSettler, workspaceID string) error {
		if err := u.announceMentions(ctx, w, workspaceID, pageID, mentions); err != nil {
			return err
		}
		return followPassages(ctx, w, open, pageID)
	})
	if err != nil {
		return err
	}
	outcome = done
	return nil
}

// compact stores the snapshot once it is certain that it holds the same content.
func (u *PageUpkeep) compact(ctx context.Context, pageID string, former int64, snapshot PageUpdate, content PageNode) (bool, error) {
	rebuilt := u.Contents.Open()
	if err := rebuilt.Load(snapshot.Body); err != nil {
		return false, err
	}
	got, err := rebuilt.Content()
	if err != nil {
		return false, err
	}
	if !reflect.DeepEqual(got, content) {
		return false, errors.New("the snapshot of the page has another content than its updates")
	}
	return u.Repo.CompactPage(ctx, pageID, former, snapshot)
}
