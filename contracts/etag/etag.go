// Package etag implements version-based ETag / If-Match concurrency
// (FR-API-04, API-2 f, API-4).
package etag

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/sohamnagare17/todo-management/contracts/problem"
)

// FromVersion is the strong ETag for a row version, e.g. `"7"`.
func FromVersion(version int64) string {
	return `"` + strconv.FormatInt(version, 10) + `"`
}

// Set writes the ETag header for version.
func Set(w http.ResponseWriter, version int64) {
	w.Header().Set("ETag", FromVersion(version))
}

// CheckIfMatch returns nil when If-Match matches currentVersion, a 428 when
// the header is missing, and a 412 otherwise. Comparison is strong (weak
// tags never match); `*` matches any existing resource (RFC 9110).
func CheckIfMatch(r *http.Request, currentVersion int64) *problem.Problem {
	values := r.Header.Values("If-Match")
	if len(values) == 0 {
		return problem.PreconditionRequired()
	}
	want := FromVersion(currentVersion)
	for _, v := range values {
		for _, tag := range strings.Split(v, ",") {
			tag = strings.TrimSpace(tag)
			if tag == "*" || tag == want {
				return nil
			}
		}
	}
	return problem.PreconditionFailed()
}
