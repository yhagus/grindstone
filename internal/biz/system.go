package biz

import (
	"context"
	"time"
)

// SystemReader provides installation diagnostics without job payloads or audit details.
type SystemReader interface {
	OutboxBacklog(context.Context, time.Time) (OutboxBacklog, error)
	RecentAuditEvents(context.Context) ([]AuditEvent, error)
}
