// Package ratelimit implements the fixed-window rate limits of API-23
// (FR-API-07, NF-S S4). Counters live in Valkey; this package only sees the
// Counter interface, so it stays free of storage dependencies (ARC-5).
package ratelimit

import (
	"context"
	"fmt"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/sohamnagare17/todo-management/contracts/problem"
)

// Counter stores fixed-window counters.
type Counter interface {
	// Incr adds one to key, starting a window of length window if the key is
	// new, and returns the new count and the time left in the window.
	Incr(ctx context.Context, key string, window time.Duration) (count int64, ttl time.Duration, err error)
	// Get returns the current count and time left, or 0 if no window is open.
	Get(ctx context.Context, key string) (count int64, ttl time.Duration, err error)
}

// Limit is one named limit: at most Max events per Window for one subject.
type Limit struct {
	Name   string
	Max    int64
	Window time.Duration
}

// Limits are the approved values (API-23). Every value can be overridden by
// settings, e.g. for load tests.
type Limits struct {
	UserGeneral, IPGeneral, Signup, LoginUser, LoginIP, ResetUser, ResetIP Limit
}

// Defaults returns the API-23 limits.
func Defaults() Limits {
	return Limits{
		UserGeneral: Limit{"user", 600, time.Minute},
		IPGeneral:   Limit{"ip", 120, time.Minute},
		Signup:      Limit{"signup-ip", 5, time.Hour},
		LoginUser:   Limit{"login-user", 10, 15 * time.Minute}, // failed attempts only
		LoginIP:     Limit{"login-ip", 30, 15 * time.Minute},
		ResetUser:   Limit{"reset-user", 5, time.Hour},
		ResetIP:     Limit{"reset-ip", 10, time.Hour},
	}
}

// Override applies RATE_LIMIT_<NAME>=<max> settings (e.g. RATE_LIMIT_LOGIN_IP=1000).
func (l *Limits) Override(getenv func(string) string) error {
	for _, lim := range []*Limit{&l.UserGeneral, &l.IPGeneral, &l.Signup, &l.LoginUser, &l.LoginIP, &l.ResetUser, &l.ResetIP} {
		name := "RATE_LIMIT_" + strings.ToUpper(strings.ReplaceAll(lim.Name, "-", "_"))
		v := getenv(name)
		if v == "" {
			continue
		}
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 1 {
			return fmt.Errorf("%s must be a positive number, got %q", name, v)
		}
		lim.Max = n
	}
	return nil
}

// Limiter checks limits against a Counter.
type Limiter struct{ c Counter }

// New returns a Limiter backed by c.
func New(c Counter) *Limiter { return &Limiter{c: c} }

func key(l Limit, subject string) string { return "rl:" + l.Name + ":" + subject }

// Hit counts one event and reports whether it is within the limit. When it is
// not, the 429 problem carries the seconds until the window ends.
func (r *Limiter) Hit(ctx context.Context, l Limit, subject string) (*problem.Problem, error) {
	n, ttl, err := r.c.Incr(ctx, key(l, subject), l.Window)
	if err != nil {
		return nil, err
	}
	if n > l.Max {
		return problem.RateLimited(seconds(ttl, l.Window)), nil
	}
	return nil, nil
}

// Check reports whether subject is already over the limit, without counting.
// Login uses Check before the attempt and Hit only on failure, so users who
// sign in normally are never locked out (API-23).
func (r *Limiter) Check(ctx context.Context, l Limit, subject string) (*problem.Problem, error) {
	n, ttl, err := r.c.Get(ctx, key(l, subject))
	if err != nil {
		return nil, err
	}
	if n >= l.Max {
		return problem.RateLimited(seconds(ttl, l.Window)), nil
	}
	return nil, nil
}

func seconds(ttl, window time.Duration) int {
	if ttl <= 0 {
		ttl = window
	}
	return int(math.Ceil(ttl.Seconds()))
}

// Middleware counts every request against l for the subject returned by
// subject (e.g. the user ID or ClientIP). A Counter failure answers 503, never
// a silent pass (API-21).
func (r *Limiter) Middleware(l Limit, subject func(*http.Request) string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		p, err := r.Hit(req.Context(), l, subject(req))
		if err != nil {
			problem.Write(w, problem.ServiceUnavailable(1))
			return
		}
		if p != nil {
			problem.Write(w, p)
			return
		}
		next.ServeHTTP(w, req)
	})
}

// ClientIP returns the client address. Behind the ingress (trustProxy), it is
// the last X-Forwarded-For entry, the one the ingress itself appended;
// earlier entries are client-supplied and ignored.
func ClientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if xff := r.Header.Values("X-Forwarded-For"); len(xff) > 0 {
			parts := strings.Split(xff[len(xff)-1], ",")
			if ip := strings.TrimSpace(parts[len(parts)-1]); net.ParseIP(ip) != nil {
				return ip
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
