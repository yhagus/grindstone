package biz

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	// unusedBatch is how many unused files the cleaner reads at once.
	unusedBatch = 100
	// reservationMargin is how long the cleanup leaves an expired reservation alone. The link
	// of a cancelled or refused upload works for up to uploadLinkLifetime longer, and nothing
	// but the record tells soon that what it writes has no use. The minute is for clocks that
	// differ a little. A confirmation that was in time commits well within the margin too, so
	// it never waits for the storage with its workspace locked.
	reservationMargin = uploadLinkLifetime + time.Minute
	// cleanupCallTimeout bounds each request to the storage, so a store that does not answer
	// holds up neither a record nor the other work of the worker for long.
	cleanupCallTimeout = 10 * time.Second
	// exportOrphanAge is how old the file of an export has to be at least before it counts as
	// lost. A generator stores it before it records it, both within DeliveryTimeout. The
	// rest is for clocks that differ a little.
	exportOrphanAge = DeliveryTimeout + 30*time.Second
	// intakeAbandonAge is how long the author of an intake request has to send its files and
	// submit it.
	intakeAbandonAge = 24 * time.Hour
)

// UnusedFileReader finds the files that nobody needs any more: those whose reservation
// ended by expiredBefore, and complete ones that nothing has.
type UnusedFileReader interface {
	// UnusedFiles returns up to limit IDs of them, in order and after the ID after, which is
	// empty at first.
	UnusedFiles(ctx context.Context, expiredBefore time.Time, after string, limit int) ([]string, error)
}

// FileCleanupRepo keeps the records that the cleanup of the storage decides by.
type FileCleanupRepo interface {
	// ReclaimFile deletes the file with id and its pending attachment after remove, if
	// UnusedFiles would still return it. It locks the file alone meanwhile, and leaves one that
	// somebody else has locked. It reports whether it deleted the file. An error of remove
	// leaves everything as it was.
	ReclaimFile(ctx context.Context, id string, expiredBefore time.Time, remove func(StoredFile) error) (bool, error)
	// PendingFiles returns those of ids that belong to files without a confirmation.
	PendingFiles(ctx context.Context, ids []string) ([]string, error)
	// NamedObjects returns those of keys that belong to complete files.
	NamedObjects(ctx context.Context, keys []string) ([]string, error)
	// DeleteUnsubmittedIntakeRequests deletes the intake requests from before createdBefore that
	// nobody submitted, so that nothing has their files any more. It leaves those that somebody
	// else has locked.
	DeleteUnsubmittedIntakeRequests(ctx context.Context, createdBefore time.Time) error
	// ExpiredExports returns up to limit exports whose time is over.
	ExpiredExports(ctx context.Context, limit int) ([]ExpiredExport, error)
	// DeleteExpiredExport deletes the record once its object is gone.
	DeleteExpiredExport(ctx context.Context, e ExpiredExport) error
	// NamedExports returns those of keys that belong to exports.
	NamedExports(ctx context.Context, keys []string) ([]string, error)
}

// ExpiredExport names a retained file which no longer accepts download requests.
type ExpiredExport struct {
	ID, ObjectKey string
	Timesheet     bool
}

// ListedObject is an object as a listing of the storage shows it.
type ListedObject struct {
	Key      string
	StoredAt time.Time
}

// ObjectCleaner lists and removes the objects of the storage.
type ObjectCleaner interface {
	// List returns a page of the objects whose keys start with prefix. page is empty at first
	// and then the former next, which is empty after the last page.
	List(ctx context.Context, prefix, page string) (objects []ListedObject, next string, err error)
	// Delete removes the object under key, if there is one.
	Delete(ctx context.Context, key string) error
}

// FileCleanupQueue hands the work of FileCleanup to background workers.
type FileCleanupQueue interface {
	EnqueueReclaim(ctx context.Context, fileID string) error
	EnqueueSweep(ctx context.Context) error
}

// FileCleaner hands unused files and the search for lost objects to the queue. Like
// TrashCleaner it keeps no record of that, because FileCleanup ignores repeated tasks.
type FileCleaner struct {
	Repo     UnusedFileReader
	Queue    FileCleanupQueue
	Interval time.Duration
	Logger   *slog.Logger
}

// Run looks for work every Interval until ctx is done, then returns nil.
func (c *FileCleaner) Run(ctx context.Context) error {
	repeat(ctx, c.Interval, c.Logger, "storage cleanup failed", c.enqueue)
	return nil
}

// enqueue runs one scheduling pass. The workers recheck eligibility before deleting.
func (c *FileCleaner) enqueue(ctx context.Context) error {
	before := time.Now().UTC().Add(-reservationMargin)
	unused := func(ctx context.Context, after string, limit int) ([]string, error) {
		return c.Repo.UnusedFiles(ctx, before, after, limit)
	}
	if err := handAll(ctx, unusedBatch, unused, c.Queue.EnqueueReclaim); err != nil {
		return err
	}
	return c.Queue.EnqueueSweep(ctx)
}

// The names of the work of FileCleanup for a JobRecorder.
const (
	// ReclaimJob ends as reclaimed, skipped (already gone, in use or taken) or error.
	ReclaimJob = "file_reclaim"
	// SweepJob ends as done or error.
	SweepJob = "storage_sweep"
)

// FileCleanup removes what the storage holds without a use. Its methods can run any number of
// times and at once with other workers. The queue or the next round of FileCleaner repeats
// what failed.
type FileCleanup struct {
	Repo  FileCleanupRepo
	Files ObjectCleaner
	// OrphanAge is how old an object without a record has to be. A confirmation copies the
	// bytes before it records them, so this must be longer than the deadline of its request. The
	// files of exports have exportOrphanAge instead.
	OrphanAge time.Duration
	Logger    *slog.Logger
	Jobs      JobRecorder // Optional.
}

// record tells Jobs about a finished job.
func (c *FileCleanup) record(ctx context.Context, job, outcome string, started time.Time) {
	if c.Jobs != nil {
		c.Jobs.RecordJob(ctx, job, outcome, time.Since(started))
	}
}

// Reclaim removes the bytes of the file with id and then its record, if it is still unused.
// The record goes last, so a complete file counts for the quota as long as its bytes can be
// there.
func (c *FileCleanup) Reclaim(ctx context.Context, id string) error {
	started, outcome := time.Now(), "error"
	defer func() { c.record(ctx, ReclaimJob, outcome, started) }()
	reclaimed, err := c.Repo.ReclaimFile(ctx, id, started.UTC().Add(-reservationMargin), func(f StoredFile) error {
		// The link of a complete file can have written the upload again.
		if err := c.remove(ctx, f.uploadKey()); err != nil {
			return err
		}
		if !f.complete() {
			return nil
		}
		return c.remove(ctx, f.ObjectKey)
	})
	if err != nil {
		return err
	}
	outcome = "skipped"
	if reclaimed {
		outcome = "reclaimed"
		c.Logger.InfoContext(ctx, "unused file reclaimed", "file_id", id)
	}
	return nil
}

func (c *FileCleanup) remove(ctx context.Context, key string) error {
	ctx, cancel := context.WithTimeout(ctx, cleanupCallTimeout)
	defer cancel()
	return c.Files.Delete(ctx, key)
}

// Sweep removes the intake requests that their authors gave up, whose files go in the next round, the
// exports that expired, and then the objects that are old enough
// and that no record names, such as the copy of a confirmation that crashed and the exports of
// somebody who left.
func (c *FileCleanup) Sweep(ctx context.Context) error {
	started, outcome, removed := time.Now(), "error", 0
	defer func() {
		c.record(ctx, SweepJob, outcome, started)
		if removed > 0 {
			c.Logger.InfoContext(ctx, "objects without a file removed", "count", removed)
		}
	}()
	if err := c.Repo.DeleteUnsubmittedIntakeRequests(ctx, started.UTC().Add(-intakeAbandonAge)); err != nil {
		return err
	}
	if err := c.removeExpiredExports(ctx); err != nil {
		return err
	}
	for _, area := range []struct {
		prefix string
		age    time.Duration
		// named returns those of the keys that have to stay.
		named func(ctx context.Context, keys []string) ([]string, error)
	}{{exportPrefix, exportOrphanAge, c.Repo.NamedExports}, {uploadPrefix, c.OrphanAge, c.pendingUploads}, {filePrefix, c.OrphanAge, c.Repo.NamedObjects}} {
		n, err := c.sweep(ctx, area.prefix, started.Add(-area.age), area.named)
		removed += n
		if err != nil {
			return err
		}
	}
	outcome = "done"
	return nil
}

// removeExpiredExports removes the files of the exports that expired and then their records.
func (c *FileCleanup) removeExpiredExports(ctx context.Context) error {
	for {
		expired, err := c.Repo.ExpiredExports(ctx, unusedBatch)
		if err != nil {
			return err
		}
		for _, e := range expired {
			if e.ObjectKey != "" {
				if err := c.remove(ctx, e.ObjectKey); err != nil {
					return err
				}
			}
			if err := c.Repo.DeleteExpiredExport(ctx, e); err != nil {
				return err
			}
		}
		if len(expired) < unusedBatch {
			return nil
		}
	}
}

// sweep is Sweep for the keys with prefix. It returns how many objects it removed, also with
// an error.
func (c *FileCleanup) sweep(ctx context.Context, prefix string, storedBefore time.Time, named func(context.Context, []string) ([]string, error)) (removed int, err error) {
	page := ""
	for {
		objects, next, err := c.list(ctx, prefix, page)
		if err != nil {
			return removed, err
		}
		var old []string
		for _, object := range objects {
			if object.StoredAt.Before(storedBefore) {
				old = append(old, object.Key)
			}
		}
		// The records are read after the listing, so they know every file of it.
		names, err := named(ctx, old)
		if err != nil {
			return removed, err
		}
		kept := make(map[string]bool, len(names))
		for _, key := range names {
			kept[key] = true
		}
		for _, key := range old {
			if kept[key] {
				continue
			}
			if err := c.remove(ctx, key); err != nil {
				return removed, err
			}
			removed++
		}
		if next == "" {
			return removed, nil
		}
		page = next
	}
}

func (c *FileCleanup) list(ctx context.Context, prefix, page string) ([]ListedObject, string, error) {
	ctx, cancel := context.WithTimeout(ctx, cleanupCallTimeout)
	defer cancel()
	return c.Files.List(ctx, prefix, page)
}

// pendingUploads returns those of the keys that a browser may still write for a confirmation.
// What a link writes after the confirmation has no use.
func (c *FileCleanup) pendingUploads(ctx context.Context, keys []string) ([]string, error) {
	var ids []string
	for _, key := range keys {
		if id := strings.TrimPrefix(key, uploadPrefix); len(id) == 36 && uuid.Validate(id) == nil {
			ids = append(ids, id)
		}
	}
	pending, err := c.Repo.PendingFiles(ctx, ids)
	if err != nil {
		return nil, err
	}
	named := make([]string, len(pending))
	for i, id := range pending {
		named[i] = StoredFile{ID: id}.uploadKey()
	}
	return named, nil
}
