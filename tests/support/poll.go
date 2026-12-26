package support

import (
	"testing"
	"time"
)

// Poll waits until done reports true and fails t after limit. what completes
// "waited for", such as "a ready API".
func Poll(t *testing.T, limit time.Duration, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(limit); !done(); time.Sleep(100 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("waited %v for %s", limit, what)
		}
	}
}
