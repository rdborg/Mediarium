package appapi

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/rdborg/mediarium/internal/library"
	"github.com/rdborg/mediarium/internal/metadata"
)

type fakeBridge struct {
	hasTMDB         bool
	validKey        string
	addedSeasons    []int
	addedAllSeasons bool
	requests        []SeerrRequestRecord
	movieInLibrary  bool
	seriesInLibrary bool
}

func (f *fakeBridge) HasTMDBKey() bool { return f.hasTMDB }

func (f *fakeBridge) GetMovieDetail(ctx context.Context, tmdbID int) (*metadata.MovieDetail, error) {
	return &metadata.MovieDetail{
		Movie: metadata.Movie{TMDBID: tmdbID, Title: "Test Movie", ReleaseDate: "2024-01-01"},
	}, nil
}

func (f *fakeBridge) GetShowFull(ctx context.Context, tmdbID int) (*metadata.ShowFull, error) {
	return &metadata.ShowFull{
		ShowDetail: metadata.ShowDetail{
			Show: metadata.Show{TMDBID: tmdbID, Name: "Test Show", FirstAirDate: "2020-01-01"},
			Seasons: []metadata.SeasonSummary{
				{SeasonNumber: 0, EpisodeCount: 2, Name: "Specials"},
				{SeasonNumber: 1, EpisodeCount: 10, Name: "Season 1"},
				{SeasonNumber: 2, EpisodeCount: 10, Name: "Season 2"},
			},
		},
		NumberOfSeasons:  2,
		NumberOfEpisodes: 20,
	}, nil
}

func (f *fakeBridge) MovieByTMDB(tmdbID int) (library.Movie, bool, error) {
	if f.movieInLibrary {
		return library.Movie{ID: 42, TMDBID: tmdbID, Status: library.StatusDownloaded}, true, nil
	}
	return library.Movie{}, false, nil
}

func (f *fakeBridge) SeriesByTMDB(tmdbID int) (library.Series, bool, error) {
	if f.seriesInLibrary {
		return library.Series{ID: 99, TMDBID: tmdbID, EpisodeCount: 20, DownloadedCount: 20}, true, nil
	}
	return library.Series{}, false, nil
}

func (f *fakeBridge) SeriesState(series library.Series) string {
	return string(library.StatusDownloaded)
}

func (f *fakeBridge) AddAndSearchMovie(ctx context.Context, r *http.Request, tmdbID int, userID int64) (int64, error) {
	return 101, nil
}

func (f *fakeBridge) AddAndSearchSeries(ctx context.Context, r *http.Request, tmdbID int, userID int64, seasons []int) (int64, error) {
	f.addedSeasons = seasons
	return 202, nil
}

func (f *fakeBridge) TrendingMovies(ctx context.Context) ([]metadata.Movie, error) {
	return []metadata.Movie{{TMDBID: 550, Title: "Fight Club"}}, nil
}

func (f *fakeBridge) BrowseMovies(ctx context.Context, filter metadata.BrowseFilter) (*metadata.MoviePage, error) {
	return &metadata.MoviePage{Page: 1, TotalPages: 1, TotalResults: 1, Results: []metadata.Movie{{TMDBID: 550, Title: "Fight Club"}}}, nil
}

func (f *fakeBridge) BrowseTV(ctx context.Context, filter metadata.BrowseFilter) (*metadata.ShowPage, error) {
	return &metadata.ShowPage{Page: 1, TotalPages: 1, TotalResults: 1, Results: []metadata.Show{{TMDBID: 1396, Name: "Breaking Bad"}}}, nil
}

func (f *fakeBridge) UpcomingMovies(ctx context.Context, page int) (*metadata.MoviePage, error) {
	return f.BrowseMovies(ctx, metadata.BrowseFilter{Page: page})
}

func (f *fakeBridge) UpcomingTV(ctx context.Context, page int) (*metadata.ShowPage, error) {
	return f.BrowseTV(ctx, metadata.BrowseFilter{Page: page})
}

func (f *fakeBridge) SearchMulti(ctx context.Context, query string) ([]metadata.MultiResult, error) {
	return []metadata.MultiResult{{ID: 550, MediaType: "movie", Title: "Fight Club"}}, nil
}

func (f *fakeBridge) JellyfinMediaID(ctx context.Context, mediaType string, tmdbID int) string {
	return ""
}

func (f *fakeBridge) AuthenticateRequest(r *http.Request) (SeerrUser, bool) {
	switch r.Header.Get("X-Api-Key") {
	case f.validKey:
		if f.validKey != "" {
			return SeerrUser{ID: 1, Username: "admin", IsAdmin: true, CanMovies: true, CanTV: true, AddDirect: true}, true
		}
	case "requester-key":
		return SeerrUser{ID: 2, Username: "alice", IsAdmin: false, CanMovies: true, CanTV: true, AddDirect: false}, true
	case "readonly-key":
		return SeerrUser{ID: 3, Username: "bob", IsAdmin: false, ReadOnly: true}, true
	}
	if c, err := r.Cookie("connect.sid"); err == nil && c.Value == "valid-session" {
		return SeerrUser{ID: 1, Username: "admin", IsAdmin: true, CanMovies: true, CanTV: true, AddDirect: true}, true
	}
	return SeerrUser{}, false
}

func (f *fakeBridge) LoginAndSetCookie(w http.ResponseWriter, r *http.Request, username, password string) (SeerrUser, error) {
	if username == "admin" && password == "secret" {
		http.SetCookie(w, &http.Cookie{Name: "connect.sid", Value: "valid-session", Path: "/", SameSite: http.SameSiteStrictMode})
		return SeerrUser{ID: 1, Username: "admin", IsAdmin: true, CanMovies: true, CanTV: true, AddDirect: true}, nil
	}
	return SeerrUser{}, http.ErrNoCookie
}

func (f *fakeBridge) ListUsers() []SeerrUser {
	return []SeerrUser{
		{ID: 1, Username: "admin", IsAdmin: true, CanMovies: true, CanTV: true, AddDirect: true},
		{ID: 2, Username: "alice", CanMovies: true, CanTV: true},
	}
}

func (f *fakeBridge) UserQuota(userID int64) (int, int) {
	return 0, 0
}

func (f *fakeBridge) CreateRequest(ctx context.Context, r *http.Request, user SeerrUser, mediaType string, tmdbID int, seasons []int, allSeasons bool) (SeerrRequestRecord, error) {
	f.addedSeasons = seasons
	f.addedAllSeasons = allSeasons
	status := 1
	if user.AddDirect {
		status = 2
	}
	rec := SeerrRequestRecord{
		ID:        int64(len(f.requests) + 1),
		MediaType: mediaType,
		TMDBID:    tmdbID,
		ReqStatus: status,
		UserID:    user.ID,
		Username:  user.Username,
		Seasons:   seasons,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	f.requests = append(f.requests, rec)
	return rec, nil
}

func (f *fakeBridge) ListRequests(user SeerrUser) ([]SeerrRequestRecord, error) {
	if user.IsAdmin {
		return f.requests, nil
	}
	var out []SeerrRequestRecord
	for _, r := range f.requests {
		if r.UserID == user.ID {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f *fakeBridge) DeleteRequest(id int64, user SeerrUser) (bool, error) {
	for i, r := range f.requests {
		if r.ID == id {
			if !user.IsAdmin && r.UserID != user.ID {
				return false, nil
			}
			f.requests = append(f.requests[:i], f.requests[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

func TestSeerrAuthAndRequests(t *testing.T) {
	fb := &fakeBridge{hasTMDB: true, validKey: "test-key"}
	h := NewSeerrHandler(fb)

	// 1. Public status works without credentials
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status code = %d, want 200", rec.Code)
	}

	// 2. Protected route rejects missing auth
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("auth/me without key = %d, want 401", rec.Code)
	}

	// 3. Non-admin cannot enumerate /api/v1/user
	req := httptest.NewRequest(http.MethodGet, "/api/v1/user", nil)
	req.Header.Set("X-Api-Key", "requester-key")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("non-admin /user = %d, want 403", rec.Code)
	}

	// 4. Empty or missing seasons on TV request is rejected with 400
	for _, bad := range []string{`{"mediaType":"tv","mediaId":1396}`, `{"mediaType":"tv","mediaId":1396,"seasons":[]}`} {
		req = httptest.NewRequest(http.MethodPost, "/api/v1/request", bytes.NewBufferString(bad))
		req.Header.Set("X-Api-Key", "test-key")
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("bad seasons %s = %d, want 400", bad, rec.Code)
		}
	}

	// 5. Valid per-season TV request succeeds
	req = httptest.NewRequest(http.MethodPost, "/api/v1/request", bytes.NewBufferString(`{"mediaType":"tv","mediaId":1396,"seasons":[2]}`))
	req.Header.Set("X-Api-Key", "test-key")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create request = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	if len(fb.addedSeasons) != 1 || fb.addedSeasons[0] != 2 || fb.addedAllSeasons {
		t.Fatalf("seasons = %v (all=%v), want [2] (false)", fb.addedSeasons, fb.addedAllSeasons)
	}

	// 6. Read-only key is refused on POST and DELETE /api/v1/request
	req = httptest.NewRequest(http.MethodPost, "/api/v1/request", bytes.NewBufferString(`{"mediaType":"movie","mediaId":550}`))
	req.Header.Set("X-Api-Key", "readonly-key")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("readonly POST request = %d, want 403", rec.Code)
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/v1/request/1", nil)
	req.Header.Set("X-Api-Key", "readonly-key")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("readonly DELETE request = %d, want 403", rec.Code)
	}
}
