package kv

import (
	"context"
	"testing"
	"time"

	"github.com/sohamnagare17/todo-management/contracts/idempotency"
	"github.com/sohamnagare17/todo-management/contracts/ratelimit"
)

func TestAdaptersAgainstValkey(t *testing.T) {
	_, addr := startValkey(t)
	ctx := context.Background()
	c, err := Open(Options{Addr: addr})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	t.Run("rate limit counter", func(t *testing.T) {
		l := ratelimit.New(c)
		lim := ratelimit.Limit{Name: "it", Max: 2, Window: time.Minute}
		for i := range 2 {
			if p, err := l.Hit(ctx, lim, "s"); p != nil || err != nil {
				t.Fatalf("hit %d: %v %v", i+1, p, err)
			}
		}
		p, err := l.Hit(ctx, lim, "s")
		if err != nil || p == nil || p.RetryAfter < 59 || p.RetryAfter > 60 {
			t.Fatalf("3rd hit: %+v %v", p, err)
		}
		if p, err := l.Check(ctx, lim, "s"); p == nil || err != nil {
			t.Fatalf("check over limit: %v %v", p, err)
		}
		if p, err := l.Check(ctx, lim, "fresh"); p != nil || err != nil {
			t.Fatalf("check on a new subject: %v %v", p, err)
		}
	})

	t.Run("idempotency store", func(t *testing.T) {
		s := Idempotency{C: c}
		rec := idempotency.Record{Fingerprint: "fp"}
		if old, err := s.Reserve(ctx, "idem:k", rec, time.Minute); old != nil || err != nil {
			t.Fatalf("first reserve: %v %v", old, err)
		}
		old, err := s.Reserve(ctx, "idem:k", rec, time.Minute)
		if err != nil || old == nil || old.Done {
			t.Fatalf("second reserve must see the pending record: %+v %v", old, err)
		}
		done := idempotency.Record{Fingerprint: "fp", Done: true, Status: 201, ContentType: "application/json", Body: []byte(`{"id":1}`)}
		if err := s.Save(ctx, "idem:k", done, time.Minute); err != nil {
			t.Fatal(err)
		}
		old, err = s.Reserve(ctx, "idem:k", rec, time.Minute)
		if err != nil || old == nil || !old.Done || old.Status != 201 || string(old.Body) != `{"id":1}` {
			t.Fatalf("saved record: %+v %v", old, err)
		}
		if err := s.Release(ctx, "idem:k"); err != nil {
			t.Fatal(err)
		}
		if old, err := s.Reserve(ctx, "idem:k", rec, time.Minute); old != nil || err != nil {
			t.Fatalf("after release the key must be free: %v %v", old, err)
		}
	})
}
