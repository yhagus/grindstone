// Package tests runs the built server and edits through real Tiptap editors in
// Node, without a browser.
package tests

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/Deln0r/ygo/protocol"
	"github.com/gorilla/websocket"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gopkg.in/yaml.v3"
)

// patience bounds every wait for something that should happen soon.
const patience = 15 * time.Second

// environment is what all scenarios share. Each has its own server and
// documents.
type environment struct {
	binary   string
	database string
	redis    tc.Container
	// redisAddr goes through a proxy, so that a scenario can take Redis away.
	redisProxy *proxy
}

func start(t *testing.T) *environment {
	t.Helper()
	ctx := t.Context()
	env := &environment{binary: filepath.Join(t.TempDir(), "collaboration")}
	build := exec.CommandContext(ctx, "go", "build", "-race", "-o", env.binary, "../cmd/collaboration")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	pg := run(t, "postgres", "5432/tcp",
		tc.WithEnv(map[string]string{"POSTGRES_PASSWORD": "prototype", "POSTGRES_DB": "prototype"}),
		tc.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2), wait.ForListeningPort("5432/tcp")))
	env.database = fmt.Sprintf("postgres://postgres:prototype@%s/prototype?sslmode=disable", endpoint(t, pg))
	env.redis = run(t, "redis", "6379/tcp", tc.WithWaitStrategy(wait.ForLog("Ready to accept connections")))
	env.redisProxy = newProxy(t, endpoint(t, env.redis))
	return env
}

// run starts the image that the Compose files of the project pin.
func run(t *testing.T, service, port string, options ...tc.ContainerCustomizer) tc.Container {
	t.Helper()
	body, err := os.ReadFile("../../../deploy/compose/dependencies.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var project struct {
		Services map[string]struct{ Image string }
	}
	if err := yaml.Unmarshal(body, &project); err != nil {
		t.Fatal(err)
	}
	container, err := tc.Run(t.Context(), project.Services[service].Image, append(options, tc.WithExposedPorts(port))...)
	tc.CleanupContainer(t, container)
	if err != nil {
		t.Fatal(err)
	}
	return container
}

func endpoint(t *testing.T, container tc.Container) string {
	t.Helper()
	address, err := container.Endpoint(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	return address
}

// server is one process of the prototype.
type server struct {
	t    *testing.T
	addr string
	env  []string
	path string
	cmd  *exec.Cmd
}

func (e *environment) server(t *testing.T, settings ...string) *server {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	listener.Close()
	s := &server{t: t, addr: addr, path: e.binary, env: append(os.Environ(),
		"ADDR="+addr, "DATABASE_URL="+e.database, "REDIS_ADDR="+e.redisProxy.addr())}
	s.env = append(s.env, settings...)
	s.start()
	t.Cleanup(func() { s.stop(syscall.SIGTERM) })
	return s
}

func (s *server) start() {
	s.t.Helper()
	s.cmd = exec.Command(s.path)
	s.cmd.Env = s.env
	s.cmd.Stdout, s.cmd.Stderr = s.t.Output(), s.t.Output()
	if err := s.cmd.Start(); err != nil {
		s.t.Fatal(err)
	}
	eventually(s.t, "the server answers", func() bool {
		answer, err := http.Get("http://" + s.addr + "/healthz")
		if err != nil {
			return false
		}
		answer.Body.Close()
		return answer.StatusCode == http.StatusOK
	})
}

// stop ends the process with a signal and waits. SIGKILL leaves it no chance
// to save anything.
func (s *server) stop(signal syscall.Signal) {
	s.t.Helper()
	if s.cmd == nil {
		return
	}
	if err := s.cmd.Process.Signal(signal); err != nil {
		s.t.Error(err)
	}
	err := s.cmd.Wait()
	s.cmd = nil
	// The race detector reports with an exit code of its own.
	if signal == syscall.SIGTERM && err != nil {
		s.t.Errorf("server: %v", err)
	}
}

// call sends a request and decodes the answer unless it is nil.
func (s *server) call(token, method, path string, body any, want int, answer any) {
	s.t.Helper()
	encoded, err := json.Marshal(body)
	if err != nil {
		s.t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(s.t.Context(), method, "http://"+s.addr+path, bytes.NewReader(encoded))
	if err != nil {
		s.t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		s.t.Fatal(err)
	}
	defer response.Body.Close()
	got, err := io.ReadAll(response.Body)
	if err != nil {
		s.t.Fatal(err)
	}
	if response.StatusCode != want {
		s.t.Fatalf("%s %s = %d %s, want %d", method, path, response.StatusCode, got, want)
	}
	if answer != nil {
		if err := json.Unmarshal(got, answer); err != nil {
			s.t.Fatalf("%s %s: %v", method, path, err)
		}
	}
}

func (s *server) fixture(method, path string, body any) {
	s.t.Helper()
	s.call("", method, "/fixtures"+path, body, http.StatusNoContent, nil)
}

// signIn creates a session. The user ID is the name.
func (s *server) signIn(token, name string, lifetime time.Duration) {
	s.t.Helper()
	s.fixture("PUT", "/sessions/"+token, map[string]any{"userId": name, "userName": name, "lifetimeMs": lifetime.Milliseconds()})
}

func (s *server) allow(document, name, role string) {
	s.t.Helper()
	s.fixture("PUT", "/documents/"+document+"/access/"+name, map[string]any{"role": role})
}

// document creates a document named after the test, with the editors Ada and
// Bo and the reader Rae. Their tokens are "ada", "bo" and "rae" behind the
// document's name.
func (s *server) document() string {
	s.t.Helper()
	id := strings.ReplaceAll(s.t.Name(), "/", "-")
	s.fixture("PUT", "/documents/"+id, nil)
	for name, role := range map[string]string{"Ada": "editor", "Bo": "editor", "Rae": "reader"} {
		s.signIn(id+"-"+name, name, time.Hour)
		s.allow(id, name, role)
	}
	return id
}

func (s *server) text(document string) string {
	s.t.Helper()
	var answer struct{ Text string }
	s.call(document+"-Ada", "GET", "/documents/"+document+"/text", nil, http.StatusOK, &answer)
	return answer.Text
}

// participant is a Tiptap editor in a process of its own.
type participant struct {
	t   *testing.T
	in  io.Writer
	out *bufio.Reader
}

type state struct {
	Connection string
	Scope      string
	Unsaved    bool
	Refused    bool
	Renewing   bool
	CloseCode  int
	// Others are the names of the other participants.
	Others []string
	// Carets counts the cursors of others in the text.
	Carets int
}

// open starts an editor for a session. addr is a server or a proxy before it.
func open(t *testing.T, addr, document, token string) *participant {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "node", "../client/driver.mjs")
	cmd.Stderr = t.Output()
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	p := &participant{t: t, in: in, out: bufio.NewReader(out)}
	t.Cleanup(func() {
		in.Close()
		if err := cmd.Wait(); err != nil && !errors.Is(t.Context().Err(), context.Canceled) {
			t.Errorf("editor: %v", err)
		}
	})
	// Every editor claims to be Mallory. The server has to know better.
	p.do("open", map[string]any{"url": "ws://" + addr + "/documents/" + document + "/live", "token": token, "name": "Mallory"}, nil)
	return p
}

// join opens an editor and waits until it may work.
func (s *server) join(document, name, scope string) *participant {
	s.t.Helper()
	p := open(s.t, s.addr, document, document+"-"+name)
	p.until("connected as "+scope, func(now state) bool {
		return now.Connection == "connected" && now.Scope == scope && !now.Unsaved
	})
	return p
}

func (p *participant) do(op string, input map[string]any, value any) {
	p.t.Helper()
	command := map[string]any{"op": op}
	for key, field := range input {
		command[key] = field
	}
	line, err := json.Marshal(command)
	if err != nil {
		p.t.Fatal(err)
	}
	if _, err := fmt.Fprintf(p.in, "%s\n", line); err != nil {
		p.t.Fatal(err)
	}
	reply, err := p.out.ReadBytes('\n')
	if err != nil {
		p.t.Fatalf("%s: %v", op, err)
	}
	var answer struct {
		Value json.RawMessage
		Error string
	}
	if err := json.Unmarshal(reply, &answer); err != nil {
		p.t.Fatal(err)
	}
	if answer.Error != "" {
		p.t.Fatalf("%s: %s", op, answer.Error)
	}
	if value != nil {
		if err := json.Unmarshal(answer.Value, value); err != nil {
			p.t.Fatal(err)
		}
	}
}

func (p *participant) typeAt(at, text string) {
	p.t.Helper()
	p.do("type", map[string]any{"at": at, "text": text}, nil)
}

func (p *participant) setContent(nodes ...any) {
	p.t.Helper()
	p.do("setContent", map[string]any{"content": map[string]any{"type": "doc", "content": nodes}}, nil)
}

func (p *participant) text() (text string) {
	p.t.Helper()
	p.do("text", nil, &text)
	return text
}

func (p *participant) state() (now state) {
	p.t.Helper()
	p.do("state", nil, &now)
	return now
}

func (p *participant) sendRaw(message []byte) {
	p.t.Helper()
	p.do("sendRaw", map[string]any{"hex": hex.EncodeToString(message)}, nil)
}

// update returns the last local edit ("lastUpdate") or the whole document
// ("fullUpdate") as a Yjs update.
func (p *participant) update(op string) []byte {
	p.t.Helper()
	var text string
	p.do(op, nil, &text)
	update, err := hex.DecodeString(text)
	if err != nil {
		p.t.Fatal(err)
	}
	return update
}

func (p *participant) until(what string, done func(state) bool) {
	p.t.Helper()
	var last state
	eventually(p.t, what, func() bool { last = p.state(); return done(last) }, &last)
}

func (p *participant) saved() {
	p.t.Helper()
	p.until("every edit is saved", func(now state) bool { return !now.Unsaved })
}

func (p *participant) shows(want string) {
	p.t.Helper()
	var last string
	eventually(p.t, fmt.Sprintf("the editor shows %q", want), func() bool { last = p.text(); return last == want }, &last)
}

func paragraph(text string) map[string]any {
	return map[string]any{"type": "paragraph", "content": []any{map[string]any{"type": "text", "text": text}}}
}

func eventually(t *testing.T, what string, done func() bool, last ...any) {
	t.Helper()
	for deadline := time.Now().Add(patience); ; time.Sleep(20 * time.Millisecond) {
		if done() {
			return
		}
		if time.Now().After(deadline) {
			for _, value := range last {
				body, _ := json.Marshal(value)
				t.Logf("last seen: %s", body)
			}
			t.Fatalf("waited %v in vain until %s", patience, what)
		}
	}
}

// proxy is a network between two peers that can fail.
type proxy struct {
	listener net.Listener
	target   string

	mu    sync.Mutex
	down  bool
	muted bool
	conns []net.Conn
}

func newProxy(t *testing.T, target string) *proxy {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := &proxy{listener: listener, target: target}
	go p.serve()
	t.Cleanup(func() { listener.Close(); p.cut() })
	return p
}

func (p *proxy) addr() string { return p.listener.Addr().String() }

func (p *proxy) serve() {
	for {
		near, err := p.listener.Accept()
		if err != nil {
			return
		}
		far, err := net.Dial("tcp", p.target)
		p.mu.Lock()
		if err != nil || p.down {
			near.Close()
			if far != nil {
				far.Close()
			}
			p.mu.Unlock()
			continue
		}
		p.conns = append(p.conns, near, far)
		p.mu.Unlock()
		go p.copy(far, near, false)
		go p.copy(near, far, true)
	}
}

func (p *proxy) copy(to, from net.Conn, answers bool) {
	defer to.Close()
	defer from.Close()
	buffer := make([]byte, 32<<10)
	for {
		n, err := from.Read(buffer)
		p.mu.Lock()
		lost := answers && p.muted
		p.mu.Unlock()
		if n > 0 && !lost {
			if _, err := to.Write(buffer[:n]); err != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

// cut ends every connection and refuses new ones until restore.
func (p *proxy) cut() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.down = true
	for _, conn := range p.conns {
		conn.Close()
	}
	p.conns = nil
}

func (p *proxy) restore() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.down, p.muted = false, false
}

// mute loses everything the target sends from now on.
func (p *proxy) mute() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.muted = true
}

// raw is a client that need not follow the protocol.
type raw struct {
	t      *testing.T
	socket *websocket.Conn
}

func (s *server) dial(document string) *raw {
	s.t.Helper()
	socket, _, err := websocket.DefaultDialer.DialContext(s.t.Context(), "ws://"+s.addr+"/documents/"+document+"/live", nil)
	if err != nil {
		s.t.Fatal(err)
	}
	s.t.Cleanup(func() { socket.Close() })
	return &raw{t: s.t, socket: socket}
}

func (r *raw) send(message []byte) {
	r.t.Helper()
	// The server may have closed the connection already. ended tells.
	_ = r.socket.WriteMessage(websocket.BinaryMessage, message)
}

// handshake signs in and answers the server's request for edits with update.
func (r *raw) handshake(token string, update []byte) {
	r.t.Helper()
	r.send(protocol.EncodeHocuspocusToken(token))
	r.send(protocol.EncodeSyncMessage(protocol.EncodeSyncStep2(update)))
}

// ended returns the code with which the server closes the connection.
func (r *raw) ended() int {
	r.t.Helper()
	_ = r.socket.SetReadDeadline(time.Now().Add(patience))
	for {
		_, _, err := r.socket.ReadMessage()
		if closed, ok := errors.AsType[*websocket.CloseError](err); ok {
			return closed.Code
		}
		if err != nil {
			r.t.Fatalf("no close code: %v", err)
		}
	}
}

// answers waits for the server's answers to the next n edits.
func (r *raw) answers(n int) (stored []bool) {
	r.t.Helper()
	_ = r.socket.SetReadDeadline(time.Now().Add(patience))
	for len(stored) < n {
		_, body, err := r.socket.ReadMessage()
		if err != nil {
			r.t.Fatalf("%d answers instead of %d: %v", len(stored), n, err)
		}
		message, _, err := protocol.Read(body)
		if err != nil {
			r.t.Fatal(err)
		}
		if message.Type == protocol.MessageSyncStatus {
			ok, err := protocol.ReadSyncStatus(message.Payload)
			if err != nil {
				r.t.Fatal(err)
			}
			stored = append(stored, ok)
		}
	}
	return stored
}
