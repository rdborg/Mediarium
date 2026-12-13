package library_test

import (
	"slices"
	"testing"

	"github.com/rdborg/mediarium/internal/library"
)

func TestPlanRollingWindow(t *testing.T) {
	// Ten episodes: season 1 has 1-6, season 2 has 1-4, plus a special.
	mk := func() []library.Episode {
		var eps []library.Episode
		id := int64(100)
		eps = append(eps, library.Episode{ID: 99, Season: 0, Episode: 1, Status: library.StatusMissing, Monitored: true})
		for s, n := range []int{6, 4} {
			for e := 1; e <= n; e++ {
				id++
				eps = append(eps, library.Episode{ID: id, Season: s + 1, Episode: e, Status: library.StatusMissing, Monitored: true})
			}
		}
		return eps
	}
	cases := []struct {
		name      string
		edit      func(eps []library.Episode)
		watched   [][2]int
		n         int
		baseline  bool
		monitor   []int64
		unmonitor []int64
	}{
		{"off does nothing", nil, [][2]int{{1, 2}}, 0, false, nil, nil},
		{"nothing watched: no baseline, nothing changes", nil, nil, 3, false, nil, nil},
		{"window of 2 after S1E2", nil, [][2]int{{1, 1}, {1, 2}}, 2, true, nil, []int64{101, 102, 105, 106, 107, 108, 109, 110}},
		{"window crosses into the next season", nil, [][2]int{{1, 5}}, 3, true, nil, []int64{101, 102, 103, 104, 105, 109, 110}},
		{"furthest watched counts, not the order of the data", nil, [][2]int{{2, 1}, {1, 1}}, 1, true, nil, []int64{101, 102, 103, 104, 105, 106, 107, 109, 110}},
		{"nothing left after the last episode", nil, [][2]int{{2, 4}}, 5, true, nil, []int64{101, 102, 103, 104, 105, 106, 107, 108, 109, 110}},
		{"episodes with a file are never changed",
			func(eps []library.Episode) {
				eps[1].Status, eps[1].FilePath = library.StatusDownloaded, "/tv/a.mkv" // S1E1, watched, has a file
				eps[6].Status, eps[6].FilePath = library.StatusDownloaded, "/tv/b.mkv" // S1E6, outside the window
				eps[4].Status = library.StatusDownloading                              // S1E4, in the queue
			},
			[][2]int{{1, 1}}, 1, true, nil, []int64{103, 105, 107, 108, 109, 110}},
		{"window episodes that were switched off come back",
			func(eps []library.Episode) { eps[2].Monitored = false; eps[3].Monitored = false },
			[][2]int{{1, 1}}, 2, true, []int64{102, 103}, []int64{101, 104, 105, 106, 107, 108, 109, 110}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			eps := mk()
			if c.edit != nil {
				c.edit(eps)
			}
			watched := map[[2]int]bool{}
			for _, w := range c.watched {
				watched[w] = true
			}
			got := library.PlanRollingWindow(eps, watched, c.n)
			slices.Sort(got.Monitor)
			slices.Sort(got.Unmonitor)
			if got.HasBaseline != c.baseline || !slices.Equal(got.Monitor, c.monitor) || !slices.Equal(got.Unmonitor, c.unmonitor) {
				t.Fatalf("got %+v, want baseline=%v monitor=%v unmonitor=%v", got, c.baseline, c.monitor, c.unmonitor)
			}
		})
	}
}

func TestApplyRollingWindow(t *testing.T) {
	repo := newRepo(t)
	var eps []library.Episode
	for e := 1; e <= 6; e++ {
		eps = append(eps, library.Episode{Season: 1, Episode: e, AirDate: "2024-01-01"})
	}
	s, err := repo.AddSeries(library.Series{TMDBID: 7, Title: "Show", Year: 2020, Monitored: true}, eps)
	if err != nil {
		t.Fatal(err)
	}
	list, _ := repo.ListEpisodes(s.ID)
	if err := repo.SetEpisodeStatus(list[5].ID, library.StatusDownloaded, "WEBDL-1080p", ""); err != nil {
		t.Fatal(err)
	}
	if err := repo.ReplaceWatched([]library.Watched{{Kind: "episode", TitleID: s.ID, Season: 1, Episode: 2, Plays: 1}}); err != nil {
		t.Fatal(err)
	}

	// Off: nothing changes.
	if plan, err := repo.ApplyRollingWindow(s); err != nil || len(plan.Monitor)+len(plan.Unmonitor) != 0 {
		t.Fatalf("off: %+v, %v", plan, err)
	}
	if err := repo.SetSeriesRollingWindow(s.ID, 2); err != nil {
		t.Fatal(err)
	}
	s, _ = repo.GetSeries(s.ID)
	if s.RollingWindow != 2 {
		t.Fatalf("window not saved: %d", s.RollingWindow)
	}
	if _, err := repo.ApplyRollingWindow(s); err != nil {
		t.Fatal(err)
	}
	got, _ := repo.ListEpisodes(s.ID)
	want := []bool{false, false, true, true, false, true} // E6 has a file and stays as it was
	for i, e := range got {
		if e.Monitored != want[i] {
			t.Fatalf("episode %d monitored=%v, want %v", i+1, e.Monitored, want[i])
		}
	}
	if got[5].FilePath == "" && got[5].Status != library.StatusDownloaded {
		t.Fatal("the episode with a file was changed")
	}

	// A new play moves the window forward.
	if err := repo.ReplaceWatched([]library.Watched{{Kind: "episode", TitleID: s.ID, Season: 1, Episode: 3, Plays: 1}}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ApplyRollingWindow(s); err != nil {
		t.Fatal(err)
	}
	got, _ = repo.ListEpisodes(s.ID)
	want = []bool{false, false, false, true, true, true}
	for i, e := range got {
		if e.Monitored != want[i] {
			t.Fatalf("after moving: episode %d monitored=%v, want %v", i+1, e.Monitored, want[i])
		}
	}

	if err := repo.SetSeriesRollingWindow(s.ID, library.MaxRollingWindow+1); err == nil {
		t.Fatal("a window past the maximum was accepted")
	}
}
