// Package storage_test runs the object storage of the Compose files and
// transfers a file between it and Chromium through the links that the API
// signs. It fails, never skips, when a tool of web/ is missing.
package storage_test

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

const (
	binaryType = "application/octet-stream"

	// slowSize is more than the buffers between the store and a client that
	// stops reading can hold.
	slowSize = 32 << 20
)

// TestPrivateTransfer takes a file through the browser, then replaces the
// storage container and reads the file again, for each kind of data location.
func TestPrivateTransfer(t *testing.T) {
	t.Chdir("../..")
	server := prepareServer(t)
	for _, location := range []struct {
		name, owner string
		path        func(*testing.T) string
	}{
		{"named volume", "volume", func(*testing.T) string { return "" }},
		{"host directory", "directory", hostDirectory},
	} {
		t.Run(location.name, func(t *testing.T) { transfer(t, location.path(t), server, location.owner) })
	}
}

// transfer runs server with the storage at location. The work item belongs to
// a user called owner.
func transfer(t *testing.T, location, server, owner string) {
	i := start(t, location)
	frontend, stranger := servePage(t), servePage(t)
	t.Setenv("WEB_APP_URL", frontend+"/app")
	t.Setenv("STORAGE_ALLOWED_TYPES", binaryType)
	run(t, true, "make", "storage-init")
	base, stop := startAPI(t, server)
	item := newWorkItem(t, base, owner)

	file := everyByte(1 << 20)
	page := startBrowser(t)
	if status := page.open(t, frontend); status != 200 {
		t.Fatalf("the page = %d, want 200", status)
	}

	const name = "Übersicht 100%25.bin"
	reserved := item.reserve(t, name, len(file))
	requirePublic(t, reserved.URL)
	if got := page.upload(t, reserved.URL, "text/html", file); got.Status == 200 {
		t.Error("the store took a type that the link does not name")
	}
	if got := page.upload(t, reserved.URL, binaryType, file[1:]); got.Status == 200 {
		t.Error("the store took a size that the link does not name")
	}
	if got := page.upload(t, reserved.URL, binaryType, file); got.Status != 200 {
		t.Fatalf("upload = %d %s %s, want 200", got.Status, got.Error, got.Body)
	}
	item.confirm(t, reserved.ID)
	link := item.download(t, reserved.ID)
	requirePublic(t, link.URL)
	page.requireFile(t, link.URL, file)
	slow := startSlowDownload(t, item)

	t.Run("the link holds no permission beyond its own", func(t *testing.T) {
		address, _, _ := strings.Cut(link.URL, "?")
		for what, url := range map[string]string{
			"anonymous read":                    address,
			"read of another object":            strings.Replace(link.URL, "?", "x?", 1),
			"read at the address of the server": strings.Replace(link.URL, "//localhost:", "//127.0.0.1:", 1),
		} {
			if status := page.open(t, url); status != 403 {
				t.Errorf("%s = %d, want 403", what, status)
			}
		}
		page.open(t, frontend)
	})
	t.Run("a page of another origin cannot read the file", func(t *testing.T) {
		page.open(t, stranger)
		if got := page.fetch(t, "GET", link.URL, nil); got.Error == "" {
			t.Errorf("read from %s = %d, want a refusal by the browser", stranger, got.Status)
		}
		page.open(t, frontend)
	})
	t.Run("links last 60 seconds and five minutes", func(t *testing.T) {
		if got := parse(t, link.URL).Query().Get("X-Amz-Expires"); got != "60" {
			t.Errorf("X-Amz-Expires of a download = %q, want 60", got)
		}
		if got := parse(t, reserved.URL).Query().Get("X-Amz-Expires"); got != "300" {
			t.Errorf("X-Amz-Expires of an upload = %q, want 300", got)
		}
	})
	t.Run("the browser saves the file under its name", func(t *testing.T) {
		if got := page.save(t, item.download(t, reserved.ID).URL); got.Text != name || !bytes.Equal(got.Body, file) {
			t.Errorf("the browser saves %d bytes as %q, want the %d uploaded as %q", len(got.Body), got.Text, len(file), name)
		}
	})
	t.Run("a link ends for new requests only", func(t *testing.T) {
		time.Sleep(time.Until(slow.link.ExpiresAt.Add(time.Second)))
		for _, expired := range []string{link.URL, slow.link.URL} {
			if status := page.open(t, expired); status != 403 {
				t.Errorf("read through an expired link = %d, want 403", status)
			}
		}
		page.open(t, frontend)
		slow.finish(t)
	})
	t.Run("a new container serves the same file", func(t *testing.T) {
		i.recreate(t)
		page.requireFile(t, item.download(t, reserved.ID).URL, file)
	})

	seen := page.seen(t)
	requireText(t, seen, "X-Amz-Signature=") // The transcript covers the links.
	requireNoSecret(t, "what the browser received", seen)
	requireNoSecret(t, "the log of the storage container", i.compose(t, "logs"))
	logged := stop()
	requireNoSecret(t, "the log of the API", logged)
	if strings.Contains(logged, "X-Amz-") {
		t.Error("the log of the API contains a link")
	}
}

// everyByte returns size bytes with every value, so that a conversion to text
// is noticed. The period is odd, so a block that moved is noticed too.
func everyByte(size int) []byte {
	file := make([]byte, size)
	for n := range file {
		file[n] = byte(n % 257)
	}
	return file
}

// slowDownload is a transfer whose client stopped reading.
type slowDownload struct {
	link download
	body io.Reader
}

// startSlowDownload attaches a file of slowSize and requests it, but does not
// read it yet.
func startSlowDownload(t *testing.T, item workItem) slowDownload {
	t.Helper()
	reserved := item.reserve(t, "slow.bin", slowSize)
	sent := transferDirectly(t, http.MethodPut, reserved.URL, everyByte(slowSize))
	sent.Body.Close()
	item.confirm(t, reserved.ID)
	link := item.download(t, reserved.ID)
	received := transferDirectly(t, http.MethodGet, link.URL, nil)
	t.Cleanup(func() { received.Body.Close() })
	return slowDownload{link: link, body: received.Body}
}

// transferDirectly sends a request without the browser, which must answer 200.
// The caller closes the body of the answer.
func transferDirectly(t *testing.T, method, link string, body []byte) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, link, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if method == http.MethodPut {
		req.Header.Set("Content-Type", binaryType)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		t.Fatalf("%s of the slow file = %d, want 200", method, res.StatusCode)
	}
	return res
}

// finish reads the file to its end and compares every byte.
func (s slowDownload) finish(t *testing.T) {
	t.Helper()
	got, err := io.ReadAll(s.body)
	if err != nil {
		t.Fatalf("the slow download ended after %d bytes: %v", len(got), err)
	}
	if !bytes.Equal(got, everyByte(slowSize)) {
		t.Errorf("the slow download holds %d bytes that differ from the %d uploaded", len(got), slowSize)
	}
}

// requireFile downloads link in the page and compares every byte.
func (b browser) requireFile(t *testing.T, link string, want []byte) {
	t.Helper()
	got := b.fetch(t, "GET", link, nil)
	if got.Status != 200 {
		t.Fatalf("download = %d %s %s, want 200", got.Status, got.Error, got.Body)
	}
	if !bytes.Equal(got.Body, want) {
		t.Fatalf("downloaded %d bytes that differ from the %d uploaded", len(got.Body), len(want))
	}
}

// requirePublic fails when link leads to the address that only the server uses.
func requirePublic(t *testing.T, link string) {
	t.Helper()
	if got, want := parse(t, link).Host, "localhost:"+os.Getenv("STORAGE_PORT"); got != want {
		t.Errorf("the link leads to %s, want %s", got, want)
	}
}

func parse(t *testing.T, link string) *url.URL {
	t.Helper()
	parsed, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}
