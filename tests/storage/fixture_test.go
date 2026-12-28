package storage_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"grindstone/internal/biz"
	"grindstone/internal/conf"
	"grindstone/internal/storage"
)

// fixturePath issues signed links to anyone who asks. Only test files hold it,
// so no command of the project can serve it: see TestFixtureStaysInTests.
const fixturePath = "/signed-transfer-fixture"

// uploaded is what every link for an upload takes.
var uploaded = biz.FileContent{Type: "application/octet-stream", Size: 1 << 20}

// linkRequest asks the fixture for a link.
type linkRequest struct {
	Method, Object string
	Lifetime       string
}

// startFixture serves a page and its signed links on a free port of localhost
// until t ends, and returns its origin. store decides where the links lead.
func startFixture(t *testing.T, store func() *storage.Store) string {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, "<!doctype html><title>Signed transfer</title>")
	})
	mux.HandleFunc("POST "+fixturePath, func(w http.ResponseWriter, r *http.Request) {
		var request linkRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		lifetime, err := time.ParseDuration(request.Lifetime)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		sign := store().SignDownload
		if request.Method == http.MethodPut {
			sign = func(ctx context.Context, key string, lifetime time.Duration) (string, error) {
				return store().SignUpload(ctx, key, uploaded, lifetime)
			}
		}
		link, err := sign(r.Context(), request.Object, lifetime)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		_, _ = io.WriteString(w, link)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return strings.Replace(server.URL, "127.0.0.1", "localhost", 1)
}

// configuredStore opens the storage that the environment describes.
func configuredStore(t *testing.T) *storage.Store {
	t.Helper()
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	return storage.New(cfg)
}
