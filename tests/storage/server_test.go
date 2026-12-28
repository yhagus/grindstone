package storage_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"grindstone/tests/support"
)

const (
	adminEmail    = "admin@acme.internal"
	adminPassword = "test-admin-secret"

	// startLimit is how long the server may take to answer its first request.
	startLimit = 30 * time.Second
	// stopLimit is how long it may take to end before it is killed.
	stopLimit = 10 * time.Second
)

// prepareServer builds the server and gives it a migrated and seeded database and an empty
// Redis through the environment. It returns the path of the binary.
func prepareServer(t *testing.T) string {
	t.Helper()
	for key, value := range support.StartDatabase(t).Env {
		t.Setenv(key, value)
	}
	redis, err := tc.Run(t.Context(), support.Image(t, "redis"), tc.WithExposedPorts("6379/tcp"), tc.WithWaitStrategy(wait.ForLog("Ready to accept connections")))
	tc.CleanupContainer(t, redis)
	if err != nil {
		t.Fatal(err)
	}
	redisAddr, err := redis.Endpoint(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range map[string]string{
		"APP_ENV": "test", "REDIS_ADDR": redisAddr,
		"JWT_SECRET":            "test-only-generated-project-storage-suite",
		"OUTBOX_ENCRYPTION_KEY": "3f8e1c7a5b2d904e6f0a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f67",
		"SEED_ADMIN_EMAIL":      adminEmail, "SEED_ADMIN_PASSWORD": adminPassword,
	} {
		t.Setenv(key, value)
	}
	run(t, true, "make", "db-migrate")
	run(t, true, "make", "db-seed")
	binary := filepath.Join(t.TempDir(), "server")
	run(t, true, "go", "build", "-o", binary, "./cmd/server")
	return binary
}

// startAPI runs the API with the settings in the environment until t ends. stop ends it
// early and returns what it logged.
func startAPI(t *testing.T, binary string) (base string, stop func() string) {
	t.Helper()
	addr := support.FreeAddr(t)
	var log bytes.Buffer
	cmd := exec.Command(binary, "api")
	cmd.Env = append(cmd.Environ(), "HTTP_ADDR="+addr, "GRPC_ADDR=127.0.0.1:0", "LOG_LEVEL=debug")
	cmd.Stdout, cmd.Stderr = &log, &log
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	stop = sync.OnceValue(func() string {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		kill := time.AfterFunc(stopLimit, func() { _ = cmd.Process.Kill() })
		defer kill.Stop()
		_ = cmd.Wait() // The log tells more than its result.
		return log.String()
	})
	t.Cleanup(func() {
		if logged := stop(); t.Failed() {
			t.Logf("the log of the API:\n%s", logged)
		}
	})
	base = "http://" + addr
	support.Poll(t, startLimit, "the API to start", func() bool {
		res, err := http.Get(base + "/livez")
		if err != nil {
			return false
		}
		res.Body.Close()
		return res.StatusCode == http.StatusOK
	})
	return base, stop
}

// workItem is where a member attaches files.
type workItem struct {
	member support.Client
	// attachments is the path of its files.
	attachments string
}

// newWorkItem creates a work item in a workspace of its own, which belongs to a new user
// called owner.
func newWorkItem(t *testing.T, base, owner string) workItem {
	t.Helper()
	const password = "test-member-secret"
	email := owner + "@acme.internal"
	var created struct{ ID string }
	administrator := support.SignIn(t, base, adminEmail, adminPassword)
	administrator.Call(t, "POST", "users", map[string]any{"email": email, "name": owner, "password": password, "emailVerified": true, "roleIds": []string{}}, 201, nil)
	administrator.Call(t, "POST", "workspaces", map[string]any{"name": owner, "slug": owner, "ownerEmail": email}, 201, &created)
	workspace := "workspaces/" + created.ID

	member := support.SignIn(t, base, email, password)
	var categories []struct{ ID string }
	member.Call(t, "GET", workspace+"/status-categories", nil, 200, &categories)
	member.Call(t, "POST", workspace+"/workflows", map[string]any{"name": "Delivery", "statuses": []map[string]string{
		{"name": "Pending", "color": "#8b8d98", "categoryId": categories[1].ID}, {"name": "Done", "color": "#30a46c", "categoryId": categories[3].ID}}}, 201, &created)
	member.Call(t, "POST", workspace+"/projects", map[string]any{"name": "Atlas", "identifier": "ATL", "workflowId": created.ID}, 201, &created)
	member.Call(t, "POST", workspace+"/projects/"+created.ID+"/lists", map[string]any{"name": "List"}, 201, &created)
	member.Call(t, "POST", workspace+"/work-items", map[string]any{"listId": created.ID, "title": "Ship"}, 201, &created)
	return workItem{member: member, attachments: workspace + "/work-items/" + created.ID + "/attachments"}
}

// upload is a reserved attachment with the link for its bytes.
type upload struct{ ID, URL string }

// reserve asks for an upload of binary data.
func (i workItem) reserve(t *testing.T, name string, size int) upload {
	t.Helper()
	var u upload
	i.member.Call(t, "POST", i.attachments, map[string]any{"name": name, "contentType": binaryType, "sizeBytes": size}, 201, &u)
	return u
}

func (i workItem) confirm(t *testing.T, id string) {
	t.Helper()
	i.member.Call(t, "POST", i.attachments+"/"+id+"/confirmation", nil, 200, nil)
}

// download is a link for the bytes of a confirmed attachment.
type download struct {
	URL       string
	ExpiresAt time.Time
}

func (i workItem) download(t *testing.T, id string) download {
	t.Helper()
	var d download
	i.member.Call(t, "POST", i.attachments+"/"+id+"/download-link", nil, 200, &d)
	return d
}

// servePage serves an empty page on a free port of localhost until t ends, and returns its
// origin.
func servePage(t *testing.T) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, "<!doctype html><title>Signed transfer</title>")
	}))
	t.Cleanup(server.Close)
	return strings.Replace(server.URL, "127.0.0.1", "localhost", 1)
}
