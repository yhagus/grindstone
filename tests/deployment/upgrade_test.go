package deployment_test

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"grindstone/tests/support"
)

const sourceRevision = "d4fce630a06100757fac5fe4662caa1207a01ecb"

func TestReleaseUpgrade(t *testing.T) {
	path := os.Getenv("GRINDSTONE_SOURCE")
	if path == "" {
		t.Skip("set GRINDSTONE_SOURCE and GRINDSTONE_CANDIDATE to rehearse an upgrade")
	}
	source := readCandidate(t, path)
	target := nameImages(t)
	if source.Revision != sourceRevision || source.Version != "1.0.0-rc.1" || target.candidate == nil || target.candidate.Version != "1.0.0-rc.2" {
		t.Fatal("expected the supported rc.1 to rc.2 upgrade")
	}
	o := startOperator(t)
	d := sourceInstallation(t, source, o, nil)
	d.make(t, "deploy-db-migrate")
	d.make(t, "deploy-db-seed")
	d.make(t, "deploy-storage-init")
	d.make(t, "up")
	d.requireContainers(t, "api", "queue", "web")
	records := "UPGRADE_RECORDS=" + filepath.Join(t.TempDir(), "records.json")
	d.releaseBrowser(t, "upgrade", records, "UPGRADE_CREATE=1")
	d.waitQueue(t, drained)
	d.compose(t, "stop", "web", "api", "queue")
	selectRelease(d, target.candidate)
	requireSchema(t, d, false)
	d.compose(t, "create", "--no-build", "web", "api", "queue")
	if d.inspect(t, "api", "{{.Image}}") != target.candidate.Backend.Digest {
		t.Fatal("candidate was not staged")
	}
	selectRelease(d, source)
	d.make(t, "up")
	d.requireContainers(t, "api", "queue", "web")
	d.releaseBrowser(t, "upgrade", records, "UPGRADE_MODE=rollback")
	t.Log("image rollback on unchanged schema 64 passed")
	d.waitQueue(t, drained)
	d.compose(t, "stop", "queue")
	d.releaseBrowser(t, "upgrade", records, "UPGRADE_MODE=assign")
	d.waitQueue(t, "Consumer: stopped\nDue now: 1\n")
	job := assignment(t, d, "pending", "")
	d.compose(t, "stop", "web", "api")
	backup := newBackup(t)
	env := backup.environment(t, d)
	id := strings.TrimSpace(run(t, backup.dir, env, backup.cli, "backup", "create"))
	backup.reject(t, env, id, "BACKUP_ENCRYPTION_KEY")
	backup.reject(t, env, id, "OUTBOX_ENCRYPTION_KEY")
	selectRelease(d, target.candidate)
	requireSchema(t, d, false)
	backup.verify(t, env, id)
	t.Log("both wrong keys stopped verification before migration, matched backup verified")

	// Prove restorability before migrating. Keep this copy offline as the recovery target.
	recovered := sourceInstallation(t, source, startOperator(t), d.settings(t))
	recovered.make(t, "deploy-storage-init")
	restoreEnv := backup.environment(t, recovered)
	backup.verify(t, restoreEnv, id)
	result := run(t, backup.dir, restoreEnv, backup.cli, "backup", "restore", id)
	if !strings.Contains(result, backupContents) {
		t.Fatal("unexpected restore inventory")
	}
	t.Log(strings.TrimSpace(result))

	d.make(t, "setup")
	d.make(t, "deploy-db-migrate")
	requireSchema(t, d, true)
	// The operator loses the rollout after commit, before seed and restart.
	d.compose(t, "down")
	recovered.compose(t, "up", "--detach", "--wait", "api", "web")
	recovered.releaseBrowser(t, "upgrade", records, "UPGRADE_MODE=offline")
	assignment(t, recovered, "pending", job)
	verifyRollout(t, recovered, records, job, false)
	t.Log("matched recovery on schema 64 passed")
	recovered.make(t, "down")

	// Resume the original, isolated installation, with its own Inbox and queue.
	d.make(t, "deploy-db-seed")
	verifyRollout(t, d, records, job, true)
	t.Log("upgrade to schema 65 passed")
}

func sourceInstallation(t *testing.T, source *candidate, o *operator, original map[string]string) *deployment {
	t.Helper()
	d := checkOut(t, images{source.Backend.Tag, source.Web.Tag, source})
	d.make(t, "setup")
	settings := d.readEnv(t) + `
DEPLOY_DEPENDENCIES=external
DB_ADDR=host.docker.internal:` + o.port(t, "postgres", "5432") + `
DB_NAME=projects
DB_USER=operator
DB_PASSWORD=operator-database-pw
DB_SSLMODE=require
REDIS_ADDR=host.docker.internal:` + o.port(t, "redis", "6379") + `
STORAGE_ENDPOINT=http://host.docker.internal:` + o.port(t, "rustfs", "9000") + `
STORAGE_PUBLIC_ENDPOINT=http://localhost:` + o.port(t, "rustfs", "9000") + `
STORAGE_ACCESS_KEY=operator-access
STORAGE_SECRET_KEY=operator-storage-pw
WEB_APP_URL=` + d.webURL + `
CORS_ORIGINS=
AUTH_THROTTLE_LOGIN=100/1m
THROTTLE_LIMIT=1000
`
	if original != nil {
		generated := d.settings(t)
		for _, name := range []string{"OUTBOX_ENCRYPTION_KEY", "SEED_ADMIN_PASSWORD"} {
			settings = strings.Replace(settings, generated[name], original[name], 1)
		}
	}
	d.writeEnv(t, settings)
	d.make(t, "setup")
	return d
}

const drained = "Consumer: running\nDue now: 0\nWaiting for a retry: 0\nHanded to the queue: 0\nBeing handled: 0\n"

func selectRelease(d *deployment, c *candidate) {
	d.candidate = c
	d.env = append(d.env, "IMAGE="+c.Backend.Tag, "WEB_IMAGE="+c.Web.Tag)
}

func requireSchema(t *testing.T, d *deployment, migrated bool) {
	t.Helper()
	status := d.make(t, "deploy-db-status")
	if !strings.Contains(status, "applied 00064_general_settings.sql") {
		t.Fatal("missing schema 64")
	}
	if migrated {
		if !strings.Contains(status, "applied 00065_job_history.sql") || strings.Contains(status, "pending ") {
			t.Fatal("schema 65 was not applied")
		}
	} else if !strings.Contains(status, "pending 00065_job_history.sql") || strings.Count(status, "pending ") != 1 {
		t.Fatal("expected only schema 65 pending")
	}
}

func verifyRollout(t *testing.T, d *deployment, records, job string, migrated bool) {
	t.Helper()
	d.make(t, "up")
	d.requireContainers(t, "api", "queue", "web")
	if d.check(t, "ready") != "ok\n" {
		t.Fatal("unready API")
	}
	if migrated {
		requireSchema(t, d, true)
	} else {
		status := d.make(t, "deploy-db-status")
		if !strings.Contains(status, "applied 00064_general_settings.sql") || strings.Contains(status, "pending ") {
			t.Fatal("expected schema 64")
		}
	}
	d.waitQueue(t, drained)
	d.compose(t, "restart", "queue")
	d.waitQueue(t, drained)
	assignment(t, d, "completed", job)
	d.releaseBrowser(t, "upgrade", records, "UPGRADE_MODE=delivered")
}

func assignment(t *testing.T, d *deployment, state, id string) string {
	t.Helper()
	settings := d.settings(t)
	admin := support.SignIn(t, d.webURL, settings["SEED_ADMIN_EMAIL"], settings["SEED_ADMIN_PASSWORD"])
	var list struct {
		Items []struct {
			ID, Kind, State string
			Attempts        []struct{ Result string }
		}
	}
	admin.Call(t, "GET", "jobs", nil, 200, &list)
	for _, job := range list.Items {
		if job.Kind != "work_item.changed" || id != "" && job.ID != id {
			continue
		}
		if job.ID == "" || job.State != state || state == "pending" && len(job.Attempts) != 0 || state == "completed" && (len(job.Attempts) != 1 || job.Attempts[0].Result != "completed") {
			t.Fatalf("expected %s assignment with no duplicate attempts", state)
		}
		return job.ID
	}
	t.Fatal("assignment job missing")
	return ""
}

const backupContents = "application=1.0.0-rc.1 schema=64 objects=3"

type releaseBackup struct{ dir, cli, repo, key string }

func newBackup(t *testing.T) releaseBackup {
	t.Helper()
	dir := t.TempDir()
	archive := filepath.Join(dir, "source.tar")
	run(t, "../..", nil, "git", "archive", "--output="+archive, sourceRevision)
	run(t, dir, nil, "tar", "-xf", archive)
	cli := filepath.Join(dir, "grindstone")
	run(t, dir, nil, "go", "build", "-trimpath", "-ldflags=-X grindstone/internal/version.Application=1.0.0-rc.1", "-o", cli, "./cmd/grindstone")
	key := make([]byte, 32)
	_, _ = rand.Read(key)
	return releaseBackup{dir, cli, t.TempDir(), hex.EncodeToString(key)}
}

func (b releaseBackup) environment(t *testing.T, d *deployment) []string {
	t.Helper()
	env := []string{"APP_ENV=production", "BACKUP_DIR=" + b.repo, "BACKUP_ENCRYPTION_KEY=" + b.key}
	for name, value := range d.settings(t) {
		env = append(env, name+"="+strings.ReplaceAll(value, "host.docker.internal", "127.0.0.1"))
	}
	return env
}

func (b releaseBackup) reject(t *testing.T, env []string, id, key string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), b.cli, "backup", "verify", id)
	cmd.Dir = b.dir
	cmd.Env = append(append(os.Environ(), env...), key+"="+strings.Repeat("cb", 32))
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "incorrect "+key) {
		t.Fatalf("verification did not reject incorrect %s", key)
	}
}

func (b releaseBackup) verify(t *testing.T, env []string, id string) {
	t.Helper()
	out := run(t, b.dir, env, b.cli, "backup", "verify", id)
	if !strings.Contains(out, backupContents) {
		t.Fatal("unexpected verified backup inventory")
	}
}
