package biz

import (
	"context"
	"log/slog"
	"time"
)

// StorageStatus tells whether the server can use the object storage.
type StorageStatus string

const (
	// StorageReady is a store that answers and shows its bucket for the keys of the server.
	StorageReady StorageStatus = "ready"
	// StorageUnreachable is a store that gives no answer, or says that it cannot work now.
	StorageUnreachable StorageStatus = "unreachable"
	// StorageMisconfigured is a store that answers, but refuses the keys or lacks the bucket.
	StorageMisconfigured StorageStatus = "misconfigured"
	// StorageNotConfigured is an installation without the keys of a store.
	StorageNotConfigured StorageStatus = "not_configured"
)

// largestWorkspaces is how many workspaces the diagnostics name.
const largestWorkspaces = 10

// FileTotal counts files and adds up their sizes.
type FileTotal struct{ Files, Bytes int64 }

// WorkspaceUsage is what the files of a workspace take of its quota.
type WorkspaceUsage struct {
	ID, Name  string
	UsedBytes int64
}

// ProjectUsage attributes occupied space once for each project using a file.
type ProjectUsage struct {
	WorkspaceID, WorkspaceName, Identifier string
	UsedBytes                              int64
}

// StorageUsage is what the records say about the files of all workspaces.
type StorageUsage struct {
	// Complete counts confirmed files, also those without an owner.
	Complete FileTotal
	// Pending counts uploads whose reservation still runs.
	Pending FileTotal
	// Reclaimable counts the files that UnusedFileReader finds.
	Reclaimable       FileTotal
	Abandoned, Failed FileTotal
	ExpiredExports    int64
	Projects          []ProjectUsage
	// Largest holds the workspaces that use most, the largest first.
	Largest []WorkspaceUsage
}

// StorageUsageReader adds up the records of files.
type StorageUsageReader interface {
	filePolicyReader
	// StorageUsage returns the usage at the moment at, with the files that are unused by
	// expiredBefore and up to largest workspaces.
	StorageUsage(ctx context.Context, at, expiredBefore time.Time, largest int) (StorageUsage, error)
}

// StorageChecker asks the object storage whether it works.
type StorageChecker interface {
	// Check asks once and reads no file. The error is the cause of any status but
	// StorageReady. It holds no key and no link.
	Check(ctx context.Context) (StorageStatus, error)
}

// StorageDiagnosis is the state of the object storage without anything about single files.
type StorageDiagnosis struct {
	Status    StorageStatus
	CheckedAt time.Time
	Usage     StorageUsage
	// Limits is nil in an installation without object storage.
	Limits *FileLimits
}

// StorageDiagnosticsUsecase tells how the object storage is doing.
type StorageDiagnosticsUsecase struct {
	Usage StorageUsageReader
	// Store is nil in an installation without object storage.
	Store  StorageChecker
	Limits FileLimits
	// Logger receives why the store is not ready.
	Logger *slog.Logger
}

// Diagnose reads the usage and asks the store, for a few seconds at most. A store that is not
// ready is a status and no error.
func (uc StorageDiagnosticsUsecase) Diagnose(ctx context.Context) (StorageDiagnosis, error) {
	now := time.Now().UTC()
	usage, err := uc.Usage.StorageUsage(ctx, now, now.Add(-reservationMargin), largestWorkspaces)
	if err != nil {
		return StorageDiagnosis{}, err
	}
	if uc.Store == nil {
		return StorageDiagnosis{Status: StorageNotConfigured, CheckedAt: now, Usage: usage}, nil
	}
	uc.Limits, err = uc.Usage.FileLimits(ctx, uc.Limits)
	if err != nil {
		return StorageDiagnosis{}, err
	}
	checkCtx, cancel := context.WithTimeout(ctx, storageAnswerTimeout)
	defer cancel()
	status, cause := uc.Store.Check(checkCtx)
	if cause != nil {
		uc.Logger.ErrorContext(ctx, "object storage failed", "status", status, "error", cause)
	}
	return StorageDiagnosis{Status: status, CheckedAt: now, Usage: usage, Limits: &uc.Limits}, nil
}

type filePolicyReader interface {
	FileLimits(ctx context.Context, defaults FileLimits) (FileLimits, error)
}

type StorageControls struct {
	Repo interface {
		SaveFileLimits(context.Context, FileLimits) error
	}
	Audit      *Auditor
	Configured bool
	Cleaner    FileCleaner
}

// Update replaces the upload policy for future reservations only.
func (c StorageControls) Update(ctx context.Context, limits FileLimits) (err error) {
	defer func() { c.Audit.Result(ctx, AuditEvent{TargetType: "installation", Action: "storage.update"}, err) }()
	if !c.Configured {
		return Unavailable
	}
	return c.Repo.SaveFileLimits(ctx, limits)
}

// QueueCleanup schedules the same checks as the periodic worker.
func (c StorageControls) QueueCleanup(ctx context.Context) (err error) {
	defer func() { c.Audit.Result(ctx, AuditEvent{TargetType: "installation", Action: "storage.cleanup"}, err) }()
	if !c.Configured {
		return Unavailable
	}
	return c.Cleaner.enqueue(ctx)
}
