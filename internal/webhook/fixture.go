//go:build webhookfixture

package webhook

import "os"

// Only the tagged feature build can reach the exact test receiver.
func init() { fixture = os.Getenv("WEBHOOK_FIXTURE") }
