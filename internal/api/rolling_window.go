package api

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/rdborg/mediarium/internal/library"
)

// Rolling window (per show, off by default): keep the next N episodes after
// the furthest one watched monitored, and stop monitoring the other episodes
// that have no file yet. It reads what has been watched from the media
// servers (see watched.go), so it does nothing until "Read what's been
// watched" is on and the show has a watched episode on record. Files are
// never touched, and an episode that already has a file is never changed.

const (
	rollingNeedsSync  = `The rolling window needs "Read what's been watched" to be switched on under Settings > Media servers and apps > Media servers. Until then it does nothing.`
	rollingNeedsWatch = "No watched episode of this show has been found yet, so the rolling window does nothing until one is. Play an episode on a media server and it starts at the next sync."
)

type rollingWindowState struct {
	Episodes int `json:"episodes"` // 0 = off
	// Active is whether the window can work for this show right now.
	Active bool `json:"active"`
	// Note explains why not, in plain words; empty when it is active or off.
	Note string `json:"note,omitempty"`
	// Monitored and Unmonitored are how many episodes the last apply changed.
	Monitored   int `json:"monitored,omitempty"`
	Unmonitored int `json:"unmonitored,omitempty"`
}

// rollingState says whether the show's window can work, without changing anything.
func (s *Server) rollingState(sr library.Series) rollingWindowState {
	st := rollingWindowState{Episodes: sr.RollingWindow}
	if sr.RollingWindow <= 0 {
		return st
	}
	if !s.watchedSyncOn() {
		st.Note = rollingNeedsSync
		return st
	}
	watched, err := s.MovieRepo.WatchedEpisodes(sr.ID)
	if err != nil || len(watched) == 0 {
		st.Note = rollingNeedsWatch
		return st
	}
	st.Active = true
	return st
}

// applyRollingWindow moves a show's window to where its watch data says, when
// the show has one and watch data is available.
func (s *Server) applyRollingWindow(sr library.Series) rollingWindowState {
	st := s.rollingState(sr)
	if !st.Active {
		return st
	}
	plan, err := s.MovieRepo.ApplyRollingWindow(sr)
	if err != nil {
		slog.Warn("rolling window: could not apply", "series", sr.ID, "err", err)
		return st
	}
	st.Monitored, st.Unmonitored = len(plan.Monitor), len(plan.Unmonitor)
	if st.Monitored+st.Unmonitored > 0 {
		slog.Info("rolling window: moved", "series", sr.ID, "title", sr.Title, "window", sr.RollingWindow, "monitored", st.Monitored, "unmonitored", st.Unmonitored)
	}
	return st
}

// applyAllRollingWindows runs every show's window (after a watched sync).
func (s *Server) applyAllRollingWindows() {
	shows, err := s.MovieRepo.ListSeries()
	if err != nil {
		slog.Warn("rolling window: could not list shows", "err", err)
		return
	}
	for _, sr := range shows {
		if sr.RollingWindow > 0 {
			s.applyRollingWindow(sr)
		}
	}
}

// GET /api/series/{id}/rolling-window
func (s *Server) handleGetSeriesRollingWindow(w http.ResponseWriter, r *http.Request) {
	sr, ok := s.rollingSeries(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, s.rollingState(sr))
}

// PUT /api/series/{id}/rolling-window {"episodes": 5}
func (s *Server) handleSetSeriesRollingWindow(w http.ResponseWriter, r *http.Request) {
	sr, ok := s.rollingSeries(w, r)
	if !ok {
		return
	}
	var req struct {
		Episodes int `json:"episodes"`
	}
	if err := decodeJSON(r, &req); err != nil || req.Episodes < 0 || req.Episodes > library.MaxRollingWindow {
		writeError(w, http.StatusBadRequest, "Choose how many episodes to keep ahead, from 1 to "+strconv.Itoa(library.MaxRollingWindow)+", or 0 to switch the rolling window off.")
		return
	}
	if err := s.MovieRepo.SetSeriesRollingWindow(sr.ID, req.Episodes); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	sr.RollingWindow = req.Episodes
	writeJSON(w, http.StatusOK, s.applyRollingWindow(sr))
}

func (s *Server) rollingSeries(w http.ResponseWriter, r *http.Request) (library.Series, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "That isn't a valid show ID.")
		return library.Series{}, false
	}
	sr, err := s.MovieRepo.GetSeries(id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "That show isn't in your library.")
		return library.Series{}, false
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return library.Series{}, false
	}
	return sr, true
}
