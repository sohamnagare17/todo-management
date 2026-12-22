package kv

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"github.com/valkey-io/valkey-go"
)

// startValkey runs a real Valkey in Docker (TST-4). Skipped with -short.
func startValkey(t *testing.T) (testcontainers.Container, string) {
	t.Helper()
	if testing.Short() {
		t.Skip("needs Docker; skipped with -short")
	}
	ctx := context.Background()
	c, err := testcontainers.Run(ctx, "valkey/valkey:8-alpine",
		testcontainers.WithExposedPorts("6379/tcp"),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("6379/tcp").WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		t.Fatalf("start valkey: %v", err)
	}
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(c) })
	addr, err := c.PortEndpoint(ctx, "6379/tcp", "")
	if err != nil {
		t.Fatal(err)
	}
	return c, addr
}

func TestOpenPingAndUnavailable(t *testing.T) {
	c, addr := startValkey(t)
	ctx := context.Background()

	cl, err := Open(Options{Addr: addr})
	if err != nil {
		t.Fatal(err)
	}
	defer cl.Close()
	if err := cl.Ping(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}

	// Stop Valkey: requests must report ErrUnavailable (API-21), not hang.
	stop := 5 * time.Second
	if err := c.Stop(ctx, &stop); err != nil {
		t.Fatal(err)
	}
	pctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := cl.Ping(pctx); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("ping after stop = %v, want ErrUnavailable", err)
	}
}

func TestOpenFailsWhenUnreachable(t *testing.T) {
	_, err := Open(Options{Addr: "127.0.0.1:1", Timeout: 300 * time.Millisecond})
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("got %v, want ErrUnavailable", err)
	}
	if _, err := Open(Options{}); err == nil {
		t.Fatal("expected an error for an empty address")
	}
}

func TestClassify(t *testing.T) {
	if Classify(nil) != nil {
		t.Fatal("nil must stay nil")
	}
	if err := Classify(valkey.Nil); !valkey.IsValkeyNil(err) || errors.Is(err, ErrUnavailable) {
		t.Fatalf("valkey nil must pass through, got %v", err)
	}
	if err := Classify(context.Canceled); errors.Is(err, ErrUnavailable) {
		t.Fatal("cancellation is not unavailability")
	}
	if err := Classify(errors.New("dial tcp: connection refused")); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("connection errors must be ErrUnavailable, got %v", err)
	}
}
