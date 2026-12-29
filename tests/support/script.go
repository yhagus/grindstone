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

// answerLimit is how long a script may take for one command.
const answerLimit = 2 * time.Minute

// Script is a Node.js process that carries out the commands of a test.
type Script struct {
	cmd    *exec.Cmd
	in     io.WriteCloser
	out    *bufio.Reader
	errors bytes.Buffer
}

// StartScript runs script, a path from the project root, until t ends. The
// script reads a command per line from standard input and answers each with a
// line of JSON. It needs the tools of web/ and fails without them, naming suite.
func StartScript(t *testing.T, suite, script string) *Script {
	t.Helper()
	return startScript(t, suite, script, "dependencies")
}

// startScript needs tool as well, an argument of scripts/web-tools.sh.
func startScript(t *testing.T, suite, script, tool string) *Script {
	t.Helper()
	root := projectRoot(t)
	tools := exec.CommandContext(t.Context(), "sh", "scripts/web-tools.sh", suite, tool)
	tools.Dir = root
	if out, err := tools.CombinedOutput(); err != nil {
		t.Fatalf("%v: %v\n%s", tools.Args, err, out)
	}
	s := &Script{cmd: exec.Command("node", script)}
	s.cmd.Dir, s.cmd.Stderr = root, &s.errors
	in, err := s.cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := s.cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	s.in, s.out = in, bufio.NewReader(out)
	if err := s.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		in.Close() // The script ends with its input and closes what it opened.
		if err := s.cmd.Wait(); err != nil {
			t.Errorf("%s: %v\n%s", script, err, &s.errors)
		}
	})
	return s
}

// Do sends command to the script and decodes its answer into answer.
func (s *Script) Do(t *testing.T, command map[string]any, answer any) {
	t.Helper()
	line, err := json.Marshal(command)
	if err != nil {
		t.Fatal(err)
	}
	// A script that hangs ends here, which fails the command.
	limit := time.AfterFunc(answerLimit, func() { _ = s.cmd.Process.Kill() })
	defer limit.Stop()
	if _, err := s.in.Write(append(line, '\n')); err != nil {
		t.Fatalf("write to the script: %v", err)
	}
	reply, err := s.out.ReadBytes('\n')
	if err != nil {
		t.Fatalf("the script did not answer %v: %v", command["command"], err)
	}
	if err := json.Unmarshal(reply, answer); err != nil {
		t.Fatal(err)
	}
}
