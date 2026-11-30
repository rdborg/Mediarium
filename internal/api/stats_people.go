package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/rdborg/mediarium/internal/auth"
	"github.com/rdborg/mediarium/internal/requests"
)

// My Stats: what Mediarium already knows about a person. Their requests and
// whether each one has arrived, and how many titles they added themselves.
// An administrator sees the same for everyone, and for one person at a time.
// Watch history is not here: it needs a data source (a media server or
// Tracearr) and comes later.

// The state of a request as the person sees it.
const (
	reqStatePending   = "pending"   // waiting for an administrator
	reqStateApproved  = "approved"  // approved, not in the library yet
	reqStateAvailable = "available" // approved and in the library
	reqStateDeclined  = "declined"
)

type personRequest struct {
	ID          int64  `json:"id"`
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	Year        int    `json:"year,omitempty"`
	Poster      string `json:"poster,omitempty"`
	State       string `json:"state"`
	Action      string `json:"action"` // add or remove
	FourK       bool   `json:"fourK,omitempty"`
	Note        string `json:"note,omitempty"`
	RequestedAt string `json:"requestedAt"`
	DecidedAt   string `json:"decidedAt,omitempty"`
	AvailableAt string `json:"availableAt,omitempty"`
}

type personRequestCounts struct {
	Total     int `json:"total"`
	Pending   int `json:"pending"`
	Approved  int `json:"approved"` // approved and still on their way
	Available int `json:"available"`
	Declined  int `json:"declined"`
}

// personAdded is how many titles of each kind a person added by themselves
// (through a request that was approved, they count too, as the title is added
// in their name).
type personAdded struct {
	Movies int `json:"movies"`
	Shows  int `json:"shows"`
	Music  int `json:"music"`
	Books  int `json:"books"`
}

type personStats struct {
	UserID   int64               `json:"userId"`
	Name     string              `json:"name"`
	Username string              `json:"username"`
	Requests personRequestCounts `json:"requests"`
	Added    personAdded         `json:"added"`
	Recent   []personRequest     `json:"recent"`
}

// requestState is the state a request is shown in.
func requestState(r requests.Request) string {
	switch r.Status {
	case requests.Declined:
		return reqStateDeclined
	case requests.Approved:
		if r.AvailableAt != "" && r.AvailableAt != "skipped" {
			return reqStateAvailable
		}
		return reqStateApproved
	}
	return reqStatePending
}

// peopleStats builds one person's numbers.
func (s *Server) peopleStats(id int64, name, username string, withList bool) (personStats, error) {
	out := personStats{UserID: id, Name: name, Username: username, Recent: []personRequest{}}
	list, err := s.Requests.List(id)
	if err != nil {
		return out, err
	}
	for _, r := range list {
		if r.Action == requests.ActionRemove {
			continue // a removal request is not something they asked to watch
		}
		st := requestState(r)
		out.Requests.Total++
		switch st {
		case reqStatePending:
			out.Requests.Pending++
		case reqStateApproved:
			out.Requests.Approved++
		case reqStateAvailable:
			out.Requests.Available++
		case reqStateDeclined:
			out.Requests.Declined++
		}
		if withList && len(out.Recent) < 100 {
			avail := r.AvailableAt
			if avail == "skipped" {
				avail = ""
			}
			out.Recent = append(out.Recent, personRequest{
				ID: r.ID, Kind: r.Kind, Title: r.Title, Year: r.Year, Poster: r.Poster, State: st, Action: r.Action,
				FourK: r.FourK, Note: r.Note, RequestedAt: r.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"), DecidedAt: r.DecidedAt, AvailableAt: avail,
			})
		}
	}
	count := func(table string) int {
		var n int
		_ = s.db.QueryRow(`SELECT COUNT(*) FROM `+table+` WHERE added_by = ?`, id).Scan(&n)
		return n
	}
	out.Added = personAdded{Movies: count("movies"), Shows: count("series"), Music: count("artists"), Books: count("books")}
	return out, nil
}

// handleMyStats is the signed-in person's own numbers.
func (s *Server) handleMyStats(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFromContext(r.Context())
	if u == nil {
		writeError(w, http.StatusUnauthorized, "Sign in first.")
		return
	}
	st, err := s.peopleStats(u.ID, u.DisplayName(), u.Username, true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, st)
}

type peopleStatsAnswer struct {
	People []personStats       `json:"people"`
	Totals personRequestCounts `json:"totals"`
	Added  personAdded         `json:"added"`
}

// handlePeopleStats is every account's numbers, for administrators.
func (s *Server) handlePeopleStats(w http.ResponseWriter, r *http.Request) {
	accounts, err := s.Auth.ListAccounts()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := peopleStatsAnswer{People: []personStats{}}
	for i := range accounts {
		a := &accounts[i]
		st, err := s.peopleStats(a.ID, a.DisplayName(), a.Username, false)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		out.People = append(out.People, st)
		out.Totals.Total += st.Requests.Total
		out.Totals.Pending += st.Requests.Pending
		out.Totals.Approved += st.Requests.Approved
		out.Totals.Available += st.Requests.Available
		out.Totals.Declined += st.Requests.Declined
		out.Added.Movies += st.Added.Movies
		out.Added.Shows += st.Added.Shows
		out.Added.Music += st.Added.Music
		out.Added.Books += st.Added.Books
	}
	writeJSON(w, http.StatusOK, out)
}

// handlePersonStats is one account's numbers, with their requests, for administrators.
func (s *Server) handlePersonStats(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(strings.TrimSpace(r.PathValue("id")), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "That isn't an account.")
		return
	}
	a, err := s.Auth.GetAccount(id)
	if errors.Is(err, auth.ErrUserNotFound) {
		writeError(w, http.StatusNotFound, "That account doesn't exist.")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	st, err := s.peopleStats(a.ID, a.DisplayName(), a.Username, true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, st)
}
