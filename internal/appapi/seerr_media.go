package appapi

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"strconv"

	"github.com/rdborg/mediarium/internal/library"
)

func (h *SeerrAPI) requestsForTMDB(u SeerrUser, mediaType string, tmdbID int) []map[string]any {
	list, err := h.bridge.ListRequests(u)
	if err != nil {
		return []map[string]any{}
	}
	out := make([]map[string]any, 0)
	for _, item := range list {
		if item.MediaType == mediaType && item.TMDBID == tmdbID {
			out = append(out, h.buildMediaRequestPayload(context.Background(), item, false))
		}
	}
	return out
}

func (h *SeerrAPI) handleMovieDetail(w http.ResponseWriter, r *http.Request) {
	tmdbID, err := strconv.Atoi(r.PathValue("tmdbId"))
	if err != nil || tmdbID <= 0 {
		writeError(w, http.StatusBadRequest, "That isn't a valid TMDB ID.")
		return
	}
	if !h.bridge.HasTMDBKey() {
		writeError(w, http.StatusPreconditionFailed, "TMDB API key not configured.")
		return
	}
	m, err := h.bridge.GetMovieDetail(r.Context(), tmdbID)
	if err != nil {
		writeUpstreamError(w, "look up that movie", err)
		return
	}
	status := seerrMediaUnknown
	var libID int64
	if libMovie, ok, err := h.bridge.MovieByTMDB(tmdbID); err == nil && ok {
		libID = libMovie.ID
		if libMovie.Status == library.StatusDownloaded {
			status = seerrMediaAvailable
		} else {
			status = seerrMediaProcessing
		}
	}

	u, _ := h.bridge.AuthenticateRequest(r)
	mediaInfo := map[string]any{
		"id":          libID,
		"tmdbId":      tmdbID,
		"status":      status,
		"status4k":    seerrMediaUnknown,
		"voteAverage": m.VoteAverage,
		"voteCount":   m.VoteCount,
		"requests":    h.requestsForTMDB(u, "movie", tmdbID),
	}
	if jfID := h.bridge.JellyfinMediaID(r.Context(), "movie", tmdbID); jfID != "" {
		mediaInfo["jellyfinMediaId"] = jfID
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":           m.TMDBID,
		"title":        m.Title,
		"overview":     m.Overview,
		"releaseDate":  m.ReleaseDate,
		"posterPath":   m.PosterPath,
		"backdropPath": m.BackdropPath,
		"voteAverage":  m.VoteAverage,
		"voteCount":    m.VoteCount,
		"mediaType":    "movie",
		"mediaInfo":    mediaInfo,
	})
}

func (h *SeerrAPI) handleTVDetail(w http.ResponseWriter, r *http.Request) {
	tmdbID, err := strconv.Atoi(r.PathValue("tmdbId"))
	if err != nil || tmdbID <= 0 {
		writeError(w, http.StatusBadRequest, "That isn't a valid TMDB ID.")
		return
	}
	if !h.bridge.HasTMDBKey() {
		writeError(w, http.StatusPreconditionFailed, "TMDB API key not configured.")
		return
	}
	show, err := h.bridge.GetShowFull(r.Context(), tmdbID)
	if err != nil {
		writeUpstreamError(w, "look up that show", err)
		return
	}
	status := seerrMediaUnknown
	var libID int64
	if sr, ok, err := h.bridge.SeriesByTMDB(tmdbID); err == nil && ok {
		libID = sr.ID
		state := h.bridge.SeriesState(sr)
		switch {
		case state == string(library.StatusDownloaded) || (sr.EpisodeCount > 0 && sr.DownloadedCount >= sr.EpisodeCount):
			status = seerrMediaAvailable
		case sr.DownloadedCount > 0:
			status = seerrMediaPartiallyAvailable
		default:
			status = seerrMediaProcessing
		}
	}

	seasons := make([]map[string]any, 0, len(show.Seasons))
	for _, sn := range show.Seasons {
		if sn.SeasonNumber <= 0 {
			continue // skip Specials (Season 0) so Wholphin doesn't force-select it
		}
		seasons = append(seasons, map[string]any{
			"id":           sn.SeasonNumber,
			"seasonNumber": sn.SeasonNumber,
			"episodeCount": sn.EpisodeCount,
			"name":         sn.Name,
			"airDate":      sn.AirDate,
			"posterPath":   sn.PosterPath,
			"voteAverage":  show.VoteAverage,
			"voteCount":    show.VoteCount,
		})
	}

	u, _ := h.bridge.AuthenticateRequest(r)
	mediaInfo := map[string]any{
		"id":          libID,
		"tmdbId":      tmdbID,
		"status":      status,
		"status4k":    seerrMediaUnknown,
		"voteAverage": show.VoteAverage,
		"voteCount":   show.VoteCount,
		"requests":    h.requestsForTMDB(u, "tv", tmdbID),
	}
	if jfID := h.bridge.JellyfinMediaID(r.Context(), "tv", tmdbID); jfID != "" {
		mediaInfo["jellyfinMediaId"] = jfID
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":               show.TMDBID,
		"name":             show.Name,
		"overview":         show.Overview,
		"firstAirDate":     show.FirstAirDate,
		"posterPath":       show.PosterPath,
		"backdropPath":     show.BackdropPath,
		"numberOfSeasons":  show.SeasonCount(),
		"numberOfEpisodes": show.NumberOfEpisodes,
		"seasons":          seasons,
		"mediaType":        "tv",
		"mediaInfo":        mediaInfo,
	})
}

func (h *SeerrAPI) handleCreateRequest(w http.ResponseWriter, r *http.Request) {
	var body struct {
		MediaType string          `json:"mediaType"`
		MediaID   int             `json:"mediaId"`
		Is4K      bool            `json:"is4k"`
		Seasons   json.RawMessage `json:"seasons"`
	}
	if err := decodeJSON(r, &body); err != nil || body.MediaID <= 0 || (body.MediaType != "movie" && body.MediaType != "tv") {
		writeError(w, http.StatusBadRequest, `mediaType must be "movie" or "tv" and mediaId must be positive.`)
		return
	}
	if !h.bridge.HasTMDBKey() {
		writeError(w, http.StatusPreconditionFailed, "TMDB API key not configured.")
		return
	}

	user, ok := h.bridge.AuthenticateRequest(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	if user.ReadOnly {
		writeError(w, http.StatusForbidden, "Read-only accounts and API keys cannot create requests.")
		return
	}
	if (body.MediaType == "movie" && !user.CanMovies) || (body.MediaType == "tv" && !user.CanTV) {
		writeError(w, http.StatusForbidden, "Your account does not have permission to request this media type.")
		return
	}

	var (
		seasons    []int
		allSeasons bool
		err        error
	)
	if body.MediaType == "tv" {
		seasons, allSeasons, err = parseStrictSeerrSeasons(body.Seasons)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	if !user.AddDirect {
		if qLimit, qLeft := h.bridge.UserQuota(user.ID); qLimit > 0 && qLeft <= 0 {
			writeError(w, http.StatusTooManyRequests, "Request quota exceeded.")
			return
		}
	}

	rec, err := h.bridge.CreateRequest(r.Context(), r, user, body.MediaType, body.MediaID, seasons, allSeasons)
	if err != nil {
		writeUpstreamError(w, "create request", err)
		return
	}
	writeJSON(w, http.StatusCreated, h.buildMediaRequestPayload(r.Context(), rec, true))
}

func (h *SeerrAPI) handleListRequests(w http.ResponseWriter, r *http.Request) {
	u, _ := h.bridge.AuthenticateRequest(r)
	all, err := h.bridge.ListRequests(u)
	if err != nil {
		writeUpstreamError(w, "list requests", err)
		return
	}
	take := 10
	if v, err := strconv.Atoi(r.URL.Query().Get("take")); err == nil && v > 0 {
		take = min(100, max(1, v))
	}
	skip := 0
	if v, err := strconv.Atoi(r.URL.Query().Get("skip")); err == nil && v >= 0 {
		skip = v
	}
	end := min(len(all), skip+take)
	var slice []SeerrRequestRecord
	if skip < len(all) {
		slice = all[skip:end]
	}

	pageItems := make([]map[string]any, 0, len(slice))
	for _, item := range slice {
		pageItems = append(pageItems, h.buildMediaRequestPayload(r.Context(), item, true))
	}

	pages := 0
	if len(all) > 0 {
		pages = int(math.Ceil(float64(len(all)) / float64(take)))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"pageInfo": map[string]any{
			"pages":    pages,
			"pageSize": take,
			"results":  len(all),
			"page":     (skip / take) + 1,
		},
		"results": pageItems,
	})
}

func (h *SeerrAPI) handleRequestCount(w http.ResponseWriter, r *http.Request) {
	u, _ := h.bridge.AuthenticateRequest(r)
	all, err := h.bridge.ListRequests(u)
	if err != nil {
		writeUpstreamError(w, "count requests", err)
		return
	}
	var movies, tv, pending, approved, declined, available int
	for _, item := range all {
		switch item.ReqStatus {
		case 1:
			pending++
		case 3:
			declined++
		default:
			approved++
		}
		if item.MediaType == "movie" {
			movies++
			if m, ok, err := h.bridge.MovieByTMDB(item.TMDBID); err == nil && ok && m.Status == library.StatusDownloaded {
				available++
			}
		} else if item.MediaType == "tv" {
			tv++
			if sr, ok, err := h.bridge.SeriesByTMDB(item.TMDBID); err == nil && ok && sr.EpisodeCount > 0 && sr.DownloadedCount >= sr.EpisodeCount {
				available++
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"total":     len(all),
		"movie":     movies,
		"tv":        tv,
		"pending":   pending,
		"approved":  approved,
		"declined":  declined,
		"available": available,
	})
}

func (h *SeerrAPI) handleDeleteRequest(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Invalid request ID.")
		return
	}
	u, _ := h.bridge.AuthenticateRequest(r)
	if u.ReadOnly {
		writeError(w, http.StatusForbidden, "Read-only accounts and API keys cannot delete requests.")
		return
	}
	deleted, err := h.bridge.DeleteRequest(id, u)
	if err != nil {
		writeUpstreamError(w, "delete request", err)
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "Request not found.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func seerrRatingPayload(title string, voteAverage float64) map[string]any {
	score := int(math.Round(voteAverage * 10))
	criticsRating := "Rotten"
	if score >= 60 {
		criticsRating = "Fresh"
	}
	audienceRating := "Spilled"
	if score >= 60 {
		audienceRating = "Upright"
	}
	return map[string]any{
		"title":          title,
		"url":            "",
		"criticsRating":  criticsRating,
		"criticsScore":   score,
		"audienceRating": audienceRating,
		"audienceScore":  score,
	}
}

func (h *SeerrAPI) handleMovieRatings(w http.ResponseWriter, r *http.Request) {
	tmdbID, err := strconv.Atoi(r.PathValue("tmdbId"))
	if err != nil || tmdbID <= 0 || !h.bridge.HasTMDBKey() {
		writeJSON(w, http.StatusOK, seerrRatingPayload("", 0))
		return
	}
	m, err := h.bridge.GetMovieDetail(r.Context(), tmdbID)
	if err != nil {
		writeJSON(w, http.StatusOK, seerrRatingPayload("", 0))
		return
	}
	writeJSON(w, http.StatusOK, seerrRatingPayload(m.Title, m.VoteAverage))
}

func (h *SeerrAPI) handleTVRatings(w http.ResponseWriter, r *http.Request) {
	tmdbID, err := strconv.Atoi(r.PathValue("tmdbId"))
	if err != nil || tmdbID <= 0 || !h.bridge.HasTMDBKey() {
		writeJSON(w, http.StatusOK, seerrRatingPayload("", 0))
		return
	}
	show, err := h.bridge.GetShowFull(r.Context(), tmdbID)
	if err != nil {
		writeJSON(w, http.StatusOK, seerrRatingPayload("", 0))
		return
	}
	writeJSON(w, http.StatusOK, seerrRatingPayload(show.Name, show.VoteAverage))
}

func (h *SeerrAPI) buildMediaRequestPayload(ctx context.Context, item SeerrRequestRecord, includeMedia bool) map[string]any {
	mediaStatus := seerrMediaProcessing
	if item.ReqStatus == 1 {
		mediaStatus = seerrMediaPending
	} else if item.ReqStatus == 3 {
		mediaStatus = seerrMediaUnknown
	}
	var title, posterPath string
	if item.MediaType == "movie" {
		if libMovie, ok, err := h.bridge.MovieByTMDB(item.TMDBID); err == nil && ok {
			if libMovie.Status == library.StatusDownloaded {
				mediaStatus = seerrMediaAvailable
			} else if item.ReqStatus == 2 {
				mediaStatus = seerrMediaProcessing
			}
			title = libMovie.Title
			posterPath = libMovie.PosterPath
		}
	} else if item.MediaType == "tv" {
		if sr, ok, err := h.bridge.SeriesByTMDB(item.TMDBID); err == nil && ok {
			state := h.bridge.SeriesState(sr)
			switch {
			case state == string(library.StatusDownloaded) || (sr.EpisodeCount > 0 && sr.DownloadedCount >= sr.EpisodeCount):
				mediaStatus = seerrMediaAvailable
			case sr.DownloadedCount > 0:
				mediaStatus = seerrMediaPartiallyAvailable
			case item.ReqStatus == 2:
				mediaStatus = seerrMediaProcessing
			}
			title = sr.Title
			posterPath = sr.PosterPath
		}
	}

	reqStatus := item.ReqStatus
	if reqStatus == 0 {
		reqStatus = 2
	}
	reqUserID := item.UserID
	if reqUserID == 0 {
		reqUserID = 1
	}
	reqUserName := item.Username
	if reqUserName == "" {
		reqUserName = "Admin"
	}

	out := map[string]any{
		"id":        item.ID,
		"status":    reqStatus,
		"type":      item.MediaType,
		"mediaType": item.MediaType,
		"is4k":      false,
		"createdAt": item.CreatedAt,
		"updatedAt": item.CreatedAt,
		"requestedBy": map[string]any{
			"id":          reqUserID,
			"displayName": reqUserName,
		},
	}
	if len(item.Seasons) > 0 {
		seasonsArr := make([]map[string]any, 0, len(item.Seasons))
		for _, sn := range item.Seasons {
			seasonsArr = append(seasonsArr, map[string]any{
				"id":           sn,
				"seasonNumber": sn,
				"status":       mediaStatus,
			})
		}
		out["seasons"] = seasonsArr
	}

	if includeMedia {
		mediaObj := map[string]any{
			"id":        item.LibraryID,
			"tmdbId":    item.TMDBID,
			"mediaType": item.MediaType,
			"status":    mediaStatus,
			"status4k":  seerrMediaUnknown,
			"createdAt": item.CreatedAt,
			"updatedAt": item.CreatedAt,
		}
		if item.MediaType == "tv" && title != "" {
			mediaObj["name"] = title
		} else if title != "" {
			mediaObj["title"] = title
		}
		if posterPath != "" {
			mediaObj["posterPath"] = posterPath
		}
		if jfID := h.bridge.JellyfinMediaID(ctx, item.MediaType, item.TMDBID); jfID != "" {
			mediaObj["jellyfinMediaId"] = jfID
		}
		out["media"] = mediaObj
	}
	return out
}
