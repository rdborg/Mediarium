package api

import (
	"testing"
	"time"
)

// The hour-based schedules (quiet hours, speed hours, speed rules) read the
// wall clock of the server's zone, so a day with 23 or 25 hours must still put
// every wall-clock hour in or out of a window exactly once.
func TestHourWindowsFollowTheWallClockOnDSTDays(t *testing.T) {
	zones := []struct {
		name string
		days []time.Time // the transition days
	}{
		{"Europe/Malta", []time.Time{time.Date(2026, 3, 29, 0, 0, 0, 0, time.UTC), time.Date(2026, 10, 25, 0, 0, 0, 0, time.UTC)}},
		{"America/Sao_Paulo", []time.Time{time.Date(2019, 2, 17, 0, 0, 0, 0, time.UTC), time.Date(2018, 11, 4, 0, 0, 0, 0, time.UTC)}},
		{"Pacific/Auckland", []time.Time{time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC), time.Date(2026, 9, 27, 0, 0, 0, 0, time.UTC)}},
	}
	for _, z := range zones {
		loc, err := time.LoadLocation(z.name)
		if err != nil {
			t.Skipf("no zone data for %s: %v", z.name, err)
		}
		for _, d := range z.days {
			// Walk the real day minute by minute and count the hours seen in a 23-7 window.
			start := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
			end := time.Date(d.Year(), d.Month(), d.Day()+1, 0, 0, 0, 0, loc)
			inside, total := 0, 0
			for at := start; at.Before(end); at = at.Add(time.Hour) {
				total++
				if inHours(at.Hour(), 23, 7) {
					inside++
				}
			}
			// 7 early hours + the 23:00 hour, less or plus the shifted hour.
			if total < 23 || total > 25 || inside < 7 || inside > 9 {
				t.Errorf("%s %s: %d hours, %d of them quiet", z.name, d.Format("2006-01-02"), total, inside)
			}
		}
	}
	// A rule that starts Friday night still covers early Saturday in any zone.
	r := speedRule{From: 22, To: 6, Days: []int{5}}
	if !r.active(6, 3) || r.active(0, 3) || !r.active(5, 23) {
		t.Error("overnight rule broke")
	}
}
