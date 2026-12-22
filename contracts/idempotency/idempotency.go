// Package idempotency makes retried create requests safe (FR-API-03, AP-1,
// API-24). Records live in Valkey for 24 hours; this package only sees the
// Store interface (ARC-5).
package idempotency

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"time"

	"github.com/sohamnagare17/todo-management/contracts/problem"
)

// Header is the request header carrying the client-chosen key.
const Header = "Idempotency-Key"

// TTL is how long keys are remembered (AP-1).
const TTL = 24 * time.Hour

// Error codes (API-24).
const (
	CodeKeyReused   = "idempotency_key_reused"
	CodeInProgress  = "request_in_progress"
	CodeInvalidKey  = "invalid_idempotency_key"
	maxKeyLen       = 255
	maxBodyBytes    = 1 << 20
	replayedHeader  = "Idempotent-Replayed"
	contentTypeName = "Content-Type"
)

// Record is what is remembered for one key.
type Record struct {
	Fingerprint string `json:"fp"`
	Done        bool   `json:"done"`
	Status      int    `json:"status,omitempty"`
	ContentType string `json:"ct,omitempty"`
	Body        []byte `json:"body,omitempty"`
}

// Store keeps records.
type Store interface {
	// Reserve stores rec under key only if the key is free. If it is taken,
	// it returns the existing record instead.
	Reserve(ctx context.Context, key string, rec Record, ttl time.Duration) (existing *Record, err error)
	// Save replaces the record under key.
	Save(ctx context.Context, key string, rec Record, ttl time.Duration) error
	// Release deletes key, so the request can be retried.
	Release(ctx context.Context, key string) error
}

func validKey(k string) bool {
	if k == "" || len(k) > maxKeyLen {
		return false
	}
	for i := 0; i < len(k); i++ {
		if k[i] < '!' || k[i] > '~' {
			return false
		}
	}
	return true
}

func sum(parts ...[]byte) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write(p)
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

type recorder struct {
	http.ResponseWriter
	status int
	buf    bytes.Buffer
}

func (r *recorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *recorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	r.buf.Write(b)
	return r.ResponseWriter.Write(b)
}

// Middleware applies idempotency to POST requests that carry the header.
// subject identifies the caller (the user ID), so keys of different users
// never clash; the endpoint (method and path) is part of the key as well.
func Middleware(s Store, subject func(*http.Request) string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		k, ok := r.Header[Header]
		if r.Method != http.MethodPost || !ok {
			next.ServeHTTP(w, r)
			return
		}
		if len(k) != 1 || !validKey(k[0]) {
			problem.Write(w, problem.Validation(problem.FieldError{Field: Header, Code: CodeInvalidKey,
				Message: "must be 1 to 255 visible characters"}))
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, maxBodyBytes+1))
		if err != nil || len(body) > maxBodyBytes {
			problem.Write(w, problem.New(http.StatusRequestEntityTooLarge, "request_too_large", ""))
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))

		key := "idem:" + sum([]byte(subject(r)), []byte(r.Method+" "+r.URL.Path), []byte(k[0]))
		fp := sum([]byte(r.Method+" "+r.URL.Path), body)
		existing, err := s.Reserve(r.Context(), key, Record{Fingerprint: fp}, TTL)
		if err != nil {
			problem.Write(w, problem.ServiceUnavailable(1))
			return
		}
		if existing != nil {
			replay(w, existing, fp)
			return
		}

		rec := &recorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		ctx := context.WithoutCancel(r.Context())
		if rec.status >= 500 || rec.status == 0 {
			_ = s.Release(ctx, key) // failures are not stored: a retry runs again (API-24)
			return
		}
		_ = s.Save(ctx, key, Record{Fingerprint: fp, Done: true, Status: rec.status,
			ContentType: w.Header().Get(contentTypeName), Body: rec.buf.Bytes()}, TTL)
	})
}

func replay(w http.ResponseWriter, rec *Record, fp string) {
	switch {
	case rec.Fingerprint != fp:
		problem.Write(w, problem.Conflict(CodeKeyReused, "this key was used with a different request"))
	case !rec.Done:
		p := problem.Conflict(CodeInProgress, "the original request is still running")
		p.RetryAfter = 1
		problem.Write(w, p)
	default:
		if rec.ContentType != "" {
			w.Header().Set(contentTypeName, rec.ContentType)
		}
		w.Header().Set(replayedHeader, "true")
		w.WriteHeader(rec.Status)
		_, _ = w.Write(rec.Body)
	}
}
