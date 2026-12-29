package api

import (
	"path/filepath"
	"testing"

	"github.com/rdborg/mediarium/internal/library"
)

func TestTellUnlessReplaced(t *testing.T) {
	for _, tc := range []struct {
		name  string
		retry func() bool
		want  int
	}{
		{"another release started", func() bool { return true }, 0},
		{"no other release", func() bool { return false }, 1},
		{"the search crashed", func() bool { panic("boom") }, 1},
	} {
		s := &Server{}
		told := 0
		s.tellUnlessReplaced(func() { told++ }, tc.retry)
		s.bg.Wait()
		if told != tc.want {
			t.Errorf("%s: told %d times, want %d", tc.name, told, tc.want)
		}
	}
}

// The search after a failed episode looks at the whole show. When it only
// found another episode, the failed one still has to be reported.
func TestEpisodesDownloading(t *testing.T) {
	db, err := OpenTestDB(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s := &Server{MovieRepo: library.NewRepo(db)}
	sr, err := s.MovieRepo.AddSeries(library.Series{TMDBID: 7, Title: "Example Show", Year: 2023, Monitored: true},
		[]library.Episode{{Season: 1, Episode: 1}, {Season: 1, Episode: 2}})
	if err != nil {
		t.Fatal(err)
	}
	eps, err := s.MovieRepo.ListEpisodes(sr.ID)
	if err != nil || len(eps) != 2 {
		t.Fatalf("episodes %v, %v", eps, err)
	}
	if err := s.MovieRepo.SetEpisodeStatus(eps[1].ID, library.StatusDownloading, "", ""); err != nil {
		t.Fatal(err)
	}
	if s.episodesDownloading(sr.ID, eps[:1]) {
		t.Error("only another episode is downloading, so the failed one was not replaced")
	}
	if s.episodesDownloading(sr.ID, eps) {
		t.Error("one of the two episodes is still missing")
	}
	if !s.episodesDownloading(sr.ID, eps[1:]) {
		t.Error("the failed episode is downloading again")
	}
}
