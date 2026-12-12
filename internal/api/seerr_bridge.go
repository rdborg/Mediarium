package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/rdborg/mediarium/internal/appapi"
	"github.com/rdborg/mediarium/internal/auth"
	"github.com/rdborg/mediarium/internal/library"
	"github.com/rdborg/mediarium/internal/mediaservers"
	"github.com/rdborg/mediarium/internal/metadata"
	"github.com/rdborg/mediarium/internal/origin"
	"github.com/rdborg/mediarium/internal/requests"
)

type serverSeerrBridge struct {
	s *Server
}

func (b serverSeerrBridge) HasTMDBKey() bool { return b.s.TMDB().HasAPIKey() }

func (b serverSeerrBridge) GetMovieDetail(ctx context.Context, tmdbID int) (*metadata.MovieDetail, error) {
	return b.s.displayTMDB().GetMovieDetail(ctx, tmdbID)
}

func (b serverSeerrBridge) TrendingMovies(ctx context.Context) ([]metadata.Movie, error) {
	return b.s.displayTMDB().TrendingMovies(ctx)
}

func (b serverSeerrBridge) BrowseMovies(ctx context.Context, f metadata.BrowseFilter) (*metadata.MoviePage, error) {
	return b.s.displayTMDB().BrowseMovies(ctx, f)
}

func (b serverSeerrBridge) BrowseTV(ctx context.Context, f metadata.BrowseFilter) (*metadata.ShowPage, error) {
	return b.s.displayTMDB().BrowseTV(ctx, f)
}

func (b serverSeerrBridge) SearchMulti(ctx context.Context, query string) ([]metadata.MultiResult, error) {
	return b.s.displayTMDB().SearchMulti(ctx, query)
}

func (b serverSeerrBridge) GetShowFull(ctx context.Context, tmdbID int) (*metadata.ShowFull, error) {
	return b.s.displayTMDB().GetShowFull(ctx, tmdbID)
}

func (b serverSeerrBridge) MovieByTMDB(tmdbID int) (library.Movie, bool, error) {
	return b.s.MovieRepo.GetByTMDBID(tmdbID)
}

func (b serverSeerrBridge) SeriesByTMDB(tmdbID int) (library.Series, bool, error) {
	return b.s.MovieRepo.GetSeriesByTMDBID(tmdbID)
}

func (b serverSeerrBridge) SeriesState(series library.Series) string {
	return b.s.seriesLibraryState(series)
}

func (b serverSeerrBridge) UpcomingMovies(ctx context.Context, page int) (*metadata.MoviePage, error) {
	return b.s.displayTMDB().MovieList(ctx, metadata.ListUpcoming, page)
}

func (b serverSeerrBridge) UpcomingTV(ctx context.Context, page int) (*metadata.ShowPage, error) {
	return b.s.displayTMDB().TVList(ctx, metadata.ListUpcoming, page)
}

func (b serverSeerrBridge) seerrUserFromAuth(u *auth.User) appapi.SeerrUser {
	su := appapi.SeerrUser{
		ID:       u.ID,
		Username: u.Username,
		IsAdmin:  u.IsAdmin,
		ReadOnly: u.Viewer || u.ReadOnlyKey,
	}
	if u.Disabled || su.ReadOnly {
		return su
	}
	if u.IsAdmin {
		su.CanMovies, su.CanTV, su.AddDirect = true, true, true
		return su
	}
	if p, err := b.s.Auth.PermissionsOf(u.ID); err == nil {
		su.CanMovies = p.Allows(auth.PermMovies)
		su.CanTV = p.Allows(auth.PermTV)
		su.AddDirect = p.AddDirect
	}
	return su
}

func (b serverSeerrBridge) AuthenticateRequest(r *http.Request) (appapi.SeerrUser, bool) {
	if c, err := r.Cookie("connect.sid"); err == nil && c.Value != "" {
		clone := r.Clone(r.Context())
		clone.AddCookie(&http.Cookie{Name: auth.CookieName, Value: c.Value})
		if user, err := b.s.Auth.UserFromRequest(clone); err == nil && user != nil {
			return b.seerrUserFromAuth(user), true
		}
	}
	user, err := b.s.Auth.UserFromRequest(r)
	if err != nil || user == nil {
		return appapi.SeerrUser{}, false
	}
	return b.seerrUserFromAuth(user), true
}

func (b serverSeerrBridge) LoginAndSetCookie(w http.ResponseWriter, r *http.Request, username, password string) (appapi.SeerrUser, error) {
	user, method, ipKey, ok := b.s.authenticateCredentials(w, r, username, password, false)
	if !ok {
		return appapi.SeerrUser{}, errors.New("auth failed")
	}
	b.s.LoginLimiter.RecordSuccess(ipKey)
	token, expiresAt, err := b.s.Auth.CreateSessionVia(user.ID, method)
	if err != nil {
		return appapi.SeerrUser{}, err
	}
	auth.SetSessionCookieAt(w, token, expiresAt, b.s.isHTTPS(r), b.s.cookiePath())
	http.SetCookie(w, &http.Cookie{
		Name:     "connect.sid",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   b.s.isHTTPS(r),
		SameSite: http.SameSiteStrictMode,
		Expires:  expiresAt,
	})
	return b.seerrUserFromAuth(user), nil
}

func (b serverSeerrBridge) ListUsers() []appapi.SeerrUser {
	accounts, err := b.s.Auth.ListAccounts()
	if err != nil {
		return nil
	}
	out := make([]appapi.SeerrUser, 0, len(accounts))
	for i := range accounts {
		if accounts[i].Disabled {
			continue
		}
		out = append(out, b.seerrUserFromAuth(&accounts[i].User))
	}
	return out
}

func (b serverSeerrBridge) UserQuota(userID int64) (int, int) {
	q := b.s.requestQuota(userID)
	return q.Limit, q.Left
}

func (b serverSeerrBridge) AddAndSearchMovie(ctx context.Context, r *http.Request, tmdbID int, userID int64) (int64, error) {
	if existing, ok, err := b.s.MovieRepo.GetByTMDBID(tmdbID); err != nil {
		return 0, err
	} else if ok {
		id := existing.ID
		b.s.background(func() { b.s.searchMovieInBackground(id) })
		return id, nil
	}
	tm, err := b.s.TMDB().GetMovie(ctx, tmdbID)
	if err != nil {
		return 0, err
	}
	rootPath, problem := b.s.folderForNewMovie("")
	if problem != "" {
		rootPath = b.s.newMovieFolder()
	}
	rootPath = b.s.animeMovieFolderFor(*tm, rootPath)
	created, err := b.s.MovieRepo.Add(library.Movie{
		TMDBID:      tm.TMDBID,
		Title:       tm.Title,
		Year:        tm.Year(),
		Overview:    tm.Overview,
		PosterPath:  tm.PosterPath,
		Monitored:   true,
		ReleaseDate: tm.ReleaseDate,
		NoUpgrade:   b.s.noUpgradeByDefault(),
		AddedBy:     userID,
		Genres:      b.s.TMDB().MovieGenres(ctx, *tm),
		RootPath:    rootPath,
		Origin:      origin.Origin{Kind: origin.API},
	})
	if err != nil {
		return 0, err
	}
	id := created.ID
	b.s.background(func() { b.s.searchMovieInBackground(id) })
	return id, nil
}

func (b serverSeerrBridge) AddAndSearchSeries(ctx context.Context, r *http.Request, tmdbID int, userID int64, seasons []int) (int64, error) {
	by := userOrigin(r, origin.Search)
	if existing, ok, err := b.s.MovieRepo.GetSeriesByTMDBID(tmdbID); err != nil {
		return 0, err
	} else if ok {
		id := existing.ID
		for _, sn := range seasons {
			_ = b.s.MovieRepo.SetSeasonMonitored(id, sn, true)
		}
		b.s.background(func() { b.s.searchSeriesInBackgroundBy(id, by) })
		return id, nil
	}
	rootPath, _ := b.s.folderForNewShow("")
	created, err := b.s.addSeriesFromTMDB(ctx, tmdbID, userID, b.s.noUpgradeByDefault(), rootPath, addOrigin(r))
	if err != nil {
		return 0, err
	}
	id := created.ID
	if len(seasons) > 0 {
		_, _ = b.s.MovieRepo.ApplyMonitorMode(id, library.MonitorNone, todayUTC(), false)
		for _, sn := range seasons {
			_ = b.s.MovieRepo.SetSeasonMonitored(id, sn, true)
		}
	}
	b.s.background(func() { b.s.searchSeriesInBackgroundBy(id, by) })
	return id, nil
}

func (b serverSeerrBridge) CreateRequest(ctx context.Context, r *http.Request, user appapi.SeerrUser, mediaType string, tmdbID int, seasons []int, allSeasons bool) (appapi.SeerrRequestRecord, error) {
	payloadMap := map[string]any{
		"tmdbId":    tmdbID,
		"searchNow": true,
	}
	if mediaType == "tv" {
		if allSeasons {
			payloadMap["monitor"] = "all"
		} else {
			payloadMap["monitor"] = "none"
			payloadMap["seasons"] = seasons
		}
	}
	raw, _ := json.Marshal(payloadMap)
	info, err := b.s.describeRequest(ctx, mediaType, raw)
	if err != nil {
		return appapi.SeerrRequestRecord{}, err
	}

	var libID int64
	reqStatus := 1 // 1 = Pending Approval
	if user.AddDirect {
		reqStatus = 2 // 2 = Approved
		if mediaType == "movie" {
			libID, err = b.AddAndSearchMovie(ctx, r, tmdbID, user.ID)
		} else {
			var targetSeasons []int
			if !allSeasons {
				targetSeasons = seasons
			}
			libID, err = b.AddAndSearchSeries(ctx, r, tmdbID, user.ID, targetSeasons)
		}
		if err != nil {
			return appapi.SeerrRequestRecord{}, err
		}
	}

	req, err := b.s.Requests.Create(requests.Request{
		Kind:        mediaType,
		Title:       info.title,
		Year:        info.year,
		Poster:      info.poster,
		Payload:     string(raw),
		RequestedBy: user.ID,
	})
	if err != nil {
		return appapi.SeerrRequestRecord{}, err
	}
	if user.AddDirect {
		_ = b.s.Requests.Decide(req.ID, requests.Approved, "", user.ID)
	} else {
		b.s.notifyEvent("request", "New request: "+requestName(req), fmt.Sprintf("New request for %s via Seerr client. Approve or decline it under Activity > Requests.", requestName(req)))
	}

	created := req.CreatedAt.UTC().Format(time.RFC3339)
	if req.CreatedAt.IsZero() {
		created = time.Now().UTC().Format(time.RFC3339)
	}
	return appapi.SeerrRequestRecord{
		ID:        req.ID,
		MediaType: mediaType,
		TMDBID:    tmdbID,
		LibraryID: libID,
		ReqStatus: reqStatus,
		UserID:    user.ID,
		Username:  user.Username,
		Seasons:   seasons,
		CreatedAt: created,
	}, nil
}

func (b serverSeerrBridge) ListRequests(user appapi.SeerrUser) ([]appapi.SeerrRequestRecord, error) {
	var by int64
	if !user.IsAdmin {
		by = user.ID
	}
	list, err := b.s.Requests.List(by)
	if err != nil {
		return nil, err
	}
	out := make([]appapi.SeerrRequestRecord, 0, len(list))
	for _, item := range list {
		if item.Action != requests.ActionAdd || (item.Kind != "movie" && item.Kind != "tv") {
			continue
		}
		var p struct {
			TMDBID  int   `json:"tmdbId"`
			Seasons []int `json:"seasons"`
		}
		_ = json.Unmarshal([]byte(item.Payload), &p)
		if p.TMDBID <= 0 {
			continue
		}
		reqStatus := 1
		switch item.Status {
		case requests.Approved:
			reqStatus = 2
		case requests.Declined:
			reqStatus = 3
		}
		var libID int64
		if item.Kind == "movie" {
			if m, ok, err := b.MovieByTMDB(p.TMDBID); err == nil && ok {
				libID = m.ID
			}
		} else if sr, ok, err := b.SeriesByTMDB(p.TMDBID); err == nil && ok {
			libID = sr.ID
		}
		username := item.Requester
		if username == "" {
			username = "Admin"
		}
		created := item.CreatedAt.UTC().Format(time.RFC3339)
		if item.CreatedAt.IsZero() {
			created = time.Now().UTC().Format(time.RFC3339)
		}
		out = append(out, appapi.SeerrRequestRecord{
			ID:        item.ID,
			MediaType: item.Kind,
			TMDBID:    p.TMDBID,
			LibraryID: libID,
			ReqStatus: reqStatus,
			UserID:    item.RequestedBy,
			Username:  username,
			Seasons:   p.Seasons,
			CreatedAt: created,
		})
	}
	return out, nil
}

func (b serverSeerrBridge) DeleteRequest(id int64, user appapi.SeerrUser) (bool, error) {
	req, err := b.s.Requests.Get(id)
	if errors.Is(err, requests.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !user.IsAdmin && req.RequestedBy != user.ID {
		return false, nil
	}
	if err := b.s.Requests.Delete(id); err != nil {
		return false, err
	}
	return true, nil
}

func (b serverSeerrBridge) JellyfinMediaID(ctx context.Context, mediaType string, tmdbID int) string {
	if b.s.MediaServers == nil || b.s.mediaFinder == nil {
		return ""
	}
	servers, err := b.s.MediaServers.List()
	if err != nil {
		return ""
	}
	kind := mediaservers.MediaMovie
	if mediaType == "tv" {
		kind = mediaservers.MediaTV
	}
	for _, link := range b.s.mediaFinder.Links(ctx, servers, kind, tmdbID) {
		if link.Kind != mediaservers.KindJellyfin {
			continue
		}
		if u, err := url.Parse(link.URL); err == nil {
			if id := u.Query().Get("id"); id != "" {
				return id
			}
			if idx := strings.Index(u.Fragment, "?"); idx >= 0 {
				if q, err := url.ParseQuery(u.Fragment[idx+1:]); err == nil {
					if id := q.Get("id"); id != "" {
						return id
					}
				}
			}
		}
	}
	return ""
}
