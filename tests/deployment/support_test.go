package deployment_test

import (
	"bufio"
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
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"

	"grindstone/tests/support"
)

// waitLimit is longer than three failed healthchecks take.
const waitLimit = 60 * time.Second

// images are the names of the images that the first `make up` builds.
type images struct{ backend, web string }

// nameImages removes the images when t ends.
func nameImages(t *testing.T) images {
	t.Helper()
	run := uuid.NewString()[:8]
	i := images{backend: "grindstone-deployment:" + run, web: "grindstone-deployment-web:" + run}
	t.Cleanup(func() {
		if out, err := exec.Command("docker", "image", "rm", i.backend, i.web).CombinedOutput(); err != nil {
			t.Errorf("remove the images: %v\n%s", err, out)
		}
	})
	return i
}

// deployment is an installation in a clean checkout, with a project name and
// host ports of its own.
type deployment struct {
	dir, project, webURL string
	env                  []string
}

// checkOut copies the files that a clone would have. The containers, volumes
// and network of the deployment are removed when t ends.
func checkOut(t *testing.T, i images) *deployment {
	t.Helper()
	d := &deployment{dir: t.TempDir(), project: "deployment-" + uuid.NewString()[:8]}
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
	webPort := freePort(t)
	d.webURL = "http://localhost:" + webPort
	// Only what keeps this run apart from others on the machine.
	d.env = []string{"DEPLOY_PROJECT=" + d.project, "WEB_PORT=" + webPort, "STORAGE_PORT=" + freePort(t), "IMAGE=" + i.backend, "WEB_IMAGE=" + i.web}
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
	poll(t, service+" "+want, func() bool {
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
	poll(t, "queue status with "+want, func() bool {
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
func selfSigned(t *testing.T) (certificate, key string) {
	t.Helper()
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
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
type browser struct {
	in     io.WriteCloser
	out    *bufio.Reader
	errors bytes.Buffer
}

// startBrowser needs the tools of web/ and fails without them.
func startBrowser(t *testing.T) *browser {
	t.Helper()
	run(t, "../..", nil, "sh", "scripts/web-tools.sh", "The deployment tests", "chromium")
	b := &browser{}
	cmd := exec.Command("node", "browser.mjs")
	cmd.Stderr = &b.errors
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	b.in, b.out = in, bufio.NewReader(out)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		in.Close() // The script ends with its input and closes Chromium.
		if err := cmd.Wait(); err != nil {
			t.Errorf("browser: %v\n%s", err, &b.errors)
		}
	})
	return b
}

// view is what the page shows after a command.
type view struct{ Error, Path, Text string }

func (b *browser) do(t *testing.T, command map[string]string) view {
	t.Helper()
	line, err := json.Marshal(command)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.in.Write(append(line, '\n')); err != nil {
		t.Fatalf("browser: %v", err)
	}
	reply, err := b.out.ReadBytes('\n')
	if err != nil {
		t.Fatalf("browser did not answer %s: %v", command["command"], err)
	}
	var v view
	if err := json.Unmarshal(reply, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// signIn goes through the sign-in page to the dashboard of email.
func (b *browser) signIn(t *testing.T, d *deployment, email, password string) {
	t.Helper()
	v := b.do(t, map[string]string{"command": "signIn", "url": d.webURL, "email": email, "password": password})
	if v.Error != "" || !strings.Contains(v.Text, email) {
		t.Fatalf("no dashboard of %s after signing in, but %s: %s\n%s", email, v.Path, v.Error, v.Text)
	}
}

// waitSession reloads until the page shows the dashboard of email again. A
// reload keeps only the refresh cookie, so it proves that the session goes on.
func (b *browser) waitSession(t *testing.T, email string) {
	t.Helper()
	var v view
	defer func() {
		if t.Failed() {
			t.Logf("last page: %+v", v)
		}
	}()
	poll(t, "dashboard after a reload", func() bool {
		v = b.do(t, map[string]string{"command": "reload"})
		return v.Path == "/dashboard" && strings.Contains(v.Text, email)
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

func poll(t *testing.T, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(waitLimit); !done(); time.Sleep(200 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("no %s in time", what)
		}
	}
}

func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	_, port, err := net.SplitHostPort(l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	return port
}
