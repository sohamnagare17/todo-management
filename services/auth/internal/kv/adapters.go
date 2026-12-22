package kv

import (
	"context"
	"encoding/json"
	"time"

	"github.com/valkey-io/valkey-go"

	"github.com/sohamnagare17/todo-management/contracts/idempotency"
)

// Incr implements ratelimit.Counter: INCR, start the window if new, read the
// time left. EXPIRE NX only sets the expiry once, so retries cannot extend it.
func (c *Client) Incr(ctx context.Context, key string, window time.Duration) (int64, time.Duration, error) {
	res := c.DoMulti(ctx,
		c.B().Incr().Key(key).Build(),
		c.B().Pexpire().Key(key).Milliseconds(window.Milliseconds()).Nx().Build(),
		c.B().Pttl().Key(key).Build(),
	)
	for _, r := range res {
		if err := r.Error(); err != nil {
			return 0, 0, Classify(err)
		}
	}
	n, _ := res[0].AsInt64()
	ttl, _ := res[2].AsInt64()
	return n, time.Duration(ttl) * time.Millisecond, nil
}

// Get implements ratelimit.Counter.
func (c *Client) Get(ctx context.Context, key string) (int64, time.Duration, error) {
	res := c.DoMulti(ctx, c.B().Get().Key(key).Build(), c.B().Pttl().Key(key).Build())
	n, err := res[0].AsInt64()
	if valkey.IsValkeyNil(err) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, Classify(err)
	}
	ttl, err := res[1].AsInt64()
	if err != nil {
		return 0, 0, Classify(err)
	}
	return n, time.Duration(ttl) * time.Millisecond, nil
}

// Idempotency adapts the client to idempotency.Store.
type Idempotency struct{ C *Client }

// Reserve stores rec only if key is free (SET NX); otherwise returns the existing record.
func (s Idempotency) Reserve(ctx context.Context, key string, rec idempotency.Record, ttl time.Duration) (*idempotency.Record, error) {
	b, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	for range 2 { // a second try covers a key that expires between SET and GET
		err := s.C.Do(ctx, s.C.B().Set().Key(key).Value(string(b)).Nx().Px(ttl).Build()).Error()
		if err == nil {
			return nil, nil
		}
		if !valkey.IsValkeyNil(err) {
			return nil, Classify(err)
		}
		raw, err := s.C.Do(ctx, s.C.B().Get().Key(key).Build()).AsBytes()
		if valkey.IsValkeyNil(err) {
			continue
		}
		if err != nil {
			return nil, Classify(err)
		}
		var old idempotency.Record
		if err := json.Unmarshal(raw, &old); err != nil {
			return nil, err
		}
		return &old, nil
	}
	return nil, ErrUnavailable
}

// Save replaces the record, keeping the 24-hour expiry (AP-1).
func (s Idempotency) Save(ctx context.Context, key string, rec idempotency.Record, ttl time.Duration) error {
	b, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	return Classify(s.C.Do(ctx, s.C.B().Set().Key(key).Value(string(b)).Px(ttl).Build()).Error())
}

// Release deletes the record so the request can be retried.
func (s Idempotency) Release(ctx context.Context, key string) error {
	return Classify(s.C.Do(ctx, s.C.B().Del().Key(key).Build()).Error())
}
