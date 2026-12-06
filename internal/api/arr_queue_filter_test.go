package api_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/rdborg/mediarium/internal/library"
	"github.com/rdborg/mediarium/internal/queue"
)

// The queue and queue/details answers honour the id filters the arr apps
// send (#244), and paging totals follow the filtered list.
func TestArrQueueFilters(t *testing.T) {
	server, base, admin, _, _ := familyServer(t)
	key := postJSON[map[string]any](t, admin, base+"/api/auth/api-keys", map[string]any{"name": "queue"}, http.StatusCreated)["key"].(string)
	radarr, sonarr := base+"/radarr/api/v3", base+"/sonarr/api/v3"

	add := func(it queue.Item) {
		t.Helper()
		it.NZBURL, it.SizeBytes, it.Protocol = "http://127.0.0.1:1/x.nzb", 1000, queue.ProtocolUsenet
		id, err := server.QueueRepo.Enqueue(it)
		if err != nil {
			t.Fatal(err)
		}
		_ = server.QueueRepo.SetStatus(id, queue.StatusDownloading, "")
	}
	var movies [3]library.Movie
	for i := range movies {
		m, err := server.MovieRepo.Add(library.Movie{TMDBID: 800 + i, Title: fmt.Sprintf("Queue Movie %d", i+1), Year: 2020, Monitored: true})
		if err != nil {
			t.Fatal(err)
		}
		movies[i] = m
		add(queue.Item{MovieID: m.ID, ReleaseTitle: fmt.Sprintf("Queue.Movie.%d.2020.1080p.WEB-DL.x264-GRP", i+1)})
	}
	var shows [2]library.Series
	var showEps [2]library.Episode
	for i := range shows {
		sr, err := server.MovieRepo.AddSeries(library.Series{TMDBID: 900 + i, Title: fmt.Sprintf("Queue Show %d", i+1), Year: 2020, Monitored: true},
			[]library.Episode{{Season: 1, Episode: 1, Title: "One", AirDate: "2020-01-01", Monitored: true}})
		if err != nil {
			t.Fatal(err)
		}
		eps, err := server.MovieRepo.ListEpisodes(sr.ID)
		if err != nil || len(eps) != 1 {
			t.Fatalf("episodes: %v %v", eps, err)
		}
		shows[i], showEps[i] = sr, eps[0]
		add(queue.Item{SeriesID: sr.ID, Season: 1, Episode: 1, ReleaseTitle: fmt.Sprintf("Queue.Show.%d.S01E01.1080p.WEB-DL.x264-GRP", i+1)})
	}

	tests := []struct {
		name     string
		url      string
		paged    bool
		want     int // records in all
		wantPage int // records on the page; 0 means all of them
	}{
		{"radarr queue, no filter", radarr + "/queue", true, 3, 0},
		{"radarr queue, one movie id", fmt.Sprintf("%s/queue?movieIds=%d", radarr, movies[1].ID), true, 1, 0},
		{"radarr queue, repeated ids", fmt.Sprintf("%s/queue?movieIds=%d&movieIds=%d", radarr, movies[0].ID, movies[2].ID), true, 2, 0},
		{"radarr queue, comma ids", fmt.Sprintf("%s/queue?movieIds=%d,%d", radarr, movies[0].ID, movies[2].ID), true, 2, 0},
		{"radarr queue, unknown id", radarr + "/queue?movieIds=99999", true, 0, 0},
		{"radarr queue, paging follows the filter", fmt.Sprintf("%s/queue?movieIds=%d,%d,%d&pageSize=1", radarr, movies[0].ID, movies[1].ID, movies[2].ID), true, 3, 1},
		{"radarr details, no filter", radarr + "/queue/details", false, 3, 0},
		{"radarr details, movieId", fmt.Sprintf("%s/queue/details?movieId=%d", radarr, movies[2].ID), false, 1, 0},
		{"radarr details, unknown movieId", radarr + "/queue/details?movieId=99999", false, 0, 0},
		{"sonarr queue, no filter", sonarr + "/queue", true, 2, 0},
		{"sonarr queue, seriesIds", fmt.Sprintf("%s/queue?seriesIds=%d", sonarr, shows[1].ID), true, 1, 0},
		{"sonarr queue, episodeIds", fmt.Sprintf("%s/queue?episodeIds=%d", sonarr, showEps[0].ID), true, 1, 0},
		{"sonarr queue, series and another show's episode", fmt.Sprintf("%s/queue?seriesIds=%d&episodeIds=%d", sonarr, shows[1].ID, showEps[0].ID), true, 0, 0},
		{"sonarr details, no filter", sonarr + "/queue/details", false, 2, 0},
		{"sonarr details, seriesId", fmt.Sprintf("%s/queue/details?seriesId=%d", sonarr, shows[0].ID), false, 1, 0},
		{"sonarr details, unknown seriesId", sonarr + "/queue/details?seriesId=99999", false, 0, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := arrCall(t, "GET", tc.url, key, nil, http.StatusOK)
			if !tc.paged {
				if n := len(list(got)); n != tc.want {
					t.Fatalf("%d records, want %d: %v", n, tc.want, got)
				}
				return
			}
			page := obj(got)
			if page["totalRecords"] != float64(tc.want) {
				t.Fatalf("totalRecords %v, want %d: %v", page["totalRecords"], tc.want, page)
			}
			wantHere := tc.wantPage
			if wantHere == 0 {
				wantHere = tc.want
			}
			if n := len(list(page["records"])); n != wantHere {
				t.Fatalf("%d records on the page, want %d", n, wantHere)
			}
		})
	}
}
