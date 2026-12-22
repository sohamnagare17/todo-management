package apitime

import (
	"testing"
	"time"
)

func TestFormatTimestamp(t *testing.T) {
	kolkata := time.FixedZone("IST", 5*3600+1800)
	tests := []struct {
		in   time.Time
		want string
	}{
		{time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC), "2026-12-22T10:00:00.000Z"},
		{time.Date(2026, 12, 22, 10, 0, 0, 123456789, kolkata), "2026-12-22T04:30:00.123Z"},
	}
	for _, tc := range tests {
		if got := FormatTimestamp(tc.in); got != tc.want {
			t.Fatalf("got %s want %s", got, tc.want)
		}
	}
}

func TestParseTimestamp(t *testing.T) {
	tests := []struct {
		in  string
		ok  bool
		utc string
	}{
		{"2026-12-22T10:00:00Z", true, "2026-12-22T10:00:00.000Z"},
		{"2026-12-22T15:30:00.5+05:30", true, "2026-12-22T10:00:00.500Z"},
		{"2026-12-22T10:00:00", false, ""},
		{"2026-12-22", false, ""},
		{"", false, ""},
	}
	for _, tc := range tests {
		got, p := ParseTimestamp("at", tc.in)
		if !tc.ok {
			if p == nil || p.Errors[0].Field != "at" || p.Errors[0].Code != CodeInvalidTimestamp {
				t.Fatalf("%q: want field error, got %+v", tc.in, p)
			}
			continue
		}
		if p != nil || FormatTimestamp(got) != tc.utc || got.Location() != time.UTC {
			t.Fatalf("%q: got %v %+v", tc.in, got, p)
		}
	}
}

func TestDueValidate(t *testing.T) {
	tests := []struct {
		d      Due
		fields []string
	}{
		{Due{Date: "2026-12-25"}, nil},
		{Due{Date: "2026-12-25", Time: "00:00"}, nil},
		{Due{Date: "2026-12-25", Time: "23:59"}, nil},
		{Due{Date: "2026-02-30"}, []string{"due.date"}},
		{Due{Date: "25-12-2026"}, []string{"due.date"}},
		{Due{Date: ""}, []string{"due.date"}},
		{Due{Date: "2026-12-25", Time: "24:00"}, []string{"due.time"}},
		{Due{Date: "2026-12-25", Time: "9:00"}, []string{"due.time"}},
		{Due{Date: "x", Time: "12:60"}, []string{"due.date", "due.time"}},
	}
	for _, tc := range tests {
		p := tc.d.Validate("due")
		if tc.fields == nil {
			if p != nil {
				t.Fatalf("%+v: unexpected %+v", tc.d, p)
			}
			continue
		}
		if p == nil || p.Status != 400 || len(p.Errors) != len(tc.fields) {
			t.Fatalf("%+v: got %+v", tc.d, p)
		}
		for i, f := range tc.fields {
			if p.Errors[i].Field != f {
				t.Fatalf("%+v: field %d = %s want %s", tc.d, i, p.Errors[i].Field, f)
			}
		}
	}
}

func TestDueOf(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no tzdata")
	}
	at := time.Date(2026, 12, 26, 2, 30, 0, 0, time.UTC) // 21:30 on the 25th in New York
	if got := DueOf(at, ny, false); got != (Due{Date: "2026-12-25"}) {
		t.Fatalf("got %+v", got)
	}
	if got := DueOf(at, ny, true); got != (Due{Date: "2026-12-25", Time: "21:30"}) {
		t.Fatalf("got %+v", got)
	}
}
