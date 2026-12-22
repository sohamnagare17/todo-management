// Package apitime formats and parses the API's dates and times (FR-API-09,
// AP-4): RFC 3339 timestamps in UTC, and the `Due` shape {date, time?}.
package apitime

import (
	"regexp"
	"time"

	"github.com/sohamnagare17/todo-management/contracts/problem"
)

// Layouts used on the wire.
const (
	TimestampLayout = "2006-01-02T15:04:05.000Z07:00" // RFC 3339, UTC, milliseconds
	DateLayout      = "2006-01-02"
	ClockLayout     = "15:04"
)

// Field error codes.
const (
	CodeInvalidTimestamp = "invalid_timestamp"
	CodeInvalidDate      = "invalid_date"
	CodeInvalidTime      = "invalid_time"
)

var clockPattern = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`) // Due.time in api/todo.yaml

// FormatTimestamp renders t in UTC as RFC 3339 with milliseconds.
func FormatTimestamp(t time.Time) string { return t.UTC().Format(TimestampLayout) }

// ParseTimestamp accepts any RFC 3339 timestamp (any offset, any fraction)
// and returns it in UTC. field names the input in the 400 problem.
func ParseTimestamp(field, s string) (time.Time, *problem.Problem) {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}, fieldErr(field, CodeInvalidTimestamp, "must be an RFC 3339 timestamp with time zone")
	}
	return t.UTC(), nil
}

// Due is the API's due shape: a plain date and an optional local HH:MM time,
// both evaluated in the workspace time zone.
type Due struct {
	Date string `json:"date"`
	Time string `json:"time,omitempty"`
}

// Validate checks Date is a real YYYY-MM-DD date and Time, when present, is
// HH:MM. Field names are prefix + ".date" / ".time".
func (d Due) Validate(prefix string) *problem.Problem {
	var errs []problem.FieldError
	if _, err := time.Parse(DateLayout, d.Date); err != nil {
		errs = append(errs, problem.FieldError{Field: prefix + ".date", Code: CodeInvalidDate, Message: "must be a date YYYY-MM-DD"})
	}
	if d.Time != "" && !clockPattern.MatchString(d.Time) {
		errs = append(errs, problem.FieldError{Field: prefix + ".time", Code: CodeInvalidTime, Message: "must be a time HH:MM"})
	}
	if errs != nil {
		return problem.Validation(errs...)
	}
	return nil
}

// DueOf builds the Due for t in loc; withTime=false keeps only the date.
func DueOf(t time.Time, loc *time.Location, withTime bool) Due {
	t = t.In(loc)
	d := Due{Date: t.Format(DateLayout)}
	if withTime {
		d.Time = t.Format(ClockLayout)
	}
	return d
}

func fieldErr(field, code, msg string) *problem.Problem {
	return problem.Validation(problem.FieldError{Field: field, Code: code, Message: msg})
}
