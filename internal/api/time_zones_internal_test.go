package api

import (
	"testing"
	"time"
)

// withLocalZone runs the test with time.Local set to a zone, and skips when the
// machine has no time zone data.
func withLocalZone(t *testing.T, name string) {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Skipf("no time zone data for %s: %v", name, err)
	}
	old := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = old })
}

// A plain day in a date filter means the whole local day, also on the day the
// clocks change (23 or 25 hours long) and across the date line.
func TestParseDayAcrossDaylightSavingChanges(t *testing.T) {
	tests := []struct {
		zone, day string
		hours     float64
	}{
		{"Europe/Malta", "2026-03-29", 23},
		{"Europe/Malta", "2026-10-25", 25},
		{"America/New_York", "2026-03-08", 23},
		{"America/New_York", "2026-11-01", 25},
		{"Pacific/Auckland", "2026-09-27", 23},
		{"Pacific/Auckland", "2027-04-04", 25},
		{"Europe/Malta", "2026-12-20", 24},
	}
	for _, tt := range tests {
		t.Run(tt.zone+" "+tt.day, func(t *testing.T) {
			withLocalZone(t, tt.zone)
			from, err := parseDay(tt.day, false)
			if err != nil {
				t.Fatal(err)
			}
			to, err := parseDay(tt.day, true)
			if err != nil {
				t.Fatal(err)
			}
			if h := to.Sub(from).Hours(); h != tt.hours {
				t.Errorf("the day is %v hours long, want %v", h, tt.hours)
			}
			if from.Format("2006-01-02 15:04") != tt.day+" 00:00" {
				t.Errorf("the day starts at %s", from.Format("2006-01-02 15:04"))
			}
		})
	}
}

// The "coming up" list is decided in UTC, so the zone of the server changes
// nothing, and an evening show dated the day before still shows on its day.
func TestUpcomingEntriesDoNotDependOnTheServerZone(t *testing.T) {
	now := time.Date(2026, 3, 29, 0, 30, 0, 0, time.UTC) // the night Europe changes its clocks
	entries := []calendarEntryPayload{
		{Kind: "episode", ID: 1, ReleaseDate: "2026-03-28", AirAt: "2026-03-29T01:00:00Z"}, // US evening, UTC next day
		{Kind: "episode", ID: 2, ReleaseDate: "2026-03-28", AirAt: "2026-03-28T23:00:00Z"}, // already aired
		{Kind: "movie", ID: 3, ReleaseDate: "2026-03-29"},
		{Kind: "episode", ID: 4, ReleaseDate: "2026-03-30", AirAt: "2026-03-30T02:00:00+02:00"},
	}
	var want []int64
	for _, zone := range []string{"UTC", "Europe/Malta", "America/New_York", "Pacific/Auckland"} {
		withLocalZone(t, zone)
		var got []int64
		for _, e := range upcomingEntries(entries, now, 10) {
			got = append(got, int64(e.ID))
		}
		if want == nil {
			want = got
			if len(got) != 3 || got[0] != 3 && got[0] != 1 {
				t.Fatalf("got %v", got)
			}
			continue
		}
		if len(got) != len(want) {
			t.Fatalf("%s: got %v, want %v", zone, got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("%s: got %v, want %v", zone, got, want)
			}
		}
	}
}

func TestInHoursWrapsMidnightEveryDay(t *testing.T) {
	tests := []struct {
		h, from, to int
		want        bool
	}{
		{23, 22, 6, true}, {0, 22, 6, true}, {5, 22, 6, true}, {6, 22, 6, false}, {21, 22, 6, false},
		{2, 1, 7, true}, {7, 1, 7, false}, {3, 3, 3, true}, // from == to: the whole day
	}
	for _, tt := range tests {
		if got := inHours(tt.h, tt.from, tt.to); got != tt.want {
			t.Errorf("inHours(%d, %d, %d) = %v, want %v", tt.h, tt.from, tt.to, got, tt.want)
		}
	}
}
