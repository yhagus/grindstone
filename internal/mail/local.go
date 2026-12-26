package mail

import (
	"context"
	"fmt"

	"grindstone/internal/biz"
)

// LocalSender stands in for a mail server in local mail mode. It refuses every
// event at once, so the log reports the mail and its content is erased instead
// of going out late when a mail server is configured.
type LocalSender struct{}

// Send returns an error that wraps biz.ErrUndeliverable.
func (LocalSender) Send(_ context.Context, e biz.OutboxEvent) error {
	return fmt.Errorf("no mail server for %s mail, MAIL_MODE=local: %w", e.Kind, biz.ErrUndeliverable)
}
