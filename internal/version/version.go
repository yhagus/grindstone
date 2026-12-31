// Package version identifies the application build in diagnostics and backups.
package version

// Application is set by release builds with -ldflags '-X grindstone/internal/version.Application=...'.
var Application = "dev"
