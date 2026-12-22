// Package page implements opaque cursor pagination (AP-2, FR-API-06):
// `?limit=` (default 20, 1..100) and `?cursor=`, answered with
// `{ "items": [...], "nextCursor": "..." }`.
package page

import (
	"encoding/base64"
	"encoding/json"
	"net/url"
	"strconv"

	"github.com/sohamnagare17/todo-management/contracts/problem"
)

// Limit bounds, from the Limit parameter in api/*.yaml.
const (
	DefaultLimit = 20
	MaxLimit     = 100
	MinLimit     = 1
)

// Field error codes.
const (
	CodeInvalidLimit  = "invalid_limit"
	CodeInvalidCursor = "invalid_cursor"
)

// Page is the response body of every list.
type Page[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"nextCursor,omitempty"`
}

// New returns a page; a nil slice becomes [] so `items` is never null.
func New[T any](items []T, nextCursor string) Page[T] {
	if items == nil {
		items = []T{}
	}
	return Page[T]{Items: items, NextCursor: nextCursor}
}

// ParseLimit reads `limit` from q. Missing means DefaultLimit; anything not an
// integer in [MinLimit, MaxLimit] is a 400 with a field error.
func ParseLimit(q url.Values) (int, *problem.Problem) {
	raw := q.Get("limit")
	if raw == "" {
		return DefaultLimit, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < MinLimit || n > MaxLimit {
		return 0, problem.Validation(problem.FieldError{
			Field: "limit", Code: CodeInvalidLimit, Message: "limit must be an integer from 1 to 100",
		})
	}
	return n, nil
}

// EncodeCursor turns any JSON-serialisable position into an opaque cursor
// (unpadded base64url of its JSON).
func EncodeCursor(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// DecodeCursor reverses EncodeCursor into dst. Malformed input is a 400 with
// a field error on `cursor`.
func DecodeCursor(cursor string, dst any) *problem.Problem {
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err == nil {
		err = json.Unmarshal(b, dst)
	}
	if err != nil {
		return problem.Validation(problem.FieldError{
			Field: "cursor", Code: CodeInvalidCursor, Message: "cursor is not valid",
		})
	}
	return nil
}

// ParseCursor reads `cursor` from q into dst; it reports false when absent.
func ParseCursor(q url.Values, dst any) (bool, *problem.Problem) {
	raw := q.Get("cursor")
	if raw == "" {
		return false, nil
	}
	if p := DecodeCursor(raw, dst); p != nil {
		return false, p
	}
	return true, nil
}
