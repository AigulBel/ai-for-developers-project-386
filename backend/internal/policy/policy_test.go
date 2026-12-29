package policy

import (
	"testing"
	"time"
)

func TestWindowForTomorrowAnd14Days(t *testing.T) {
	now := time.Date(2026, time.December, 18, 23, 59, 0, 0, Location)
	window := WindowFrom(now, 30)

	if window.Start != "2026-12-19" {
		t.Fatalf("window start = %q, want 2026-12-19", window.Start)
	}
	if window.End != "2027-01-01" {
		t.Fatalf("window end = %q, want 2027-01-01", window.End)
	}
	if len(window.Days) != 14 {
		t.Fatalf("days = %d, want 14", len(window.Days))
	}
	if window.Days[0].Date != "2026-12-19" || window.Days[13].Date != "2027-01-01" {
		t.Fatalf("unexpected day range: %s .. %s", window.Days[0].Date, window.Days[13].Date)
	}

	first := window.Days[0].Slots[0]
	wantStart := time.Date(2026, time.December, 19, 9, 0, 0, 0, Location)
	if !first.Start.Equal(wantStart) || first.End.Sub(first.Start) != 30*time.Minute {
		t.Fatalf("first slot = %v-%v, want %v-%v", first.Start, first.End, wantStart, wantStart.Add(30*time.Minute))
	}
	last := window.Days[0].Slots[len(window.Days[0].Slots)-1]
	wantLastEnd := time.Date(2026, time.December, 19, 18, 0, 0, 0, Location)
	if !last.End.Equal(wantLastEnd) {
		t.Fatalf("last slot end = %v, want %v", last.End, wantLastEnd)
	}
	if len(window.Days[0].Slots) != 18 {
		t.Fatalf("30-minute slots per day = %d, want 18", len(window.Days[0].Slots))
	}
}

func TestSlotStepAndTail(t *testing.T) {
	now := time.Date(2026, time.December, 18, 10, 0, 0, 0, Location)

	window90 := WindowFrom(now, 90)
	if got := len(window90.Days[0].Slots); got != 6 {
		t.Fatalf("90-minute slots = %d, want 6", got)
	}
	if got := window90.Days[0].Slots[1].Start.Format("15:04"); got != "10:30" {
		t.Fatalf("second 90-minute slot starts %s, want 10:30", got)
	}

	window120 := WindowFrom(now, 120)
	if got := len(window120.Days[0].Slots); got != 4 {
		t.Fatalf("120-minute slots = %d, want 4", got)
	}
	last := window120.Days[0].Slots[3]
	if got := last.Start.Format("15:04"); got != "15:00" {
		t.Fatalf("last 120-minute slot starts %s, want 15:00", got)
	}
	if got := last.End.Format("15:04"); got != "17:00" {
		t.Fatalf("last 120-minute slot ends %s, want 17:00", got)
	}
}

func TestCandidateSlot(t *testing.T) {
	now := time.Date(2026, time.December, 18, 10, 0, 0, 0, Location)

	validStart := time.Date(2026, time.December, 19, 6, 0, 0, 0, time.UTC) // 09:00 Moscow
	slot, ok := CandidateSlot(now, 30, validStart)
	if !ok {
		t.Fatal("expected 09:00 Moscow to be a candidate")
	}
	if slot.End.Sub(slot.Start) != 30*time.Minute {
		t.Fatalf("slot duration = %v, want 30m", slot.End.Sub(slot.Start))
	}

	cases := []struct {
		name  string
		start time.Time
		dur   int
	}{
		{"today is excluded", time.Date(2026, time.December, 18, 9, 0, 0, 0, Location), 30},
		{"day 15 is excluded", time.Date(2027, time.January, 2, 9, 0, 0, 0, Location), 30},
		{"off-grid start", time.Date(2026, time.December, 19, 9, 5, 0, 0, Location), 30},
		{"evening start", time.Date(2026, time.December, 19, 18, 0, 0, 0, Location), 30},
		{"120-minute tail is not a slot", time.Date(2026, time.December, 19, 16, 0, 0, 0, Location), 120},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := CandidateSlot(now, tc.dur, tc.start); ok {
				t.Fatalf("expected %v (%d min) to be rejected", tc.start, tc.dur)
			}
		})
	}

	// Last day of the window (today+14).
	lastDayStart := time.Date(2027, time.January, 1, 9, 0, 0, 0, Location)
	if _, ok := CandidateSlot(now, 30, lastDayStart); !ok {
		t.Fatal("expected day 14 09:00 to be a candidate")
	}
}

func TestValidEventTypeID(t *testing.T) {
	valid := []string{
		"a",
		"intro",
		"deep-session",
		"type-44444444-4444-4444-8444-444444444444",
		"a1-b2-c3",
		"0123456789",
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	}
	for _, id := range valid {
		if !ValidEventTypeID(id) {
			t.Errorf("ValidEventTypeID(%q) = false, want true", id)
		}
	}

	invalid := []string{
		"",
		"Intro",
		"my type",
		"my_type",
		"-intro",
		"intro-",
		"deep--session",
		"привет",
		"intro!",
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	}
	for _, id := range invalid {
		if ValidEventTypeID(id) {
			t.Errorf("ValidEventTypeID(%q) = true, want false", id)
		}
	}
}

func TestValidDuration(t *testing.T) {
	for _, valid := range []int{15, 30, 45, 60, 90, 120, 540} {
		if !ValidDuration(valid) {
			t.Errorf("ValidDuration(%d) = false, want true", valid)
		}
	}
	for _, invalid := range []int{0, 14, 20, 545, 541, -15} {
		if ValidDuration(invalid) {
			t.Errorf("ValidDuration(%d) = true, want false", invalid)
		}
	}
}

func TestOverlapsHalfOpen(t *testing.T) {
	base := time.Date(2026, time.December, 19, 9, 0, 0, 0, Location)
	at := func(minutes int) time.Time { return base.Add(time.Duration(minutes) * time.Minute) }

	if !Overlaps(at(0), at(60), at(30), at(90)) {
		t.Fatal("partial overlap should be detected")
	}
	if Overlaps(at(0), at(60), at(60), at(120)) {
		t.Fatal("adjacent intervals must not overlap")
	}
	if Overlaps(at(60), at(120), at(0), at(60)) {
		t.Fatal("adjacent intervals in reverse order must not overlap")
	}
	if !Overlaps(at(0), at(90), at(30), at(45)) {
		t.Fatal("contained interval should overlap")
	}
}
