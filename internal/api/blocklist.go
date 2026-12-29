package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/rdborg/mediarium/internal/blocklist"
	"github.com/rdborg/mediarium/internal/download"
	"github.com/rdborg/mediarium/internal/indexers"
	"github.com/rdborg/mediarium/internal/library"
)

const (
	// maxAutoRetries bounds automatic "try the next-best release" attempts
	// per movie/series per day, so an indexer full of duds can't keep the
	// downloader busy forever.
	maxAutoRetries = 5
	retryWindow    = 24 * time.Hour
)

// badReleaseError marks a pipeline failure that is the release's fault (no
// video inside, failed repair, unusable NZB) as opposed to a problem with
// our setup (no download client, VPN down, disk full), which must never
// blocklist anything.
type badReleaseError struct{ err error }

func (e *badReleaseError) Error() string { return e.err.Error() }
func (e *badReleaseError) Unwrap() error { return e.err }

func badRelease(err error) error { return &badReleaseError{err: err} }

func isBadRelease(err error) bool {
	var b *badReleaseError
	var d *download.ReleaseError
	return errors.As(err, &b) || errors.As(err, &d)
}

// dropBlocked removes blocklisted releases from search results, and those
// held back for now when blocked comes from searchSkipKeys. sc is the title the
// search is for: a release blocklisted for that title alone is dropped too. A
// search for no one title (sc is zero) drops only what is blocked everywhere.
func dropBlocked(results []indexers.Result, blocked map[string]bool, sc blocklist.Scope) []indexers.Result {
	if len(blocked) == 0 {
		return results
	}
	out := make([]indexers.Result, 0, len(results))
	for _, r := range results {
		if !searchSkips(r, blocked, sc) {
			out = append(out, r)
		}
	}
	return out
}

// blockedKeys returns the blocklist as a lookup set; on a database error it
// logs and returns an empty set (a hiccup shouldn't stop automation).
func (s *Server) blockedKeys() map[string]bool {
	keys, err := s.Blocklist.Keys()
	if err != nil {
		log.Printf("api: load blocklist: %v", err)
		return map[string]bool{}
	}
	return keys
}

// blocklistBadRelease blocklists a release that failed through its own
// fault and reports whether it was recorded. A pipeline calls it before it
// hands the title back to "missing", so no automation run can see the title
// as wanted while the bad release is not blocklisted yet (and grab it
// again), and then calls retryAfterBadRelease.
func (s *Server) blocklistBadRelease(queueID int64, releaseTitle string, protocol indexers.Protocol, movieID, seriesID int64, cause error) bool {
	reason := blocklistReason(cause)
	if err := s.Blocklist.Add(blocklist.Entry{
		ReleaseTitle: releaseTitle, Protocol: string(protocol), Reason: reason, MovieID: movieID, SeriesID: seriesID,
		ReleaseID: s.queueReleaseID(queueID),
	}); err != nil {
		log.Printf("api: %v", err)
		return false
	}
	_ = s.QueueRepo.LogItemActivity(movieID, seriesID, "blocklisted", fmt.Sprintf("Blocklisted \"%s\": %s", releaseTitle, reason))
	return true
}

// retryAfterBadRelease, when automation is on, tries the next-best release
// for the same movie or series in the background. Call it only after the
// failed item has been put back to "missing". targets are the episodes the
// failed download was for (none for a movie). tell sends the "failed" message,
// and runs only when no other release took over: see tellUnlessReplaced.
func (s *Server) retryAfterBadRelease(movieID, seriesID int64, targets []library.Episode, tell func()) {
	s.tellUnlessReplaced(tell, func() bool {
		if movieID != 0 {
			return s.retryMovie(movieID)
		}
		return seriesID != 0 && s.retrySeries(seriesID) && s.episodesDownloading(seriesID, targets)
	})
}

// tellUnlessReplaced runs retry in the background and calls tell when retry
// did not start another release. A title whose first five releases are broken
// then sends one message when Mediarium gives up, or only "ready to watch"
// when the sixth works, and not one message for every broken release.
func (s *Server) tellUnlessReplaced(tell func(), retry func() bool) {
	s.background(func() {
		replaced := false
		// Deferred, so a crash in the search can't swallow the message.
		defer func() {
			if !replaced {
				tell()
			}
		}()
		replaced = retry()
	})
}

// episodesDownloading reports whether a download runs again for every one of
// these episodes. A search for the whole show may have found only others.
func (s *Server) episodesDownloading(seriesID int64, targets []library.Episode) bool {
	all, err := s.MovieRepo.ListEpisodes(seriesID)
	if err != nil {
		return false
	}
	busy := make(map[int64]bool, len(all))
	for _, ep := range all {
		busy[ep.ID] = ep.Status == library.StatusDownloading
	}
	for _, ep := range targets {
		if !busy[ep.ID] {
			return false
		}
	}
	return true
}

func (s *Server) retryBudgetLeft(movieID, seriesID int64) bool {
	n, err := s.Blocklist.CountRecent(movieID, seriesID, time.Now().Add(-retryWindow))
	if err != nil {
		log.Printf("api: %v", err)
		return false
	}
	if n > maxAutoRetries {
		log.Printf("api: giving up on automatic retries (movie %d / series %d): %d releases blocklisted in the last day", movieID, seriesID, n)
		s.retryEvent(movieID, seriesID, retryPausedMessage(n))
		return false
	}
	return true
}

// retryMovie reports whether it started another release.
func (s *Server) retryMovie(movieID int64) bool {
	if !s.automationEnabled() || !s.moviesEnabled() {
		return false
	}
	m, err := s.MovieRepo.Get(movieID)
	if err != nil || !m.Monitored || m.Status != library.StatusMissing || !s.retryBudgetLeft(movieID, 0) {
		return false
	}
	instances, err := s.searchableIndexers()
	if err != nil || len(instances) == 0 {
		return false
	}
	profiles, err := s.loadProfiles()
	if err != nil {
		return false
	}
	if !s.huntMovie(context.Background(), m, instances, profiles, s.searchSkipKeys(), false) {
		s.retryEvent(movieID, 0, noOtherRelease)
		return false
	}
	return true
}

// retrySeries reports whether it started another release for the show.
func (s *Server) retrySeries(seriesID int64) bool {
	if !s.automationEnabled() || !s.tvEnabled() {
		return false
	}
	sr, err := s.MovieRepo.GetSeries(seriesID)
	if err != nil || !sr.Monitored || !s.retryBudgetLeft(0, seriesID) {
		return false
	}
	instances, err := s.searchableIndexers()
	if err != nil || len(instances) == 0 {
		return false
	}
	profiles, err := s.loadProfiles()
	if err != nil {
		return false
	}
	if s.autoGrabTV(s.targetedTVSearcher(context.Background(), instances, maxTVSearchesPerHunt, false), "retry", profiles, tvScope{seriesID: seriesID}) == 0 {
		s.retryEvent(0, seriesID, noOtherRelease)
		return false
	}
	return true
}

type blocklistPayload struct {
	ID           int64  `json:"id"`
	ReleaseTitle string `json:"releaseTitle"`
	Protocol     string `json:"protocol"`
	Reason       string `json:"reason"`
	CreatedAt    string `json:"createdAt,omitempty"`
	// Scope is "all" (the release is blocked for every title) or "item" (for
	// the one title named by the fields below only).
	Scope string `json:"scope"`
	// ItemKind (movie, series, album or book), ItemID and ItemTitle name the
	// title the entry was made for, when there is one. For an entry for
	// everywhere it is where the release failed.
	ItemKind  string `json:"itemKind,omitempty"`
	ItemID    int64  `json:"itemId,omitempty"`
	ItemTitle string `json:"itemTitle,omitempty"`
}

// parseBlocklistScope reads the scope a request names: "item" is for one title,
// "all" or nothing is everywhere.
func parseBlocklistScope(scope string) (itemOnly, ok bool) {
	switch scope {
	case "", blocklist.ScopeAll:
		return false, true
	case blocklist.ScopeItem:
		return true, true
	}
	return false, false
}

// blocklistedByYou is the Activity line for a release a person blocklisted,
// with a note when it is blocked for this one title only. Each wording is one
// whole sentence so the activity feed can translate it.
func blocklistedByYou(releaseTitle string, itemOnly bool) string {
	if itemOnly {
		return feedLine("Blocklisted \"%s\": by you (only for this title)", releaseTitle)
	}
	return feedLine("Blocklisted \"%s\": by you", releaseTitle)
}

// feedLine is fmt.Sprintf for a line of the activity feed that is built
// somewhere other than the LogActivity calls: the translation list
// (tools/msgextract) picks up its format as a sentence the screen shows.
func feedLine(format string, args ...any) string { return fmt.Sprintf(format, args...) }

// blocklistTitle names the title an entry is tied to.
func (s *Server) blocklistTitle(e blocklist.Entry, movies, shows map[int64]library.TitleBrief) (kind string, id int64, title string) {
	switch {
	case e.MovieID != 0:
		if m, ok := movies[e.MovieID]; ok {
			return "movie", e.MovieID, m.Title
		}
	case e.SeriesID != 0:
		if sr, ok := shows[e.SeriesID]; ok {
			return "series", e.SeriesID, sr.Title
		}
	case e.AlbumID != 0:
		if al, err := s.MusicRepo.GetAlbum(e.AlbumID); err == nil {
			return "album", e.AlbumID, al.Title
		}
	case e.BookID != 0:
		if b, err := s.BookRepo.Get(e.BookID); err == nil {
			return "book", e.BookID, b.Title
		}
	}
	return "", 0, ""
}

// handleListBlocklist lists the blocklist, newest first. With no query it is
// every entry, as a plain list. With limit (and offset) it is one page, and the
// answer is {items, total, limit, offset}; the limit is at most 500.
func (s *Server) handleListBlocklist(w http.ResponseWriter, r *http.Request) {
	var (
		entries       []blocklist.Entry
		total         int
		err           error
		limit, offset int
	)
	paged := r.URL.Query().Get("limit") != ""
	if paged {
		limit, _ = strconv.Atoi(r.URL.Query().Get("limit"))
		offset, _ = strconv.Atoi(r.URL.Query().Get("offset"))
		limit = min(max(limit, 1), 500)
		offset = max(offset, 0)
		entries, total, err = s.Blocklist.Page(limit, offset)
	} else {
		entries, err = s.Blocklist.List()
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// The movies and shows the entries belong to are read together, not one
	// query for each entry: the whole blocklist can be thousands long.
	var movieIDs, showIDs []int64
	for _, e := range entries {
		if e.MovieID != 0 {
			movieIDs = append(movieIDs, e.MovieID)
		} else if e.SeriesID != 0 {
			showIDs = append(showIDs, e.SeriesID)
		}
	}
	movies, _ := s.MovieRepo.MovieBriefs(movieIDs)
	shows, _ := s.MovieRepo.SeriesBriefs(showIDs)
	out := []blocklistPayload{}
	for _, e := range entries {
		p := blocklistPayload{ID: e.ID, ReleaseTitle: e.ReleaseTitle, Protocol: e.Protocol, Reason: e.Reason, Scope: blocklist.ScopeAll}
		if e.ItemOnly {
			p.Scope = blocklist.ScopeItem
		}
		p.ItemKind, p.ItemID, p.ItemTitle = s.blocklistTitle(e, movies, shows)
		if !e.CreatedAt.IsZero() {
			p.CreatedAt = e.CreatedAt.Format(time.RFC3339)
		}
		out = append(out, p)
	}
	if paged {
		writeJSON(w, http.StatusOK, map[string]any{"items": out, "total": total, "limit": limit, "offset": offset})
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleRemoveBlocklistEntry(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "That isn't a valid blocklist ID.")
		return
	}
	if err := s.Blocklist.Remove(id); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "That blocklist entry no longer exists.")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, nil)
}

// handleKeepBlocklistEntry is "Keep anyway" on a release that was turned away
// because its file was far shorter than the movie or episode: the choice is
// remembered, the entry is dropped and the release can be grabbed again.
func (s *Server) handleKeepBlocklistEntry(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "That isn't a valid blocklist ID.")
		return
	}
	title, reason, err := s.Blocklist.ReleaseOf(id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "That blocklist entry no longer exists.")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if reason != incompleteReason {
		writeError(w, http.StatusConflict, "Only a release that was turned away for being too short can be kept this way.")
		return
	}
	if _, err := s.Blocklist.KeepShort(title, incompleteReason); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	_ = s.QueueRepo.LogActivity(0, "retried", fmt.Sprintf("Kept \"%s\" although its file is shorter than expected", title))
	writeJSON(w, http.StatusOK, nil)
}

// handleSetBlocklistScope switches an entry between "all" (every title) and
// "item" (only the title it was made for).
func (s *Server) handleSetBlocklistScope(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "That isn't a valid blocklist ID.")
		return
	}
	var req struct {
		Scope string `json:"scope"`
	}
	if err := decodeJSON(r, &req); err != nil || req.Scope == "" {
		writeError(w, http.StatusBadRequest, "Send the scope as \"item\" or \"all\".")
		return
	}
	itemOnly, ok := parseBlocklistScope(req.Scope)
	if !ok {
		writeError(w, http.StatusBadRequest, "Send the scope as \"item\" or \"all\".")
		return
	}
	switch err := s.Blocklist.SetScope(id, itemOnly); {
	case errors.Is(err, sql.ErrNoRows):
		writeError(w, http.StatusNotFound, "That blocklist entry no longer exists.")
	case errors.Is(err, blocklist.ErrNoTitle):
		writeError(w, http.StatusConflict, "This release isn't tied to a title, so it can only be blocked everywhere.")
	case err != nil:
		writeError(w, http.StatusInternalServerError, err.Error())
	default:
		writeJSON(w, http.StatusOK, nil)
	}
}

func (s *Server) handleClearBlocklist(w http.ResponseWriter, r *http.Request) {
	if err := s.Blocklist.Clear(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, nil)
}
