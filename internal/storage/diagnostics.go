package storage

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/service/s3"

	"grindstone/internal/biz"
	"grindstone/internal/conf"
)

// NewDiagnostics builds the diagnostics that the API and the storage command share.
func NewDiagnostics(cfg *conf.Config, logger *slog.Logger, usage biz.StorageUsageReader) biz.StorageDiagnosticsUsecase {
	diagnostics := biz.StorageDiagnosticsUsecase{Usage: usage, Logger: logger}
	if cfg.ValidateStorage() != nil {
		return diagnostics
	}
	diagnostics.Store = New(cfg)
	diagnostics.Limits = biz.FileLimits{MaxFileBytes: cfg.StorageMaxFileBytes, WorkspaceQuotaBytes: cfg.StorageWorkspaceQuotaBytes}
	return diagnostics
}

// Check implements biz.StorageChecker. It asks for the bucket at the address of the server and
// says nothing about the one for browsers.
func (s *Store) Check(ctx context.Context) (biz.StorageStatus, error) {
	// The status is that of this moment, so a second attempt would only delay it.
	once := func(o *s3.Options) { o.RetryMaxAttempts = 1 }
	_, err := s.server.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: &s.bucket}, once)
	if err == nil {
		return biz.StorageReady, nil
	}
	cause := fmt.Errorf("check bucket: %w", withoutURL(err))
	status := statusOf(err)
	if status == 0 || status == http.StatusTooManyRequests || status >= http.StatusInternalServerError {
		return biz.StorageUnreachable, cause
	}
	return biz.StorageMisconfigured, cause
}
