// Package repo is the Auth service's repository layer (ARC-6): it wraps the
// sqlc-generated queries (DBD-1) with domain types and named errors, so the
// service layer never sees SQL, BLOB IDs or millisecond integers (DBD-2).
package repo

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/sohamnagare17/todo-management/services/auth/internal/store"
	"github.com/sohamnagare17/todo-management/services/auth/internal/store/db"
)

// Named errors returned by the repository.
var (
	ErrNotFound        = errors.New("repo: not found")
	ErrUsernameTaken   = errors.New("repo: username taken")
	ErrVersionMismatch = errors.New("repo: version mismatch")
	ErrCodeAlreadyUsed = errors.New("repo: recovery code already used")
)

// User is an account (DBD-6).
type User struct {
	ID                uuid.UUID
	Username          string // as entered
	DisplayName       string
	TimeZone          string
	PasswordHash      string // argon2id (DBD-7)
	PasswordChangedAt time.Time
	Version           int64 // profile ETag (API-2f)
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// RecoveryCode is one stored, hashed recovery code.
type RecoveryCode struct {
	ID       uuid.UUID
	SetID    uuid.UUID
	CodeHash string
}

// Event types written to the outbox (API-19).
const (
	EventUserCreated        = "user.created"
	EventUserProfileUpdated = "user.profile_updated"
	EventUserDeleted        = "user.deleted"
)

// Event is one outbox row.
type Event struct {
	Seq       int64 // publication order (DBD-7)
	ID        uuid.UUID
	Type      string
	UserID    uuid.UUID
	Payload   string // JSON "data" of the envelope
	CreatedAt time.Time
}

// NormalizeUsername gives the case-insensitive form used for uniqueness and login (ACS-7).
func NormalizeUsername(username string) string { return strings.ToLower(username) }

// Repo gives access to the Auth tables.
type Repo struct{ s *store.Store }

// New returns a repository over an opened store.
func New(s *store.Store) *Repo { return &Repo{s: s} }

// Tx is a set of repository operations bound to one connection or transaction.
type Tx struct{ q *db.Queries }

// InTx runs fn in one write transaction (ARC-3: a change and its outbox event commit together).
func (r *Repo) InTx(ctx context.Context, fn func(tx *Tx) error) error {
	return r.s.InTx(ctx, func(t *sql.Tx) error { return fn(&Tx{q: db.New(t)}) })
}

// Reader returns operations on the read-only pool, for reads outside a transaction.
func (r *Repo) Reader() *Tx { return &Tx{q: db.New(r.s.Read)} }

func ms(t time.Time) int64     { return t.UnixMilli() }
func fromMS(v int64) time.Time { return time.UnixMilli(v).UTC() }

func toUser(u db.User) (User, error) {
	id, err := uuid.FromBytes(u.ID)
	if err != nil {
		return User{}, err
	}
	return User{
		ID: id, Username: u.Username, DisplayName: u.DisplayName, TimeZone: u.TimeZone,
		PasswordHash: u.PasswordHash, PasswordChangedAt: fromMS(u.PasswordChangedAt),
		Version: u.Version, CreatedAt: fromMS(u.CreatedAt), UpdatedAt: fromMS(u.UpdatedAt),
	}, nil
}

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func isUniqueViolation(err error, column string) bool {
	var se *sqlite.Error
	return errors.As(err, &se) && se.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE &&
		strings.Contains(se.Error(), column)
}

// CreateUser inserts u with version 1; ErrUsernameTaken if the name exists in any letter case.
func (t *Tx) CreateUser(ctx context.Context, u User) error {
	err := t.q.CreateUser(ctx, db.CreateUserParams{
		ID: u.ID[:], Username: u.Username, UsernameNorm: NormalizeUsername(u.Username),
		DisplayName: u.DisplayName, TimeZone: u.TimeZone, PasswordHash: u.PasswordHash,
		PasswordChangedAt: ms(u.PasswordChangedAt), CreatedAt: ms(u.CreatedAt), UpdatedAt: ms(u.UpdatedAt),
	})
	if isUniqueViolation(err, "users.username_norm") {
		return ErrUsernameTaken
	}
	return err
}

// UserByID returns the user or ErrNotFound.
func (t *Tx) UserByID(ctx context.Context, id uuid.UUID) (User, error) {
	u, err := t.q.GetUserByID(ctx, id[:])
	if err != nil {
		return User{}, notFound(err)
	}
	return toUser(u)
}

// UserByUsername looks the user up ignoring letter case (ACS-7), or ErrNotFound.
func (t *Tx) UserByUsername(ctx context.Context, username string) (User, error) {
	u, err := t.q.GetUserByUsernameNorm(ctx, NormalizeUsername(username))
	if err != nil {
		return User{}, notFound(err)
	}
	return toUser(u)
}

// UpdateProfile changes the display name and time zone if the stored version is
// still expectedVersion (If-Match), and returns the new version.
// ErrNotFound if the user is gone; ErrVersionMismatch if the version is stale.
func (t *Tx) UpdateProfile(ctx context.Context, id uuid.UUID, expectedVersion int64, displayName, timeZone string, at time.Time) (int64, error) {
	n, err := t.q.UpdateProfile(ctx, db.UpdateProfileParams{
		DisplayName: displayName, TimeZone: timeZone, UpdatedAt: ms(at), ID: id[:], Version: expectedVersion,
	})
	if err != nil {
		return 0, err
	}
	if n == 0 {
		if _, err := t.q.GetUserByID(ctx, id[:]); err != nil {
			return 0, notFound(err)
		}
		return 0, ErrVersionMismatch
	}
	return expectedVersion + 1, nil
}

// UpdatePassword stores a new hash; ErrNotFound if the user is gone.
func (t *Tx) UpdatePassword(ctx context.Context, id uuid.UUID, hash string, at time.Time) error {
	n, err := t.q.UpdatePassword(ctx, db.UpdatePasswordParams{
		PasswordHash: hash, PasswordChangedAt: ms(at), UpdatedAt: ms(at), ID: id[:],
	})
	if err == nil && n == 0 {
		err = ErrNotFound
	}
	return err
}

// DeleteUser removes the user; recovery codes go with it (ON DELETE CASCADE). ErrNotFound if gone.
func (t *Tx) DeleteUser(ctx context.Context, id uuid.UUID) error {
	n, err := t.q.DeleteUser(ctx, id[:])
	if err == nil && n == 0 {
		err = ErrNotFound
	}
	return err
}

// ReplaceRecoveryCodes deletes the user's codes and stores a new set (AC-2).
func (t *Tx) ReplaceRecoveryCodes(ctx context.Context, userID, setID uuid.UUID, hashes []string, at time.Time) error {
	if err := t.q.DeleteRecoveryCodes(ctx, userID[:]); err != nil {
		return err
	}
	for _, h := range hashes {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		if err := t.q.InsertRecoveryCode(ctx, db.InsertRecoveryCodeParams{
			ID: id[:], UserID: userID[:], SetID: setID[:], CodeHash: h, CreatedAt: ms(at),
		}); err != nil {
			return err
		}
	}
	return nil
}

// UnusedRecoveryCodes lists the user's codes that have not been used.
func (t *Tx) UnusedRecoveryCodes(ctx context.Context, userID uuid.UUID) ([]RecoveryCode, error) {
	rows, err := t.q.ListUnusedRecoveryCodes(ctx, userID[:])
	if err != nil {
		return nil, err
	}
	out := make([]RecoveryCode, 0, len(rows))
	for _, r := range rows {
		id, err := uuid.FromBytes(r.ID)
		if err != nil {
			return nil, err
		}
		set, err := uuid.FromBytes(r.SetID)
		if err != nil {
			return nil, err
		}
		out = append(out, RecoveryCode{ID: id, SetID: set, CodeHash: r.CodeHash})
	}
	return out, nil
}

// CountUnusedRecoveryCodes returns how many codes the user has left.
func (t *Tx) CountUnusedRecoveryCodes(ctx context.Context, userID uuid.UUID) (int64, error) {
	return t.q.CountUnusedRecoveryCodes(ctx, userID[:])
}

// MarkRecoveryCodeUsed uses a code once; ErrCodeAlreadyUsed if it was used (or removed) already.
func (t *Tx) MarkRecoveryCodeUsed(ctx context.Context, codeID uuid.UUID, at time.Time) error {
	n, err := t.q.MarkRecoveryCodeUsed(ctx, db.MarkRecoveryCodeUsedParams{UsedAt: sql.NullInt64{Int64: ms(at), Valid: true}, ID: codeID[:]})
	if err == nil && n == 0 {
		err = ErrCodeAlreadyUsed
	}
	return err
}

// AppendEvent writes an event to the outbox; call it in the same InTx as the change (ARC-3).
func (t *Tx) AppendEvent(ctx context.Context, e Event) error {
	return t.q.InsertOutboxEvent(ctx, db.InsertOutboxEventParams{
		EventID: e.ID[:], Type: e.Type, UserID: e.UserID[:], Payload: e.Payload, CreatedAt: ms(e.CreatedAt),
	})
}

// UnpublishedEvents returns up to limit unpublished events, oldest first.
func (t *Tx) UnpublishedEvents(ctx context.Context, limit int) ([]Event, error) {
	rows, err := t.q.ListUnpublishedOutbox(ctx, int64(limit))
	if err != nil {
		return nil, err
	}
	out := make([]Event, 0, len(rows))
	for _, r := range rows {
		id, err := uuid.FromBytes(r.EventID)
		if err != nil {
			return nil, err
		}
		uid, err := uuid.FromBytes(r.UserID)
		if err != nil {
			return nil, err
		}
		out = append(out, Event{Seq: r.ID, ID: id, Type: r.Type, UserID: uid, Payload: r.Payload, CreatedAt: fromMS(r.CreatedAt)})
	}
	return out, nil
}

// MarkEventPublished records that the event at seq was published.
func (t *Tx) MarkEventPublished(ctx context.Context, seq int64, at time.Time) error {
	return t.q.MarkOutboxPublished(ctx, db.MarkOutboxPublishedParams{PublishedAt: sql.NullInt64{Int64: ms(at), Valid: true}, ID: seq})
}

// PurgePublishedEvents deletes events published before cutoff and returns how many.
func (t *Tx) PurgePublishedEvents(ctx context.Context, cutoff time.Time) (int64, error) {
	return t.q.DeletePublishedOutboxBefore(ctx, sql.NullInt64{Int64: ms(cutoff), Valid: true})
}
