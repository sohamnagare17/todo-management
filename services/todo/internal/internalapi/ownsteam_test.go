package internalapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const secret = "0123456789abcdef0123456789abcdef"

type fakeOwnership struct {
	owns bool
	err  error
	got  string
}

func (f *fakeOwnership) OwnsTeam(_ context.Context, id string) (bool, error) {
	f.got = id
	return f.owns, f.err
}

func call(t *testing.T, svc TeamOwnership, header string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(Route, NewOwnsTeamHandler(svc, secret))
	req := httptest.NewRequest(http.MethodGet, "/internal/v1/users/u-1/owns-team", nil)
	if header != "" {
		req.Header.Set(SecretHeader, header)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestOwnsTeam(t *testing.T) {
	f := &fakeOwnership{owns: true}
	rec := call(t, f, secret)
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"ownsTeam":true}` {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
	if f.got != "u-1" {
		t.Fatalf("user ID not passed through: %q", f.got)
	}
}

func TestNoTeamsStub(t *testing.T) {
	rec := call(t, NoTeams{}, secret)
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"ownsTeam":false}` {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}

func TestOwnsTeamRejectsWrongSecret(t *testing.T) {
	for _, h := range []string{"", "wrong"} {
		rec := call(t, NoTeams{}, h)
		if rec.Code != http.StatusUnauthorized || rec.Header().Get("Content-Type") != "application/problem+json" {
			t.Errorf("secret %q: got %d %s", h, rec.Code, rec.Header().Get("Content-Type"))
		}
	}
}

func TestOwnsTeamServiceError(t *testing.T) {
	rec := call(t, &fakeOwnership{err: errors.New("db down")}, secret)
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "db down") {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}
