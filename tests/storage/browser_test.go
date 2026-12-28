package storage_test

import (
	"testing"

	"grindstone/tests/support"
)

// browser is a Chromium page that browser.mjs drives.
type browser struct{ *support.Browser }

// answer is what the page observed.
type answer struct {
	Status int
	Body   []byte
	// Error is set when the browser withheld the response from the page.
	Error string
	Text  string
}

func startBrowser(t *testing.T) browser {
	t.Helper()
	return browser{support.StartBrowser(t, "The storage tests", "tests/storage/browser.mjs")}
}

func (b browser) do(t *testing.T, command map[string]any) answer {
	t.Helper()
	var a answer
	b.Do(t, command, &a)
	return a
}

// open navigates to url, which then is the origin of later requests.
func (b browser) open(t *testing.T, url string) int {
	t.Helper()
	return b.do(t, map[string]any{"command": "open", "url": url}).Status
}

// fetch sends a request from the script of the open page.
func (b browser) fetch(t *testing.T, method, url string, body []byte) answer {
	t.Helper()
	return b.do(t, map[string]any{"command": "fetch", "method": method, "url": url, "body": body})
}

// upload sends body to link with a Content-Type, for which the browser asks the store first.
func (b browser) upload(t *testing.T, link, contentType string, body []byte) answer {
	t.Helper()
	return b.do(t, map[string]any{"command": "fetch", "method": "PUT", "url": link, "contentType": contentType, "body": body})
}

// save follows link and returns the name and the bytes of the file that the browser saves.
func (b browser) save(t *testing.T, link string) answer {
	t.Helper()
	return b.do(t, map[string]any{"command": "save", "url": link})
}

// seen returns the page and everything the browser received since it started.
func (b browser) seen(t *testing.T) string {
	t.Helper()
	return b.do(t, map[string]any{"command": "seen"}).Text
}
