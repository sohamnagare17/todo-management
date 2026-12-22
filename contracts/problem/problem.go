// Package problem implements RFC 9457 problem details extended with a stable
// `code` and per-field `errors`, matching the Problem schema in api/*.yaml
// (API-2, FR-API-05).
package problem

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// ContentType is the media type of every error response.
const ContentType = "application/problem+json"

// Default codes for the generic statuses. Business errors (403, 404, 409)
// always carry a caller-supplied code such as `task_not_found`.
const (
	CodeValidation           = "validation_failed"
	CodeUnauthorized         = "unauthorized"
	CodePreconditionFailed   = "precondition_failed"
	CodePreconditionRequired = "precondition_required"
	CodeRateLimited          = "rate_limited"
	CodeServiceUnavailable   = "service_unavailable" // API-21
	CodeInternal             = "internal_error"
)

// FieldError is one entry of the `errors` list.
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Problem is the response body. RetryAfter is sent as the Retry-After header
// (seconds) and is not part of the body.
type Problem struct {
	Type       string       `json:"type"`
	Title      string       `json:"title"`
	Status     int          `json:"status"`
	Detail     string       `json:"detail,omitempty"`
	Instance   string       `json:"instance,omitempty"`
	Code       string       `json:"code"`
	Errors     []FieldError `json:"errors,omitempty"`
	RetryAfter int          `json:"-"`
}

// Error lets a *Problem travel as an error value.
func (p *Problem) Error() string {
	if p.Detail != "" {
		return p.Code + ": " + p.Detail
	}
	return p.Code
}

// New builds a problem of type about:blank with the standard status title.
func New(status int, code, detail string) *Problem {
	return &Problem{Type: "about:blank", Title: http.StatusText(status), Status: status, Code: code, Detail: detail}
}

// Validation is a 400 with per-field errors.
func Validation(errs ...FieldError) *Problem {
	p := New(http.StatusBadRequest, CodeValidation, "")
	p.Errors = errs
	return p
}

// Unauthorized is a 401: missing, invalid or expired session.
func Unauthorized(code string) *Problem {
	if code == "" {
		code = CodeUnauthorized
	}
	return New(http.StatusUnauthorized, code, "")
}

// Forbidden is a 403 with a business code.
func Forbidden(code, detail string) *Problem { return New(http.StatusForbidden, code, detail) }

// NotFound is a 404 with a business code (also used for non-members, FR-API-01).
func NotFound(code string) *Problem { return New(http.StatusNotFound, code, "") }

// Conflict is a 409 with a business code.
func Conflict(code, detail string) *Problem { return New(http.StatusConflict, code, detail) }

// PreconditionFailed is a 412: the If-Match version is outdated (FR-API-04).
func PreconditionFailed() *Problem {
	return New(http.StatusPreconditionFailed, CodePreconditionFailed, "The resource has changed; fetch it again.")
}

// PreconditionRequired is a 428: If-Match is missing (API-4).
func PreconditionRequired() *Problem {
	return New(http.StatusPreconditionRequired, CodePreconditionRequired, "The If-Match header is required.")
}

// RateLimited is a 429 with Retry-After in seconds (FR-API-07).
func RateLimited(retryAfterSeconds int) *Problem {
	p := New(http.StatusTooManyRequests, CodeRateLimited, "")
	p.RetryAfter = retryAfterSeconds
	return p
}

// ServiceUnavailable is a 503 `service_unavailable` with Retry-After (API-21).
func ServiceUnavailable(retryAfterSeconds int) *Problem {
	p := New(http.StatusServiceUnavailable, CodeServiceUnavailable, "")
	p.RetryAfter = retryAfterSeconds
	return p
}

// Internal is a 500. It takes no error on purpose: internal error text must
// never reach the client; log it at the call site.
func Internal() *Problem { return New(http.StatusInternalServerError, CodeInternal, "") }

// Write sends p with Content-Type application/problem+json and, when set,
// Retry-After. A nil p is written as Internal().
func Write(w http.ResponseWriter, p *Problem) {
	if p == nil {
		p = Internal()
	}
	h := w.Header()
	h.Set("Content-Type", ContentType)
	if p.RetryAfter > 0 {
		h.Set("Retry-After", strconv.Itoa(p.RetryAfter))
	}
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p)
}
