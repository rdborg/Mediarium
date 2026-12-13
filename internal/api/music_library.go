package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/rdborg/mediarium/internal/cleanup"
	"github.com/rdborg/mediarium/internal/music"
	"github.com/rdborg/mediarium/internal/musicbrainz"
	"github.com/rdborg/mediarium/internal/origin"
)

// Music library: finding artists on MusicBrainz, adding them with their
// albums, browsing, monitoring and removing. Searching for and grabbing
// albums is in music_search.go, the download pipeline in pipeline_music.go.

// musicArtistResultPayload is one MusicBrainz artist search result.
type musicArtistResultPayload struct {
	MBID           string `json:"mbid"`
	Name           string `json:"name"`
	SortName       string `json:"sortName"`
	Disambiguation string `json:"disambiguation,omitempty"`
	Type           string `json:"type,omitempty"`
	Country        string `json:"country,omitempty"`
	Score          int    `json:"score"`
	// ArtistID is the library id when the artist is already added, else 0.
	ArtistID int64 `json:"artistId"`
}

// musicArtistPayload is an artist in the library.
type musicArtistPayload struct {
	ID             int64  `json:"id"`
	MBID           string `json:"mbid"`
	Name           string `json:"name"`
	SortName       string `json:"sortName"`
	Disambiguation string `json:"disambiguation,omitempty"`
	Monitored      bool   `json:"monitored"`
	MonitorNew     bool   `json:"monitorNew"`
	// FolderName is the artist's own folder name ("" = named after the artist);
	// FolderPath is the full folder new downloads go to, "" while the music
	// folder is not set.
	FolderName      string   `json:"folderName"`
	FolderPath      string   `json:"folderPath,omitempty"`
	ProfileID       int64    `json:"profileId"` // 0 = the default profile
	ProfileName     string   `json:"profileName"`
	AddedAt         string   `json:"addedAt"`
	AddedBy         *userRef `json:"addedBy"`
	CoverURL        string   `json:"coverUrl"` // a picture of the artist on this server: GET /api/music/artists/{id}/cover
	ImageURL        string   `json:"imageUrl"` // the same address, under the name the artist cards use
	AlbumCount      int      `json:"albumCount"`
	MonitoredCount  int      `json:"monitoredCount"`
	DownloadedCount int      `json:"downloadedCount"`
	// Albums is only set on GET /api/music/artists/{id} and the add answer.
	Albums []musicAlbumPayload `json:"albums,omitempty"`
	// Filter is what the artist page lists and following adds (the artist's own choice or the library's).
	// Manual is set for an artist added by hand: not on MusicBrainz, never looked up again.
	Manual bool `json:"manual,omitempty"`
	// Only set on GET /api/music/artists/{id}.
	Filter *musicFilterPayload `json:"filter,omitempty"`
	// Origin is how the artist came into the library (a person, a request, a
	// library folder scan...), for administrators on GET /api/music/artists/{id};
	// left out when it was added before that was recorded.
	Origin *originView `json:"origin,omitempty"`
}

// musicAlbumPayload is one album, EP or single.
type musicAlbumPayload struct {
	ID              int64  `json:"id"`
	ArtistID        int64  `json:"artistId"`
	ArtistName      string `json:"artistName,omitempty"`
	MBID            string `json:"mbid"`
	Title           string `json:"title"`
	Type            string `json:"type"` // album, ep or single
	ReleaseDate     string `json:"releaseDate"`
	Year            int    `json:"year"`
	Monitored       bool   `json:"monitored"`
	Status          string `json:"status"` // missing, downloading or downloaded
	Quality         string `json:"quality,omitempty"`
	Path            string `json:"path,omitempty"`
	CoverURL        string `json:"coverUrl"`         // the cover on this server: GET /api/music/albums/{id}/cover
	CoverArchiveURL string `json:"coverArchiveUrl"`  // the same cover at the Cover Art Archive
	Manual          bool   `json:"manual,omitempty"` // added by hand: not on MusicBrainz, never looked up again
	// Tracks is only set on GET /api/music/albums/{id} (empty until the
	// tracklist has been fetched, which happens on the first grab or import).
	Tracks []musicTrackPayload `json:"tracks,omitempty"`
	// OnlySong is the song the album was added for ("Add only this song");
	// empty when the whole album is wanted. Only set on GET /api/music/albums/{id}.
	OnlySong string `json:"onlySong,omitempty"`
	// Origin is how the album came into the library (with its artist, added by
	// a person, found by following the artist...), for administrators on GET
	// /api/music/albums/{id} and /api/music/artists/{id}; left out when it was
	// added before that was recorded.
	Origin *originView `json:"origin,omitempty"`
}

type musicTrackPayload struct {
	ID       int64  `json:"id"`
	Disc     int    `json:"disc"`
	Position int    `json:"position"`
	Title    string `json:"title"`
	LengthMs int    `json:"lengthMs"`
	HasFile  bool   `json:"hasFile"`
	FilePath string `json:"filePath,omitempty"`
	// Monitored is false for a track that is not wanted (the album was added
	// for one song only): it is not imported and not counted as missing.
	Monitored bool `json:"monitored"`
}

func toMusicAlbumPayload(a music.Album) musicAlbumPayload {
	return musicAlbumPayload{
		ID: a.ID, ArtistID: a.ArtistID, MBID: a.MBID, Title: a.Title, Type: a.Type, ReleaseDate: a.ReleaseDate,
		Year: a.Year(), Monitored: a.Monitored, Status: string(a.Status), Quality: a.Quality, Path: a.Path,
		CoverURL: albumCoverURL(a.ID), CoverArchiveURL: manualBlank(a.MBID, musicbrainz.CoverArtURL(a.MBID)), Manual: a.Manual(),
	}
}

func (s *Server) toMusicArtistPayload(a music.Artist, profiles []music.Profile, who func(int64) *userRef) musicArtistPayload {
	p, _ := s.resolveMusicProfile(profiles, a.ProfileID)
	folderPath := ""
	if root := s.musicRoot(); root != "" {
		folderPath = filepath.Join(root, music.ArtistFolder(a.FolderBase(), music.Sanitizer(s.musicSanitizer())))
	}
	return musicArtistPayload{
		ID: a.ID, MBID: a.MBID, Name: a.Name, SortName: a.SortName, Disambiguation: a.Disambiguation,
		FolderName: a.FolderName, FolderPath: folderPath,
		Monitored: a.Monitored, MonitorNew: a.MonitorNew, ProfileID: a.ProfileID, ProfileName: p.Name,
		AddedAt: a.AddedAt, AddedBy: who(a.AddedBy), CoverURL: artistCoverURL(a.ID), ImageURL: artistCoverURL(a.ID), Manual: a.Manual(),
	}
}

// musicID parses the {id} path value.
func musicID(w http.ResponseWriter, r *http.Request, what string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "That isn't a valid "+what+" ID.")
		return 0, false
	}
	return id, true
}

// loadAlbum looks up the {id} album and its artist, answering 404/500 itself.
func (s *Server) loadAlbum(w http.ResponseWriter, r *http.Request) (music.Album, music.Artist, bool) {
	id, ok := musicID(w, r, "album")
	if !ok {
		return music.Album{}, music.Artist{}, false
	}
	album, err := s.MusicRepo.GetAlbum(id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "That album isn't in your library.")
		return music.Album{}, music.Artist{}, false
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return music.Album{}, music.Artist{}, false
	}
	artist, err := s.MusicRepo.GetArtist(album.ArtistID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return music.Album{}, music.Artist{}, false
	}
	return album, artist, true
}

// musicBrainzError answers a failed MusicBrainz call: 404 for an unknown
// id, 502 for anything else (the service is down or busy).
func musicBrainzError(w http.ResponseWriter, err error, notFound string) {
	if errors.Is(err, musicbrainz.ErrNotFound) {
		writeError(w, http.StatusNotFound, notFound)
		return
	}
	writeUpstreamError(w, "reach the music database", err)
}

// handleMusicSearchArtists finds artists on MusicBrainz by name, marking
// the ones already in the library.
func (s *Server) handleMusicSearchArtists(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeError(w, http.StatusBadRequest, "q is required")
		return
	}
	switch r.URL.Query().Get("type") {
	case "all":
		s.musicSearchAll(w, r, q)
		return
	case "album", "song":
		s.musicSearchAlbums(w, r, q, r.URL.Query().Get("type") == "song")
		return
	}
	found, err := s.MusicBrainz().SearchArtists(r.Context(), q, 25)
	if err != nil {
		musicBrainzError(w, err, "nothing found")
		return
	}
	// Best match first; artists with the same name and score are listed with
	// the newest one on top.
	sort.SliceStable(found, func(i, j int) bool {
		if found[i].Score != found[j].Score {
			return found[i].Score > found[j].Score
		}
		yi, yj := found[i].BeginYear(), found[j].BeginYear()
		if (yi == 0) != (yj == 0) {
			return yj == 0
		}
		return yi > yj
	})
	out := make([]musicArtistResultPayload, len(found))
	for i, a := range found {
		out[i] = musicArtistResultPayload{MBID: a.ID, Name: a.Name, SortName: a.SortName, Disambiguation: a.Disambiguation, Type: a.Type, Country: a.Country, Score: a.Score}
		if existing, ok, err := s.MusicRepo.GetArtistByMBID(a.ID); err == nil && ok {
			out[i].ArtistID = existing.ID
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// Monitoring choices when adding an artist.
const (
	monitorAll    = "all"    // every album, EP and single
	monitorFuture = "future" // only releases that are not out yet, and new ones found later
	monitorNone   = "none"   // nothing; the artist is only listed
)

// artistID is the shape of a music database ID: a UUID.
var artistID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type addArtistRequest struct {
	MBID      string `json:"mbid"`
	Monitor   string `json:"monitor"`   // all (default), future or none
	ProfileID int64  `json:"profileId"` // 0 = the default music profile
	SearchNow bool   `json:"searchNow"` // search for the monitored albums straight away
	// AlbumMBID (with monitor "none") monitors just this album of the artist.
	AlbumMBID  string `json:"albumMbid,omitempty"`
	AlbumTitle string `json:"albumTitle,omitempty"` // for the request list only
	// Song (with AlbumMBID) makes only that song of the album wanted: "Add
	// only this song". The album is added and searched as a whole.
	Song string `json:"song,omitempty"`
}

// handleAddArtist adds an artist from MusicBrainz with its albums, EPs and
// singles (studio releases; live albums and compilations are left out), and
// monitors them as asked: all, only future releases, or none.
func (s *Server) handleAddArtist(w http.ResponseWriter, r *http.Request) {
	if s.mustRequest(r) {
		s.fileRequest(w, r, "music")
		return
	}
	var req addArtistRequest
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.MBID) == "" {
		writeError(w, http.StatusBadRequest, "mbid is required")
		return
	}
	req.MBID = strings.TrimSpace(req.MBID)
	if !artistID.MatchString(req.MBID) {
		writeError(w, http.StatusBadRequest, "That artist ID doesn't look right. Search for the artist and pick them from the results.")
		return
	}
	if req.Monitor == "" {
		req.Monitor = monitorAll
	}
	if req.Monitor != monitorAll && req.Monitor != monitorFuture && req.Monitor != monitorNone {
		writeError(w, http.StatusBadRequest, `monitor must be "all", "future" or "none"`)
		return
	}
	profiles, err := s.MusicRepo.ListProfiles()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if req.ProfileID != 0 {
		if p, _ := s.resolveMusicProfile(profiles, req.ProfileID); p.ID != req.ProfileID {
			writeError(w, http.StatusBadRequest, "There's no music profile with that ID.")
			return
		}
	}
	if existing, ok, err := s.MusicRepo.GetArtistByMBID(req.MBID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	} else if ok {
		writeError(w, http.StatusConflict, fmt.Sprintf("%s is already in your library", existing.Name))
		return
	}

	userID, byline := requester(r)
	how := addOrigin(r)
	artist, albums, err := s.addArtistFromMusicBrainz(r.Context(), req.MBID, req.Monitor, req.ProfileID, userID, how)
	if errors.Is(err, music.ErrArtistExists) {
		writeError(w, http.StatusConflict, "That artist is already in your library.")
		return
	}
	if err != nil {
		musicBrainzError(w, err, "Couldn't find that artist in the music database.")
		return
	}
	_ = s.QueueRepo.LogActivity(0, "added", fmt.Sprintf("%s added to the music library with %s%s", artist.Name, plural(len(albums), "release"), byline))
	if want := strings.TrimSpace(req.AlbumMBID); want != "" {
		found := false
		for i, a := range albums {
			if a.MBID != want {
				continue
			}
			found = true
			if !a.Monitored {
				if err := s.MusicRepo.SetAlbumMonitored(a.ID, true); err != nil {
					writeError(w, http.StatusInternalServerError, err.Error())
					return
				}
				albums[i].Monitored = true
			}
			s.wantOnlySong(a.ID, req.Song)
		}
		// A soundtrack or compilation found through one of its songs is not in
		// the artist's own list of albums: it is added to the artist all the same.
		if !found && mbidPattern.MatchString(want) {
			if added, err := s.addAlbumByMBID(r.Context(), artist.ID, want, origin.Origin{Kind: how.Kind, Name: how.Name, UserID: userID}); err == nil {
				s.wantOnlySong(added.ID, req.Song)
				albums = append(albums, added)
			} else {
				slog.Info("music: add the album picked with the artist", "album", want, "err", err)
			}
		}
	}
	if req.SearchNow {
		by := userOrigin(r, origin.Search)
		s.background(func() {
			s.searchArtistAlbums(withGrabBy(context.Background(), by), artist.ID)
		})
	}
	payload := s.toMusicArtistPayload(artist, profiles, s.accountNames())
	payload.Albums = make([]musicAlbumPayload, 0, len(albums))
	for _, a := range albums {
		payload.AlbumCount++
		if a.Monitored {
			payload.MonitoredCount++
		}
		payload.Albums = append(payload.Albums, toMusicAlbumPayload(a))
	}
	writeJSON(w, http.StatusCreated, payload)
}

// addArtistFromMusicBrainz looks an artist and its release groups up and
// adds them. monitor is all, future or none; how is how the artist came into
// the library (its albums come the same way, by userID).
func (s *Server) addArtistFromMusicBrainz(ctx context.Context, mbid, monitor string, profileID, userID int64, how origin.Origin) (music.Artist, []music.Album, error) {
	mb := s.MusicBrainz()
	a, err := mb.GetArtist(ctx, mbid)
	if err != nil {
		return music.Artist{}, nil, err
	}
	all, err := mb.ArtistReleaseGroups(ctx, mbid, nil, true)
	if err != nil {
		return music.Artist{}, nil, err
	}
	// The library's filter decides what is added. Groups the bootleg test has
	// not looked at yet are added once it has, so adding the artist does not
	// wait for one request per release.
	groups, later := s.passingGroups(ctx, s.libraryMusicFilter(), all, false)
	today := time.Now().UTC().Format("2006-01-02")
	toAlbum := func(g musicbrainz.ReleaseGroup) music.Album {
		return music.Album{
			MBID: g.ID, Title: g.Title, Type: albumType(g.PrimaryType), ReleaseDate: g.FirstReleaseDate,
			Monitored: monitor == monitorAll || (monitor == monitorFuture && !albumReleased(g.FirstReleaseDate, today)),
			Origin:    origin.Origin{Kind: how.Kind, Name: how.Name, UserID: userID},
		}
	}
	albums := make([]music.Album, 0, len(groups))
	for _, g := range groups {
		albums = append(albums, toAlbum(g))
	}
	artist, added, err := s.MusicRepo.AddArtist(music.Artist{
		MBID: a.ID, Name: a.Name, SortName: a.SortName, Disambiguation: a.Disambiguation,
		FolderName: s.defaultArtistFolder(a.Name, a.Disambiguation),
		Monitored:  monitor != monitorNone, MonitorNew: monitor != monitorNone, ProfileID: profileID, AddedBy: userID, Origin: how,
	}, albums)
	if err == nil && len(later) > 0 {
		s.background(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
			defer cancel()
			status := s.resolveGroups(ctx, groupIDs(later))
			var more []music.Album
			for _, g := range later {
				if official, known := status[g.ID]; known && !official {
					continue
				}
				more = append(more, toAlbum(g))
			}
			if _, err := s.MusicRepo.AddAlbums(artist.ID, more); err != nil {
				slog.Warn("music: add checked releases", "artist", artist.Name, "err", err)
			}
		})
	}
	return artist, added, err
}

// defaultArtistFolder is the folder name a new artist starts with: "" (named
// after the artist) unless another artist in the library has the same name
// and MusicBrainz gave a disambiguation, then "Name (disambiguation)".
func (s *Server) defaultArtistFolder(name, disambiguation string) string {
	d := strings.TrimSpace(disambiguation)
	if d == "" {
		return ""
	}
	list, err := s.MusicRepo.ListArtists()
	if err != nil {
		return ""
	}
	if !sameNameInLibrary(name, list) {
		return ""
	}
	folder, err := music.CleanFolderName(name+" ("+d+")", music.Sanitizer(s.musicSanitizer()))
	if err != nil {
		return ""
	}
	return folder
}

// sameNameInLibrary reports whether an artist of that name is in the list.
func sameNameInLibrary(name string, list []music.ArtistSummary) bool {
	key := music.NormalizeName(name)
	for _, o := range list {
		if music.NormalizeName(o.Name) == key {
			return true
		}
	}
	return false
}

func groupIDs(groups []musicbrainz.ReleaseGroup) []string {
	ids := make([]string, len(groups))
	for i, g := range groups {
		ids[i] = g.ID
	}
	return ids
}

// albumType maps a MusicBrainz primary type onto album, ep or single.
func albumType(primary string) string {
	switch strings.ToLower(primary) {
	case "ep":
		return music.TypeEP
	case "single":
		return music.TypeSingle
	}
	return music.TypeAlbum
}

// albumReleased reports whether a release date ("YYYY[-MM[-DD]]") is today
// or earlier. An unknown date counts as not released yet (MusicBrainz lists
// announced albums without one).
func albumReleased(date, today string) bool {
	return date != "" && date <= today
}

// handleListArtists lists the artists in the library with album counts.
func (s *Server) handleListArtists(w http.ResponseWriter, r *http.Request) {
	list, err := s.MusicRepo.ListArtists()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	profiles, err := s.MusicRepo.ListProfiles()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	who := s.accountNames()
	out := make([]musicArtistPayload, len(list))
	for i, a := range list {
		out[i] = s.toMusicArtistPayload(a.Artist, profiles, who)
		out[i].AlbumCount, out[i].MonitoredCount, out[i].DownloadedCount = a.Albums, a.Monitored, a.Downloaded
	}
	writeJSON(w, http.StatusOK, out)
}

// handleGetArtist returns one artist with its albums, EPs and singles.
func (s *Server) handleGetArtist(w http.ResponseWriter, r *http.Request) {
	id, ok := musicID(w, r, "artist")
	if !ok {
		return
	}
	artist, err := s.MusicRepo.GetArtist(id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "That artist isn't in your library.")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	albums, err := s.MusicRepo.ListAlbums(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	profiles, err := s.MusicRepo.ListProfiles()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	who := s.accountNames()
	admin := isAdminRequest(r)
	out := s.toMusicArtistPayload(artist, profiles, who)
	if admin { // who added what is for administrators, as for movies and shows
		out.Origin = originOut(artist.Origin, who(artist.AddedBy))
	}
	fp := s.artistFilterPayload(id)
	out.Filter = &fp
	out.Albums = make([]musicAlbumPayload, 0, len(albums))
	for _, a := range albums {
		out.AlbumCount++
		if a.Monitored {
			out.MonitoredCount++
		}
		if a.Status == music.StatusDownloaded {
			out.DownloadedCount++
		}
		ap := toMusicAlbumPayload(a)
		if admin {
			ap.Origin = originOut(a.Origin, who(a.Origin.UserID))
		} else {
			ap.Path = "" // only administrators see where the files lie
		}
		out.Albums = append(out.Albums, ap)
	}
	writeJSON(w, http.StatusOK, out)
}

// handleGetAlbum returns one album with its tracklist and which tracks have
// a file.
func (s *Server) handleGetAlbum(w http.ResponseWriter, r *http.Request) {
	album, artist, ok := s.loadAlbum(w, r)
	if !ok {
		return
	}
	tracks, err := s.MusicRepo.ListTracks(album.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := toMusicAlbumPayload(album)
	if isAdminRequest(r) {
		out.Origin = originOut(album.Origin, s.accountNames()(album.Origin.UserID))
	} else {
		out.Path = "" // only administrators see where the files lie
	}
	out.ArtistName = artist.Name
	out.Tracks = make([]musicTrackPayload, len(tracks))
	for i, t := range tracks {
		out.Tracks[i] = musicTrackPayload{ID: t.ID, Disc: t.Disc, Position: t.Position, Title: t.Title, LengthMs: t.LengthMs, HasFile: t.FilePath != "", FilePath: fileLabel(r, t.FilePath), Monitored: t.Monitored}
	}
	out.OnlySong, _ = s.MusicRepo.OnlySong(album.ID)
	writeJSON(w, http.StatusOK, out)
}

// handleSetAlbumMonitored switches monitoring on or off for one album, with a
// body of {"monitored": true} or {"monitored": false}.
func (s *Server) handleSetAlbumMonitored(w http.ResponseWriter, r *http.Request) {
	id, ok := musicID(w, r, "album")
	if !ok {
		return
	}
	var req struct {
		Monitored bool `json:"monitored"`
		// Song, when sent, makes only that song of the album wanted ("Add
		// only this song"); an empty one makes every track wanted again.
		Song *string `json:"song"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Couldn't read that request. Reload the page and try again.")
		return
	}
	err := s.MusicRepo.SetAlbumMonitored(id, req.Monitored)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "That album isn't in your library.")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if req.Song != nil {
		if strings.TrimSpace(*req.Song) == "" {
			s.wantAllTracks(id)
		} else {
			s.wantOnlySong(id, *req.Song)
		}
	}
	writeJSON(w, http.StatusOK, nil)
}

// handleAlbumEvents lists an album's own activity log, newest first (at most
// 200 events): searches and why nothing was taken, grabs, download steps,
// imports and failures.
func (s *Server) handleAlbumEvents(w http.ResponseWriter, r *http.Request) {
	album, _, ok := s.loadAlbum(w, r)
	if !ok {
		return
	}
	events, err := s.QueueRepo.AlbumEvents(album.ID, maxItemEvents)
	writeItemEvents(w, events, err, isAdminRequest(r))
}

// handleDeleteArtist removes an artist and its albums from the library. Its
// downloads are always cancelled and their working folders deleted; with
// ?deleteFiles=true the album folders in the music library go too (only
// folders inside the music folder, never anything outside it).
func (s *Server) handleDeleteArtist(w http.ResponseWriter, r *http.Request) {
	id, ok := musicID(w, r, "artist")
	if !ok {
		return
	}
	if _, err := s.removeArtist(id, r.URL.Query().Get("deleteFiles") == "true"); err != nil {
		writeRemoveError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, nil)
}

// removeArtist takes one artist out of the music library. Their downloads
// are cancelled either way; the album folders are deleted only when
// deleteFiles is set. It returns the artist's name; the error is a
// *removeProblem when the person can be told what went wrong.
func (s *Server) removeArtist(id int64, deleteFiles bool) (string, error) {
	artist, err := s.MusicRepo.GetArtist(id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", &removeProblem{http.StatusNotFound, "That artist isn't in your library."}
	}
	if err != nil {
		return "", &removeProblem{http.StatusInternalServerError, err.Error()}
	}
	albums, err := s.MusicRepo.ListAlbums(id)
	if err != nil {
		return artist.Name, &removeProblem{http.StatusInternalServerError, err.Error()}
	}
	root := s.musicRoot()
	var folders []string
	if deleteFiles {
		for _, a := range albums {
			if a.Path != "" {
				folders = append(folders, a.Path)
			}
		}
		if err := checkRemovable(root, folders); err != nil {
			return artist.Name, &removeProblem{http.StatusConflict, err.Error()}
		}
	}
	albumIDs := map[int64]bool{}
	for _, a := range albums {
		albumIDs[a.ID] = true
	}
	if err := s.removeAlbumDownloads(albumIDs, artist.Name); err != nil {
		return artist.Name, &removeProblem{http.StatusInternalServerError, err.Error()}
	}
	if deleteFiles {
		// A download that was importing when it was cancelled finishes its
		// import first, so an album may have a folder now that it did not
		// have a moment ago. That folder goes too.
		if now, err := s.MusicRepo.ListAlbums(id); err == nil {
			albums, folders = now, folders[:0]
			for _, a := range now {
				if a.Path != "" {
					folders = append(folders, a.Path)
				}
			}
			if err := checkRemovable(root, folders); err != nil {
				return artist.Name, &removeProblem{http.StatusConflict, err.Error()}
			}
		}
	}
	for _, f := range folders {
		if _, err := s.discardFolder(root, f, artist.Name+" - "+filepath.Base(f)); err != nil {
			return artist.Name, &removeProblem{http.StatusInternalServerError, err.Error()}
		}
		cleanup.PruneEmptyFolders(root, filepath.Dir(f)) // the artist folder, once empty
	}
	if err := s.MusicRepo.DeleteArtist(id); err != nil {
		return artist.Name, &removeProblem{http.StatusInternalServerError, err.Error()}
	}
	s.forgetManualCovers(albums)
	msg := artist.Name + " removed from the music library"
	if len(folders) > 0 {
		msg += fmt.Sprintf(", with %s", plural(len(folders), "album folder"))
	}
	_ = s.QueueRepo.LogActivity(0, "removed", msg)
	return artist.Name, nil
}

// removeAlbumDownloads cancels and forgets every download of the given
// albums, deleting their working folders (like removeDownloadsFor for
// movies and shows).
func (s *Server) removeAlbumDownloads(albumIDs map[int64]bool, title string) error {
	items, err := s.QueueRepo.List()
	if err != nil {
		return err
	}
	cancelled := 0
	for _, it := range items {
		if it.AlbumID == 0 || !albumIDs[it.AlbumID] {
			continue
		}
		running := s.pipelines.cancel(it.ID, cancelWait)
		if s.torrents.stopQueue(it.ID) {
			running = true
		}
		if running || isActiveStatus(it.Status) {
			cancelled++
		}
		ref, inClient := s.clientRefFor(it)
		s.removeWorkDir(s.workDirFor(it.ID))
		_ = s.QueueRepo.Delete(it.ID)
		s.removeFromClient(ref, inClient, false)
	}
	if cancelled > 0 {
		_ = s.QueueRepo.LogActivity(0, "removed", fmt.Sprintf("Cancelled %s of %s and removed their files from the downloads folder", plural(cancelled, "download"), title))
	}
	return nil
}

// musicWantedPayload is one album automation is still looking for.
type musicWantedPayload struct {
	musicAlbumPayload
	ProfileName  string `json:"profileName"`
	Cutoff       string `json:"cutoff,omitempty"`
	LastSearch   string `json:"lastSearch,omitempty"`
	LastSearchAt string `json:"lastSearchAt,omitempty"`
}

// handleMusicWanted lists what automation is still looking for (?kind=):
// "missing" (default: monitored albums of monitored artists, out already,
// nothing downloaded) or "cutoff" (downloaded below the profile cutoff, or
// only on a fallback profile).
func (s *Server) handleMusicWanted(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	if kind == "" {
		kind = "missing"
	}
	if kind != "missing" && kind != "cutoff" {
		writeError(w, http.StatusBadRequest, `kind must be "missing" or "cutoff"`)
		return
	}
	wanted, err := s.wantedAlbums(kind == "cutoff")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	albumIDs := make([]int64, len(wanted))
	for i, wa := range wanted {
		albumIDs[i] = wa.album.ID
	}
	searches, _ := s.QueueRepo.LastAlbumSearches(albumIDs)
	out := make([]musicWantedPayload, 0, len(wanted))
	for _, wa := range wanted {
		p := musicWantedPayload{musicAlbumPayload: toMusicAlbumPayload(wa.album), ProfileName: wa.profile.Name}
		p.ArtistName = wa.artist.Name
		if kind == "cutoff" {
			p.Cutoff = string(wa.profile.Cutoff)
		}
		if e, ok := searches[wa.album.ID]; ok {
			p.LastSearch, p.LastSearchAt = e.Message, e.At
		}
		out = append(out, p)
	}
	writeJSON(w, http.StatusOK, out)
}

// wantedAlbum is an album automation looks for, with its artist and profile.
type wantedAlbum struct {
	album   music.Album
	artist  music.Artist
	profile music.Profile
}

// wantedAlbums lists the monitored albums that are
// missing (and out already) or, with upgrades set, downloaded but wanting
// an upgrade.
func (s *Server) wantedAlbums(upgrades bool) ([]wantedAlbum, error) {
	artists, err := s.MusicRepo.ListArtists()
	if err != nil {
		return nil, err
	}
	profiles, err := s.MusicRepo.ListProfiles()
	if err != nil {
		return nil, err
	}
	byID := map[int64]music.Artist{}
	for _, a := range artists {
		byID[a.ID] = a.Artist
	}
	albums, err := s.MusicRepo.ListAllAlbums()
	if err != nil {
		return nil, err
	}
	today := time.Now().UTC().Format("2006-01-02")
	var out []wantedAlbum
	for _, al := range albums {
		// The album's own flag decides; the artist's only says whether new
		// releases are picked up (see handleUpdateArtist).
		artist, ok := byID[al.ArtistID]
		if !ok || !al.Monitored {
			continue
		}
		profile, ok := s.resolveMusicProfile(profiles, artist.ProfileID)
		if !ok {
			slog.Warn("music: no quality profiles")
			return nil, nil
		}
		switch {
		case !upgrades && al.Status == music.StatusMissing && (albumReleased(al.ReleaseDate, today) || al.Manual()):
		case upgrades && al.Status == music.StatusDownloaded && profile.WantsUpgrade(music.Tier(al.Quality)):
		default:
			continue
		}
		out = append(out, wantedAlbum{album: al, artist: artist, profile: profile})
	}
	return out, nil
}

// musicSearchAlbums answers a music search by album title, or by song title
// with the albums the song is on (#143): a soundtrack can be found by a song
// from the film. The answer has the shape of a Discover album, marked when it
// is already in the library.
func (s *Server) musicSearchAlbums(w http.ResponseWriter, r *http.Request, q string, bySong bool) {
	var found []musicbrainz.FoundAlbum
	var err error
	if bySong {
		found, err = s.MusicBrainz().SearchSongs(r.Context(), q, 25)
	} else {
		found, err = s.MusicBrainz().SearchAlbums(r.Context(), q, 25)
	}
	if err != nil {
		musicBrainzError(w, err, "nothing found")
		return
	}
	cands := make([]discoverCandidate, 0, len(found))
	songs := make([]string, 0, len(found))
	for _, f := range found {
		typ := strings.ToLower(f.PrimaryType)
		if t, ok := discoverType(f.PrimaryType); ok {
			typ = t
		}
		cands = append(cands, discoverCandidate{mbid: f.ID, title: f.Title, typ: typ, artistName: f.ArtistName, artistMBID: f.ArtistID, date: f.FirstReleaseDate})
		songs = append(songs, f.Song)
	}
	items, err := s.discoverItems(cands)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	for i := range items {
		items[i].Song = songs[i]
	}
	writeJSON(w, http.StatusOK, items)
}
