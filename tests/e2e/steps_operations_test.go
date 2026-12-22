package e2e

import (
	"context"
	"fmt"

	"github.com/sohamnagare17/todo-management/tests/e2e/client/authclient"
	"github.com/sohamnagare17/todo-management/tests/e2e/client/todoclient"
)

func (s *scenario) healthIsChecked(ctx context.Context, service string) error {
	switch service {
	case "auth":
		c, err := authclient.NewClient(s.authURL, authclient.WithHTTPClient(s.auth.HTTPClient()))
		if err != nil {
			return err
		}
		resp, err := c.Healthz(ctx)
		if err != nil {
			return err
		}
		s.status = resp.StatusCode
		return resp.Body.Close()
	case "todo":
		c, err := todoclient.NewClient(s.todoURL, todoclient.WithHTTPClient(s.todo.HTTPClient()))
		if err != nil {
			return err
		}
		resp, err := c.Healthz(ctx)
		if err != nil {
			return err
		}
		s.status = resp.StatusCode
		return resp.Body.Close()
	}
	return fmt.Errorf("unknown service %q", service)
}

func (s *scenario) responseStatusIs(want int) error {
	if s.status != want {
		return fmt.Errorf("status %d, want %d", s.status, want)
	}
	return nil
}
