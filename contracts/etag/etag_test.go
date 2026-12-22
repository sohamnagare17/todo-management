package etag

import (
	"net/http/httptest"
	"testing"
)

func TestCheckIfMatch(t *testing.T) {
	tests := []struct {
		name    string
		headers []string
		status  int
	}{
		{"missing", nil, 428},
		{"match", []string{`"7"`}, 0},
		{"stale", []string{`"6"`}, 412},
		{"unquoted", []string{`7`}, 412},
		{"weak never matches", []string{`W/"7"`}, 412},
		{"list", []string{`"5", "7"`}, 0},
		{"multiple headers", []string{`"5"`, `"7"`}, 0},
		{"star", []string{`*`}, 0},
		{"empty value", []string{``}, 412},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("PATCH", "/v1/tasks/x", nil)
			for _, h := range tc.headers {
				r.Header.Add("If-Match", h)
			}
			p := CheckIfMatch(r, 7)
			if tc.status == 0 && p != nil || tc.status != 0 && (p == nil || p.Status != tc.status) {
				t.Fatalf("got %+v, want %d", p, tc.status)
			}
		})
	}
}

func TestSet(t *testing.T) {
	rec := httptest.NewRecorder()
	Set(rec, 42)
	if got := rec.Header().Get("ETag"); got != `"42"` {
		t.Fatalf("got %q", got)
	}
}
