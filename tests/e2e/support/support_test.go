package support

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRunIDFromEnv(t *testing.T) {
	t.Setenv("E2E_RUN_ID", "abc123")
	id, err := RunID()
	if err != nil || id != "abc123" {
		t.Fatalf("RunID() = %q, %v", id, err)
	}
	t.Setenv("E2E_RUN_ID", "Bad-Id")
	if _, err := RunID(); err == nil {
		t.Fatal("expected error for invalid E2E_RUN_ID")
	}
}

func TestRandomRunIDAndUsernames(t *testing.T) {
	t.Setenv("E2E_RUN_ID", "")
	id, err := RunID()
	if err != nil || len(id) != 8 {
		t.Fatalf("RunID() = %q, %v", id, err)
	}
	g := NewNames(id)
	a, _ := g.Username("asha")
	b, err := g.Username("asha")
	if err != nil || a == b || !strings.HasPrefix(a, "asha_"+id+"_") {
		t.Fatalf("usernames %q %q, %v", a, b, err)
	}
	if _, err := NewNames(id).Username(strings.Repeat("x", 25)); err == nil {
		t.Fatal("expected error for a username over 30 characters")
	}
}

func TestSpecsLoad(t *testing.T) {
	for _, f := range []string{"auth.yaml", "todo.yaml"} {
		if _, err := LoadSpec(t.Context(), "../../../api/"+f); err != nil {
			t.Fatal(err)
		}
	}
}

func TestValidatingClient(t *testing.T) {
	spec, err := LoadSpec(t.Context(), "../../../api/auth.yaml")
	if err != nil {
		t.Fatal(err)
	}
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
	defer srv.Close()
	get := func() error {
		resp, err := spec.HTTPClient().Get(srv.URL + "/healthz")
		if err == nil {
			_ = resp.Body.Close()
		}
		return err
	}
	if err := get(); err != nil {
		t.Fatalf("200 from /healthz should match the spec: %v", err)
	}
	status = http.StatusTeapot
	if err := get(); err == nil {
		t.Fatal("418 from /healthz is not in the spec and should fail")
	}
}
