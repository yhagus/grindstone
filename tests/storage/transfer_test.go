// Package storage_test runs the object storage of the Compose files and
// transfers a file between it and Chromium through signed links. It fails,
// never skips, when a tool of web/ is missing.
package storage_test

import (
	"bytes"
	"encoding/json"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"grindstone/internal/storage"
	"grindstone/tests/support"
)

// TestPrivateTransfer takes a file through the browser, then replaces the
// storage container and reads the file again, for each kind of data location.
func TestPrivateTransfer(t *testing.T) {
	t.Chdir("../..")
	for _, location := range []struct {
		name string
		path func(*testing.T) string
	}{
		{"named volume", func(*testing.T) string { return "" }},
		{"host directory", hostDirectory},
	} {
		t.Run(location.name, func(t *testing.T) { transfer(t, location.path(t)) })
	}
}

func transfer(t *testing.T, location string) {
	i := start(t, location)
	var store *storage.Store
	links := func() *storage.Store { return store }
	frontend, stranger := startFixture(t, links), startFixture(t, links)
	t.Setenv("WEB_APP_URL", frontend+"/app")
	store = configuredStore(t)
	run(t, true, "make", "storage-init")

	// Every byte value, so that a conversion to text is noticed.
	file := make([]byte, 1<<20)
	for n := range file {
		file[n] = byte(n % 251)
	}
	page := startBrowser(t)
	if status := page.open(t, frontend); status != 200 {
		t.Fatalf("the page of the fixture = %d, want 200", status)
	}

	upload := page.link(t, "PUT", "reports/known.bin", "60s")
	requirePublic(t, upload)
	if got := page.upload(t, upload, "text/html", file); got.Status == 200 {
		t.Error("the store took a type that the link does not name")
	}
	if got := page.upload(t, upload, "application/octet-stream", file[1:]); got.Status == 200 {
		t.Error("the store took a size that the link does not name")
	}
	if got := page.upload(t, upload, "application/octet-stream", file); got.Status != 200 {
		t.Fatalf("upload = %d %s %s, want 200", got.Status, got.Error, got.Body)
	}
	download := page.link(t, "GET", "reports/known.bin", "60s")
	requirePublic(t, download)
	page.requireFile(t, download, file)

	t.Run("the link holds no permission beyond its own", func(t *testing.T) {
		address, _, _ := strings.Cut(download, "?")
		if status := page.open(t, address); status != 403 {
			t.Errorf("anonymous read = %d, want 403", status)
		}
		if status := page.open(t, strings.Replace(download, "known.bin", "other.bin", 1)); status != 403 {
			t.Errorf("read of another object = %d, want 403", status)
		}
		page.open(t, frontend)
	})
	t.Run("a page of another origin cannot read the file", func(t *testing.T) {
		page.open(t, stranger)
		if got := page.fetch(t, "GET", download, nil); got.Error == "" {
			t.Errorf("read from %s = %d, want a refusal by the browser", stranger, got.Status)
		}
		page.open(t, frontend)
	})
	t.Run("a download link lasts 60 seconds at most", func(t *testing.T) {
		query := parse(t, download).Query()
		if got := query.Get("X-Amz-Expires"); got != "60" {
			t.Errorf("X-Amz-Expires = %q, want 60", got)
		}
		if got := page.requestLink(t, "GET", "reports/known.bin", "61s"); got.Status != 400 {
			t.Errorf("a link for 61 seconds = %d %s, want 400", got.Status, got.Body)
		}
	})
	t.Run("an upload link lasts five minutes at most", func(t *testing.T) {
		query := parse(t, page.link(t, "PUT", "reports/known.bin", "5m")).Query()
		if got := query.Get("X-Amz-Expires"); got != "300" {
			t.Errorf("X-Amz-Expires = %q, want 300", got)
		}
		if got := page.requestLink(t, "PUT", "reports/known.bin", "301s"); got.Status != 400 {
			t.Errorf("a link for 301 seconds = %d %s, want 400", got.Status, got.Body)
		}
	})
	t.Run("an expired link is refused", func(t *testing.T) {
		short := page.link(t, "GET", "reports/known.bin", "3s")
		page.requireFile(t, short, file)
		support.Poll(t, 15*time.Second, "a link for 3 seconds to stop working", func() bool {
			return page.fetch(t, "GET", short, nil).Status != 200
		})
		if status := page.open(t, short); status != 403 {
			t.Errorf("read through an expired link = %d, want 403", status)
		}
		page.open(t, frontend)
	})
	t.Run("a new container serves the same file", func(t *testing.T) {
		i.recreate(t)
		page.requireFile(t, page.link(t, "GET", "reports/known.bin", "60s"), file)
	})

	seen := page.seen(t)
	requireText(t, seen, "X-Amz-Signature=") // The transcript covers the links.
	requireNoSecret(t, "what the browser received", seen)
	requireNoSecret(t, "the log of the storage container", i.compose(t, "logs"))
}

// requestLink asks the fixture for a link from the open page.
func (b browser) requestLink(t *testing.T, method, object, lifetime string) answer {
	t.Helper()
	body, err := json.Marshal(linkRequest{Method: method, Object: object, Lifetime: lifetime})
	if err != nil {
		t.Fatal(err)
	}
	return b.fetch(t, "POST", fixturePath, body)
}

func (b browser) link(t *testing.T, method, object, lifetime string) string {
	t.Helper()
	got := b.requestLink(t, method, object, lifetime)
	if got.Status != 200 {
		t.Fatalf("%s link = %d %s %s, want 200", method, got.Status, got.Error, got.Body)
	}
	return string(got.Body)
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
