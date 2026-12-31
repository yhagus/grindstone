//go:build unix

package browser_test

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"grindstone/internal/biz"
	"grindstone/internal/conf"
	"grindstone/tests/support"
)

// Exhaust one job per language through the same failing consumer as tests/queue.
// Leave two other jobs handed off but unclaimed. The browser uses a healthy
// worker so a retry has a visible effect through GET /roles.
func (a *app) serveJobs(t *testing.T, g group) site {
	fixture := *a
	fixture.server = filepath.Join(t.TempDir(), "server")
	a.run(t, "go", "build", "-tags", "eventfixture", "-o", fixture.server, "./cmd/server")
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	state := support.OpenState(t, cfg)
	key, err := hex.DecodeString(os.Getenv("OUTBOX_ENCRYPTION_KEY"))
	if err != nil {
		t.Fatal(err)
	}
	outbox, err := biz.NewOutbox(key)
	if err != nil {
		t.Fatal(err)
	}
	var log buffer
	failing := start(t, &log, []string{"EVENT_FIXTURE=fail"}, fixture.server, "worker")
	for _, language := range []string{"en", "id"} {
		id, err := outbox.Record(t.Context(), state, biz.OutboxMessage{Kind: "fixture_account_created", Payload: []byte("private-" + language)})
		if err != nil {
			t.Fatal(err)
		}
		support.Poll(t, 45*time.Second, "job failure", func() bool {
			e, _ := state.OutboxEvent(t, id)
			if e.State == "pending" {
				state.MakeOutboxDue(t, id)
			}
			return e.State == "failed"
		})
	}
	failing.stop(t)
	state.QueueJob(t, "11111111-1234-4567-a123-123456789012")
	state.QueueJob(t, "22222222-1234-4567-a123-123456789012")
	return fixture.serveStatic(t, g)
}
