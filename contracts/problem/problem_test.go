package problem

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestConstructors(t *testing.T) {
	tests := []struct {
		name   string
		p      *Problem
		status int
		code   string
		retry  string
	}{
		{"validation", Validation(FieldError{"title", "required", "x"}), 400, CodeValidation, ""},
		{"unauthorized default", Unauthorized(""), 401, CodeUnauthorized, ""},
		{"unauthorized code", Unauthorized("invalid_credentials"), 401, "invalid_credentials", ""},
		{"forbidden", Forbidden("owner_only", "d"), 403, "owner_only", ""},
		{"not found", NotFound("task_not_found"), 404, "task_not_found", ""},
		{"conflict", Conflict("assignment_locked", "d"), 409, "assignment_locked", ""},
		{"412", PreconditionFailed(), 412, CodePreconditionFailed, ""},
		{"428", PreconditionRequired(), 428, CodePreconditionRequired, ""},
		{"429", RateLimited(30), 429, CodeRateLimited, "30"},
		{"503", ServiceUnavailable(5), 503, CodeServiceUnavailable, "5"},
		{"500", Internal(), 500, CodeInternal, ""},
		{"nil", nil, 500, CodeInternal, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			Write(rec, tc.p)
			if rec.Code != tc.status {
				t.Fatalf("status %d, want %d", rec.Code, tc.status)
			}
			if ct := rec.Header().Get("Content-Type"); ct != ContentType {
				t.Fatalf("content-type %q", ct)
			}
			if got := rec.Header().Get("Retry-After"); got != tc.retry {
				t.Fatalf("retry-after %q, want %q", got, tc.retry)
			}
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			for _, k := range []string{"type", "title", "status", "code"} {
				if _, ok := body[k]; !ok {
					t.Fatalf("missing required %q in %s", k, rec.Body)
				}
			}
			if body["code"] != tc.code || body["title"] != http.StatusText(tc.status) {
				t.Fatalf("body %s", rec.Body)
			}
			if _, ok := body["retryAfter"]; ok {
				t.Fatal("RetryAfter leaked into body")
			}
		})
	}
}

func TestFieldErrorsShape(t *testing.T) {
	b, _ := json.Marshal(Validation(FieldError{Field: "limit", Code: "invalid_limit", Message: "m"}))
	want := `{"type":"about:blank","title":"Bad Request","status":400,"code":"validation_failed","errors":[{"field":"limit","code":"invalid_limit","message":"m"}]}`
	if string(b) != want {
		t.Fatalf("got %s", b)
	}
}

func TestErrorString(t *testing.T) {
	var err error = Conflict("dup", "already exists")
	var p *Problem
	if !errors.As(err, &p) || err.Error() != "dup: already exists" || NotFound("x").Error() != "x" {
		t.Fatalf("got %q", err.Error())
	}
}
