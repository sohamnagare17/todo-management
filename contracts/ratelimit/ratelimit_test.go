package ratelimit

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// memCounter is an in-memory Counter with a controllable clock.
type memCounter struct {
	mu   sync.Mutex
	now  time.Time
	vals map[string]int64
	ends map[string]time.Time
	err  error
}

func newMem() *memCounter {
	return &memCounter{now: time.Unix(0, 0), vals: map[string]int64{}, ends: map[string]time.Time{}}
}

func (m *memCounter) Incr(_ context.Context, k string, w time.Duration) (int64, time.Duration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return 0, 0, m.err
	}
	if end, ok := m.ends[k]; !ok || !m.now.Before(end) {
		m.vals[k], m.ends[k] = 0, m.now.Add(w)
	}
	m.vals[k]++
	return m.vals[k], m.ends[k].Sub(m.now), nil
}

func (m *memCounter) Get(_ context.Context, k string) (int64, time.Duration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return 0, 0, m.err
	}
	end, ok := m.ends[k]
	if !ok || !m.now.Before(end) {
		return 0, 0, nil
	}
	return m.vals[k], end.Sub(m.now), nil
}

func TestHitAllowsUpToMaxThenBlocksUntilWindowEnds(t *testing.T) {
	m := newMem()
	l := New(m)
	lim := Limit{"t", 3, time.Minute}
	ctx := context.Background()
	for i := range 3 {
		if p, err := l.Hit(ctx, lim, "a"); p != nil || err != nil {
			t.Fatalf("hit %d blocked: %v %v", i+1, p, err)
		}
	}
	m.now = m.now.Add(20 * time.Second)
	p, err := l.Hit(ctx, lim, "a")
	if err != nil || p == nil || p.Status != http.StatusTooManyRequests || p.RetryAfter != 40 {
		t.Fatalf("4th hit: %+v %v (want 429, retry 40s)", p, err)
	}
	if p, _ := l.Hit(ctx, lim, "b"); p != nil {
		t.Fatal("subjects must be counted separately")
	}
	m.now = m.now.Add(41 * time.Second)
	if p, _ := l.Hit(ctx, lim, "a"); p != nil {
		t.Fatal("a new window must allow again")
	}
}

func TestCheckDoesNotCount(t *testing.T) {
	m := newMem()
	l := New(m)
	lim := Limit{"login-user", 2, time.Minute}
	ctx := context.Background()
	for range 5 {
		if p, err := l.Check(ctx, lim, "asha"); p != nil || err != nil {
			t.Fatalf("check must not count: %v %v", p, err)
		}
	}
	_, _ = l.Hit(ctx, lim, "asha")
	_, _ = l.Hit(ctx, lim, "asha")
	if p, _ := l.Check(ctx, lim, "asha"); p == nil || p.RetryAfter != 60 {
		t.Fatalf("after 2 failures check must block: %+v", p)
	}
}

func TestErrorsPropagate(t *testing.T) {
	m := newMem()
	m.err = errors.New("down")
	l := New(m)
	if _, err := l.Hit(context.Background(), Limit{"t", 1, time.Minute}, "a"); err == nil {
		t.Fatal("Hit must return counter errors")
	}
	if _, err := l.Check(context.Background(), Limit{"t", 1, time.Minute}, "a"); err == nil {
		t.Fatal("Check must return counter errors")
	}
}

func TestMiddleware(t *testing.T) {
	m := newMem()
	h := New(m).Middleware(Limit{"ip", 1, time.Minute}, func(*http.Request) string { return "x" },
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	codes := []int{}
	for range 2 {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		codes = append(codes, rec.Code)
		if rec.Code == http.StatusTooManyRequests && rec.Header().Get("Retry-After") != "60" {
			t.Errorf("Retry-After = %q", rec.Header().Get("Retry-After"))
		}
	}
	if codes[0] != http.StatusNoContent || codes[1] != http.StatusTooManyRequests {
		t.Fatalf("codes = %v", codes)
	}
	m.err = errors.New("down")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusServiceUnavailable || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("counter failure must give 503 with Retry-After, got %d", rec.Code)
	}
}

func TestDefaultsAndOverride(t *testing.T) {
	l := Defaults()
	if l.UserGeneral.Max != 600 || l.IPGeneral.Max != 120 || l.Signup.Max != 5 || l.Signup.Window != time.Hour ||
		l.LoginUser.Max != 10 || l.LoginIP.Max != 30 || l.LoginIP.Window != 15*time.Minute ||
		l.ResetUser.Max != 5 || l.ResetIP.Max != 10 {
		t.Fatalf("defaults do not match API-23: %+v", l)
	}
	env := map[string]string{"RATE_LIMIT_LOGIN_IP": "1000"}
	if err := l.Override(func(k string) string { return env[k] }); err != nil || l.LoginIP.Max != 1000 {
		t.Fatalf("override: %v %+v", err, l.LoginIP)
	}
	env = map[string]string{"RATE_LIMIT_SIGNUP_IP": "0"}
	if err := l.Override(func(k string) string { return env[k] }); err == nil {
		t.Fatal("zero must be rejected")
	}
}

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "10.0.0.5:1234"
	r.Header.Add("X-Forwarded-For", "6.6.6.6, 203.0.113.7")
	if got := ClientIP(r, true); got != "203.0.113.7" {
		t.Fatalf("trusted: %q (must take the entry the ingress appended)", got)
	}
	if got := ClientIP(r, false); got != "10.0.0.5" {
		t.Fatalf("untrusted: %q", got)
	}
	r.Header.Set("X-Forwarded-For", "not-an-ip")
	if got := ClientIP(r, true); got != "10.0.0.5" {
		t.Fatalf("bad header must fall back: %q", got)
	}
	r.RemoteAddr = "weird"
	if got := ClientIP(r, false); got != "weird" {
		t.Fatalf("unsplittable address: %q", got)
	}
}
