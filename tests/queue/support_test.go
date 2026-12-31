package queue_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

const (
	composeFile   = "tests/queue/testdata/compose.yaml"
	adminLogin    = `{"email":"admin@acme.internal","password":"test-admin-secret"}`
	deliveryLimit = 45 * time.Second
)

// installation is a Compose project with the containers of the built image. The
// suite replaces its containers and observes them through published ports.
type installation struct {
	state *support.State
	// image is the production image, and fixture the same one with a server that
	// also records and handles a test event.
	image, fixture string
}

// install builds the images and starts the migrated and seeded dependencies.
func install(t *testing.T) *installation {
	t.Helper()
	t.Chdir("../..")
	project := "queue-" + uuid.NewString()[:8]
	in := &installation{image: project + ":production", fixture: project + ":fixture"}
	for key, value := range map[string]string{
		"COMPOSE_PROJECT_NAME": project, "COMPOSE_FILE": composeFile,
		"BACKEND_IMAGE": in.image, "MAILPIT_IMAGE": support.Image(t, "mailpit"), "REDIS_DATA": "", "POSTGRES_DATA": "",
		"DB_NAME": "starter", "DB_USER": "starter", "DB_PASSWORD": "test-pg-secret",
		"JWT_SECRET":            "test-only-generated-project-queue-suite",
		"OUTBOX_ENCRYPTION_KEY": "6c0f3e1a9b2d4c58e7f0a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f6",
		"SEED_ADMIN_EMAIL":      "admin@acme.internal", "SEED_ADMIN_PASSWORD": "test-admin-secret",
		"EMAIL_VERIFICATION_ENABLED": "true", "WORKER_CONCURRENCY": "10", "EVENT_FIXTURE": "", "REDIS_PASSWORD": "",
	} {
		t.Setenv(key, value)
	}
	t.Cleanup(func() {
		ctx := context.Background() // t's context has ended.
		if t.Failed() {
			logs, _ := exec.CommandContext(ctx, "docker", "compose", "logs", "--tail", "60", "api", "worker").CombinedOutput()
			t.Logf("%s", logs)
		}
		if out, err := exec.CommandContext(ctx, "docker", "compose", "down", "--volumes", "--timeout", "5").CombinedOutput(); err != nil {
			t.Errorf("remove the installation: %v\n%s", err, out)
		}
		if out, err := exec.CommandContext(ctx, "docker", "image", "rm", "--force", in.image, in.fixture).CombinedOutput(); err != nil {
			t.Errorf("remove the images: %v\n%s", err, out)
		}
	})
	docker(t, "build", "--load", "--tag", in.image, ".")
	in.buildFixture(t)
	compose(t, "up", "--detach", "--wait", "postgres", "redis", "mailpit")
	compose(t, "run", "--rm", "--entrypoint", "/app/migrate", "api", "up")
	compose(t, "run", "--rm", "--entrypoint", "/app/seed", "api")
	in.state = support.OpenState(t, &conf.Config{DbAddr: address(t, "postgres", "5432"), DbName: "starter", DbUser: "starter",
		DbPassword: "test-pg-secret", DbSslmode: "disable"})
	return in
}

// buildFixture replaces the server of the production image with one built with
// the test event.
func (in *installation) buildFixture(t *testing.T) {
	t.Helper()
	server := filepath.Join(t.TempDir(), "server")
	build := exec.CommandContext(t.Context(), "go", "build", "-tags", "eventfixture", "-o", server, "./cmd/server")
	build.Env = append(build.Environ(), "CGO_ENABLED=0", "GOOS=linux", "GOARCH="+docker(t, "version", "--format", "{{.Server.Arch}}"))
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	container := docker(t, "create", in.image)
	defer docker(t, "rm", container)
	docker(t, "cp", server, container+":/app/server")
	docker(t, "commit", container, in.fixture)
}

// docker runs a command that must succeed and returns its trimmed output.
func docker(t *testing.T, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(t.Context(), "docker", args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("docker %v: %v\n%s%s", args, err, &stdout, &stderr)
	}
	return strings.TrimSpace(stdout.String())
}

func compose(t *testing.T, args ...string) string {
	t.Helper()
	return docker(t, append([]string{"compose"}, args...)...)
}

// attempt runs a command that may fail and returns everything it prints.
func attempt(t *testing.T, args ...string) (output string, succeeded bool) {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "docker", args...).CombinedOutput()
	if exit := (*exec.ExitError)(nil); err != nil && !errors.As(err, &exit) {
		t.Fatalf("docker %v: %v", args, err)
	}
	return string(out), err == nil
}

// address returns where the host reaches a published port. It changes with
// every replacement of the container.
func address(t *testing.T, service, port string) string {
	t.Helper()
	return compose(t, "port", service, port)
}

// replace runs services in new containers with settings on top of the suite's.
func replace(t *testing.T, services []string, settings ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "docker", append([]string{"compose", "up", "--detach", "--no-deps", "--force-recreate"}, services...)...)
	cmd.Env = append(cmd.Environ(), settings...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("replace %v: %v\n%s", services, err, out)
	}
	for _, service := range services {
		if service == "api" {
			waitReady(t)
		}
	}
}

func waitReady(t *testing.T) {
	t.Helper()
	support.Poll(t, deliveryLimit, "a ready API", func() bool {
		res, err := http.Get("http://" + address(t, "api", "8000") + "/readyz")
		if err != nil {
			return false
		}
		res.Body.Close()
		return res.StatusCode == http.StatusOK
	})
}

// stopWorker sends SIGTERM as Compose does and requires a clean exit within the
// grace period.
func stopWorker(t *testing.T) {
	t.Helper()
	compose(t, "stop", "worker")
	if code := docker(t, "inspect", "--format", "{{.State.ExitCode}}", compose(t, "ps", "--all", "--quiet", "worker")); code != "0" {
		t.Fatalf("worker exited with %s, want 0", code)
	}
}

// post sends body to an authentication operation and decodes its answer.
func post(t *testing.T, operation, body string, want int, out any) {
	t.Helper()
	request(t, "POST", "auth/"+operation, body, "", want, out)
}

func request(t *testing.T, method, path, body, token string, want int, out any) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, "http://"+address(t, "api", "8000")+"/api/v1/"+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != want {
		t.Fatalf("%s %s = %d, want %d: %s", method, path, res.StatusCode, want, data)
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			t.Fatal(err)
		}
	}
}

// account is a registration and the event it recorded.
type account struct{ ID, Email, Event string }

func (in *installation) register(t *testing.T) account {
	t.Helper()
	a := account{Email: "ada-" + uuid.NewString() + "@example.test"}
	post(t, "register", `{"email":"`+a.Email+`","password":"correct-horse","name":"Ada"}`, 201, &a)
	a.Event = in.state.LatestOutboxEvent(t)
	return a
}

func (in *installation) event(t *testing.T, id string) support.OutboxEvent {
	t.Helper()
	e, found := in.state.OutboxEvent(t, id)
	if !found {
		t.Fatalf("event %s is missing", id)
	}
	return e
}

// wait polls the event until it is in state after attempts.
func (in *installation) wait(t *testing.T, id, state string, attempts int) {
	t.Helper()
	var e support.OutboxEvent
	defer func() {
		if t.Failed() {
			t.Logf("event %s ended as %s after %d attempts, last error %q", id, e.State, e.Attempts, e.LastError)
		}
	}()
	support.Poll(t, deliveryLimit, "event in state "+state, func() bool {
		e = in.event(t, id)
		return e.State == state && e.Attempts == attempts
	})
}

// joined returns the names of the roles the test event created, for the account
// or, with an empty ID, for all of them.
func joined(t *testing.T, accountID string) []string {
	t.Helper()
	var session struct{ AccessToken string }
	post(t, "login", adminLogin, 200, &session)
	var roles []struct{ Name string }
	request(t, "GET", "roles", "", session.AccessToken, 200, &roles)
	var names []string
	for _, role := range roles {
		if strings.HasPrefix(role.Name, "joined-"+accountID) {
			names = append(names, role.Name)
		}
	}
	return names
}

// mailTo returns the texts of the captured mail to addr.
func mailTo(t *testing.T, addr string) []string {
	t.Helper()
	base := "http://" + address(t, "mailpit", "8025") + "/api/v1/"
	var list struct {
		Messages []struct {
			ID string
			To []struct{ Address string }
		}
	}
	get(t, base+"messages?limit=1000", &list)
	var texts []string
	for _, m := range list.Messages {
		if len(m.To) == 1 && m.To[0].Address == addr {
			var full struct{ Text string }
			get(t, base+"message/"+m.ID, &full)
			texts = append(texts, full.Text)
		}
	}
	return texts
}

func get(t *testing.T, url string, out any) {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET %s = %d", url, res.StatusCode)
	}
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		t.Fatal(err)
	}
}

// openRedis connects to a Redis that asks for password, or for none if it is empty.
func openRedis(t *testing.T, password string) *redis.Client {
	t.Helper()
	client := redis.NewClient(&redis.Options{Addr: address(t, "redis", "6379"), Password: password})
	t.Cleanup(func() { client.Close() })
	return client
}
