package clock

import (
	"testing"
	"time"
)

func TestFake(t *testing.T) {
	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("x", 3600))
	f := NewFake(start)
	if !f.Now().Equal(start) || f.Now().Location() != time.UTC {
		t.Fatalf("NewFake: %v", f.Now())
	}
	f.Advance(90 * time.Minute)
	if want := start.Add(90 * time.Minute); !f.Now().Equal(want) {
		t.Fatalf("Advance: %v, want %v", f.Now(), want)
	}
	f.Set(start)
	if !f.Now().Equal(start) {
		t.Fatalf("Set: %v", f.Now())
	}
}

func TestRealIsUTC(t *testing.T) {
	var c Clock = Real{}
	if c.Now().Location() != time.UTC {
		t.Fatal("Real clock must return UTC")
	}
}
