package policy

import (
	"regexp"
	"time"
	_ "time/tzdata"
)

const (
	TimeZone             = "Europe/Moscow"
	WorkStartHour        = 9
	WorkEndHour          = 18
	WindowDays           = 14
	MinDuration          = 15
	MaxDuration          = 540
	DurationStep         = 15
	MinutesPerHour       = 60
	MaxEventTypeIDLength = 64
)

var (
	Location = mustLoadLocation()

	eventTypeIDPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
)

func mustLoadLocation() *time.Location {
	loc, err := time.LoadLocation(TimeZone)
	if err != nil {
		panic("load time zone " + TimeZone + ": " + err.Error())
	}
	return loc
}

// Slot is a candidate appointment interval [Start, End).
type Slot struct {
	Start time.Time
	End   time.Time
}

// Day is a single calendar day of the booking window in the owner's time zone.
type Day struct {
	Date  string
	Slots []Slot
}

// Window is the current 14-day booking window.
type Window struct {
	Start string
	End   string
	Days  []Day
}

// ValidDuration reports whether minutes is an allowed event type duration.
func ValidDuration(minutes int) bool {
	return minutes >= MinDuration && minutes <= MaxDuration && minutes%DurationStep == 0
}

// ValidEventTypeID reports whether id is an owner-defined event type slug.
func ValidEventTypeID(id string) bool {
	if len(id) < 1 || len(id) > MaxEventTypeIDLength {
		return false
	}
	return eventTypeIDPattern.MatchString(id)
}

// WindowFrom computes the booking window for the given instant and duration.
// The first day is tomorrow in the owner's time zone, the last day is today+14 inclusive.
func WindowFrom(now time.Time, durationMinutes int) Window {
	locNow := now.In(Location)
	today := time.Date(locNow.Year(), locNow.Month(), locNow.Day(), 0, 0, 0, 0, Location)
	firstDay := today.AddDate(0, 0, 1)

	days := make([]Day, 0, WindowDays)
	for i := 0; i < WindowDays; i++ {
		date := firstDay.AddDate(0, 0, i)
		days = append(days, Day{
			Date:  date.Format("2006-01-02"),
			Slots: slotsForDay(date, durationMinutes),
		})
	}

	return Window{
		Start: days[0].Date,
		End:   days[len(days)-1].Date,
		Days:  days,
	}
}

func slotsForDay(day time.Time, durationMinutes int) []Slot {
	year, month, dayOfMonth := day.Date()
	workStart := time.Date(year, month, dayOfMonth, WorkStartHour, 0, 0, 0, Location)
	workEnd := time.Date(year, month, dayOfMonth, WorkEndHour, 0, 0, 0, Location)
	duration := time.Duration(durationMinutes) * time.Minute

	slots := make([]Slot, 0)
	for start := workStart; !start.Add(duration).After(workEnd); start = start.Add(duration) {
		slots = append(slots, Slot{Start: start, End: start.Add(duration)})
	}
	return slots
}

// CandidateSlot returns the matching candidate slot of the current window for start.
func CandidateSlot(now time.Time, durationMinutes int, start time.Time) (Slot, bool) {
	window := WindowFrom(now, durationMinutes)
	for _, day := range window.Days {
		for _, slot := range day.Slots {
			if slot.Start.Equal(start) {
				return slot, true
			}
		}
	}
	return Slot{}, false
}

// Overlaps reports whether two half-open intervals [startA, endA) and [startB, endB) overlap.
func Overlaps(startA, endA, startB, endB time.Time) bool {
	return startA.Before(endB) && startB.Before(endA)
}
