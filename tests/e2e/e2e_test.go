// Package e2e runs the Gherkin scenarios in features/ with godog against the
// running services (TST-1). See README.md for the environment variables.
package e2e

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	"github.com/cucumber/godog/colors"

	"github.com/sohamnagare17/todo-management/tests/e2e/support"
)

// env is the shared, read-only test environment built once per run.
type env struct {
	authURL, todoURL string
	auth, todo       *support.Spec
	names            *support.Names
}

func TestFeatures(t *testing.T) {
	if os.Getenv("E2E_BASE_URL") == "" {
		t.Skip("E2E_BASE_URL is not set: skipping Gherkin end-to-end scenarios (see tests/e2e/README.md)")
	}
	e, err := newEnv(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	opts := godog.Options{
		Format:      "pretty",
		Output:      colors.Colored(os.Stdout),
		Paths:       []string{"../../features"},
		Tags:        os.Getenv("GODOG_TAGS"),
		Concurrency: 4, // scenarios are independent (TST-2)
		Strict:      true,
		TestingT:    t,
	}
	suite := godog.TestSuite{Name: "e2e", ScenarioInitializer: e.initScenario, Options: &opts}
	if suite.Run() != 0 {
		t.Fatal("Gherkin scenarios failed")
	}
}

func newEnv(ctx context.Context) (*env, error) {
	base := strings.TrimRight(os.Getenv("E2E_BASE_URL"), "/")
	e := &env{authURL: urlFromEnv("E2E_AUTH_URL", base), todoURL: urlFromEnv("E2E_TODO_URL", base)}
	var err error
	if e.auth, err = support.LoadSpec(ctx, "../../api/auth.yaml"); err != nil {
		return nil, err
	}
	if e.todo, err = support.LoadSpec(ctx, "../../api/todo.yaml"); err != nil {
		return nil, err
	}
	runID, err := support.RunID()
	if err != nil {
		return nil, err
	}
	fmt.Printf("e2e run id: %s\n", runID)
	e.names = support.NewNames(runID)
	return e, nil
}

// urlFromEnv returns the variable's value, or base when it is unset. The
// ingress routes /v1/auth to Auth and other /v1 paths to TODO (ARC-12), so
// API calls can share E2E_BASE_URL; probes such as /healthz are not routed
// and need the per-service URLs.
func urlFromEnv(name, base string) string {
	if v := os.Getenv(name); v != "" {
		return strings.TrimRight(v, "/")
	}
	return base
}

// scenario holds the state of one scenario; nothing is shared between scenarios.
type scenario struct {
	*env
	status int
}

func (e *env) initScenario(sc *godog.ScenarioContext) {
	s := &scenario{env: e}
	sc.Step(`^the (auth|todo) service health is checked$`, s.healthIsChecked)
	sc.Step(`^the response status is (\d+)$`, s.responseStatusIs)
}
