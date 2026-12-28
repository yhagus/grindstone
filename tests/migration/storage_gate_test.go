package migration_test

import (
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"testing"

	"grindstone/tests/support"
)

// storageGate stands between the server and its object store. Links lead past it.
type storageGate struct {
	mu sync.Mutex
	// refuses tells which requests get no answer.
	refuses func(*http.Request) bool
	// refused counts them by method.
	refused map[string]int
	// continued counts the requests for a further page of a listing.
	continued int
	held      *heldRequest
}

// heldRequest is a request that waits in front of the store.
type heldRequest struct {
	matches          func(*http.Request) bool
	arrived, resumed chan struct{}
}

// newStorageGate points the servers of t at store through a gate, which is open at first.
func newStorageGate(t *testing.T, store support.Storage) *storageGate {
	t.Helper()
	target, err := url.Parse(store.Env["STORAGE_ENDPOINT"])
	if err != nil {
		t.Fatal(err)
	}
	g := &storageGate{refused: map[string]int{}}
	g.open()
	proxy := &httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
		r.SetURL(target)
		r.Out.Host = r.In.Host // The signature covers it.
	}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !g.admit(r) {
			panic(http.ErrAbortHandler) // No answer, as from a store that stopped.
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	t.Setenv("STORAGE_ENDPOINT", server.URL)
	return g
}

func (g *storageGate) admit(r *http.Request) bool {
	g.mu.Lock()
	if g.refuses(r) {
		g.refused[r.Method]++
		g.mu.Unlock()
		return false
	}
	if strings.Contains(r.URL.RawQuery, "continuation-token=") {
		g.continued++
	}
	held := g.held
	if held == nil || !held.matches(r) {
		g.mu.Unlock()
		return true
	}
	g.held = nil
	g.mu.Unlock()
	close(held.arrived)
	select {
	case <-held.resumed:
		return true
	case <-r.Context().Done():
		return false
	}
}

// refuse lets the requests that match fail from now on, as an outage does.
func (g *storageGate) refuse(matches func(*http.Request) bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.refuses = matches
}

// shut makes the store unreachable for the server.
func (g *storageGate) shut() { g.refuse(func(*http.Request) bool { return true }) }

// open ends refuse and shut.
func (g *storageGate) open() { g.refuse(func(*http.Request) bool { return false }) }

func (g *storageGate) refusals(method string) int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.refused[method]
}

func (g *storageGate) furtherPages() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.continued
}

// hold stops the next request that matches. arrived ends once it waits, and resume lets it go.
func (g *storageGate) hold(t *testing.T, matches func(*http.Request) bool) (arrived <-chan struct{}, resume func()) {
	t.Helper()
	held := &heldRequest{matches, make(chan struct{}), make(chan struct{})}
	g.mu.Lock()
	g.held = held
	g.mu.Unlock()
	resume = sync.OnceFunc(func() { close(held.resumed) })
	t.Cleanup(resume)
	return held.arrived, resume
}
