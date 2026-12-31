package deployment_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"

	"grindstone/tests/support"
)

// Clear operator settings before any subprocess can inherit them, including
// browsers and teardown commands. Keep tool paths, Docker context and the
// explicit release manifests. Optional settings are commented in the template.
func TestMain(m *testing.M) {
	template, err := os.ReadFile("../../.env.example")
	if err != nil {
		panic(err)
	}
	settings := regexp.MustCompile(`(?m)^(?:# )?([A-Z][A-Z0-9_]*)=`)
	for _, match := range settings.FindAllStringSubmatch(string(template), -1) {
		if err := os.Unsetenv(match[1]); err != nil {
			panic(err)
		}
	}
	for _, key := range []string{"APP_ENV", "COMPOSE_FILE", "COMPOSE_ENV_FILES", "COMPOSE_DISABLE_ENV_FILE", "COMPOSE_PROJECT_NAME", "COMPOSE_PROFILES"} {
		if err := os.Unsetenv(key); err != nil {
			panic(err)
		}
	}
	m.Run()
}

// waitLimit is longer than three failed healthchecks take.
const waitLimit = 60 * time.Second

// imageRemovalLimit is how long an image may stay in use after its deployment
// is gone.
const imageRemovalLimit = 15 * time.Second

// images are the names of the images that the first `make up` builds.
type images struct {
	backend, web string
	candidate    *candidate
}

// nameImages removes the images when t ends.
func nameImages(t *testing.T) images {
	t.Helper()
	if path := os.Getenv("GRINDSTONE_CANDIDATE"); path != "" {
		c := readCandidate(t, path)
		return images{backend: c.Backend.Tag, web: c.Web.Tag, candidate: c}
	}
	run := uuid.NewString()[:8]
	i := images{backend: "grindstone-deployment:" + run, web: "grindstone-deployment-web:" + run}
	t.Cleanup(func() {
		for _, image := range []string{i.backend, i.web} {
			var out []byte
			// Docker can still be removing the last container that used the image.
			for deadline := time.Now().Add(imageRemovalLimit); ; time.Sleep(time.Second) {
				var err error
				if out, err = exec.Command("docker", "image", "rm", image).CombinedOutput(); err == nil {
					break
				}
				if time.Now().After(deadline) {
					t.Errorf("remove the image: %v\n%s", err, out)
					break
				}
			}
		}
	})
	return i
}

// deployment is an installation in a clean checkout, with a project name and
// host ports of its own.
type deployment struct {
	dir, project, webURL string
	candidate            *candidate
	env                  []string
}

// checkOut copies the files that a clone would have. The containers, volumes
// and network of the deployment are removed when t ends.
func checkOut(t *testing.T, i images) *deployment {
	t.Helper()
	d := &deployment{candidate: i.candidate, dir: t.TempDir(), project: "deployment-" + uuid.NewString()[:8]}
	for name := range strings.SplitSeq(run(t, "../..", nil, "git", "ls-files", "-z", "--cached", "--others", "--exclude-standard"), "\x00") {
		body, err := os.ReadFile(filepath.Join("../..", name))
		if name == "" || os.IsNotExist(err) {
			continue // Deleted, but not committed yet.
		}
		if err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(d.dir, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, body, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	webPort := support.FreePort(t)
	d.webURL = "http://localhost:" + webPort
	// Only what keeps this run apart from others on the machine.
	d.env = []string{"POSTGRES_DATA=", "REDIS_DATA=", "STORAGE_DATA=", "PUBLISH_ADDRESS=127.0.0.1", "DEPLOY_PROJECT=" + d.project, "WEB_PORT=" + webPort, "STORAGE_PORT=" + support.FreePort(t), "IMAGE=" + i.backend, "WEB_IMAGE=" + i.web}
	t.Cleanup(func() {
		if _, err := os.Stat(filepath.Join(d.dir, ".env")); err != nil {
			return // Nothing was started.
		}
		if t.Failed() {
			t.Logf("%s", d.command(context.Background(), "sh", "scripts/deploy.sh", "logs", "--tail", "60", "web", "api", "queue"))
		}
		cmd := exec.Command("sh", "scripts/deploy.sh", "down", "--volumes", "--timeout", "5")
		cmd.Dir, cmd.Env = d.dir, append(os.Environ(), d.env...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("remove the deployment: %v\n%s", err, out)
		}
	})
	return d
}

// command runs a program in the checkout and returns all it wrote.
func (d *deployment) command(ctx context.Context, name string, args ...string) string {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir, cmd.Env = d.dir, append(os.Environ(), d.env...)
	out, _ := cmd.CombinedOutput() // The caller looks at the output only.
	return string(out)
}

// make runs a target that must succeed and returns its standard output.
func (d *deployment) make(t *testing.T, target string) string {
	t.Helper()
	return run(t, d.dir, d.env, "make", "--silent", target)
}

// compose runs a Compose command on the deployment, as the guide tells an
// operator to.
func (d *deployment) compose(t *testing.T, args ...string) string {
	t.Helper()
	return run(t, d.dir, d.env, "sh", append([]string{"scripts/deploy.sh"}, args...)...)
}

// settings reads .env as the server does.
func (d *deployment) settings(t *testing.T) map[string]string {
	t.Helper()
	values, err := godotenv.Read(filepath.Join(d.dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	return values
}

func (d *deployment) readEnv(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(d.dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func (d *deployment) writeEnv(t *testing.T, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(d.dir, ".env"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// requireContainers fails unless the project has exactly these containers,
// stopped ones included, all running and healthy.
func (d *deployment) requireContainers(t *testing.T, want ...string) {
	t.Helper()
	out := run(t, ".", nil, "docker", "ps", "--all", "--filter", "label=com.docker.compose.project="+d.project,
		"--format", `{{.Label "com.docker.compose.service"}} {{.State}} {{.Status}}`)
	var got []string
	for line := range strings.Lines(out) {
		fields := strings.Fields(line)
		if !strings.Contains(line, "(healthy)") || fields[1] != "running" {
			t.Errorf("container is not healthy: %s", line)
		}
		got = append(got, fields[0])
	}
	if c := d.candidate; c != nil {
		for _, service := range got {
			var image candidateImage
			switch service {
			case "api", "queue":
				image = c.Backend
			case "web":
				image = c.Web
			default:
				continue
			}
			if id := d.inspect(t, service, "{{.Image}}"); id != image.Digest {
				t.Fatalf("%s runs %s, expected %s", service, id, image.Digest)
			}
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("containers = %v, want %v", got, want)
	}
}

// inspect prints a property of the container of service, running or not.
func (d *deployment) inspect(t *testing.T, service, format string) string {
	t.Helper()
	id := strings.TrimSpace(d.compose(t, "ps", "--all", "--quiet", service))
	return strings.TrimSpace(run(t, ".", nil, "docker", "inspect", "--format", format, id))
}

func (d *deployment) waitHealth(t *testing.T, service, want string) {
	t.Helper()
	var got string
	support.Poll(t, waitLimit, service+" "+want, func() bool {
		got = d.inspect(t, service, "{{.State.Health.Status}}")
		return got == want
	})
}

// check asks the API container about itself.
func (d *deployment) check(t *testing.T, question string) string {
	t.Helper()
	return d.command(t.Context(), "sh", "scripts/deploy.sh", "exec", "-T", "api", "/app/healthcheck", question)
}

// waitQueue waits until `make deploy-queue-status` prints want.
func (d *deployment) waitQueue(t *testing.T, want string) {
	t.Helper()
	var got string
	defer func() {
		if t.Failed() {
			t.Logf("last queue status:\n%s", got)
		}
	}()
	support.Poll(t, waitLimit, "queue status with "+want, func() bool {
		got = d.make(t, "deploy-queue-status")
		return strings.Contains(got, want)
	})
}

// post sends body to an authentication operation through the web container.
func (d *deployment) post(t *testing.T, operation, body string) (status int, errorCode string) {
	t.Helper()
	res, err := http.Post(d.webURL+"/api/v1/auth/"+operation, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	var problem struct{ ErrorCode string }
	_ = json.Unmarshal(data, &problem) // An empty body has no error code.
	return res.StatusCode, problem.ErrorCode
}

func (d *deployment) requirePost(t *testing.T, operation, body string, want int, code string) {
	t.Helper()
	if status, got := d.post(t, operation, body); status != want || got != code {
		t.Fatalf("%s = %d %q, want %d %q", operation, status, got, want, code)
	}
}

// operator runs the dependencies that a deployment does not bring.
type operator struct {
	env []string
}

func startOperator(t *testing.T) *operator {
	t.Helper()
	certificate, key := selfSigned(t)
	o := &operator{env: []string{
		"COMPOSE_PROJECT_NAME=operator-" + uuid.NewString()[:8], "COMPOSE_FILE=testdata/dependencies.yaml",
		"MAILPIT_IMAGE=" + support.Image(t, "mailpit"), "DATABASE_CERTIFICATE=" + certificate, "DATABASE_KEY=" + key,
		"DB_NAME=projects", "DB_USER=operator", "DB_PASSWORD=operator-database-pw",
		"STORAGE_ACCESS_KEY=operator-access", "STORAGE_SECRET_KEY=operator-storage-pw",
		"POSTGRES_DATA=", "REDIS_DATA=", "STORAGE_DATA=",
	}}
	t.Cleanup(func() {
		cmd := exec.Command("docker", "compose", "down", "--volumes", "--timeout", "5")
		cmd.Env = append(os.Environ(), o.env...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("remove the operator's services: %v\n%s", err, out)
		}
	})
	o.compose(t, "up", "--detach", "--wait")
	return o
}

func (o *operator) compose(t *testing.T, args ...string) string {
	t.Helper()
	return strings.TrimSpace(run(t, ".", o.env, "docker", append([]string{"compose"}, args...)...))
}

// port returns the port of this machine that leads to a service.
func (o *operator) port(t *testing.T, service, port string) string {
	t.Helper()
	_, number, err := net.SplitHostPort(o.compose(t, "port", service, port))
	if err != nil {
		t.Fatal(err)
	}
	return number
}

func (o *operator) externalSettings(t *testing.T, storage string) string {
	t.Helper()
	return `
DEPLOY_DEPENDENCIES=external
DB_ADDR=host.docker.internal:` + o.port(t, "postgres", "5432") + `
DB_NAME=projects
DB_USER=operator
DB_PASSWORD=operator-database-pw
DB_SSLMODE=require
REDIS_ADDR=host.docker.internal:` + o.port(t, "redis", "6379") + `
STORAGE_ENDPOINT=http://host.docker.internal:` + storage + `
STORAGE_ACCESS_KEY=operator-access
STORAGE_SECRET_KEY=operator-storage-pw
`
}

// mails counts the captured messages to addr.
func (o *operator) mails(t *testing.T, addr string) int {
	t.Helper()
	res, err := http.Get("http://127.0.0.1:" + o.port(t, "mailpit", "8025") + "/api/v1/search?query=to:" + addr)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var found struct{ Messages []struct{ ID string } }
	if err := json.NewDecoder(res.Body).Decode(&found); err != nil {
		t.Fatal(err)
	}
	return len(found.Messages)
}

// selfSigned returns a certificate and its key in PEM.
func selfSigned(t *testing.T, names ...string) (certificate, key string) {
	t.Helper()
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{DNSNames: names, SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	public, err := x509.CreateCertificate(rand.Reader, template, template, private.Public(), private)
	if err != nil {
		t.Fatal(err)
	}
	secret, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: public})),
		string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: secret}))
}

// browser is a Chromium page that browser.mjs drives.
type browser struct{ *support.Browser }

func startBrowser(t *testing.T) browser {
	t.Helper()
	return browser{support.StartBrowser(t, "The deployment tests", "tests/deployment/browser.mjs")}
}

// view is what the page shows after a command.
type view struct{ Error, Path, Text string }

func (b browser) do(t *testing.T, command map[string]any) view {
	t.Helper()
	var v view
	b.Do(t, command, &v)
	return v
}

// signIn goes through the sign-in page to the dashboard of email.
func (b browser) signIn(t *testing.T, d *deployment, email, password string) {
	t.Helper()
	v := b.do(t, map[string]any{"command": "signIn", "url": d.webURL, "email": email, "password": password})
	if v.Error != "" || !strings.Contains(v.Text, email) {
		t.Fatalf("no dashboard of %s after signing in, but %s: %s\n%s", email, v.Path, v.Error, v.Text)
	}
}

// waitSession reloads until the page shows the dashboard of email again. A
// reload keeps only the refresh cookie, so it proves that the session goes on.
func (b browser) waitSession(t *testing.T, email string) {
	t.Helper()
	var v view
	defer func() {
		if t.Failed() {
			t.Logf("last page: %+v", v)
		}
	}()
	support.Poll(t, waitLimit, "dashboard after a reload", func() bool {
		v = b.do(t, map[string]any{"command": "reload"})
		return v.Path == "/admin" && strings.Contains(v.Text, email)
	})
}

// run executes a command in dir that must succeed and returns its standard
// output.
func run(t *testing.T, dir string, env []string, name string, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(t.Context(), name, args...)
	cmd.Dir, cmd.Env = dir, append(os.Environ(), env...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s %v: %v\n%s%s", name, args, err, &stdout, &stderr)
	}
	return stdout.String()
}

func TestDeploymentEnvironment(t *testing.T) {
	if os.Getenv("GRINDSTONE_ENV_PROBE") == "" {
		run(t, ".", []string{"GRINDSTONE_ENV_PROBE=1", "JWT_SECRET=synthetic", "DEPLOY_DEPENDENCIES=external", "BACKUP_ENCRYPTION_KEY=synthetic", "COMPOSE_ENV_FILES=ignored"}, os.Args[0], "-test.run=^TestDeploymentEnvironment$")
		return
	}
	output := run(t, ".", nil, "sh", "-c", `test -n "$PATH" && printf '%s' "${JWT_SECRET+x}${DEPLOY_DEPENDENCIES+x}${BACKUP_ENCRYPTION_KEY+x}${COMPOSE_ENV_FILES+x}"`)
	if output != "" {
		t.Fatal("deployment subprocess inherited operator settings")
	}
}
