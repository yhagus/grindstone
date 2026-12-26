package storage_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os/exec"
	"testing"
	"time"
)

// browser is a Chromium page that browser.mjs drives.
type browser struct {
	in     io.WriteCloser
	out    *bufio.Reader
	errors bytes.Buffer
}

// answer is what the page observed.
type answer struct {
	Status int
	Body   []byte
	// Error is set when the browser withheld the response from the page.
	Error string
	Text  string
}

// startBrowser needs the tools of web/ and fails without them.
func startBrowser(t *testing.T) *browser {
	t.Helper()
	run(t, true, "sh", "scripts/web-tools.sh", "The storage tests", "chromium")
	b := &browser{}
	cmd := exec.Command("node", "tests/storage/browser.mjs")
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
	// A page that hangs also ends here, which fails the pending command.
	limit := time.AfterFunc(2*time.Minute, func() { _ = cmd.Process.Kill() })
	t.Cleanup(func() {
		defer limit.Stop()
		in.Close() // The script ends with its input and closes Chromium.
		if err := cmd.Wait(); err != nil {
			t.Errorf("browser: %v\n%s", err, &b.errors)
		}
	})
	return b
}

func (b *browser) do(t *testing.T, command map[string]any) answer {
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
		t.Fatalf("browser did not answer %v: %v", command["command"], err)
	}
	var a answer
	if err := json.Unmarshal(reply, &a); err != nil {
		t.Fatal(err)
	}
	return a
}

// open navigates to url, which then is the origin of later requests.
func (b *browser) open(t *testing.T, url string) int {
	t.Helper()
	return b.do(t, map[string]any{"command": "open", "url": url}).Status
}

// fetch sends a request from the script of the open page.
func (b *browser) fetch(t *testing.T, method, url string, body []byte) answer {
	t.Helper()
	return b.do(t, map[string]any{"command": "fetch", "method": method, "url": url, "body": body})
}

// seen returns the page and everything the browser received since it started.
func (b *browser) seen(t *testing.T) string {
	t.Helper()
	return b.do(t, map[string]any{"command": "seen"}).Text
}
