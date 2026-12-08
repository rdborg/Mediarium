package appapi

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/rdborg/mediarium/internal/library"
	"github.com/rdborg/mediarium/internal/metadata"
)

type Bridge interface {
	HasTMDBKey() bool
	GetMovieDetail(ctx context.Context, tmdbID int) (*metadata.MovieDetail, error)
	GetShowFull(ctx context.Context, tmdbID int) (*metadata.ShowFull, error)
	MovieByTMDB(tmdbID int) (library.Movie, bool, error)
	SeriesByTMDB(tmdbID int) (library.Series, bool, error)
	SeriesState(series library.Series) string
	AddAndSearchMovie(ctx context.Context, r *http.Request, tmdbID int, userID int64) (int64, error)
	TrendingMovies(ctx context.Context) ([]metadata.Movie, error)
	BrowseMovies(ctx context.Context, f metadata.BrowseFilter) (*metadata.MoviePage, error)
	BrowseTV(ctx context.Context, f metadata.BrowseFilter) (*metadata.ShowPage, error)
	SearchMulti(ctx context.Context, query string) ([]metadata.MultiResult, error)
	AddAndSearchSeries(ctx context.Context, r *http.Request, tmdbID int, userID int64, seasons []int) (int64, error)
	JellyfinMediaID(ctx context.Context, mediaType string, tmdbID int) string
	AuthenticateRequest(r *http.Request) (SeerrUser, bool)
	LoginAndSetCookie(w http.ResponseWriter, r *http.Request, username, password string) (SeerrUser, error)
	UserQuota(userID int64) (limit, left int)
	UpcomingMovies(ctx context.Context, page int) (*metadata.MoviePage, error)
	UpcomingTV(ctx context.Context, page int) (*metadata.ShowPage, error)
	ListUsers() []SeerrUser
	CreateRequest(ctx context.Context, r *http.Request, user SeerrUser, mediaType string, tmdbID int, seasons []int, allSeasons bool) (SeerrRequestRecord, error)
	ListRequests(user SeerrUser) ([]SeerrRequestRecord, error)
	DeleteRequest(id int64, user SeerrUser) (bool, error)
}

type SeerrAPI struct {
	bridge         Bridge
	searchMu       sync.Mutex
	searchCache    map[string]seerrSearchEntry
	searchInflight map[string]*seerrSearchFlight
}

func NewSeerrHandler(bridge Bridge) http.Handler {
	h := &SeerrAPI{
		bridge:         bridge,
		searchCache:    make(map[string]seerrSearchEntry),
		searchInflight: make(map[string]*seerrSearchFlight),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/auth/jellyfin", h.handleSeerrLogin)
	mux.HandleFunc("POST /api/v1/auth/local", h.handleSeerrLogin)
	mux.HandleFunc("GET /api/v1/status", h.withAuth(h.handleStatus))
	mux.HandleFunc("GET /api/v1/settings/public", h.withAuth(h.handlePublicSettings))
	mux.HandleFunc("GET /api/v1/auth/me", h.withAuth(h.handleAuthMe))
	mux.HandleFunc("GET /api/v1/movie/{tmdbId}", h.withAuth(h.handleMovieDetail))
	mux.HandleFunc("GET /api/v1/tv/{tmdbId}", h.withAuth(h.handleTVDetail))
	mux.HandleFunc("GET /api/v1/request", h.withAuth(h.handleListRequests))
	mux.HandleFunc("POST /api/v1/request", h.withAuth(h.handleCreateRequest))
	mux.HandleFunc("GET /api/v1/request/count", h.withAuth(h.handleRequestCount))
	mux.HandleFunc("DELETE /api/v1/request/{id}", h.withAuth(h.handleDeleteRequest))
	mux.HandleFunc("GET /api/v1/discover/genreslider/movie", h.withAuth(h.handleMovieGenres))
	mux.HandleFunc("GET /api/v1/discover/genreslider/tv", h.withAuth(h.handleTVGenres))
	mux.HandleFunc("GET /api/v1/discover/trending", h.withAuth(h.handleDiscoverTrending))
	mux.HandleFunc("GET /api/v1/discover/movies", h.withAuth(h.handleDiscoverMovies))
	mux.HandleFunc("GET /api/v1/discover/movies/upcoming", h.withAuth(h.handleDiscoverMoviesUpcoming))
	mux.HandleFunc("GET /api/v1/discover/movies/genre/{genreId}", h.withAuth(h.handleDiscoverMoviesByGenre))
	mux.HandleFunc("GET /api/v1/discover/tv", h.withAuth(h.handleDiscoverTV))
	mux.HandleFunc("GET /api/v1/discover/tv/upcoming", h.withAuth(h.handleDiscoverTVUpcoming))
	mux.HandleFunc("GET /api/v1/discover/tv/genre/{genreId}", h.withAuth(h.handleDiscoverTVByGenre))
	mux.HandleFunc("GET /api/v1/search", h.withAuth(h.handleSearch))
	mux.HandleFunc("GET /api/v1/service/radarr", h.withAuth(h.handleServiceRadarrList))
	mux.HandleFunc("GET /api/v1/service/radarr/{id}", h.withAuth(h.handleServiceRadarrDetail))
	mux.HandleFunc("GET /api/v1/service/sonarr", h.withAuth(h.handleServiceSonarrList))
	mux.HandleFunc("GET /api/v1/service/sonarr/{id}", h.withAuth(h.handleServiceSonarrDetail))
	mux.HandleFunc("GET /api/v1/movie/{tmdbId}/ratings", h.withAuth(h.handleMovieRatings))
	mux.HandleFunc("GET /api/v1/tv/{tmdbId}/ratings", h.withAuth(h.handleTVRatings))
	mux.HandleFunc("GET /api/v1/movie/{tmdbId}/similar", h.withAuth(h.handleEmptyPage))
	mux.HandleFunc("GET /api/v1/movie/{tmdbId}/recommendations", h.withAuth(h.handleEmptyPage))
	mux.HandleFunc("GET /api/v1/tv/{tmdbId}/similar", h.withAuth(h.handleEmptyPage))
	mux.HandleFunc("GET /api/v1/tv/{tmdbId}/recommendations", h.withAuth(h.handleEmptyPage))
	mux.HandleFunc("GET /api/v1/issue/count", h.withAuth(h.handleIssueCount))
	mux.HandleFunc("GET /api/v1/user/{id}/{sub}", h.withAuth(h.handleUserSubpath))
	mux.HandleFunc("GET /api/v1/service/sonarr/lookup/{tmdbId}", h.withAuth(h.handleSonarrLookup))
	mux.HandleFunc("GET /api/v1/settings/discover", h.withAuth(h.handleEmptyList))
	mux.HandleFunc("GET /api/v1/settings/sonarr", h.withAuth(h.handleServiceSonarrList))
	mux.HandleFunc("GET /api/v1/discover/watchlist", h.withAuth(h.handleEmptyPage))
	mux.HandleFunc("GET /api/v1/media", h.withAuth(h.handleMediaList))
	mux.HandleFunc("GET /api/v1/user", h.withAuth(h.handleListUsers))
	mux.HandleFunc("GET /api/v1/user/{id}", h.withAuth(h.handleGetUser))
	mux.HandleFunc("GET /api/v1/settings/radarr", h.withAuth(h.handleServiceRadarrList))
	mux.HandleFunc("GET /api/v1/user/{id}/settings/main", h.withAuth(h.handleUserSettingsMain))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[SEERR 404] %s %s", r.Method, r.URL.RequestURI())
		writeError(w, http.StatusNotFound, "Not found.")
	})
	return mux
}

const seerrCookieName = "connect.sid"

const (
	seerrFlagOwner      = 2
	seerrFlagApproves   = 16
	seerrFlagAsks       = 32
	seerrFlagAutoOk     = 128
	seerrFlagUhd        = 1024
	seerrFlagReports    = 4194304
	seerrFlagSeesRecent = 67108864
)

const (
	seerrMediaUnknown            = 1
	seerrMediaPending            = 2
	seerrMediaProcessing         = 3
	seerrMediaPartiallyAvailable = 4
	seerrMediaAvailable          = 5
)

type SeerrRequestRecord struct {
	ID        int64
	MediaType string
	TMDBID    int
	LibraryID int64
	ReqStatus int // 1 = Pending Approval, 2 = Approved, 3 = Declined
	UserID    int64
	Username  string
	Seasons   []int
	CreatedAt string
}

type SeerrUser struct {
	ID        int64
	Username  string
	IsAdmin   bool
	ReadOnly  bool
	CanMovies bool
	CanTV     bool
	AddDirect bool
}

func (h *SeerrAPI) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/status" || r.URL.Path == "/api/v1/settings/public" {
			next(w, r)
			return
		}
		if _, ok := h.bridge.AuthenticateRequest(r); !ok {
			writeError(w, http.StatusUnauthorized, "Authentication required.")
			return
		}
		next(w, r)
	}
}

func seerrUserPayload(u SeerrUser, requestCount int) map[string]any {
	return map[string]any{
		"id":               u.ID,
		"username":         u.Username,
		"displayName":      u.Username,
		"jellyfinUsername": u.Username,
		"permissions":      seerrPermissions(u),
		"requestCount":     requestCount,
	}
}

func (h *SeerrAPI) handleListUsers(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.bridge.AuthenticateRequest(r)
	if !ok || !caller.IsAdmin {
		writeError(w, http.StatusForbidden, "Administrator permission required.")
		return
	}
	users := h.bridge.ListUsers()
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	results := make([]map[string]any, 0, len(users))
	for _, u := range users {
		if q != "" && !strings.Contains(strings.ToLower(u.Username), q) {
			continue
		}
		reqs, _ := h.bridge.ListRequests(u)
		results = append(results, seerrUserPayload(u, len(reqs)))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"pageInfo": map[string]any{
			"pages":    1,
			"pageSize": max(20, len(results)),
			"results":  len(results),
			"page":     1,
		},
		"results": results,
	})
}

func (h *SeerrAPI) handleGetUser(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.bridge.AuthenticateRequest(r)
	if !ok || !caller.IsAdmin {
		writeError(w, http.StatusForbidden, "Administrator permission required.")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Invalid user ID.")
		return
	}
	for _, u := range h.bridge.ListUsers() {
		if u.ID == id {
			reqs, _ := h.bridge.ListRequests(u)
			writeJSON(w, http.StatusOK, seerrUserPayload(u, len(reqs)))
			return
		}
	}
	writeError(w, http.StatusNotFound, "User not found.")
}

func (h *SeerrAPI) handleStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"version":         "1.33.2",
		"commitTag":       "0.1.0",
		"updateAvailable": false,
		"commitsBehind":   0,
		"restartRequired": false,
	})
}

func (h *SeerrAPI) handlePublicSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"initialized":            true,
		"applicationTitle":       "Mediarium",
		"applicationUrl":         "",
		"hideAvailable":          false,
		"localSigningKey":        "",
		"mediaServerType":        3,
		"enablePushRegistration": false,
	})
}

func seerrPermissions(u SeerrUser) int {
	if u.IsAdmin {
		return seerrFlagOwner
	}
	perms := 0
	if u.CanMovies || u.CanTV {
		perms |= seerrFlagAsks
	}
	if u.AddDirect {
		perms |= seerrFlagAutoOk
	}
	return perms
}

func (h *SeerrAPI) handleSeerrLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid login payload.")
		return
	}
	username := strings.TrimSpace(body.Username)
	if username == "" {
		username = strings.TrimSpace(body.Email)
	}
	if username == "" || body.Password == "" {
		writeError(w, http.StatusBadRequest, "Username and password are required.")
		return
	}
	u, err := h.bridge.LoginAndSetCookie(w, r, username, body.Password)
	if err != nil {
		return
	}
	reqs, _ := h.bridge.ListRequests(u)
	writeJSON(w, http.StatusOK, map[string]any{
		"id":           u.ID,
		"displayName":  u.Username,
		"permissions":  seerrPermissions(u),
		"requestCount": len(reqs),
	})
}

func (h *SeerrAPI) handleAuthMe(w http.ResponseWriter, r *http.Request) {
	u, ok := h.bridge.AuthenticateRequest(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":           u.ID,
		"displayName":  u.Username,
		"permissions":  seerrPermissions(u),
		"requestCount": h.requestCountFor(u),
	})
}

func (h *SeerrAPI) handleServiceRadarrList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, []map[string]any{
		{
			"id":              0,
			"name":            "Mediarium",
			"is4k":            false,
			"isDefault":       true,
			"activeProfileId": 1,
			"activeDirectory": "/data/movies",
		},
	})
}

func (h *SeerrAPI) handleServiceRadarrDetail(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"server": map[string]any{
			"id":              0,
			"name":            "Mediarium",
			"is4k":            false,
			"isDefault":       true,
			"activeProfileId": 1,
			"activeDirectory": "/data/movies",
		},
		"profiles": []map[string]any{
			{"id": 1, "name": "Default"},
		},
		"rootFolders": []map[string]any{
			{"id": 1, "path": "/data/movies"},
		},
	})
}

func (h *SeerrAPI) handleServiceSonarrList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, []map[string]any{
		{
			"id":                      0,
			"name":                    "Mediarium",
			"is4k":                    false,
			"isDefault":               true,
			"activeProfileId":         1,
			"activeDirectory":         "/data/shows",
			"activeLanguageProfileId": 1,
		},
	})
}

func (h *SeerrAPI) handleServiceSonarrDetail(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"server": map[string]any{
			"id":                      0,
			"name":                    "Mediarium",
			"is4k":                    false,
			"isDefault":               true,
			"activeProfileId":         1,
			"activeDirectory":         "/data/shows",
			"activeLanguageProfileId": 1,
		},
		"profiles": []map[string]any{
			{"id": 1, "name": "Default"},
		},
		"rootFolders": []map[string]any{
			{"id": 1, "path": "/data/shows"},
		},
		"languageProfiles": []map[string]any{
			{"id": 1, "name": "English"},
		},
	})
}

func (h *SeerrAPI) handleEmptyPage(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"page":         1,
		"totalPages":   1,
		"totalResults": 0,
		"results":      []any{},
	})
}

func (h *SeerrAPI) handleEmptyList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, []any{})
}

func (h *SeerrAPI) handleIssueCount(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"total":     0,
		"video":     0,
		"audio":     0,
		"subtitles": 0,
		"others":    0,
		"open":      0,
		"closed":    0,
	})
}

func (h *SeerrAPI) handleSonarrLookup(w http.ResponseWriter, r *http.Request) {
	tmdbID, err := strconv.Atoi(r.PathValue("tmdbId"))
	if err != nil || tmdbID <= 0 {
		writeError(w, http.StatusBadRequest, "Invalid TMDB ID.")
		return
	}
	show, err := h.bridge.GetShowFull(r.Context(), tmdbID)
	if err != nil {
		writeJSON(w, http.StatusOK, []any{})
		return
	}
	seasons := make([]map[string]any, 0, len(show.Seasons))
	for _, sn := range show.Seasons {
		seasons = append(seasons, map[string]any{
			"seasonNumber": sn.SeasonNumber,
			"monitored":    sn.SeasonNumber > 0,
		})
	}
	writeJSON(w, http.StatusOK, []map[string]any{
		{
			"title":   show.Name,
			"tvdbId":  0,
			"seasons": seasons,
		},
	})
}

func (h *SeerrAPI) handleMediaList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"pageInfo": map[string]any{
			"pages":    1,
			"pageSize": 15,
			"results":  0,
			"page":     1,
		},
		"results": []any{},
	})
}

func (h *SeerrAPI) handleUserSettingsMain(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"region":              "US",
		"originalLanguage":    "en",
		"discoverRegion":      "US",
		"streamingRegion":     "US",
		"watchlistSyncMovies": false,
		"watchlistSyncTv":     false,
	})
}

func (h *SeerrAPI) handleUserSubpath(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sub := r.PathValue("sub")
	if id == "jellyfin" {
		u, ok := h.bridge.AuthenticateRequest(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "Authentication required.")
			return
		}
		writeJSON(w, http.StatusOK, seerrUserPayload(u, h.requestCountFor(u)))
		return
	}
	if sub == "quota" {
		u, _ := h.bridge.AuthenticateRequest(r)
		limit, left := h.bridge.UserQuota(u.ID)
		if limit <= 0 {
			writeJSON(w, http.StatusOK, map[string]any{
				"movie": map[string]any{"used": 0, "remaining": 999, "restricted": !u.CanMovies},
				"tv":    map[string]any{"used": 0, "remaining": 999, "restricted": !u.CanTV},
			})
			return
		}
		used := max(0, limit-left)
		q := map[string]any{"used": used, "remaining": left, "limit": limit, "restricted": false}
		writeJSON(w, http.StatusOK, map[string]any{"movie": q, "tv": q})
		return
	}
	writeError(w, http.StatusNotFound, "Not found.")
}

func (h *SeerrAPI) requestCountFor(u SeerrUser) int {
	list, _ := h.bridge.ListRequests(u)
	return len(list)
}
