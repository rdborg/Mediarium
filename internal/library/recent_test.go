package library_test

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/rdborg/mediarium/internal/library"
	"github.com/rdborg/mediarium/internal/library/librarytest"
	"github.com/rdborg/mediarium/internal/store"
)

// The state of every show is worked out for the rows that can be shown only.
// This checks that the short query gives the same rows, in the same order, as
// working out every row first and cutting the list after that.
func TestRecentlyAddedMatchesTheFullList(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	sz := librarytest.Size{Movies: 40, Shows: 15, EpisodesPerShow: 4, Monitored: true, DownloadedEvery: 3, FileDir: "/library"}
	if err := librarytest.Fill(db, sz); err != nil {
		t.Fatal(err)
	}
	// Every title gets its own moment, movies and shows mixed.
	if _, err := db.Exec(`UPDATE movies SET added_at = printf('2026-01-01T00:%02d:%02d.000Z', id % 60, id / 60 * 2)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE series SET added_at = printf('2026-01-01T00:%02d:%02d.000Z', id % 60, id / 60 * 2 + 1)`); err != nil {
		t.Fatal(err)
	}
	const full = `SELECT kind, id, tmdb_id, title, year, poster, added_at, state FROM (
		SELECT 'movie' AS kind, id, tmdb_id, title, COALESCE(year, 0) AS year, COALESCE(poster_path, '') AS poster, added_at,
			CASE WHEN status IN ('downloaded', 'downloading') THEN status WHEN monitored = 0 THEN 'unmonitored' ELSE 'missing' END AS state
		FROM movies WHERE copy_of IS NULL
		UNION ALL
		SELECT 'series', s.id, s.tmdb_id, s.title, COALESCE(s.year, 0), COALESCE(s.poster_path, ''), s.added_at,
			CASE
				WHEN EXISTS (SELECT 1 FROM episodes e WHERE e.series_id = s.id AND e.status = 'downloading') THEN 'downloading'
				WHEN (SELECT COUNT(*) FROM episodes e WHERE e.series_id = s.id AND e.status = 'downloaded') > 0
					AND NOT EXISTS (SELECT 1 FROM episodes e WHERE e.series_id = s.id AND e.season > 0 AND e.monitored = 1 AND e.status = 'missing') THEN 'downloaded'
				WHEN (SELECT COUNT(*) FROM episodes e WHERE e.series_id = s.id AND e.status = 'downloaded') > 0 THEN 'partial'
				WHEN s.monitored = 0 THEN 'unmonitored'
				ELSE 'missing'
			END
		FROM series s WHERE s.copy_of IS NULL
	) ORDER BY added_at DESC LIMIT ?`
	repo := library.NewRepo(db)
	for _, limit := range []int{1, 7, 20, 100} {
		var want []library.RecentItem
		rows, err := db.Query(full, limit)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var it library.RecentItem
			if err := rows.Scan(&it.Kind, &it.ID, &it.TMDBID, &it.Title, &it.Year, &it.PosterPath, &it.AddedAt, &it.State); err != nil {
				t.Fatal(err)
			}
			want = append(want, it)
		}
		rows.Close()
		got, err := repo.RecentlyAdded(limit)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("limit %d: got %+v, want %+v", limit, got, want)
		}
	}
}
