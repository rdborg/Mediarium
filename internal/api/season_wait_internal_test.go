package api

import (
	"testing"
	"time"

	"github.com/rdborg/mediarium/internal/library"
)

func TestHoldForWholeSeason(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	day := func(off int) string { return now.AddDate(0, 0, off).Format("2006-01-02") }
	ep := func(n int, air string) library.Episode { return library.Episode{Season: 1, Episode: n, AirDate: air} }
	airing := []library.Episode{ep(1, day(-14)), ep(2, day(-7)), ep(3, day(0)), ep(4, day(7))}
	ended := []library.Episode{ep(1, day(-30)), ep(2, day(-23)), ep(3, day(-16))}
	old := []library.Episode{ep(1, day(-400)), ep(2, day(-393)), ep(3, "")}
	tests := []struct {
		name   string
		choice string
		season int
		eps    []library.Episode
		want   bool
	}{
		{"airing season, waiting", library.SeasonPackWait, 1, airing, true},
		{"ended season is not held", library.SeasonPackWait, 1, ended, false},
		{"default choice", library.SeasonPackDefault, 1, airing, false},
		{"prefer packs", library.SeasonPackOn, 1, airing, false},
		{"specials are never held", library.SeasonPackWait, 0, airing, false},
		{"one episode is never held", library.SeasonPackWait, 1, airing[:1], false},
		{"an old season with a missing date is let go", library.SeasonPackWait, 1, old, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sr := library.Series{SeasonPack: tt.choice, TMDBStatus: "Returning Series"}
			if got := holdForWholeSeason(sr, tt.season, tt.eps, now); got != tt.want {
				t.Errorf("holdForWholeSeason = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWaitChoiceTakesPacks(t *testing.T) {
	s := &Server{}
	if !s.wantsSeasonPacks(library.Series{SeasonPack: library.SeasonPackWait}) {
		t.Error("a show that waits for the season must take the pack")
	}
	if !library.ValidSeasonPack("wait") {
		t.Error("wait is a valid choice")
	}
}
