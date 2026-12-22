package support

import (
	"crypto/rand"
	"fmt"
	"os"
	"regexp"
	"sync/atomic"
)

// Username rules from api/auth.yaml (signUp): 3-30 chars of [A-Za-z0-9_-].
var (
	usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{3,30}$`)
	runIDPattern    = regexp.MustCompile(`^[a-z0-9]{1,12}$`)
)

const runIDAlphabet = "abcdefghijklmnopqrstuvwxyz0123456789"

// RunID returns E2E_RUN_ID if set, or a random 8-character id, so names from
// repeated runs never collide (TST-6).
func RunID() (string, error) {
	if id := os.Getenv("E2E_RUN_ID"); id != "" {
		if !runIDPattern.MatchString(id) {
			return "", fmt.Errorf("E2E_RUN_ID %q must match %s", id, runIDPattern)
		}
		return id, nil
	}
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = runIDAlphabet[int(b[i])%len(runIDAlphabet)]
	}
	return string(b), nil
}

// Names produces run-unique usernames such as asha_<runId>_<n>. It is safe
// for concurrent use by parallel scenarios.
type Names struct {
	runID string
	n     atomic.Int64
}

// NewNames returns a generator for the given run id.
func NewNames(runID string) *Names { return &Names{runID: runID} }

// Username returns a new username for base (for example "asha").
func (g *Names) Username(base string) (string, error) {
	name := fmt.Sprintf("%s_%s_%d", base, g.runID, g.n.Add(1))
	if !usernamePattern.MatchString(name) {
		return "", fmt.Errorf("username %q breaks the spec rules %s", name, usernamePattern)
	}
	return name, nil
}
