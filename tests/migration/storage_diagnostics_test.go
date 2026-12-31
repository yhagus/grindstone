package migration_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

// diagnostics reads what an Administrator learns about the storage, in a fixed order and
// without the time of the check, which has to be now.
func (a identityAdmin) diagnostics(t *testing.T) string {
	t.Helper()
	b, _ := apiHTTP(t, a.base, "GET", "storage/diagnostics", "", a.token, 200, "")
	reply := decoded[map[string]any](t, b)
	checkedAt, err := time.Parse(time.RFC3339, fmt.Sprint(reply["checkedAt"]))
	if err != nil || time.Since(checkedAt).Abs() > time.Minute {
		t.Errorf("checkedAt is %v, want now", reply["checkedAt"])
	}
	delete(reply, "checkedAt")
	sorted, err := json.Marshal(reply)
	if err != nil {
		t.Fatal(err)
	}
	return string(sorted)
}

// TestStorageDiagnostics has an installation of its own, because the diagnostics are about all
// workspaces.
func TestStorageDiagnostics(t *testing.T) {
	startUpgrade(t, "admin@example.test", adminPassword)
	for _, target := range []string{"db-migrate", "db-seed"} {
		if out, err := exec.CommandContext(t.Context(), "make", target).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", target, err, out)
		}
	}
	store := startStorage(t)
	gate := newStorageGate(t, store)
	t.Setenv("STORAGE_ALLOWED_TYPES", "text/plain")
	t.Setenv("STORAGE_MAX_FILE_MB", "1")
	t.Setenv("STORAGE_WORKSPACE_QUOTA_MB", "2")
	t.Setenv("STORAGE_CLEANUP_INTERVAL", "24h")
	command := filepath.Join(t.TempDir(), "storage.exe")
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", command, "./cmd/storage").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}

	// said collects everything that the application tells an Administrator, an operator or
	// the log.
	var said strings.Builder
	statusCommand := func(t *testing.T, wantCode int, env ...string) string {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), command, "status")
		cmd.Env = append(os.Environ(), env...)
		var problems strings.Builder
		cmd.Stderr = &problems
		out, err := cmd.Output()
		code := 0
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			code = exit.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if code != wantCode {
			t.Errorf("storage status ends with %d, want %d\n%s%s", code, wantCode, out, problems.String())
		}
		said.Write(out)
		said.WriteString(problems.String())
		return string(out)
	}

	addr, _, stop := startServer(t, append([]string{"LOG_LEVEL=debug"}, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	requireReply := func(t *testing.T, want string) {
		t.Helper()
		got := a.diagnostics(t)
		said.WriteString(got)
		if got != want {
			t.Errorf("the diagnostics are\n%s\nwant\n%s", got, want)
		}
	}
	if got := statusCommand(t, 0); !strings.Contains(got, "Complete files: 0 (0 bytes)\n") {
		t.Errorf("an empty installation has %q, want no files", got)
	}

	s, other := a.newWorkplace(t, "measured", "SIZE"), a.newWorkplace(t, "larger", "MORE")
	item, purged := s.newItem(t, s.list.ID, "Confidential item", ""), s.newItem(t, s.list.ID, "Purged", "")
	complete := s.reserve(t, s.owner, item.ID, "confidential.txt", 5, 201, "")
	complete.send(t, "hello")
	s.confirm(t, s.owner, item.ID, complete.ID, 200, "")
	pending := s.reserve(t, s.owner, item.ID, "pending.txt", 700, 201, "")
	expired := s.reserve(t, s.owner, item.ID, "expired.txt", 900, 201, "")
	a.state.BackdateReservation(t, expired.ID, 2*time.Hour)
	s.attach(t, s.owner, purged.ID, "ownerless.txt", strings.Repeat("o", 60))
	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", purged.ID), 204, "")
	other.attach(t, other.owner, other.newItem(t, other.list.ID, "Ship", "").ID, "large.txt", strings.Repeat("l", 1000))

	// The files of 5, 60 and 1000 bytes are complete. Nobody needs those of 60 and 900.
	const usage = `"usage":{"abandoned":{"bytes":900,"files":1},"complete":{"bytes":1065,"files":3},"expiredExports":0,"failed":{"bytes":0,"files":0},"pending":{"bytes":700,"files":1},"reclaimable":{"bytes":960,"files":2}}`
	const limits = `"limits":{"allowedTypes":["text/plain"],"maxFileBytes":1048576,"workspaceQuotaBytes":2097152},`
	workspaces := fmt.Sprintf(`"workspaces":[{"id":%q,"name":%q,"usedBytes":1000},{"id":%q,"name":%q,"usedBytes":765}]`, other.w.ID, other.w.Name, s.w.ID, s.w.Name)
	projects := fmt.Sprintf(`"projects":[{"identifier":"MORE","usedBytes":1000,"workspaceId":%q,"workspaceName":%q},{"identifier":"SIZE","usedBytes":705,"workspaceId":%q,"workspaceName":%q}],`, other.w.ID, other.w.Name, s.w.ID, s.w.Name)
	reply := func(status string) string {
		return `{` + limits + projects + `"status":"` + status + `",` + usage + `,` + workspaces + `}`
	}
	report := func(status string) string {
		return "Storage: " + status + `
Complete files: 3 (1065 bytes)
Pending uploads: 1 (700 bytes)
Reclaimable files: 2 (960 bytes)
Largest file allowed: 1048576 bytes
Quota per workspace: 2097152 bytes
Usage by workspace:
  ` + other.w.ID + ` 1000 bytes "` + other.w.Name + `"
  ` + s.w.ID + ` 765 bytes "` + s.w.Name + `"
`
	}
	requireReport := func(t *testing.T, status string, wantCode int, env ...string) {
		t.Helper()
		if got, want := statusCommand(t, wantCode, env...), report(status); got != want {
			t.Errorf("storage status prints\n%s\nwant\n%s", got, want)
		}
	}

	t.Run("a store that works", func(t *testing.T) {
		requireReply(t, reply("ready"))
		requireReport(t, "ready", 0)
	})
	t.Run("who may ask", func(t *testing.T) {
		apiHTTP(t, a.base, "GET", "storage/diagnostics", "", "", 401, "AUTH_UNAUTHENTICATED")
		apiHTTP(t, a.base, "GET", "storage/diagnostics", "", s.owner, 403, "AUTH_FORBIDDEN")
		b, _ := apiHTTP(t, a.base, "POST", "roles", `{"name":"accounts","permissions":["users:read"]}`, a.token, 201, "")
		a.create(t, "without-storage", decoded[support.StoredRole](t, b).ID)
		apiHTTP(t, a.base, "GET", "storage/diagnostics", "", a.signIn(t, "without-storage").AccessToken, 403, "AUTH_FORBIDDEN")
		b, _ = apiHTTP(t, a.base, "POST", "roles", `{"name":"storage","permissions":["storage:read"]}`, a.token, 201, "")
		a.create(t, "with-storage", decoded[support.StoredRole](t, b).ID)
		apiHTTP(t, a.base, "GET", "storage/diagnostics", "", a.signIn(t, "with-storage").AccessToken, 200, "")
	})
	t.Run("the files stay with the members", func(t *testing.T) {
		path := s.path("work-items/" + item.ID + "/attachments")
		apiHTTP(t, a.base, "GET", path, "", a.token, 403, "AUTH_FORBIDDEN")
		a.create(t, "stranger")
		apiHTTP(t, a.base, "GET", path, "", a.signIn(t, "stranger").AccessToken, 404, "NOT_FOUND")
	})
	t.Run("an outage", func(t *testing.T) {
		gate.shut()
		defer gate.open()
		requireReply(t, reply("unreachable"))
		requireReport(t, "unreachable", 1)
	})
	t.Run("a store that does not answer", func(t *testing.T) {
		arrived, resume := gate.hold(t, func(r *http.Request) bool { return true })
		started := time.Now()
		requireReply(t, reply("unreachable"))
		if took := time.Since(started); took > 6*time.Second {
			t.Errorf("the diagnostics took %s, want a few seconds", took)
		}
		<-arrived
		resume()
	})
	t.Run("the return of the store", func(t *testing.T) {
		requireReply(t, reply("ready"))
		requireReport(t, "ready", 0)
	})
	t.Run("every workspace using storage", func(t *testing.T) {
		var last workplace
		for i := range 9 {
			next := a.newWorkplace(t, fmt.Sprintf("small-%d", i), fmt.Sprintf("SMALL%d", i))
			next.reserve(t, next.owner, next.newItem(t, next.list.ID, "Ship", "").ID, "small.txt", 100-i, 201, "")
			last = next
		}
		got := decoded[struct {
			Workspaces []struct {
				ID        string
				UsedBytes int
			}
		}](t, []byte(a.diagnostics(t))).Workspaces
		if len(got) != 11 || got[0].ID != other.w.ID || got[1].ID != s.w.ID || got[10].ID != last.w.ID || got[10].UsedBytes != 92 {
			t.Errorf("the workspaces are %v, want all eleven in descending order down to 92 bytes", got)
		}
	})
	said.WriteString(stop())

	// The other servers see eleven workspaces, so only the status is compared.
	const wrongKey = "0b7d3e9f1a5c8246d0e7b3f9a1c5d8240e6b7f93"
	for _, installation := range []struct {
		name, status string
		hasLimits    bool
		env          []string
	}{
		{"wrong keys", "misconfigured", true, []string{"STORAGE_SECRET_KEY=" + wrongKey}},
		{"a missing bucket", "misconfigured", true, []string{"STORAGE_BUCKET=nowhere"}},
		{"no keys", "not_configured", false, []string{"STORAGE_ACCESS_KEY=", "STORAGE_SECRET_KEY="}},
	} {
		t.Run(installation.name, func(t *testing.T) {
			addr, _, stop := startServer(t, append(installation.env, generousLimits...)...)
			b := newRoleAdmin(t, addr)
			body := b.diagnostics(t)
			got := decoded[struct {
				Status string
				Limits *struct{ MaxFileBytes int64 }
				Usage  struct{ Complete struct{ Files, Bytes int64 } }
			}](t, []byte(body))
			if got.Status != installation.status || (got.Limits != nil) != installation.hasLimits || got.Usage.Complete.Files != 3 || got.Usage.Complete.Bytes != 1065 {
				t.Errorf("the diagnostics are %s, want %s with 3 complete files of 1065 bytes and limits = %t", body, installation.status, installation.hasLimits)
			}
			out := statusCommand(t, 1, installation.env...)
			if !strings.HasPrefix(out, "Storage: "+installation.status+"\nComplete files: 3 (1065 bytes)\n") {
				t.Errorf("storage status prints\n%s\nwant %s", out, installation.status)
			}
			said.WriteString(body)
			said.WriteString(stop())
		})
	}

	t.Run("a worker during an outage", func(t *testing.T) {
		gate.shut()
		addr, _, stop := startServer(t, append([]string{"LOG_LEVEL=debug", "STORAGE_CLEANUP_INTERVAL=1s"}, generousLimits...)...)
		a.base = "http://" + addr
		support.Poll(t, reclaimLimit, "a failed cleanup", func() bool { return gate.refusals("DELETE") > 0 })
		support.Poll(t, reclaimLimit, "a failed maintenance attempt", func() bool {
			raw, _ := apiHTTP(t, a.base, "GET", "jobs?state=failed", "", a.token, 200, "")
			jobs := decoded[struct {
				Items []struct {
					Kind, Outcome       string
					CanRetry, CanCancel bool
					Attempts            []struct{ Result string }
				}
			}](t, raw)
			for _, job := range jobs.Items {
				if job.Kind == "storage.reclaim" && job.Outcome == "maintenance_failed" && !job.CanRetry && !job.CanCancel && len(job.Attempts) > 0 && job.Attempts[0].Result == "maintenance_failed" {
					return true
				}
			}
			return false
		})
		if got := a.diagnostics(t); !strings.Contains(got, `"reclaimable":{"bytes":960,"files":2}`) || !strings.Contains(got, `"status":"unreachable"`) {
			t.Errorf("the diagnostics during the outage are %s, want the two reclaimable files", got)
		}
		gate.open()
		support.Poll(t, reclaimLimit, "the cleanup after the outage", func() bool {
			return strings.Contains(a.diagnostics(t), `"reclaimable":{"bytes":0,"files":0}`)
		})
		said.WriteString(stop())
	})

	everything := said.String()
	for _, want := range []string{"object storage failed", "component=worker"} {
		if !strings.Contains(everything, want) {
			t.Errorf("the log lacks %q", want)
		}
	}
	for _, u := range []upload{complete, pending} {
		link, err := url.Parse(u.URL)
		if err != nil {
			t.Fatal(err)
		}
		signature := link.Query().Get("X-Amz-Signature")
		if signature == "" {
			t.Fatal("the link has no signature")
		}
		for _, secret := range []string{signature, link.Path} {
			if strings.Contains(everything, secret) {
				t.Errorf("the application tells %s of a link", secret)
			}
		}
	}
	for _, secret := range []string{"X-Amz-", "://", store.SecretKey, wrongKey, store.Env["STORAGE_ACCESS_KEY"], a.token, s.owner, "confidential.txt", "Confidential item"} {
		if strings.Contains(everything, secret) {
			t.Errorf("the application tells %s", secret)
		}
	}
}
