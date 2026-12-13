package api_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/rdborg/mediarium/internal/library"
)

func TestRollingWindowNeedsWatchData(t *testing.T) {
	server, base, client := loginNewServer(t)
	var eps []library.Episode
	for e := 1; e <= 6; e++ {
		eps = append(eps, library.Episode{Season: 1, Episode: e, AirDate: "2024-01-01"})
	}
	sr, err := server.MovieRepo.AddSeries(library.Series{TMDBID: 11, Title: "Show", Year: 2020, Monitored: true}, eps)
	if err != nil {
		t.Fatal(err)
	}
	url := base + "/api/series/" + itoa(sr.ID) + "/rolling-window"
	monitored := func() []bool {
		list, _ := server.MovieRepo.ListEpisodes(sr.ID)
		out := make([]bool, len(list))
		for i, e := range list {
			out[i] = e.Monitored
		}
		return out
	}

	// Watch reading is off: the setting is saved, says why it does nothing, and changes no episode.
	st := postJSONMethod[map[string]any](t, client, http.MethodPut, url, map[string]any{"episodes": 2}, http.StatusOK)
	if st["active"] == true || !strings.Contains(st["note"].(string), "Read what's been watched") {
		t.Fatalf("sync off: %v", st)
	}
	for i, m := range monitored() {
		if !m {
			t.Fatalf("episode %d was unmonitored with no watch data", i+1)
		}
	}

	// Reading is on but nothing is watched: still nothing changes.
	postJSONMethod[map[string]any](t, client, http.MethodPut, base+"/api/watched/settings", map[string]any{"sync": true}, http.StatusOK)
	st = postJSONMethod[map[string]any](t, client, http.MethodPut, url, map[string]any{"episodes": 2}, http.StatusOK)
	if st["active"] == true || !strings.Contains(st["note"].(string), "No watched episode") {
		t.Fatalf("nothing watched: %v", st)
	}

	// A watched episode starts the window.
	if err := server.MovieRepo.ReplaceWatched([]library.Watched{{Kind: "episode", TitleID: sr.ID, Season: 1, Episode: 2, Plays: 1}}); err != nil {
		t.Fatal(err)
	}
	st = postJSONMethod[map[string]any](t, client, http.MethodPut, url, map[string]any{"episodes": 2}, http.StatusOK)
	if st["active"] != true {
		t.Fatalf("with watch data: %v", st)
	}
	want := []bool{false, false, true, true, false, false}
	for i, m := range monitored() {
		if m != want[i] {
			t.Fatalf("episode %d monitored=%v, want %v", i+1, m, want[i])
		}
	}

	// The monitor modes would fight the window, so they are refused until it is off.
	postJSON[map[string]any](t, client, base+"/api/series/"+itoa(sr.ID)+"/monitor-mode", map[string]any{"mode": "all"}, http.StatusConflict)
	postJSONMethod[map[string]any](t, client, http.MethodPut, url, map[string]any{"episodes": 0}, http.StatusOK)
	postJSON[map[string]any](t, client, base+"/api/series/"+itoa(sr.ID)+"/monitor-mode", map[string]any{"mode": "all"}, http.StatusOK)

	postJSONMethod[map[string]any](t, client, http.MethodPut, url, map[string]any{"episodes": 500}, http.StatusBadRequest)
}
