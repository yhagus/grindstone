package support

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os/exec"
	"testing"
	"time"
)

// answerLimit is how long the page may take for one command.
const answerLimit = 2 * time.Minute

// Browser is a Chromium page that a script of the suite drives.
type Browser struct {
	cmd    *exec.Cmd
	in     io.WriteCloser
	out    *bufio.Reader
	errors bytes.Buffer
}

// StartBrowser runs script, a path from the project root, until t ends. The
// script reads a command per line from standard input and answers each with a
// line of JSON. It needs the tools of web/ and fails without them, naming suite.
func StartBrowser(t *testing.T, suite, script string) *Browser {
	t.Helper()
	root := projectRoot(t)
	tools := exec.CommandContext(t.Context(), "sh", "scripts/web-tools.sh", suite, "chromium")
	tools.Dir = root
	if out, err := tools.CombinedOutput(); err != nil {
		t.Fatalf("%v: %v\n%s", tools.Args, err, out)
	}
	b := &Browser{cmd: exec.Command("node", script)}
	b.cmd.Dir, b.cmd.Stderr = root, &b.errors
	in, err := b.cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := b.cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	b.in, b.out = in, bufio.NewReader(out)
	if err := b.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		in.Close() // The script ends with its input and closes Chromium.
		if err := b.cmd.Wait(); err != nil {
			t.Errorf("browser: %v\n%s", err, &b.errors)
		}
	})
	return b
}

// Do sends command to the script and decodes its answer into answer.
func (b *Browser) Do(t *testing.T, command map[string]any, answer any) {
	t.Helper()
	line, err := json.Marshal(command)
	if err != nil {
		t.Fatal(err)
	}
	// A page that hangs ends here, which fails the command.
	limit := time.AfterFunc(answerLimit, func() { _ = b.cmd.Process.Kill() })
	defer limit.Stop()
	if _, err := b.in.Write(append(line, '\n')); err != nil {
		t.Fatalf("browser: %v", err)
	}
	reply, err := b.out.ReadBytes('\n')
	if err != nil {
		t.Fatalf("browser did not answer %v: %v", command["command"], err)
	}
	if err := json.Unmarshal(reply, answer); err != nil {
		t.Fatal(err)
	}
}
