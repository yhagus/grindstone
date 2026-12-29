// Package api serves the prototype over HTTP.
package api

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"grindstone/prototypes/collaboration/internal/live"
	"grindstone/prototypes/collaboration/internal/store"
)

type api struct {
	store *store.Store
	hub   *live.Hub
	log   *slog.Logger
}

// New returns the handler of every route. README.md describes them. Pages from
// origin may call it.
func New(documents *store.Store, hub *live.Hub, origin string, log *slog.Logger) http.Handler {
	a := &api{store: documents, hub: hub, log: log}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(http.ResponseWriter, *http.Request) {})
	mux.Handle("GET /documents/{id}/live", hub)
	mux.HandleFunc("GET /documents/{id}/content", a.as(store.Reader, a.content))
	mux.HandleFunc("GET /documents/{id}/text", a.as(store.Reader, a.text))
	mux.HandleFunc("GET /documents/{id}/revisions/{revision}", a.as(store.Reader, a.revision))
	mux.HandleFunc("POST /documents/{id}/revisions", a.as(store.Editor, a.saveRevision))
	mux.HandleFunc("POST /documents/{id}/revisions/{revision}/restore", a.as(store.Editor, a.restore))
	mux.HandleFunc("POST /documents/{id}/copies", a.as(store.Reader, a.copy))
	mux.HandleFunc("POST /documents/{id}/compact", a.as(store.Editor, a.compact))

	// Fixtures in place of the application's accounts and permissions. Anyone
	// may call them, which is one reason not to expose this server.
	mux.HandleFunc("PUT /fixtures/documents/{id}", a.fixture(func(r *http.Request, _ fixture) error {
		return a.store.PutDocument(r.Context(), r.PathValue("id"))
	}))
	mux.HandleFunc("PUT /fixtures/sessions/{token}", a.fixture(func(r *http.Request, f fixture) error {
		return a.store.PutSession(r.Context(), r.PathValue("token"), f.UserID, f.UserName, time.Now().Add(time.Duration(f.LifetimeMS)*time.Millisecond))
	}))
	mux.HandleFunc("DELETE /fixtures/sessions/{token}", a.fixture(func(r *http.Request, _ fixture) error {
		return a.store.DeleteSession(r.Context(), r.PathValue("token"))
	}))
	mux.HandleFunc("PUT /fixtures/documents/{id}/access/{user}", a.fixture(func(r *http.Request, f fixture) error {
		return a.store.PutAccess(r.Context(), r.PathValue("id"), r.PathValue("user"), f.Role)
	}))
	mux.HandleFunc("DELETE /fixtures/documents/{id}/access/{user}", a.fixture(func(r *http.Request, _ fixture) error {
		return a.store.DeleteAccess(r.Context(), r.PathValue("id"), r.PathValue("user"))
	}))
	return allow(origin, mux)
}

func allow(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Vary", "Origin")
		if r.Header.Get("Origin") == origin {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

type operation func(r *http.Request, access store.Access) (status int, answer any, err error)

// as runs next for a session that has at least the given role on the document.
func (a *api) as(role store.Role, next operation) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		r = r.WithContext(ctx)
		token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		access, err := a.store.Authorize(ctx, r.PathValue("id"), token)
		if err == nil && role == store.Editor && access.Role != store.Editor {
			err = store.ErrDenied
		}
		if err != nil {
			a.fail(w, err)
			return
		}
		status, answer, err := next(r, access)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.reply(w, status, answer)
	}
}

func (a *api) reply(w http.ResponseWriter, status int, answer any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(answer); err != nil {
		a.log.Info("answer not sent", "error", err)
	}
}

var errRequest = errors.New("invalid request")

func (a *api) fail(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "internal error"
	for known, code := range map[error]int{
		errRequest:        http.StatusBadRequest,
		store.ErrSession:  http.StatusUnauthorized,
		store.ErrDenied:   http.StatusForbidden,
		store.ErrNotFound: http.StatusNotFound,
	} {
		if errors.Is(err, known) {
			status, message = code, known.Error()
		}
	}
	if status == http.StatusInternalServerError {
		a.log.Error("request failed", "error", err)
	}
	a.reply(w, status, map[string]string{"error": message})
}

func (a *api) content(r *http.Request, _ store.Access) (int, any, error) {
	doc, err := a.store.Read(r.Context(), r.PathValue("id"))
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, doc.Content(), nil
}

func (a *api) text(r *http.Request, _ store.Access) (int, any, error) {
	doc, err := a.store.Read(r.Context(), r.PathValue("id"))
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, map[string]string{"text": doc.Content().PlainText()}, nil
}

func (a *api) saveRevision(r *http.Request, access store.Access) (int, any, error) {
	var input struct {
		Name string `json:"name"`
	}
	if err := decode(r, &input); err != nil {
		return 0, nil, err
	}
	if input.Name == "" {
		return 0, nil, fmt.Errorf("%w: a revision needs a name", errRequest)
	}
	revision, err := a.store.SaveRevision(r.Context(), r.PathValue("id"), access, input.Name)
	return http.StatusCreated, revision, err
}

func revisionID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("revision"), 10, 64)
	if err != nil {
		return 0, store.ErrNotFound
	}
	return id, nil
}

func (a *api) revision(r *http.Request, _ store.Access) (int, any, error) {
	id, err := revisionID(r)
	if err != nil {
		return 0, nil, err
	}
	revision, err := a.store.Revision(r.Context(), r.PathValue("id"), id)
	return http.StatusOK, revision, err
}

func (a *api) restore(r *http.Request, access store.Access) (int, any, error) {
	id, err := revisionID(r)
	if err != nil {
		return 0, nil, err
	}
	revision, err := a.store.Restore(r.Context(), r.PathValue("id"), access, id)
	if err != nil {
		return 0, nil, err
	}
	a.hub.Saved(r.PathValue("id"))
	return http.StatusCreated, revision, nil
}

func (a *api) copy(r *http.Request, access store.Access) (int, any, error) {
	id := rand.Text()
	if err := a.store.Copy(r.Context(), r.PathValue("id"), access, id); err != nil {
		return 0, nil, err
	}
	return http.StatusCreated, map[string]string{"id": id}, nil
}

func (a *api) compact(r *http.Request, _ store.Access) (int, any, error) {
	removed, err := a.store.Compact(r.Context(), r.PathValue("id"))
	return http.StatusOK, map[string]int64{"removedUpdates": removed}, err
}

type fixture struct {
	UserID     string     `json:"userId"`
	UserName   string     `json:"userName"`
	LifetimeMS int64      `json:"lifetimeMs"`
	Role       store.Role `json:"role"`
}

func (a *api) fixture(change func(*http.Request, fixture) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input fixture
		err := decode(r, &input)
		if err == nil {
			err = change(r, input)
		}
		if err != nil {
			a.fail(w, err)
			return
		}
		a.hub.AccessChanged()
		w.WriteHeader(http.StatusNoContent)
	}
}

// decode reads the JSON body, which may be missing.
func decode(r *http.Request, into any) error {
	if r.ContentLength == 0 {
		return nil
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(into); err != nil {
		return fmt.Errorf("%w: %v", errRequest, err)
	}
	return nil
}
