package apiversion

import "testing"

func TestPath(t *testing.T) {
	tests := map[string]string{"/tasks": "/v1/tasks", "/me": "/v1/me", "": "/v1"}
	for in, want := range tests {
		if got := Path(in); got != want {
			t.Fatalf("Path(%q) = %q, want %q", in, got, want)
		}
	}
	if AuthPrefix != "/v1/auth" {
		t.Fatal(AuthPrefix)
	}
}
