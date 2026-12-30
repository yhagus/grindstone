package data

import (
	"context"
	"strings"

	"grindstone/internal/biz"
)

// FileLimits applies the installation override without changing the lifetime of a reservation.
func (s *Store) FileLimits(ctx context.Context, defaults biz.FileLimits) (biz.FileLimits, error) {
	var row struct {
		MaxFileBytes, WorkspaceQuotaBytes int64
		Types                             string
	}
	err := s.db.WithContext(ctx).Table("installation_settings").
		Select("max_file_bytes, workspace_quota_bytes, array_to_string(allowed_types, ',') AS types").Take(&row).Error
	if row.MaxFileBytes != 0 {
		defaults.MaxFileBytes = row.MaxFileBytes
		defaults.WorkspaceQuotaBytes = row.WorkspaceQuotaBytes
		defaults.AllowedTypes = strings.Split(row.Types, ",")
	}
	return defaults, err
}

func (w workspaceWriter) FileLimits(ctx context.Context, defaults biz.FileLimits) (biz.FileLimits, error) {
	return (&Store{db: w.tx}).FileLimits(ctx, defaults)
}

func (s *Store) SaveFileLimits(ctx context.Context, limits biz.FileLimits) error {
	return s.db.WithContext(ctx).Exec("UPDATE installation_settings SET max_file_bytes = ?, workspace_quota_bytes = ?, allowed_types = string_to_array(?, ',')",
		limits.MaxFileBytes, limits.WorkspaceQuotaBytes, strings.Join(limits.AllowedTypes, ",")).Error
}
