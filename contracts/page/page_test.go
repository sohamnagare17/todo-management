package page

import (
	"encoding/json"
	"net/url"
	"testing"
)

func TestParseLimit(t *testing.T) {
	tests := []struct {
		raw  string
		want int
		bad  bool
	}{
		{"", DefaultLimit, false}, {"1", 1, false}, {"100", 100, false}, {"55", 55, false},
		{"0", 0, true}, {"101", 0, true}, {"-3", 0, true}, {"abc", 0, true}, {"2.5", 0, true},
	}
	for _, tc := range tests {
		q := url.Values{}
		if tc.raw != "" {
			q.Set("limit", tc.raw)
		}
		got, p := ParseLimit(q)
		if tc.bad {
			if p == nil || p.Status != 400 || p.Errors[0].Field != "limit" || p.Errors[0].Code != CodeInvalidLimit {
				t.Fatalf("limit %q: want 400 field error, got %+v", tc.raw, p)
			}
			continue
		}
		if p != nil || got != tc.want {
			t.Fatalf("limit %q: got %d %+v", tc.raw, got, p)
		}
	}
}

type pos struct {
	K string `json:"k"`
	N int    `json:"n"`
}

func TestCursorRoundTrip(t *testing.T) {
	c, err := EncodeCursor(pos{"0190-abc", 7})
	if err != nil {
		t.Fatal(err)
	}
	var got pos
	ok, p := ParseCursor(url.Values{"cursor": {c}}, &got)
	if !ok || p != nil || got != (pos{"0190-abc", 7}) {
		t.Fatalf("got %v %v %+v", ok, p, got)
	}
}

func TestCursorErrors(t *testing.T) {
	if _, err := EncodeCursor(func() {}); err == nil {
		t.Fatal("want marshal error")
	}
	if ok, p := ParseCursor(url.Values{}, &pos{}); ok || p != nil {
		t.Fatal("absent cursor")
	}
	for _, c := range []string{"!!!", "bm90IGpzb24", "W10"} { // bad base64, not JSON, wrong JSON type
		ok, p := ParseCursor(url.Values{"cursor": {c}}, &pos{})
		if ok || p == nil || p.Status != 400 || p.Errors[0].Field != "cursor" || p.Errors[0].Code != CodeInvalidCursor {
			t.Fatalf("cursor %q: got %v %+v", c, ok, p)
		}
	}
}

func TestPageJSON(t *testing.T) {
	tests := []struct {
		p    Page[int]
		want string
	}{
		{New[int](nil, ""), `{"items":[]}`},
		{New([]int{1, 2}, "abc"), `{"items":[1,2],"nextCursor":"abc"}`},
	}
	for _, tc := range tests {
		b, _ := json.Marshal(tc.p)
		if string(b) != tc.want {
			t.Fatalf("got %s want %s", b, tc.want)
		}
	}
}
