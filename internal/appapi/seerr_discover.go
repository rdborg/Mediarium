package appapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/rdborg/mediarium/internal/library"
	"github.com/rdborg/mediarium/internal/metadata"
)

type seerrGenreSlider struct {
	ID        int      `json:"id"`
	Name      string   `json:"name"`
	Backdrops []string `json:"backdrops"`
}

type seerrSearchEntry struct {
	results []map[string]any
	expires time.Time
}

type seerrSearchFlight struct {
	done    chan struct{}
	results []map[string]any
	err     error
}

func (h *SeerrAPI) handleMovieGenres(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, []seerrGenreSlider{
		{ID: 28, Name: "Action", Backdrops: []string{}},
		{ID: 12, Name: "Adventure", Backdrops: []string{}},
		{ID: 16, Name: "Animation", Backdrops: []string{}},
		{ID: 35, Name: "Comedy", Backdrops: []string{}},
		{ID: 80, Name: "Crime", Backdrops: []string{}},
		{ID: 99, Name: "Documentary", Backdrops: []string{}},
		{ID: 18, Name: "Drama", Backdrops: []string{}},
		{ID: 10751, Name: "Family", Backdrops: []string{}},
		{ID: 14, Name: "Fantasy", Backdrops: []string{}},
		{ID: 27, Name: "Horror", Backdrops: []string{}},
		{ID: 9648, Name: "Mystery", Backdrops: []string{}},
		{ID: 10749, Name: "Romance", Backdrops: []string{}},
		{ID: 878, Name: "Science Fiction", Backdrops: []string{}},
		{ID: 53, Name: "Thriller", Backdrops: []string{}},
	})
}

func (h *SeerrAPI) handleTVGenres(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, []seerrGenreSlider{
		{ID: 10759, Name: "Action & Adventure", Backdrops: []string{}},
		{ID: 16, Name: "Animation", Backdrops: []string{}},
		{ID: 35, Name: "Comedy", Backdrops: []string{}},
		{ID: 80, Name: "Crime", Backdrops: []string{}},
		{ID: 99, Name: "Documentary", Backdrops: []string{}},
		{ID: 18, Name: "Drama", Backdrops: []string{}},
		{ID: 10751, Name: "Family", Backdrops: []string{}},
		{ID: 9648, Name: "Mystery", Backdrops: []string{}},
		{ID: 10765, Name: "Sci-Fi & Fantasy", Backdrops: []string{}},
	})
}

func (h *SeerrAPI) mapMovieCard(m metadata.Movie) map[string]any {
	status := seerrMediaUnknown
	if libMovie, ok, err := h.bridge.MovieByTMDB(m.TMDBID); err == nil && ok {
		if libMovie.Status == library.StatusDownloaded {
			status = seerrMediaAvailable
		} else {
			status = seerrMediaProcessing
		}
	}
	return map[string]any{
		"id":           m.TMDBID,
		"mediaType":    "movie",
		"title":        m.Title,
		"overview":     m.Overview,
		"releaseDate":  m.ReleaseDate,
		"posterPath":   m.PosterPath,
		"backdropPath": m.BackdropPath,
		"voteAverage":  m.VoteAverage,
		"voteCount":    m.VoteCount,
		"mediaInfo":    map[string]any{"status": status},
	}
}

func (h *SeerrAPI) handleDiscoverTrending(w http.ResponseWriter, r *http.Request) {
	movies, err := h.bridge.TrendingMovies(r.Context())
	if err != nil {
		writeUpstreamError(w, "load trending", err)
		return
	}
	results := make([]map[string]any, 0, len(movies))
	for _, m := range movies {
		results = append(results, h.mapMovieCard(m))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"page": 1, "totalPages": 1, "totalResults": len(results), "results": results,
	})
}

func (h *SeerrAPI) handleDiscoverMovies(w http.ResponseWriter, r *http.Request) {
	h.serveBrowseMovies(w, r, metadata.BrowseFilter{Page: pageParam(r)})
}

func (h *SeerrAPI) handleDiscoverMoviesUpcoming(w http.ResponseWriter, r *http.Request) {
	pg, err := h.bridge.UpcomingMovies(r.Context(), pageParam(r))
	if err != nil {
		writeUpstreamError(w, "upcoming movies", err)
		return
	}
	results := make([]map[string]any, 0, len(pg.Results))
	for _, m := range pg.Results {
		results = append(results, h.mapMovieCard(m))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"page":         pg.Page,
		"totalPages":   max(1, pg.TotalPages),
		"totalResults": pg.TotalResults,
		"results":      results,
	})
}

func (h *SeerrAPI) handleDiscoverMoviesByGenre(w http.ResponseWriter, r *http.Request) {
	gid, _ := strconv.Atoi(r.PathValue("genreId"))
	h.serveBrowseMovies(w, r, metadata.BrowseFilter{Page: pageParam(r), Genre: gid})
}

func (h *SeerrAPI) serveBrowseMovies(w http.ResponseWriter, r *http.Request, f metadata.BrowseFilter) {
	pg, err := h.bridge.BrowseMovies(r.Context(), f)
	if err != nil {
		writeUpstreamError(w, "browse movies", err)
		return
	}
	results := make([]map[string]any, 0, len(pg.Results))
	for _, m := range pg.Results {
		results = append(results, h.mapMovieCard(m))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"page": pg.Page, "totalPages": pg.TotalPages, "totalResults": pg.TotalResults, "results": results,
	})
}

func (h *SeerrAPI) handleDiscoverTV(w http.ResponseWriter, r *http.Request) {
	h.serveBrowseTV(w, r, metadata.BrowseFilter{Page: pageParam(r)})
}

func (h *SeerrAPI) handleDiscoverTVUpcoming(w http.ResponseWriter, r *http.Request) {
	pg, err := h.bridge.UpcomingTV(r.Context(), pageParam(r))
	if err != nil {
		writeUpstreamError(w, "upcoming tv", err)
		return
	}
	results := make([]map[string]any, 0, len(pg.Results))
	for _, sr := range pg.Results {
		status := seerrMediaUnknown
		if libShow, ok, err := h.bridge.SeriesByTMDB(sr.TMDBID); err == nil && ok {
			if libShow.DownloadedCount > 0 {
				status = seerrMediaAvailable
			} else {
				status = seerrMediaProcessing
			}
		}
		results = append(results, map[string]any{
			"id":           sr.TMDBID,
			"name":         sr.Name,
			"overview":     sr.Overview,
			"firstAirDate": sr.FirstAirDate,
			"posterPath":   sr.PosterPath,
			"backdropPath": sr.BackdropPath,
			"voteAverage":  sr.VoteAverage,
			"voteCount":    sr.VoteCount,
			"mediaType":    "tv",
			"mediaInfo": map[string]any{
				"tmdbId": sr.TMDBID,
				"status": status,
			},
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"page":         pg.Page,
		"totalPages":   max(1, pg.TotalPages),
		"totalResults": pg.TotalResults,
		"results":      results,
	})
}

func (h *SeerrAPI) handleDiscoverTVByGenre(w http.ResponseWriter, r *http.Request) {
	gid, _ := strconv.Atoi(r.PathValue("genreId"))
	h.serveBrowseTV(w, r, metadata.BrowseFilter{Page: pageParam(r), Genre: gid})
}

func (h *SeerrAPI) serveBrowseTV(w http.ResponseWriter, r *http.Request, f metadata.BrowseFilter) {
	pg, err := h.bridge.BrowseTV(r.Context(), f)
	if err != nil {
		writeUpstreamError(w, "browse tv", err)
		return
	}
	results := make([]map[string]any, 0, len(pg.Results))
	for _, sr := range pg.Results {
		status := seerrMediaUnknown
		if libShow, ok, err := h.bridge.SeriesByTMDB(sr.TMDBID); err == nil && ok {
			if libShow.DownloadedCount > 0 {
				status = seerrMediaAvailable
			} else {
				status = seerrMediaProcessing
			}
		}
		results = append(results, map[string]any{
			"id":           sr.TMDBID,
			"mediaType":    "tv",
			"name":         sr.Name,
			"overview":     sr.Overview,
			"firstAirDate": sr.FirstAirDate,
			"posterPath":   sr.PosterPath,
			"backdropPath": sr.BackdropPath,
			"voteAverage":  sr.VoteAverage,
			"voteCount":    sr.VoteCount,
			"mediaInfo":    map[string]any{"status": status},
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"page": pg.Page, "totalPages": pg.TotalPages, "totalResults": pg.TotalResults, "results": results,
	})
}

func (h *SeerrAPI) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("query"))
	if len([]rune(q)) < 2 {
		writeJSON(w, http.StatusOK, map[string]any{
			"page": 1, "totalPages": 1, "totalResults": 0, "results": []any{},
		})
		return
	}

	cacheKey := strings.ToLower(q)
	now := time.Now()
	h.searchMu.Lock()
	if entry, ok := h.searchCache[cacheKey]; ok && now.Before(entry.expires) {
		h.searchMu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{
			"page": 1, "totalPages": 1, "totalResults": len(entry.results), "results": entry.results,
		})
		return
	}
	if flight, ok := h.searchInflight[cacheKey]; ok {
		h.searchMu.Unlock()
		<-flight.done
		writeJSON(w, http.StatusOK, map[string]any{
			"page": 1, "totalPages": 1, "totalResults": len(flight.results), "results": flight.results,
		})
		return
	}
	flight := &seerrSearchFlight{done: make(chan struct{})}
	h.searchInflight[cacheKey] = flight
	h.searchMu.Unlock()

	items, err := h.bridge.SearchMulti(r.Context(), q)
	var results []map[string]any
	if err == nil {
		results = make([]map[string]any, 0, len(items))
		for _, it := range items {
			status := seerrMediaUnknown
			if it.MediaType == "tv" {
				if libShow, ok, err := h.bridge.SeriesByTMDB(it.ID); err == nil && ok {
					if libShow.DownloadedCount > 0 {
						status = seerrMediaAvailable
					} else {
						status = seerrMediaProcessing
					}
				}
			} else {
				if libMovie, ok, err := h.bridge.MovieByTMDB(it.ID); err == nil && ok {
					if libMovie.Status == library.StatusDownloaded {
						status = seerrMediaAvailable
					} else {
						status = seerrMediaProcessing
					}
				}
			}

			card := map[string]any{
				"id":           it.ID,
				"mediaType":    it.MediaType,
				"overview":     it.Overview,
				"posterPath":   it.PosterPath,
				"voteAverage":  it.VoteAverage,
				"voteCount":    it.VoteCount,
				"backdropPath": "",
				"mediaInfo":    map[string]any{"tmdbId": it.ID, "status": status},
			}
			if it.MediaType == "tv" {
				card["name"] = it.DisplayTitle()
				card["firstAirDate"] = it.FirstAirDate
			} else {
				card["title"] = it.DisplayTitle()
				card["releaseDate"] = it.ReleaseDate
			}
			results = append(results, card)
		}
	} else {
		results = []map[string]any{}
	}

	h.searchMu.Lock()
	delete(h.searchInflight, cacheKey)
	if err == nil {
		if len(h.searchCache) > 250 {
			for k, e := range h.searchCache {
				if now.After(e.expires) {
					delete(h.searchCache, k)
				}
			}
		}
		h.searchCache[cacheKey] = seerrSearchEntry{results: results, expires: time.Now().Add(5 * time.Minute)}
	}
	flight.results = results
	flight.err = err
	close(flight.done)
	h.searchMu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"page": 1, "totalPages": 1, "totalResults": len(results), "results": results,
	})
}
