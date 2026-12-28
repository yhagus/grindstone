package biz

import (
	"context"
	"log/slog"
	"time"
)

// StorageStatus tells whether the server can use the object storage.
type StorageStatus string

const (
	StorageReady StorageStatus = "ready"
	// StorageUnreachable is a store that gives no answer, or says that it cannot work now.
	StorageUnreachable StorageStatus = "unreachable"
	// StorageMisconfigured is a store that answers, but refuses the keys or lacks the bucket.
	StorageMisconfigured StorageStatus = "misconfigured"
	// StorageNotConfigured is an installation without the keys of a store.
	StorageNotConfigured StorageStatus = "not_configured"
)

const (
	// storageCheckTimeout keeps the diagnostics quick when the store does not answer.
	storageCheckTimeout = 3 * time.Second
	// largestWorkspaces is how many workspaces the diagnostics name.
	largestWorkspaces = 10
)

// FileTotal counts files and adds up their sizes.
type FileTotal struct{ Files, Bytes int64 }

// WorkspaceUsage is what the files of a workspace take of its quota.
type WorkspaceUsage struct {
	ID, Name  string
	UsedBytes int64
}

// StorageUsage is what the records say about the files of all workspaces.
type StorageUsage struct {
	// Complete counts confirmed files, also those without an owner.
	Complete FileTotal
	// Pending counts uploads whose reservation still runs.
	Pending FileTotal
	// Reclaimable counts the files that UnusedFileReader finds.
	Reclaimable FileTotal
	// Largest holds the workspaces that use most, the largest first.
	Largest []WorkspaceUsage
}

// StorageUsageReader adds up the records of files.
type StorageUsageReader interface {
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
	checkCtx, cancel := context.WithTimeout(ctx, storageCheckTimeout)
	defer cancel()
	status, cause := uc.Store.Check(checkCtx)
	if cause != nil {
		uc.Logger.ErrorContext(ctx, "object storage failed", "status", status, "error", cause)
	}
	return StorageDiagnosis{Status: status, CheckedAt: now, Usage: usage, Limits: &uc.Limits}, nil
}
