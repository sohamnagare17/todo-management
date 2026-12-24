package repo

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/sohamnagare17/todo-management/services/auth/internal/store"
)

const hash = "$argon2id$v=19$m=65536,t=3,p=2$c2FsdA$aGFzaA"

var t0 = time.Date(2026, 12, 24, 10, 0, 0, 123_000_000, time.UTC)

func newRepo(t *testing.T) *Repo {
	t.Helper()
	s, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return New(s)
}

func newUser(t *testing.T, name string) User {
	t.Helper()
	id, err := uuid.NewV7()
	if err != nil {
		t.Fatal(err)
	}
	return User{ID: id, Username: name, DisplayName: "Asha", TimeZone: "Asia/Kolkata",
		PasswordHash: hash, PasswordChangedAt: t0, CreatedAt: t0, UpdatedAt: t0}
}

func create(t *testing.T, r *Repo, u User) {
	t.Helper()
	if err := r.InTx(context.Background(), func(tx *Tx) error { return tx.CreateUser(context.Background(), u) }); err != nil {
		t.Fatal(err)
	}
}

func TestCreateAndReadUser(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	u := newUser(t, "Asha_K")
	create(t, r, u)

	got, err := r.Reader().UserByID(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	u.Version = 1
	if got != u {
		t.Fatalf("round trip:\n got %+v\nwant %+v", got, u)
	}
	// Login ignores letter case (ACS-7) and keeps the name as entered.
	got, err = r.Reader().UserByUsername(ctx, "asha_k")
	if err != nil || got.Username != "Asha_K" {
		t.Fatalf("by username: %+v %v", got, err)
	}
	if _, err := r.Reader().UserByUsername(ctx, "nobody"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing user: %v", err)
	}
	if _, err := r.Reader().UserByID(ctx, uuid.New()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing id: %v", err)
	}
}

func TestUsernameUniqueIgnoringCase(t *testing.T) {
	r := newRepo(t)
	create(t, r, newUser(t, "asha"))
	err := r.InTx(context.Background(), func(tx *Tx) error { return tx.CreateUser(context.Background(), newUser(t, "ASHA")) })
	if !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("want ErrUsernameTaken, got %v", err)
	}
}

func TestSchemaChecksRejectBadRows(t *testing.T) {
	r := newRepo(t)
	cases := map[string]func(*User){
		"short username":    func(u *User) { u.Username = "ab" },
		"long username":     func(u *User) { u.Username = "abcdefghijklmnopqrstuvwxyz12345" },
		"bad character":     func(u *User) { u.Username = "asha k" },
		"empty displayname": func(u *User) { u.DisplayName = "" },
		"plain password":    func(u *User) { u.PasswordHash = "secret" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			u := newUser(t, "valid_name")
			mutate(&u)
			err := r.InTx(context.Background(), func(tx *Tx) error { return tx.CreateUser(context.Background(), u) })
			if err == nil {
				t.Fatal("row accepted, want CHECK failure")
			}
		})
	}
}

func TestUpdateProfileUsesVersion(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	u := newUser(t, "asha")
	create(t, r, u)
	t1 := t0.Add(time.Minute)

	var v int64
	err := r.InTx(ctx, func(tx *Tx) (err error) {
		v, err = tx.UpdateProfile(ctx, u.ID, 1, "Asha K", "UTC", t1)
		return err
	})
	if err != nil || v != 2 {
		t.Fatalf("update: v=%d err=%v", v, err)
	}
	got, _ := r.Reader().UserByID(ctx, u.ID)
	if got.DisplayName != "Asha K" || got.TimeZone != "UTC" || got.Version != 2 || !got.UpdatedAt.Equal(t1) {
		t.Fatalf("after update: %+v", got)
	}
	// A stale If-Match version is refused; an unknown user is not found.
	err = r.InTx(ctx, func(tx *Tx) error { _, err := tx.UpdateProfile(ctx, u.ID, 1, "x", "UTC", t1); return err })
	if !errors.Is(err, ErrVersionMismatch) {
		t.Fatalf("stale version: %v", err)
	}
	err = r.InTx(ctx, func(tx *Tx) error { _, err := tx.UpdateProfile(ctx, uuid.New(), 1, "x", "UTC", t1); return err })
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown user: %v", err)
	}
}

func TestUpdatePasswordAndDelete(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	u := newUser(t, "asha")
	create(t, r, u)
	t1 := t0.Add(time.Hour)
	newHash := hash + "2"

	if err := r.InTx(ctx, func(tx *Tx) error { return tx.UpdatePassword(ctx, u.ID, newHash, t1) }); err != nil {
		t.Fatal(err)
	}
	got, _ := r.Reader().UserByID(ctx, u.ID)
	if got.PasswordHash != newHash || !got.PasswordChangedAt.Equal(t1) || got.Version != 1 {
		t.Fatalf("after password change: %+v (version must not change)", got)
	}
	if err := r.InTx(ctx, func(tx *Tx) error { return tx.UpdatePassword(ctx, uuid.New(), newHash, t1) }); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown user: %v", err)
	}

	setID := uuid.New()
	if err := r.InTx(ctx, func(tx *Tx) error { return tx.ReplaceRecoveryCodes(ctx, u.ID, setID, []string{hash}, t1) }); err != nil {
		t.Fatal(err)
	}
	if err := r.InTx(ctx, func(tx *Tx) error { return tx.DeleteUser(ctx, u.ID) }); err != nil {
		t.Fatal(err)
	}
	if n, _ := r.Reader().CountUnusedRecoveryCodes(ctx, u.ID); n != 0 {
		t.Fatalf("codes left after delete: %d (want cascade)", n)
	}
	if err := r.InTx(ctx, func(tx *Tx) error { return tx.DeleteUser(ctx, u.ID) }); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete: %v", err)
	}
}

func TestRecoveryCodes(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	u := newUser(t, "asha")
	create(t, r, u)

	hashes := make([]string, 10)
	for i := range hashes {
		hashes[i] = hash
	}
	first := uuid.New()
	if err := r.InTx(ctx, func(tx *Tx) error { return tx.ReplaceRecoveryCodes(ctx, u.ID, first, hashes, t0) }); err != nil {
		t.Fatal(err)
	}
	codes, err := r.Reader().UnusedRecoveryCodes(ctx, u.ID)
	if err != nil || len(codes) != 10 || codes[0].SetID != first {
		t.Fatalf("codes: %d %v", len(codes), err)
	}

	// A code works once, even if two requests try it at the same moment.
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = r.InTx(ctx, func(tx *Tx) error { return tx.MarkRecoveryCodeUsed(ctx, codes[0].ID, t0) })
		}()
	}
	wg.Wait()
	used := 0
	for _, e := range errs {
		switch {
		case e == nil:
			used++
		case !errors.Is(e, ErrCodeAlreadyUsed):
			t.Fatalf("unexpected: %v", e)
		}
	}
	if used != 1 {
		t.Fatalf("code used %d times, want exactly 1", used)
	}
	if n, _ := r.Reader().CountUnusedRecoveryCodes(ctx, u.ID); n != 9 {
		t.Fatalf("unused = %d, want 9", n)
	}

	// Regenerating replaces the whole set (AC-2).
	second := uuid.New()
	if err := r.InTx(ctx, func(tx *Tx) error { return tx.ReplaceRecoveryCodes(ctx, u.ID, second, hashes[:3], t0) }); err != nil {
		t.Fatal(err)
	}
	codes, _ = r.Reader().UnusedRecoveryCodes(ctx, u.ID)
	if len(codes) != 3 || codes[0].SetID != second {
		t.Fatalf("after regenerate: %+v", codes)
	}
}

func TestOutboxOrderPublishAndPurge(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	u := newUser(t, "asha")

	// The user and its event commit together (ARC-3); a failure rolls back both.
	boom := errors.New("boom")
	err := r.InTx(ctx, func(tx *Tx) error {
		if err := tx.CreateUser(ctx, u); err != nil {
			return err
		}
		if err := tx.AppendEvent(ctx, Event{ID: uuid.New(), Type: EventUserCreated, UserID: u.ID, Payload: `{}`, CreatedAt: t0}); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatal(err)
	}
	if evs, _ := r.Reader().UnpublishedEvents(ctx, 10); len(evs) != 0 {
		t.Fatalf("event survived rollback: %+v", evs)
	}
	if _, err := r.Reader().UserByID(ctx, u.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("user survived rollback")
	}

	types := []string{EventUserCreated, EventUserProfileUpdated, EventUserDeleted}
	for _, typ := range types {
		e := Event{ID: uuid.New(), Type: typ, UserID: u.ID, Payload: `{"username":"asha"}`, CreatedAt: t0}
		if err := r.InTx(ctx, func(tx *Tx) error { return tx.AppendEvent(ctx, e) }); err != nil {
			t.Fatal(err)
		}
	}
	bad := Event{ID: uuid.New(), Type: "user.other", UserID: u.ID, Payload: `{}`, CreatedAt: t0}
	if err := r.InTx(ctx, func(tx *Tx) error { return tx.AppendEvent(ctx, bad) }); err == nil {
		t.Fatal("unknown event type accepted")
	}

	evs, err := r.Reader().UnpublishedEvents(ctx, 10)
	if err != nil || len(evs) != 3 {
		t.Fatalf("unpublished: %d %v", len(evs), err)
	}
	for i, e := range evs {
		if e.Type != types[i] || (i > 0 && e.Seq <= evs[i-1].Seq) {
			t.Fatalf("order broken at %d: %+v", i, evs)
		}
	}
	if first, _ := r.Reader().UnpublishedEvents(ctx, 1); len(first) != 1 || first[0].Seq != evs[0].Seq {
		t.Fatal("limit ignored")
	}

	for i, e := range evs[:2] {
		at := t0.Add(time.Duration(i) * 24 * time.Hour)
		if err := r.InTx(ctx, func(tx *Tx) error { return tx.MarkEventPublished(ctx, e.Seq, at) }); err != nil {
			t.Fatal(err)
		}
	}
	if left, _ := r.Reader().UnpublishedEvents(ctx, 10); len(left) != 1 || left[0].Seq != evs[2].Seq {
		t.Fatalf("left: %+v", left)
	}
	// Purge removes only published rows older than the cutoff.
	var n int64
	err = r.InTx(ctx, func(tx *Tx) (err error) { n, err = tx.PurgePublishedEvents(ctx, t0.Add(12*time.Hour)); return err })
	if err != nil || n != 1 {
		t.Fatalf("purged %d, err %v", n, err)
	}
}
