package api

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"testing"
	"time"

	"github.com/rdborg/mediarium/internal/library/librarytest"
)

// perfFill adds the rows a long-running install has besides the titles
// themselves: a big activity log (most of it per-title events), a download
// queue with a long finished tail.
func perfFill(t testing.TB, db *sql.DB, movies, shows int, activity int) {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	plainEvery := envInt("MEDIARIUM_PERF_PLAIN_EVERY", 4)
	base := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < activity; i++ {
		itemOnly := 0
		if i%plainEvery != 0 {
			itemOnly = 1 // most lines are a title's own history
		}
		var mid, sid any
		if i%2 == 0 {
			mid = i%movies + 1
		} else {
			sid = i%shows + 1
		}
		if _, err := tx.Exec(`INSERT INTO activity (movie_id, series_id, event_type, message, created_at, item_only) VALUES (?,?,?,?,?,?)`,
			mid, sid, "grabbed", fmt.Sprintf("Grabbed something number %d", i), base.Add(time.Duration(i)*time.Minute).Format("2006-01-02T15:04:05.000Z"), itemOnly); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 400; i++ {
		status := "completed"
		if i < 15 {
			status = "downloading"
		}
		if _, err := tx.Exec(`INSERT INTO download_queue (movie_id, release_title, nzb_url, size_bytes, status, added_at) VALUES (?,?,?,?,?,?)`,
			i%movies+1, fmt.Sprintf("Movie.%d.2020.1080p.BluRay.x264-GRP", i), "http://x/n.nzb", 1<<30, status, base.Add(time.Duration(i)*time.Hour).Format(time.RFC3339)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

// TestPerfEndpoints times the main API answers on a big library. It only runs
// with MEDIARIUM_PERF=1 (it fills 5,000 movies, 800 shows and 40,000
// episodes; MEDIARIUM_PERF_ACTIVITY sets the activity rows, default 200,000).
func TestPerfEndpoints(t *testing.T) {
	if os.Getenv("MEDIARIUM_PERF") == "" {
		t.Skip("set MEDIARIUM_PERF=1 to run the endpoint timings")
	}
	s, db, _ := bigServer(t)
	sz := librarytest.Size{Movies: 5000, Shows: 800, EpisodesPerShow: 50, Monitored: true, DownloadedEvery: 3, FileDir: "/library"}
	if err := librarytest.Fill(db, sz); err != nil {
		t.Fatal(err)
	}
	perfFill(t, db, sz.Movies, sz.Shows, envInt("MEDIARIUM_PERF_ACTIVITY", 200000))
	if _, err := db.Exec(`PRAGMA optimize = 0x10002`); err != nil {
		t.Fatal(err)
	}
	type call struct {
		name string
		h    http.HandlerFunc
		path string
		id   string
	}
	calls := []call{
		{"movies list", s.handleListMovies, "/api/movies?brief=1", ""},
		{"series list", s.handleListSeries, "/api/series?brief=1", ""},
		{"dashboard", s.handleDashboard, "/api/dashboard", ""},
		{"wanted groups", s.handleWanted, "/api/wanted?kind=missing&group=1", ""},
		{"wanted cutoff", s.handleWanted, "/api/wanted?kind=cutoff&group=1", ""},
		{"queue", s.handleListQueue, "/api/queue", ""},
		{"queue active", s.handleListQueue, "/api/queue?active=1", ""},
		{"activity", s.handleListActivity, "/api/activity", ""},
		{"activity q", s.handleListActivity, "/api/activity?q=number%2012345", ""},
		{"calendar", s.handleCalendar, "/api/calendar", ""},
		{"series detail", s.handleGetSeries, "/api/series/7", "7"},
		{"series events", s.handleSeriesEvents, "/api/series/7/events", "7"},
		{"movie detail", s.handleGetMovie, "/api/movies/70", "70"},
		{"movie events", s.handleMovieEvents, "/api/movies/70/events", "70"},
		{"suggest", s.handleLibrarySuggest, "/api/library/suggest?q=movie+41", ""},
		{"library counts", s.handleLibraryCounts, "/api/library/counts", ""},
		{"library owned", s.handleLibraryOwned, "/api/library/owned", ""},
		{"library stats", s.handleLibraryStats, "/api/stats/library", ""},
		{"stats history", s.handleStatsHistory, "/api/stats/history", ""},
	}
	for _, c := range calls {
		var runs []time.Duration
		size := 0
		code := 0
		for i := 0; i < 5; i++ {
			start := time.Now()
			rec := httptest.NewRecorder()
			req := httptest.NewRequest("GET", c.path, nil)
			if c.id != "" {
				req.SetPathValue("id", c.id)
			}
			c.h(rec, req)
			runs = append(runs, time.Since(start))
			size, code = rec.Body.Len(), rec.Code
		}
		sort.Slice(runs, func(i, j int) bool { return runs[i] < runs[j] })
		t.Logf("%-16s code %d  %8d bytes  first(cold-ish) %-10v  median %v", c.name, code, size, runs[len(runs)-1].Round(10*time.Microsecond), runs[2].Round(10*time.Microsecond))
	}
}
