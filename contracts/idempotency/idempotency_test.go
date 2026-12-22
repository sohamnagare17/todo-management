package idempotency

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type memStore struct {
	mu   sync.Mutex
	recs map[string]Record
	err  error
}

func (m *memStore) Reserve(_ context.Context, k string, rec Record, _ time.Duration) (*Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return nil, m.err
	}
	if old, ok := m.recs[k]; ok {
		return &old, nil
	}
	m.recs[k] = rec
	return nil, nil
}

func (m *memStore) Save(_ context.Context, k string, rec Record, _ time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.recs[k] = rec
	return nil
}

func (m *memStore) Release(_ context.Context, k string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.recs, k)
	return nil
}

type env struct {
	store *memStore
	calls int
	h     http.Handler
	next  func(w http.ResponseWriter, r *http.Request)
}

func newEnv() *env {
	e := &env{store: &memStore{recs: map[string]Record{}}}
	e.next = func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"call": e.calls, "echo": string(b)})
	}
	e.h = Middleware(e.store, func(r *http.Request) string { return r.Header.Get("X-User") },
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { e.calls++; e.next(w, r) }))
	return e
}

func (e *env) do(method, path, user, key, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("X-User", user)
	if key != "" {
		r.Header.Set(Header, key)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, r)
	return rec
}

func TestReplayReturnsOriginalResult(t *testing.T) {
	e := newEnv()
	first := e.do(http.MethodPost, "/v1/tasks", "u1", "k1", `{"a":1}`)
	second := e.do(http.MethodPost, "/v1/tasks", "u1", "k1", `{"a":1}`)
	if e.calls != 1 {
		t.Fatalf("handler ran %d times, want 1", e.calls)
	}
	if second.Code != http.StatusCreated || second.Body.String() != first.Body.String() ||
		second.Header().Get("Content-Type") != "application/json" || second.Header().Get(replayedHeader) != "true" {
		t.Fatalf("replay differs: %d %q", second.Code, second.Body.String())
	}
}

func TestSameKeyDifferentBodyIsRejected(t *testing.T) {
	e := newEnv()
	e.do(http.MethodPost, "/v1/tasks", "u1", "k1", `{"a":1}`)
	rec := e.do(http.MethodPost, "/v1/tasks", "u1", "k1", `{"a":2}`)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), CodeKeyReused) {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}

func TestKeysAreScopedByUserAndEndpoint(t *testing.T) {
	e := newEnv()
	e.do(http.MethodPost, "/v1/tasks", "u1", "k1", `{}`)
	e.do(http.MethodPost, "/v1/tasks", "u2", "k1", `{}`)
	e.do(http.MethodPost, "/v1/comments", "u1", "k1", `{}`)
	if e.calls != 3 {
		t.Fatalf("handler ran %d times, want 3 (different users/endpoints never clash)", e.calls)
	}
}

func TestInProgress(t *testing.T) {
	e := newEnv()
	e.next = func(w http.ResponseWriter, r *http.Request) {
		inner := e.do(http.MethodPost, "/v1/tasks", "u1", "k1", `{}`) // retry while the first still runs
		if inner.Code != http.StatusConflict || inner.Header().Get("Retry-After") != "1" ||
			!strings.Contains(inner.Body.String(), CodeInProgress) {
			t.Errorf("in-progress retry: %d %s", inner.Code, inner.Body.String())
		}
		w.WriteHeader(http.StatusCreated)
	}
	e.do(http.MethodPost, "/v1/tasks", "u1", "k1", `{}`)
}

func TestServerErrorsAreNotStored(t *testing.T) {
	e := newEnv()
	fail := true
	e.next = func(w http.ResponseWriter, _ *http.Request) {
		if fail {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}
	e.do(http.MethodPost, "/v1/tasks", "u1", "k1", `{}`)
	fail = false
	if rec := e.do(http.MethodPost, "/v1/tasks", "u1", "k1", `{}`); rec.Code != http.StatusCreated || e.calls != 2 {
		t.Fatalf("retry after a 5xx must run again: %d, calls %d", rec.Code, e.calls)
	}
}

func TestClientErrorsAreStored(t *testing.T) {
	e := newEnv()
	e.next = func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadRequest) }
	e.do(http.MethodPost, "/v1/tasks", "u1", "k1", `{}`)
	if rec := e.do(http.MethodPost, "/v1/tasks", "u1", "k1", `{}`); rec.Code != http.StatusBadRequest || e.calls != 1 {
		t.Fatalf("4xx must be replayed: %d, calls %d", rec.Code, e.calls)
	}
}

func TestPassThroughAndValidation(t *testing.T) {
	e := newEnv()
	e.do(http.MethodPost, "/v1/tasks", "u1", "", `{}`)
	e.do(http.MethodGet, "/v1/tasks", "u1", "k1", ``)
	if e.calls != 2 {
		t.Fatalf("no key or non-POST must pass through, calls %d", e.calls)
	}
	for _, bad := range []string{strings.Repeat("x", 256), "has space", "tab\t"} {
		if rec := e.do(http.MethodPost, "/v1/tasks", "u1", bad, `{}`); rec.Code != http.StatusBadRequest ||
			!strings.Contains(rec.Body.String(), CodeInvalidKey) {
			t.Errorf("key %q: %d", bad, rec.Code)
		}
	}
	r := httptest.NewRequest(http.MethodPost, "/v1/tasks", strings.NewReader("{}"))
	r.Header.Set(Header, "") // present but empty
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, r)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("empty key: %d", rec.Code)
	}
	big := e.do(http.MethodPost, "/v1/tasks", "u1", "big", strings.Repeat("x", maxBodyBytes+1))
	if big.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized body: %d", big.Code)
	}
}

func TestStoreFailureGives503(t *testing.T) {
	e := newEnv()
	e.store.err = errors.New("down")
	if rec := e.do(http.MethodPost, "/v1/tasks", "u1", "k1", `{}`); rec.Code != http.StatusServiceUnavailable || e.calls != 0 {
		t.Fatalf("got %d, calls %d", rec.Code, e.calls)
	}
}
