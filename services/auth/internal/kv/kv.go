// Package kv connects the service to Valkey, which holds sessions, rate-limit
// counters, idempotency keys and the user events stream (ARC-2, ARC-3, ARC-8).
package kv

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/valkey-io/valkey-go"
)

// ErrUnavailable means Valkey could not be reached. Requests that need it
// answer 503 with Retry-After, never a wrong 401 (API-21).
var ErrUnavailable = errors.New("valkey unavailable")

// Options configure the connection.
type Options struct {
	Addr     string // host:port
	Password string // optional; from a Kubernetes Secret
	Timeout  time.Duration
}

// Client wraps the Valkey client.
type Client struct {
	valkey.Client
}

// Open connects to Valkey. It fails if Valkey cannot be reached at startup;
// afterwards the client reconnects by itself.
func Open(opts Options) (*Client, error) {
	if opts.Addr == "" {
		return nil, errors.New("valkey address is empty")
	}
	if opts.Timeout == 0 {
		opts.Timeout = 2 * time.Second
	}
	c, err := valkey.NewClient(valkey.ClientOption{
		InitAddress:      []string{opts.Addr},
		Password:         opts.Password,
		DisableCache:     true, // values must always be read fresh (sessions, limits)
		Dialer:           net.Dialer{Timeout: opts.Timeout},
		ConnWriteTimeout: opts.Timeout,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return &Client{Client: c}, nil
}

// Ping checks the connection; it is the Valkey readiness check (ARC-14).
func (c *Client) Ping(ctx context.Context) error {
	return Classify(c.Do(ctx, c.B().Ping().Build()).Error())
}

// Classify turns connection-level failures into ErrUnavailable so callers can
// answer 503 (API-21). Valkey "nil" replies and command errors pass through.
func Classify(err error) error {
	if err == nil || valkey.IsValkeyNil(err) {
		return err
	}
	var verr *valkey.ValkeyError
	if errors.As(err, &verr) {
		return err // the server answered: not an availability problem
	}
	if errors.Is(err, context.Canceled) {
		return err
	}
	return fmt.Errorf("%w: %v", ErrUnavailable, err)
}
