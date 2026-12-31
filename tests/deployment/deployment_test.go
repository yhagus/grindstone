// Package deployment_test installs both deployment shapes from a clean checkout
// with the commands of docs/installation.md, breaks them and requires that they
// recover. It fails, never skips, when a tool of web/ is missing.
package deployment_test

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

const registration = `{"email":"grace@acme.internal","password":"correct-horse","name":"Grace"}`

// TestDeployment installs one shape after the other, because the second starts
// from the images that the first one built.
func TestDeployment(t *testing.T) {
	i := nameImages(t)
	t.Run("local dependencies", func(t *testing.T) { testLocal(t, i) })
	t.Run("external dependencies", func(t *testing.T) { testExternal(t, i) })
}

func testLocal(t *testing.T, i images) {
	six := []string{"api", "postgres", "queue", "redis", "rustfs", "web"}
	d := checkOut(t, i)
	d.make(t, "setup")
	d.make(t, "up")
	d.requireContainers(t, six...)
	requirePorts(t, d, map[string]string{"web": "8080/tcp", "rustfs": "9000/tcp"})

	if out := d.make(t, "deploy-db-status"); !strings.Contains(out, "pending 00001_roles.sql") || strings.Contains(out, "applied") {
		t.Errorf("the start changed the schema:\n%s", out)
	}
	d.make(t, "deploy-db-migrate")
	applied := d.make(t, "deploy-db-status")
	if !strings.Contains(applied, "applied 00001_roles.sql") || strings.Contains(applied, "pending") {
		t.Errorf("migrations after deploy-db-migrate:\n%s", applied)
	}
	email, password := "admin@example.test", d.settings(t)["SEED_ADMIN_PASSWORD"]
	d.requirePost(t, "login", `{"email":"`+email+`","password":"`+password+`"}`, 401, "AUTH_INVALID_CREDENTIALS")
	d.make(t, "deploy-db-seed")
	d.make(t, "deploy-storage-init")
	if out := d.make(t, "deploy-storage-status"); !strings.Contains(out, "Storage: ready\nComplete files: 0 (0 bytes)\n") {
		t.Errorf("deploy-storage-status prints\n%s\nwant a ready storage without files", out)
	}
	d.requireContainers(t, six...) // None of the commands left one behind.

	d.releaseBrowser(t, "onboarding")
	page := startBrowser(t)
	page.signIn(t, d, email, password)
	if c := d.candidate; c != nil {
		v := page.do(t, map[string]any{"command": "health", "url": d.webURL})
		if v.Error != "" || v.Path != "/admin/health" || !slices.Contains(strings.Fields(v.Text), c.Version) {
			t.Fatalf("System Health did not display candidate version %s", c.Version)
		}
		page.do(t, map[string]any{"command": "dashboard", "url": d.webURL})
	}

	t.Run("setup, seed and new containers keep the account and the session", func(t *testing.T) {
		written := d.readEnv(t)
		d.make(t, "setup")
		if d.readEnv(t) != written {
			t.Error("a second setup changed .env")
		}
		d.make(t, "deploy-db-seed")
		before := d.inspect(t, "api", "{{.Id}}")
		d.compose(t, "up", "--detach", "--wait", "--no-deps", "--force-recreate", "web", "api", "queue")
		if d.inspect(t, "api", "{{.Id}}") == before {
			t.Fatal("the API container was not replaced")
		}
		if out := d.make(t, "deploy-db-status"); out != applied {
			t.Errorf("the start changed the schema:\n%s", out)
		}
		page.waitSession(t, email)
		d.requirePost(t, "login", `{"email":"`+email+`","password":"`+password+`"}`, 200, "")
	})

	t.Run("a stopped queue differs from an idle one", func(t *testing.T) {
		d.waitQueue(t, "Consumer: running\nDue now: 0\n")
		d.compose(t, "stop", "queue")
		if code := d.inspect(t, "queue", "{{.State.Status}} {{.State.ExitCode}}"); code != "exited 0" {
			t.Errorf("the queue container is %q, want a clean exit", code)
		}
		d.requirePost(t, "password/forgot", `{"email":"`+email+`"}`, 202, "")
		d.waitQueue(t, "Consumer: stopped\nDue now: 1\nOldest due for: ")
		if got := d.check(t, "ready"); got != "ok\n" {
			t.Errorf("readiness of the API without the queue = %q, want ok", got)
		}
		d.compose(t, "start", "queue")
		// There is no mail server, so the worker gives the message up at once.
		d.waitQueue(t, "Consumer: running\nDue now: 0\nWaiting for a retry: 0\nHanded to the queue: 0\nBeing handled: 0\nFailed in the last 7 days: 1\n")
	})

	t.Run("a queue that hangs is unhealthy", func(t *testing.T) {
		d.compose(t, "kill", "--signal", "STOP", "queue")
		d.waitHealth(t, "queue", "unhealthy")
		if got := d.inspect(t, "api", "{{.State.Health.Status}}"); got != "healthy" {
			t.Errorf("the API is %s, want healthy", got)
		}
		d.compose(t, "kill", "--signal", "CONT", "queue")
		d.waitHealth(t, "queue", "healthy")
	})

	for _, service := range []string{"postgres", "redis"} {
		t.Run("recovers from a stopped "+service, func(t *testing.T) {
			testOutage(t, d, func() { d.compose(t, "stop", service) }, func() { d.compose(t, "start", service) })
			page.waitSession(t, email)
		})
	}

	t.Run("down keeps the data", func(t *testing.T) {
		d.make(t, "down")
		d.requireContainers(t)
		d.make(t, "up")
		d.requireContainers(t, six...)
		page.waitSession(t, email)
	})
}

func testExternal(t *testing.T, i images) {
	three := []string{"api", "queue", "web"}
	o := startOperator(t)
	d := checkOut(t, i)
	d.make(t, "setup")
	// Later lines win. Mail works here, so only the missing seed keeps
	// registration closed.
	settings := d.readEnv(t) + `
DEPLOY_DEPENDENCIES=external
DB_ADDR=host.docker.internal:` + o.port(t, "postgres", "5432") + `
DB_NAME=projects
DB_USER=operator
DB_PASSWORD=operator-database-pw
DB_SSLMODE=require
REDIS_ADDR=host.docker.internal:` + o.port(t, "redis", "6379") + `
STORAGE_ENDPOINT=http://host.docker.internal:` + o.port(t, "rustfs", "9000") + `
STORAGE_PUBLIC_ENDPOINT=http://files.acme.internal
STORAGE_ACCESS_KEY=operator-access
STORAGE_SECRET_KEY=operator-storage-pw
WEB_APP_URL=http://projects.acme.internal
CORS_ORIGINS=
MAIL_MODE=smtp
SMTP_ADDR=host.docker.internal:` + o.port(t, "mailpit", "1025") + `
MAIL_FROM=Projects <no-reply@acme.internal>
SEED_ADMIN_EMAIL=ada@acme.internal
SEED_ADMIN_PASSWORD=operator-admin-pw
`
	d.writeEnv(t, settings+"DB_BUNDLED=true\nDB_ADDR=postgres:5432\nDB_SSLMODE=disable\n")
	if out := d.command(t.Context(), "make", "up"); !strings.Contains(out, "DB_SSLMODE must encrypt") {
		t.Errorf("make up does not refuse a database of the operator without encryption:\n%s", out)
	}
	d.writeEnv(t, settings)
	d.make(t, "setup")
	d.make(t, "up")
	d.requireContainers(t, three...)
	requirePorts(t, d, map[string]string{"web": "8080/tcp"})

	if status, _ := d.post(t, "register", registration); status < 400 {
		t.Errorf("registration without a schema = %d, want a refusal", status)
	}
	d.make(t, "deploy-db-migrate")
	d.requirePost(t, "register", registration, 403, "AUTH_REGISTRATION_CLOSED")
	d.make(t, "deploy-db-seed")
	d.make(t, "deploy-storage-init")
	if out := d.make(t, "deploy-storage-status"); !strings.Contains(out, "Storage: ready\nComplete files: 0 (0 bytes)\n") {
		t.Errorf("deploy-storage-status prints\n%s\nwant a ready storage without files", out)
	}
	d.requireContainers(t, three...)
	page := startBrowser(t)
	page.signIn(t, d, "ada@acme.internal", "operator-admin-pw")
	d.requirePost(t, "register", registration, 403, "AUTH_REGISTRATION_CLOSED")
	support.OpenRegistration(t, d.webURL, "ada@acme.internal", "operator-admin-pw")

	t.Run("a stopped worker hands its delivery to the next one", func(t *testing.T) {
		o.compose(t, "pause", "mailpit")
		d.requirePost(t, "register", registration, 201, "")
		d.waitQueue(t, "Being handled: 1\n")
		d.compose(t, "stop", "queue")
		if code := d.inspect(t, "queue", "{{.State.ExitCode}}"); code != "0" {
			t.Errorf("the queue exited with %s, want 0", code)
		}
		d.waitQueue(t, "Consumer: stopped\nDue now: 1\n")
		o.compose(t, "unpause", "mailpit")
		if n := o.mails(t, "grace@acme.internal"); n != 0 {
			t.Fatalf("%d mails arrived without a worker", n)
		}
		d.compose(t, "start", "queue")
		support.Poll(t, waitLimit, "mail to the new account", func() bool { return o.mails(t, "grace@acme.internal") > 0 })
		d.waitQueue(t, "Consumer: running\nDue now: 0\nWaiting for a retry: 0\nHanded to the queue: 0\nBeing handled: 0\nFailed in the last 7 days: 0\n")
		if n := o.mails(t, "grace@acme.internal"); n != 1 {
			t.Errorf("%d mails arrived, want 1", n)
		}
	})

	for _, service := range []string{"postgres", "redis"} {
		t.Run("recovers from an unreachable "+service, func(t *testing.T) {
			testOutage(t, d, func() { o.compose(t, "pause", service) }, func() { o.compose(t, "unpause", service) })
			page.waitSession(t, "ada@acme.internal")
		})
	}

	t.Run("the images hold no fixture", func(t *testing.T) {
		dir := t.TempDir()
		run(t, ".", nil, "docker", "cp", d.inspect(t, "api", "{{.Id}}")+":/app/.", dir)
		if files := strings.Fields(run(t, dir, nil, "ls")); !slices.Equal(files, []string{
			"configs", "grindstone", "healthcheck", "licenses", "migrate", "migrations", "queue", "seed", "server", "setup", "storage"}) {
			t.Errorf("the backend image holds %v", files)
		}
		if files := strings.Fields(run(t, dir, nil, "ls", "licenses")); !slices.Equal(files, []string{
			"DejaVuSans.LICENSE.txt", "LICENSE-DejaVu", "Unifont.LICENSE.txt"}) {
			t.Errorf("the image has these PDF font licenses: %v", files)
		}
		for _, fixture := range []string{"EVENT_FIXTURE", "signed-transfer-fixture"} {
			if err := exec.CommandContext(t.Context(), "grep", "-rq", fixture, dir).Run(); err == nil {
				t.Errorf("the backend image contains %s", fixture)
			}
		}
		d.requirePost(t, "../echo", "", 404, "NOT_FOUND")
	})
}

// testOutage requires that the API reports a lost dependency as unready, not as
// dead, and serves again in the same process once repair ran.
func testOutage(t *testing.T, d *deployment, interrupt, repair func()) {
	t.Helper()
	started := d.inspect(t, "api", "{{.State.StartedAt}}")
	interrupt()
	begin := time.Now()
	d.waitHealth(t, "api", "unhealthy")
	d.waitHealth(t, "queue", "unhealthy")
	t.Logf("unhealthy after %s", time.Since(begin).Round(time.Second))
	if got := d.check(t, "ready"); !strings.Contains(got, "/readyz answers 503") {
		t.Errorf("readiness during the outage = %q, want 503", got)
	}
	if got := d.check(t, "live"); got != "ok\n" {
		t.Errorf("liveness during the outage = %q, want ok", got)
	}
	repair()
	d.waitHealth(t, "api", "healthy")
	d.waitHealth(t, "queue", "healthy")
	if now := d.inspect(t, "api", "{{.State.StartedAt}}"); now != started {
		t.Errorf("the API restarted at %s", now)
	}
}

// requirePorts compares the services that publish a port of this machine.
func requirePorts(t *testing.T, d *deployment, want map[string]string) {
	t.Helper()
	for _, service := range strings.Fields(d.compose(t, "ps", "--services")) {
		got := d.inspect(t, service, `{{range $port, $bound := .NetworkSettings.Ports}}{{range $bound}}{{$port}} on {{.HostIp}}{{end}}{{end}}`)
		expected := ""
		if port := want[service]; port != "" {
			expected = port + " on 127.0.0.1"
		}
		if got != expected {
			t.Errorf("%s publishes %q, want %q", service, got, expected)
		}
	}
}
